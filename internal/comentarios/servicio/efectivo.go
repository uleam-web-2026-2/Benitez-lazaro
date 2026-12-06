package servicio

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"COMUNITARIO/internal/modelos"
)

// VigenciaEfectivo es el tiempo que el negocio tiene para confirmar un pago en efectivo.
const VigenciaEfectivo = 2 * time.Hour

// ErrPagoNoPendiente: el pago que se quiere confirmar ya no está por confirmar
// (se venció, se anuló o ya se resolvió).
var ErrPagoNoPendiente = errors.New("ese pago ya no está por confirmar")

// RepositorioMedios es lo que se necesita para los pagos que no pasan por la cola
// (efectivo) y para vencer o anular pagos pendientes. Es una interfaz aparte para no
// cambiar RepositorioPagos: el repositorio de GORM implementa las dos.
type RepositorioMedios interface {
	CrearSolicitud(s *modelos.SolicitudPago) error
	// VencerPendientes pasa a «vencido» los pagos pendientes del comentario cuya hora ya llegó.
	VencerPendientes(comentarioID uint, ahora time.Time) error
	// GuardarComprobante anota el número de comprobante en el pago pendiente con esa clave.
	GuardarComprobante(clave, comprobante string) error
	// AnularPendientes pasa a «anulado» los pagos pendientes del comentario, sea cual sea el medio.
	AnularPendientes(comentarioID uint) error
}

// liberarVencidos deja «vencido» lo que ya pasó de hora, para que el comentario quede
// libre y se pueda pagar otra vez. No hace nada si no hay medios.
func (s *Servicio) liberarVencidos(comentarioID uint) error {
	if s.medios == nil {
		return nil
	}
	return s.medios.VencerPendientes(comentarioID, s.Ahora())
}

// PagarEfectivo registra un pago en efectivo, por confirmar. No hay cola ni comprobante:
// lo confirma el moderador en el local, y si pasan 2 horas sin confirmar, se vence.
func (s *Servicio) PagarEfectivo(usuarioID, comentarioID uint) (*modelos.SolicitudPago, error) {
	return s.pagarPorConfirmar(usuarioID, comentarioID, modelos.MedioEfectivo, VigenciaEfectivo)
}

// pagarPorConfirmar es el camino de los medios que no pasan por la cola (efectivo y
// DeUna): se registra el pago pendiente con su hora de vencimiento y lo confirma el negocio.
func (s *Servicio) pagarPorConfirmar(usuarioID, comentarioID uint, medio string, vigencia time.Duration) (*modelos.SolicitudPago, error) {
	if s.pagos == nil || s.medios == nil {
		return nil, ErrSinPagos
	}
	c, err := s.Repo.ObtenerComentario(comentarioID)
	if err != nil {
		return nil, err
	}
	if c.UsuarioID != usuarioID {
		return nil, ErrNoEsSuyo
	}
	if c.Estado != modelos.EstadoAprobado {
		return nil, ErrNoAprobado
	}
	if err := s.liberarVencidos(comentarioID); err != nil {
		return nil, err
	}
	if u, err := s.pagos.UltimaSolicitud(comentarioID); err == nil && u != nil &&
		(u.Estado == modelos.PagoPendiente || u.Estado == modelos.PagoAprobado) {
		return nil, ErrPagoEnCurso
	}
	ahora := s.Ahora()
	vence := ahora.Add(vigencia)
	clave := nuevaClave(comentarioID, ahora)
	if medio == modelos.MedioDeUna {
		clave = "DEUNA" + strings.TrimPrefix(clave, "pago") // la referencia que ve la persona
	}
	sol := &modelos.SolicitudPago{
		ComentarioID: comentarioID, Clave: clave, Monto: PrecioDestacar,
		Estado: modelos.PagoPendiente, Medio: medio, Vence: &vence, Creada: ahora,
	}
	if err := s.medios.CrearSolicitud(sol); err != nil {
		return nil, err
	}
	return sol, nil
}

// ConfirmarEfectivo: solo el moderador confirma, sin número de comprobante. Al
// confirmarse, el comentario queda destacado, igual que con tarjeta.
func (s *Servicio) ConfirmarEfectivo(q Quien, comentarioID uint) (*modelos.SolicitudPago, error) {
	if !q.Modera {
		return nil, fmt.Errorf("%w: solo un moderador confirma un pago", ErrSinPermiso)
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
	if sol.Estado != modelos.PagoPendiente || sol.Medio != modelos.MedioEfectivo {
		return nil, ErrPagoNoPendiente
	}
	r := CobroResuelto{ComentarioID: comentarioID, Clave: sol.Clave, Estado: modelos.PagoAprobado, MontoCobrado: sol.Monto}
	if err := s.ResolverPago(r); err != nil {
		return nil, err
	}
	return s.pagos.UltimaSolicitud(comentarioID)
}
