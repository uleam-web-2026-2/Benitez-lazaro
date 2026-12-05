package herramientas

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/comentarios/servicio"
	"COMUNITARIO/internal/modelos"
)

// repoEnMemoria: tres comentarios, dos de jose (usuario 1) y uno de eva (usuario 2). Las
// pruebas del servidor MCP no necesitan base: prueban la puerta, no el almacén.
type repoEnMemoria struct {
	servicio.Repositorio
	todos []modelos.Comentario
}

func (r *repoEnMemoria) ListarComentarios(estado string, page, limit int) ([]modelos.Comentario, error) {
	var filtrados []modelos.Comentario
	for _, c := range r.todos {
		if estado == "" || c.Estado == estado {
			filtrados = append(filtrados, c)
		}
	}
	desde := (page - 1) * limit
	if desde >= len(filtrados) {
		return nil, nil
	}
	hasta := desde + limit
	if hasta > len(filtrados) {
		hasta = len(filtrados)
	}
	return filtrados[desde:hasta], nil
}
func (r *repoEnMemoria) ObtenerComentario(id uint) (*modelos.Comentario, error) {
	if id == 0 || int(id) > len(r.todos) {
		return nil, modelos.ErrNoEncontrado
	}
	c := r.todos[id-1]
	return &c, nil
}
func (r *repoEnMemoria) GuardarComentario(c *modelos.Comentario) error {
	r.todos[c.ID-1] = *c
	return nil
}
func (r *repoEnMemoria) EnTransaccion(fn func(servicio.Repositorio) error) error { return fn(r) }

var secretoDePruebas = []byte("secreto-de-las-pruebas-mcp")

func servidorMCP(t *testing.T) (string, *repoEnMemoria) {
	t.Helper()
	repo := &repoEnMemoria{todos: []modelos.Comentario{
		{ID: 1, UsuarioID: 1, Texto: "de jose", Estado: modelos.EstadoPendiente},
		{ID: 2, UsuarioID: 2, Texto: "de eva", Estado: modelos.EstadoPendiente},
		{ID: 3, UsuarioID: 1, Texto: "otro de jose", Estado: modelos.EstadoAprobado},
	}}
	srv := httptest.NewServer(Manejador(Nuevo(servicio.Nuevo(repo)), secretoDePruebas))
	t.Cleanup(srv.Close)
	return srv.URL + "/mcp", repo
}

func token(t *testing.T, usuarioID uint, login, rol string) string {
	t.Helper()
	tk, err := auth.Firmar(auth.Claims{UsuarioID: usuarioID, Login: login, Rol: rol,
		Expira: time.Now().Add(time.Hour).Unix()}, secretoDePruebas)
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

// conBearer agrega la cabecera a cada petición, como el programa del hito.
type conBearer struct{ token string }

func (c conBearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.token)
	return http.DefaultTransport.RoundTrip(r)
}

// conectar abre una sesión con el cliente del SDK oficial. Con bearer, el token va en la
// cabecera; si no, en la dirección (?token=).
func conectar(t *testing.T, url, tk string, bearer bool) (*mcp.ClientSession, error) {
	t.Helper()
	transporte := &mcp.StreamableClientTransport{Endpoint: url, MaxRetries: -1}
	if bearer {
		transporte.HTTPClient = &http.Client{Transport: conBearer{tk}}
	} else if tk != "" {
		transporte.Endpoint += "?token=" + tk
	}
	cliente := mcp.NewClient(&mcp.Implementation{Name: "cliente-de-pruebas", Version: "1"}, nil)
	sesion, err := cliente.Connect(context.Background(), transporte, nil)
	if err == nil {
		t.Cleanup(func() { sesion.Close() })
	}
	return sesion, err
}

func llamar(t *testing.T, s *mcp.ClientSession, nombre string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: nombre, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func texto(r *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func TestListaLasHerramientasConDescripcionYParametros(t *testing.T) {
	url, _ := servidorMCP(t)
	s, err := conectar(t, url, token(t, 1, "jose", modelos.RolMiembro), true)
	if err != nil {
		t.Fatal(err)
	}
	lista, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista.Tools) < 3 {
		t.Fatalf("hay %d herramientas", len(lista.Tools))
	}
	for _, h := range lista.Tools {
		esquema, _ := json.Marshal(h.InputSchema)
		if h.Description == "" || !strings.Contains(string(esquema), `"properties"`) {
			t.Errorf("%s: sin descripción o sin parámetros: %s", h.Name, esquema)
		}
	}
}

func TestCadaQuienVeSoloLoSuyo(t *testing.T) {
	url, _ := servidorMCP(t)
	for _, bearer := range []bool{true, false} { // con la cabecera y con ?token=
		s, err := conectar(t, url, token(t, 2, "eva", modelos.RolMiembro), bearer)
		if err != nil {
			t.Fatalf("bearer=%v: %v", bearer, err)
		}
		res := llamar(t, s, "mis_comentarios", map[string]any{})
		if res.IsError || !strings.Contains(texto(res), `"de eva"`) || strings.Contains(texto(res), "jose") {
			t.Fatalf("bearer=%v, eva ve: %s", bearer, texto(res))
		}
		// El comentario 1 es de jose y está pendiente: eva no lo puede abrir.
		if res := llamar(t, s, "ver_comentario", map[string]any{"id": 1}); !res.IsError || !strings.HasPrefix(texto(res), "403") {
			t.Fatalf("bearer=%v, eva abrió el pendiente de jose: %s", bearer, texto(res))
		}
	}
}

func TestSinTokenSeRechaza(t *testing.T) {
	url, _ := servidorMCP(t)
	if _, err := conectar(t, url, "", false); err == nil {
		t.Fatal("sin token se conectó")
	}
	if _, err := conectar(t, url, "token-inventado", true); err == nil {
		t.Fatal("con un token inventado se conectó")
	}
}

func TestLaIANoPuedeMasQueLaPersona(t *testing.T) {
	url, repo := servidorMCP(t)
	jose, _ := conectar(t, url, token(t, 1, "jose", modelos.RolMiembro), true)
	res := llamar(t, jose, "cambiar_estado", map[string]any{"id": 1, "estado": "aprobado"})
	if !res.IsError || !strings.HasPrefix(texto(res), "403") || repo.todos[0].Estado != modelos.EstadoPendiente {
		t.Fatalf("jose: %s · el comentario quedó %s", texto(res), repo.todos[0].Estado)
	}
	luis, _ := conectar(t, url, token(t, 9, "luis", modelos.RolModerador), false)
	if res := llamar(t, luis, "cambiar_estado", map[string]any{"id": 1, "estado": "aprobado"}); res.IsError {
		t.Fatalf("luis: %s", texto(res))
	}
	if repo.todos[0].Estado != modelos.EstadoAprobado {
		t.Fatalf("luis aprobó y quedó %s", repo.todos[0].Estado)
	}
	// La misma máquina de estados: de aprobado no se vuelve a pendiente.
	if res := llamar(t, luis, "cambiar_estado", map[string]any{"id": 1, "estado": "pendiente"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("luis, transición prohibida: %s", texto(res))
	}
}
