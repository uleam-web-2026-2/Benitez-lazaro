// Package api arma las rutas: aquí se ve qué ruta pide token y qué rol.
package api

import (
	"net/http"
	"os"
	"strings"
	"time"

	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/comentarios/handler"
	"COMUNITARIO/internal/modelos"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
)

// OrigenFront es el front de su máquina. Es el valor por defecto de
// ORIGENES_PERMITIDOS y el origen con el que se abre el WebSocket.
const OrigenFront = "http://localhost:5173"

// Origenes devuelve los fronts que pueden leer las respuestas (CORS). Salen de la
// variable ORIGENES_PERMITIDOS, separados por comas y sin barra al final.
// Nunca "*": se nombra cada front.
func Origenes() []string {
	crudo := os.Getenv("ORIGENES_PERMITIDOS")
	if crudo == "" {
		return []string{OrigenFront}
	}
	var lista []string
	for _, o := range strings.Split(crudo, ",") {
		if o = strings.TrimSpace(o); o != "" {
			lista = append(lista, o)
		}
	}
	return lista
}

func Router(h *handler.Manejador, a *auth.Manejador, secreto []byte, ws http.HandlerFunc) http.Handler {
	r := chi.NewRouter()
	// CORS arriba de todo: responde las peticiones previas (OPTIONS), que no tienen
	// manejador. Minimo privilegio: se nombra el front, no "*".
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: Origenes(),
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	r.Use(ipDelCliente(os.Getenv("CABECERA_IP"))) // anota la IP del cliente
	r.Use(registroSinConsulta)                    // sin la consulta: /ws lleva el token ahí

	// Pública y sin sesión: la usan Render y la revisión del docente.
	r.Get("/salud", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"estado":"ok"}`))
	})

	// Pública, pero con límite: 5 intentos por minuto por IP. El sexto, 429.
	r.With(httprate.LimitBy(5, time.Minute, porIP)).Post("/login", a.Login)
	r.With(httprate.LimitBy(10, time.Minute, porIP)).Post("/registro", a.Registro)

	// El WebSocket va FUERA del guardia: el navegador no deja poner Authorization,
	// así que el token va en la dirección y lo revisa Conectar antes de Accept.
	if ws != nil {
		r.Get("/ws", ws)
	}

	r.Group(func(r chi.Router) {
		r.Use(auth.Autenticar(secreto)) // desde aquí: pide token (401)

		r.Get("/comentarios", h.Listar)
		r.Post("/comentarios", h.Crear)
		r.Get("/comentarios/{id}", h.Obtener)
		h.RutasDePago(r)
		r.Post("/comentarios/{id}/pago-efectivo", h.PagarEfectivo)
		r.Post("/comentarios/{id}/pago-deuna", h.PagarDeUna)
		h.RutasIA(r)
		r.Get("/usuarios", h.ListarUsuarios)

		r.Group(func(r chi.Router) {
			r.Use(auth.RequiereRol(modelos.RolModerador)) // desde aquí: solo moderador (403)
			r.Patch("/comentarios/{id}/estado", h.CambiarEstado)
			r.Delete("/comentarios/{id}", h.Borrar)
			r.Post("/comentarios/{id}/pago-efectivo/confirmar", h.ConfirmarEfectivo)
			r.Post("/comentarios/{id}/pago-deuna/confirmar", h.ConfirmarDeUna)
		})
	})
	return r
}

// ipDelCliente elige de dónde sale la IP. En su máquina (sin cabecera), de la
// conexión. En Render, la conexión llega desde los proxies de Render y la IP del
// cliente viene en la cabecera que Cloudflare pone siempre (CF-Connecting-IP):
// si un cliente la manda, Cloudflare la rechaza.
func ipDelCliente(cabecera string) func(http.Handler) http.Handler {
	if cabecera == "" {
		return middleware.ClientIPFromRemoteAddr
	}
	return middleware.ClientIPFromHeader(cabecera)
}

// porIP dice a quién se le cuenta cada petición: a la IP que anotó
// ipDelCliente. No se lee ninguna cabecera que el cliente pueda escribir.
func porIP(r *http.Request) (string, error) {
	ip := middleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}
