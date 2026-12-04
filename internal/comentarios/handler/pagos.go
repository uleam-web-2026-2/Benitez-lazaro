package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/comentarios/servicio"
	"COMUNITARIO/internal/modelos"

	"github.com/go-chi/chi/v5"
)

// RutasDePago agrega las dos rutas del pago. Las dos piden sesión; que el
// comentario sea de quien paga lo revisa el servicio.
func (m *Manejador) RutasDePago(r chi.Router) {
	r.Post("/comentarios/{id}/pago", m.Pagar)
	r.Get("/comentarios/{id}/pago", m.VerPago)
}

// PagoPeticion: lo que manda el formulario de pago.
type PagoPeticion struct {
	Tarjeta string `json:"tarjeta"`
	Cupon   string `json:"cupon"`
}

// PagoRespuesta: lo que el cliente necesita para mostrar el pago.
type PagoRespuesta struct {
	ComentarioID uint   `json:"comentario_id"`
	Estado       string `json:"estado"` // pendiente, aprobado o rechazado
	Monto        int    `json:"monto"`  // centavos
	Cupon        string `json:"cupon"`
	MontoCobrado int    `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}

func nuevoPago(s modelos.SolicitudPago) PagoRespuesta {
	return PagoRespuesta{ComentarioID: s.ComentarioID, Estado: s.Estado, Monto: s.Monto,
		Cupon: s.Cupon, MontoCobrado: s.MontoCobrado, Motivo: s.Motivo}
}

// POST /comentarios/{id}/pago
func (m *Manejador) Pagar(w http.ResponseWriter, r *http.Request) {
	var in PagoPeticion
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	sol, err := m.Servicio.Pagar(auth.ClaimsDe(r).UsuarioID, leerID(r), in.Tarjeta, in.Cupon)
	if err != nil {
		responderErrorPago(w, err)
		return
	}
	// 202: recibido, todavía no cobrado. El resultado llega después.
	responderJSON(w, http.StatusAccepted, nuevoPago(*sol))
}

// GET /comentarios/{id}/pago
func (m *Manejador) VerPago(w http.ResponseWriter, r *http.Request) {
	sol, err := m.Servicio.VerPago(auth.ClaimsDe(r).UsuarioID, leerID(r))
	if err != nil {
		responderErrorPago(w, err)
		return
	}
	responderJSON(w, http.StatusOK, nuevoPago(*sol))
}

// responderErrorPago agrega los errores nuevos; los demás, como siempre.
func responderErrorPago(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, servicio.ErrNoEsSuyo):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, servicio.ErrPagoEnCurso), errors.Is(err, servicio.ErrNoAprobado):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, servicio.ErrTarjeta):
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
	case errors.Is(err, servicio.ErrSinPagos):
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
	default:
		responderError(w, err)
	}
}

// AtenderCobros es la otra puerta de entrada: la cola. Recibe el mensaje
// «cobro.resuelto» y se lo pasa al servicio, igual que un manejador.
func AtenderCobros(s *servicio.Servicio) func(context.Context, []byte) error {
	return func(_ context.Context, cuerpo []byte) error {
		var m servicio.CobroResuelto
		if err := json.Unmarshal(cuerpo, &m); err != nil {
			slog.Warn("cobro.resuelto descartado", "motivo", "JSON roto")
			return nil // un mensaje roto no se arregla reintentando
		}
		err := s.ResolverPago(m)
		if errors.Is(err, modelos.ErrNoEncontrado) {
			slog.Warn("cobro.resuelto descartado", "clave", m.Clave, "motivo", err.Error())
			return nil
		}
		if err == nil {
			slog.Info("cobro.resuelto", "clave", m.Clave, "aprobado", m.Aprobado)
		}
		return err // otro error (la base): se reintenta
	}
}
