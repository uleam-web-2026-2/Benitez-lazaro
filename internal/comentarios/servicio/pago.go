package servicio

import (
	"errors"
	"strings"
	"time"

	"COMUNITARIO/internal/modelos"
)

// PrecioDestacar es lo que cuesta destacar un comentario, en centavos ($5.00).
const PrecioDestacar = 500

// Los temas de la cola: la API publica pedidos y consume resultados.
const (
	TemaCobroPedido   = "cobro_pedido"
	TemaCobroResuelto = "cobro_resuelto"
)

var (
	ErrNoEsSuyo    = errors.New("solo el dueño del comentario puede pagar por destacarlo")
	ErrPagoEnCurso = errors.New("ese comentario ya tiene un pago en curso o ya fue aprobado")
	ErrSinPagos    = errors.New("los pagos no están disponibles")
	ErrTarjeta     = errors.New("la tarjeta es obligatoria")
	ErrNoAprobado  = errors.New("el comentario debe estar aprobado antes de destacarlo con un pago")
)

// PedidoCobro es el mensaje que la API deja en la cola para que pagos cobre.
type PedidoCobro struct {
	ComentarioID uint   `json:"comentario_id"`
	Clave        string `json:"clave"`
	Monto        int    `json:"monto"`
	Cupon        string `json:"cupon"`
	Tarjeta      string `json:"tarjeta"`
}

// CobroResuelto es lo que pagos responde por la cola.
type CobroResuelto struct {
	ComentarioID uint   `json:"comentario_id"`
	Clave        string `json:"clave"`
	Estado       string `json:"estado"` // aprobado o rechazado
	MontoCobrado int    `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}

// RepositorioPagos guarda las solicitudes de pago y publica el pedido en la cola
// en la MISMA transacción que la solicitud.
type RepositorioPagos interface {
	PedirCobro(s *modelos.SolicitudPago, p PedidoCobro) error
	UltimaSolicitud(comentarioID uint) (*modelos.SolicitudPago, error)
	ResolverSolicitud(clave string, aprobado bool, montoCobrado int, motivo string) (*modelos.SolicitudPago, error)
}

// PagarCon activa los pagos en el servicio. Si el repositorio también sabe de medios
// (efectivo, vencimiento, anulación), se activan; si no, el servicio sigue como antes.
func (s *Servicio) PagarCon(r RepositorioPagos) {
	s.pagos = r
	s.medios, _ = r.(RepositorioMedios)
}

// Pagar registra la solicitud y deja el pedido en la cola. NO llama a pagos.
func (s *Servicio) Pagar(usuarioID, comentarioID uint, tarjeta, cupon string) (*modelos.SolicitudPago, error) {
	if s.pagos == nil {
		return nil, ErrSinPagos
	}
	tarjeta = strings.TrimSpace(tarjeta)
	if tarjeta == "" {
		return nil, ErrTarjeta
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
	clave := nuevaClave(comentarioID, s.Ahora())
	sol := &modelos.SolicitudPago{
		ComentarioID: comentarioID, Clave: clave, Monto: PrecioDestacar,
		Cupon: strings.TrimSpace(cupon), Estado: modelos.PagoPendiente, Medio: modelos.MedioTarjeta, Creada: s.Ahora(),
	}
	if err := s.pagos.PedirCobro(sol, PedidoCobro{ComentarioID: comentarioID, Clave: clave, Monto: PrecioDestacar, Cupon: sol.Cupon, Tarjeta: tarjeta}); err != nil {
		return nil, err
	}
	return sol, nil
}

// VerPago devuelve el último pago del comentario, solo para su dueño.
func (s *Servicio) VerPago(usuarioID, comentarioID uint) (*modelos.SolicitudPago, error) {
	if s.pagos == nil {
		return nil, ErrSinPagos
	}
	c, err := s.Repo.ObtenerComentario(comentarioID)
	if err != nil {
		return nil, err
	}
	if c.UsuarioID != usuarioID {
		return nil, ErrNoEsSuyo
	}
	return s.pagos.UltimaSolicitud(comentarioID)
}

// ResolverPago aplica lo que pagos respondió. Si se aprobó, destaca el comentario
// (sin moderador) y avisa. Es idempotente: un mensaje repetido no hace nada nuevo.
func (s *Servicio) ResolverPago(r CobroResuelto) error {
	if s.pagos == nil {
		return ErrSinPagos
	}
	sol, err := s.pagos.ResolverSolicitud(r.Clave, r.Estado == modelos.PagoAprobado, r.MontoCobrado, r.Motivo)
	if err != nil {
		return err
	}
	if sol == nil { // ya estaba resuelta: mensaje duplicado
		return nil
	}
	c, err := s.Repo.ObtenerComentario(sol.ComentarioID)
	if err != nil {
		return err
	}
	estado := "pago_rechazado"
	if r.Estado == modelos.PagoAprobado {
		estado = "pago_aprobado"
		if c.Estado == modelos.EstadoAprobado {
			if _, err := s.cambiarEstado(nil, c.ID, modelos.EstadoDestacado); err != nil {
				return err
			}
		}
	}
	if s.avisos != nil {
		s.avisos.Enviar(LlaveAviso(c.UsuarioID), Aviso{Tipo: "pago", ID: c.ID, Estado: estado})
	}
	return nil
}

func nuevaClave(comentarioID uint, t time.Time) string {
	return "pago-" + itoa(comentarioID) + "-" + itoa64(t.UnixNano())
}

func itoa(n uint) string { return itoa64(int64(n)) }

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
