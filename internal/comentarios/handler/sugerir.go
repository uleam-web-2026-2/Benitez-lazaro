package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"COMUNITARIO/internal/asistente"
	"COMUNITARIO/internal/auth"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
)

// Sugeridor atiende POST /comentarios/sugerir: el borrador entra, el tema y una
// redacción más clara salen. No se guarda nada: la persona decide y publica con
// el POST /comentarios de siempre.
type Sugeridor struct {
	Asistente *asistente.Asistente
	Limite    int                        // llamadas por usuario y por hora (el hito pide 20 o menos)
	Clave     func(*http.Request) string // a quién se le cuenta la llamada; por defecto, el usuario del token
}

// RutasIA registra la ruta solo si hay un asistente configurado.
func (m *Manejador) RutasIA(r chi.Router) {
	if m.IA != nil {
		m.IA.Rutas(r)
	}
}

// Rutas debe llamarse dentro del grupo que ya pide sesión: el límite cuenta por
// usuario, no por IP, así que va DESPUÉS del guardia.
func (s *Sugeridor) Rutas(r chi.Router) {
	clave := s.Clave
	if clave == nil {
		clave = func(r *http.Request) string {
			return strconv.FormatUint(uint64(auth.ClaimsDe(r).UsuarioID), 10)
		}
	}
	porHora := httprate.Limit(s.Limite, time.Hour,
		httprate.WithKeyFuncs(func(r *http.Request) (string, error) { return clave(r), nil }),
		httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Usaste el asistente muchas veces en la última hora. Puedes seguir escribiendo tu comentario a mano.",
				http.StatusTooManyRequests)
		}))
	r.With(porHora).Post("/comentarios/sugerir", s.sugerir)
}

func (s *Sugeridor) sugerir(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Texto string `json:"texto"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	inicio := time.Now()
	sug, err := s.Asistente.Sugerir(r.Context(), pedido.Texto)
	// Cada llamada se registra: quién, cuánto tardó y cómo terminó. Nunca la clave.
	slog.Info("ia", "usuario", s.quien(r), "ms", time.Since(inicio).Milliseconds(), "resultado", resultadoIA(err))
	switch {
	case err == nil:
		responderJSON(w, http.StatusOK, sug)
	case errors.Is(err, asistente.ErrFraseInvalida):
		http.Error(w, "Escribe tu comentario, de 5 a 1000 letras, para que el asistente lo revise.", http.StatusUnprocessableEntity)
	case errors.Is(err, asistente.ErrNoEntendio):
		http.Error(w, "No pudimos entender el borrador. Reescríbelo con más detalle o elige el tema tú.", http.StatusUnprocessableEntity)
	case errors.Is(err, asistente.ErrNoDisponible):
		slog.Warn("ia no disponible", "detalle", err.Error()) // el detalle, al registro
		http.Error(w, "El asistente no está disponible en este momento. Puedes escribir tu comentario a mano.", http.StatusServiceUnavailable)
	default:
		responderError(w, err)
	}
}

func (s *Sugeridor) quien(r *http.Request) string {
	if s.Clave != nil {
		return s.Clave(r)
	}
	return strconv.FormatUint(uint64(auth.ClaimsDe(r).UsuarioID), 10)
}

func resultadoIA(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
