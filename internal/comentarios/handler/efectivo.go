package handler

import (
	"errors"
	"net/http"
	"time"

	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/comentarios/servicio"
	"COMUNITARIO/internal/modelos"
)

// EfectivoRespuesta: lo que el cliente necesita para mostrar un pago en efectivo.
type EfectivoRespuesta struct {
	ComentarioID uint       `json:"comentario_id"`
	Estado       string     `json:"estado"` // pendiente, aprobado, vencido o anulado
	Medio        string     `json:"medio"`
	Monto        int        `json:"monto"` // centavos
	Vence        *time.Time `json:"vence,omitempty"`
}

func nuevoEfectivo(s modelos.SolicitudPago) EfectivoRespuesta {
	return EfectivoRespuesta{ComentarioID: s.ComentarioID, Estado: s.Estado, Medio: s.Medio,
		Monto: s.Monto, Vence: s.Vence}
}

// POST /comentarios/{id}/pago-efectivo  (el dueño del comentario)
func (m *Manejador) PagarEfectivo(w http.ResponseWriter, r *http.Request) {
	sol, err := m.Servicio.PagarEfectivo(auth.ClaimsDe(r).UsuarioID, leerID(r))
	if err != nil {
		responderErrorEfectivo(w, err)
		return
	}
	// 202: queda por confirmar en el local.
	responderJSON(w, http.StatusAccepted, nuevoEfectivo(*sol))
}

// POST /comentarios/{id}/pago-efectivo/confirmar  (solo moderador: lo exige el router
// y también el servicio)
func (m *Manejador) ConfirmarEfectivo(w http.ResponseWriter, r *http.Request) {
	sol, err := m.Servicio.ConfirmarEfectivo(quien(r), leerID(r))
	if err != nil {
		responderErrorEfectivo(w, err)
		return
	}
	responderJSON(w, http.StatusOK, nuevoEfectivo(*sol))
}

// responderErrorEfectivo agrega el 409 de un pago que ya no está por confirmar; los
// demás errores, como los del pago con tarjeta.
func responderErrorEfectivo(w http.ResponseWriter, err error) {
	if errors.Is(err, servicio.ErrPagoNoPendiente) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	responderErrorPago(w, err)
}
