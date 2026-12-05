package api

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegistroNoEscribeElTokenDeLaDireccion(t *testing.T) {
	var salida bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&salida, nil)))
	defer slog.SetDefault(anterior)

	h := registroSinConsulta(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/ws?token=abc.secreto.123", nil))

	if strings.Contains(salida.String(), "secreto") {
		t.Fatalf("el registro escribió el token: %s", salida.String())
	}
	if !strings.Contains(salida.String(), `"ruta":"/ws"`) {
		t.Fatalf("el registro no anotó la ruta: %s", salida.String())
	}
}
