package servicio

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"COMUNITARIO/internal/modelos"
)

// VigenciaDeUna es el tiempo que el negocio tiene para confirmar un pago por DeUna.
const VigenciaDeUna = 24 * time.Hour

// ErrComprobante: confirmar un pago por DeUna pide el número de comprobante.
var ErrComprobante = errors.New("el número de comprobante es obligatorio")

// PagarDeUna registra un pago por DeUna, por confirmar. No cobra nada: devuelve una
// referencia única (es la clave del pago) para que la persona transfiera desde su celular.
// El comentario no cambia de estado todavía. Si pasan 24 horas sin confirmar, se vence.
func (s *Servicio) PagarDeUna(usuarioID, comentarioID uint) (*modelos.SolicitudPago, error) {
	return s.pagarPorConfirmar(usuarioID, comentarioID, modelos.MedioDeUna, VigenciaDeUna)
}

// ConfirmarDeUna: solo el moderador confirma, con el número de comprobante. Al confirmarse,
// el comentario queda destacado y su autor recibe el aviso, igual que con tarjeta.
func (s *Servicio) ConfirmarDeUna(q Quien, comentarioID uint, comprobante string) (*modelos.SolicitudPago, error) {
	if !q.Modera {
		return nil, fmt.Errorf("%w: solo un moderador confirma un pago", ErrSinPermiso)
	}
	comprobante = strings.TrimSpace(comprobante)
	if comprobante == "" {
		return nil, ErrComprobante
	}
	if s.pagos == nil || s.medios == nil {
		return nil, ErrSinPagos
	}
	if err := s.liberarVencidos(comentarioID); err != nil {
		return nil, err
	}
	sol, err := s.pagos.UltimaSolicitud(comentarioID)
	if err != nil {
		return nil, err
	}
	if sol.Estado != modelos.PagoPendiente || sol.Medio != modelos.MedioDeUna {
		return nil, ErrPagoNoPendiente
	}
	if err := s.medios.GuardarComprobante(sol.Clave, comprobante); err != nil {
		return nil, err
	}
	r := CobroResuelto{ComentarioID: comentarioID, Clave: sol.Clave, Estado: modelos.PagoAprobado, MontoCobrado: sol.Monto}
	if err := s.ResolverPago(r); err != nil {
		return nil, err
	}
	return s.pagos.UltimaSolicitud(comentarioID)
}
