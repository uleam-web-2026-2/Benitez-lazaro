package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

// registroSinConsulta anota cada petición sin la consulta de la dirección:
// el WebSocket lleva el token de sesión en ?token= y no debe quedar en los registros.
func registroSinConsulta(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		siguiente.ServeHTTP(ww, r)
		estado := ww.Status()
		if estado == 0 {
			estado = http.StatusOK
		}
		slog.Info("peticion", "metodo", r.Method, "ruta", r.URL.Path,
			"estado", estado, "bytes", ww.BytesWritten(),
			"ms", time.Since(inicio).Milliseconds())
	})
}
