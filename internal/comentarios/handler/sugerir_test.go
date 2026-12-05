package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"COMUNITARIO/internal/asistente"

	"github.com/go-chi/chi/v5"
)

type modeloFijo struct{ tarda time.Duration }

func (m modeloFijo) Completar(ctx context.Context, _, _ string) (string, error) {
	select {
	case <-time.After(m.tarda):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return `{"entendido": true, "categoria_id": 1, "texto": "Mi router no enciende, ¿qué hago?"}`, nil
}

func rutasDeLaIA(m asistente.Modelo, limite int) http.Handler {
	temas := []asistente.Categoria{{ID: 1, Nombre: "Dudas técnicas"}}
	r := chi.NewRouter()
	(&Sugeridor{
		Asistente: asistente.Nuevo(m, temas, 300*time.Millisecond),
		Limite:    limite,
		// En la prueba no hay token: quién llama se lee de una cabecera.
		Clave: func(r *http.Request) string { return r.Header.Get("X-Quien") },
	}).Rutas(r)
	return r
}

func pedirSugerencia(h http.Handler, quien string) *httptest.ResponseRecorder {
	p := httptest.NewRequest("POST", "/comentarios/sugerir", strings.NewReader(`{"texto": "mi router no enciende"}`))
	p.Header.Set("X-Quien", quien)
	g := httptest.NewRecorder()
	h.ServeHTTP(g, p)
	return g
}

func TestSugerirResponde200ConLaSugerencia(t *testing.T) {
	g := pedirSugerencia(rutasDeLaIA(modeloFijo{}, 5), "ana")
	if g.Code != http.StatusOK || !strings.Contains(g.Body.String(), `"categoria_id":1`) {
		t.Fatalf("%d %s", g.Code, g.Body)
	}
}

func TestPasadoElLimiteDeLaIA429PorUsuario(t *testing.T) {
	h := rutasDeLaIA(modeloFijo{}, 3)
	for i := 1; i <= 3; i++ {
		if g := pedirSugerencia(h, "ana"); g.Code != http.StatusOK {
			t.Fatalf("llamada %d de ana: %d %s", i, g.Code, g.Body)
		}
	}
	if g := pedirSugerencia(h, "ana"); g.Code != http.StatusTooManyRequests {
		t.Fatalf("la cuarta de ana tenía que dar 429 y dio %d", g.Code)
	}
	// El límite es de cada usuario: eva todavía puede.
	if g := pedirSugerencia(h, "eva"); g.Code != http.StatusOK {
		t.Fatalf("eva: %d", g.Code)
	}
}

func TestConElModeloLentoRespondeATiempoConUnMensaje(t *testing.T) {
	h := rutasDeLaIA(modeloFijo{tarda: time.Minute}, 10)
	inicio := time.Now()
	g := pedirSugerencia(h, "ana")
	if g.Code != http.StatusServiceUnavailable || !strings.Contains(g.Body.String(), "a mano") {
		t.Fatalf("%d %s", g.Code, g.Body)
	}
	if time.Since(inicio) > 2*time.Second {
		t.Fatalf("tardó %v", time.Since(inicio))
	}
}
