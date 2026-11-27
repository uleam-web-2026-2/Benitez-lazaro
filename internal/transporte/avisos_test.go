package transporte

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/comentarios/servicio"
	"COMUNITARIO/internal/modelos"
)

const origenDePrueba = "http://localhost:5173"

var secretoDePrueba = []byte("secreto-de-prueba")

// tokenDe firma un token real para el usuario indicado.
func tokenDe(t *testing.T, id uint, login, rol string) string {
	t.Helper()
	token, err := auth.Firmar(auth.Claims{UsuarioID: id, Login: login, Rol: rol,
		Expira: time.Now().Add(time.Hour).Unix()}, secretoDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// servidorDeAvisos levanta un servidor de verdad, en un puerto libre, solo con
// la ruta /ws. Devuelve su dirección ws:// y los avisos, para enviar.
func servidorDeAvisos(t *testing.T) (string, *Avisos) {
	t.Helper()
	avisos := NuevosAvisos(secretoDePrueba, origenDePrueba)
	srv := httptest.NewServer(http.HandlerFunc(avisos.Conectar))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws", avisos
}

// conectar abre el WebSocket como lo abriría el front: con el token en la
// dirección y el Origin del front. Devuelve la conexión o la respuesta.
func conectar(t *testing.T, url, token, origen string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	if token != "" {
		url += "?token=" + token
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	cabeceras := http.Header{}
	if origen != "" {
		cabeceras.Set("Origin", origen)
	}
	return websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: cabeceras})
}

func TestWebSocketSinTokenResponde401(t *testing.T) {
	url, _ := servidorDeAvisos(t)
	_, resp, err := conectar(t, url, "", origenDePrueba)
	if err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 y llegó %v (err %v)", resp, err)
	}
}

func TestWebSocketDesdeOtroOrigenResponde403(t *testing.T) {
	url, _ := servidorDeAvisos(t)
	_, resp, err := conectar(t, url, tokenDe(t, 1, "jose", modelos.RolMiembro), "http://malo.example")
	if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("se esperaba 403 y llegó %v (err %v)", resp, err)
	}
}

func TestElAvisoLlegaSoloAlDueno(t *testing.T) {
	url, avisos := servidorDeAvisos(t)
	jose, _, err := conectar(t, url, tokenDe(t, 1, "jose", modelos.RolMiembro), origenDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	defer jose.CloseNow()
	eva, _, err := conectar(t, url, tokenDe(t, 3, "eva", modelos.RolMiembro), origenDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	defer eva.CloseNow()
	time.Sleep(100 * time.Millisecond) // que las dos queden suscritas

	avisos.Enviar(servicio.LlaveAviso(1), servicio.Aviso{Tipo: "estado_cambiado", ID: 7, Estado: "aprobado"})

	// A jose le llega, con tipo e id.
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	var recibido servicio.Aviso
	if err := wsjson.Read(ctx, jose, &recibido); err != nil {
		t.Fatalf("a jose no le llegó el aviso: %v", err)
	}
	if recibido.ID != 7 || recibido.Tipo != "estado_cambiado" {
		t.Fatalf("a jose le llegó %+v", recibido)
	}
	// A eva, en medio segundo, no le llega nada.
	ctxEva, cancelarEva := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancelarEva()
	var ajeno servicio.Aviso
	if err := wsjson.Read(ctxEva, eva, &ajeno); err == nil {
		t.Fatalf("a eva le llegó un aviso de jose: %+v", ajeno)
	}
}
