package reportes

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// fuenteFalsa: dos autores, cada uno con un comentario.
type fuenteFalsa struct{}

func (fuenteFalsa) ComentariosPorEstado() ([]ConteoEstado, error) {
	return []ConteoEstado{{"aprobado", 3}, {"destacado", 1}, {"pendiente", 2}}, nil
}
func (fuenteFalsa) TopAutores(limite int) ([]Autor, error) {
	return []Autor{{1, "José", 4, 1}, {2, "Eva", 2, 0}}, nil
}
func (fuenteFalsa) Autor(id uint) (*Autor, error) { return &Autor{id, "José", 4, 1}, nil }
func (fuenteFalsa) Recientes(uid uint, limite int) ([]Comentario, error) {
	return []Comentario{{10, uid, "Gracias por la ayuda", "aprobado"}}, nil
}

func servidor(t *testing.T) http.Handler {
	t.Helper()
	esquema, err := Esquema(Nuevo(fuenteFalsa{}))
	if err != nil {
		t.Fatal(err)
	}
	return Manejador(esquema, func(token string) (Quien, error) {
		switch token {
		case "moderador":
			return Quien{UsuarioID: 2, Modera: true}, nil
		case "miembro":
			return Quien{UsuarioID: 1}, nil
		}
		return Quien{}, errors.New("token inválido")
	})
}

func pedir(t *testing.T, h http.Handler, token, consulta string) (int, string) {
	t.Helper()
	cuerpo := `{"query":"` + consulta + `"}`
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(cuerpo))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func TestSinTokenEs401(t *testing.T) {
	if c, _ := pedir(t, servidor(t), "", "{ resumenPorEstado { estado } }"); c != 401 {
		t.Fatalf("sin token: %d", c)
	}
	if c, _ := pedir(t, servidor(t), "falso", "{ resumenPorEstado { estado } }"); c != 401 {
		t.Fatalf("token falso: %d", c)
	}
}

func TestMiembroEs403SinDatos(t *testing.T) {
	for _, q := range []string{"{ resumenPorEstado { estado total } }", "{ topAutores { nombre } }"} {
		c, cuerpo := pedir(t, servidor(t), "miembro", q)
		if c != 403 || !strings.Contains(cuerpo, "403:") || strings.Contains(cuerpo, "José") {
			t.Fatalf("%s -> %d %s", q, c, cuerpo)
		}
	}
}

func TestModeradorVeLosDosReportes(t *testing.T) {
	c, cuerpo := pedir(t, servidor(t), "moderador", "{ resumenPorEstado { estado total } topAutores(limite: 2) { nombre comentarios destacados } }")
	if c != 200 || !strings.Contains(cuerpo, `"pendiente"`) || !strings.Contains(cuerpo, "Eva") {
		t.Fatalf("%d %s", c, cuerpo)
	}
}

func TestLimiteFueraDeRangoEs422EnElError(t *testing.T) {
	c, cuerpo := pedir(t, servidor(t), "moderador", "{ topAutores(limite: 99) { nombre } }")
	if c != 200 || !strings.Contains(cuerpo, "422:") {
		t.Fatalf("%d %s", c, cuerpo)
	}
}

// Dentro del límite: la consulta de la pantalla (autor -> recientes -> autor).
func TestConsultaProfundaPeroPermitida(t *testing.T) {
	q := "{ topAutores(limite: 1) { nombre recientes(limite: 1) { texto autor { nombre } } } }"
	if c, cuerpo := pedir(t, servidor(t), "moderador", q); c != 200 || !strings.Contains(cuerpo, "Gracias") {
		t.Fatalf("%d %s", c, cuerpo)
	}
}

// Pasa el límite: se rechaza sin ejecutar nada.
func TestConsultaMasProfundaQueElLimiteEs400(t *testing.T) {
	q := "{ topAutores { recientes { autor { recientes { autor { recientes { autor { nombre } } } } } } } }"
	c, cuerpo := pedir(t, servidor(t), "moderador", q)
	t.Log(cuerpo)
	if c != 400 || strings.Contains(cuerpo, "José") {
		t.Fatalf("%d %s", c, cuerpo)
	}
}

func TestSoloPost(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/graphql", nil)
	rec := httptest.NewRecorder()
	servidor(t).ServeHTTP(rec, req)
	if rec.Code != 405 {
		t.Fatal(rec.Code)
	}
}

// docs/esquema.graphql tiene que ser el mismo texto que usa el servidor.
func TestEsquemaDeLaDocumentacionEsElMismo(t *testing.T) {
	doc, err := os.ReadFile("../../docs/esquema.graphql")
	if err != nil {
		t.Fatal(err)
	}
	if string(doc) != textoEsquema {
		t.Fatal("docs/esquema.graphql no coincide con internal/reportes/esquema.graphql")
	}
}
