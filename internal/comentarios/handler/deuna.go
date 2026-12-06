package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/comentarios/servicio"
	"COMUNITARIO/internal/modelos"
)

// DeUnaRespuesta: lo que el cliente necesita para mostrar un pago por DeUna. La
// referencia es el texto del código que la persona usa al transferir.
type DeUnaRespuesta struct {
	ComentarioID uint       `json:"comentario_id"`
	Referencia   string     `json:"referencia"`
	Estado       string     `json:"estado"` // pendiente, aprobado, vencido o anulado
	Medio        string     `json:"medio"`
	Monto        int        `json:"monto"` // centavos
	Vence        *time.Time `json:"vence,omitempty"`
	Comprobante  string     `json:"comprobante,omitempty"`
}

func nuevoDeUna(s modelos.SolicitudPago) DeUnaRespuesta {
	return DeUnaRespuesta{ComentarioID: s.ComentarioID, Referencia: s.Clave, Estado: s.Estado,
		Medio: s.Medio, Monto: s.Monto, Vence: s.Vence, Comprobante: s.Comprobante}
}

// ConfirmarDeUnaPeticion: lo que manda el negocio al confirmar.
type ConfirmarDeUnaPeticion struct {
	Comprobante string `json:"comprobante"`
}

// POST /comentarios/{id}/pago-deuna  (el dueño del comentario)
func (m *Manejador) PagarDeUna(w http.ResponseWriter, r *http.Request) {
	sol, err := m.Servicio.PagarDeUna(auth.ClaimsDe(r).UsuarioID, leerID(r))
	if err != nil {
		responderErrorDeUna(w, err)
		return
	}
	// 202: recibido y por confirmar. El comentario no cambia todavía.
	responderJSON(w, http.StatusAccepted, nuevoDeUna(*sol))
}

// POST /comentarios/{id}/pago-deuna/confirmar  (solo moderador: lo exige el router
// y también el servicio)
func (m *Manejador) ConfirmarDeUna(w http.ResponseWriter, r *http.Request) {
	var in ConfirmarDeUnaPeticion
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	sol, err := m.Servicio.ConfirmarDeUna(quien(r), leerID(r), in.Comprobante)
	if err != nil {
		responderErrorDeUna(w, err)
		return
	}
	responderJSON(w, http.StatusOK, nuevoDeUna(*sol))
}

// responderErrorDeUna agrega el 422 del comprobante vacío; los demás, como en efectivo.
func responderErrorDeUna(w http.ResponseWriter, err error) {
	if errors.Is(err, servicio.ErrComprobante) {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	responderErrorEfectivo(w, err)
}
