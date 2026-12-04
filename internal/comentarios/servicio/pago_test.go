package servicio

import (
	"errors"
	"testing"
	"time"

	"COMUNITARIO/internal/modelos"
)

var errNoHay = errors.New("no hay")

type repoPagoFalso struct {
	Repositorio
	c   *modelos.Comentario
	est string
}

func (r *repoPagoFalso) ObtenerComentario(id uint) (*modelos.Comentario, error) {
	cp := *r.c
	return &cp, nil
}
func (r *repoPagoFalso) EnTransaccion(fn func(Repositorio) error) error { return fn(r) }
func (r *repoPagoFalso) GuardarComentario(c *modelos.Comentario) error  { r.c = c; return nil }
func (r *repoPagoFalso) RegistrarPunto(*modelos.Punto) error            { return nil }
func (r *repoPagoFalso) SumarReputacion(uint, int) (int, error)         { return 10, nil }
func (r *repoPagoFalso) CatalogoMedallas() ([]modelos.Medalla, error)   { return nil, nil }

type pagosFalso struct {
	sol    *modelos.SolicitudPago
	pedido *PedidoCobro
}

func (p *pagosFalso) PedirCobro(s *modelos.SolicitudPago, pe PedidoCobro) error {
	p.sol, p.pedido = s, &pe
	return nil
}
func (p *pagosFalso) UltimaSolicitud(uint) (*modelos.SolicitudPago, error) {
	if p.sol == nil {
		return nil, errNoHay
	}
	return p.sol, nil
}
func (p *pagosFalso) ResolverSolicitud(clave string, ok bool, m int, mot string) (*modelos.SolicitudPago, error) {
	if p.sol == nil || p.sol.Estado != modelos.PagoPendiente {
		return nil, nil
	}
	p.sol.Estado = modelos.PagoRechazado
	if ok {
		p.sol.Estado = modelos.PagoAprobado
	}
	return p.sol, nil
}

func nuevo(estado string) (*Servicio, *repoPagoFalso, *pagosFalso) {
	r := &repoPagoFalso{c: &modelos.Comentario{ID: 1, UsuarioID: 7, Estado: estado}}
	p := &pagosFalso{}
	s := Nuevo(r)
	s.Ahora = func() time.Time { return time.Unix(1000, 0) }
	s.PagarCon(p)
	return s, r, p
}

func TestPagarDejaPedidoPendiente(t *testing.T) {
	s, _, p := nuevo(modelos.EstadoAprobado)
	sol, err := s.Pagar(7, 1, "4242 4242 4242 4242", "AYUDA20")
	if err != nil || sol.Estado != modelos.PagoPendiente || p.pedido.Monto != PrecioDestacar || p.pedido.Cupon != "AYUDA20" {
		t.Fatalf("sol=%v err=%v pedido=%v", sol, err, p.pedido)
	}
}

func TestPagarSoloElDueno(t *testing.T) {
	s, _, _ := nuevo(modelos.EstadoAprobado)
	if _, err := s.Pagar(8, 1, "4242", ""); !errors.Is(err, ErrNoEsSuyo) {
		t.Fatalf("err=%v", err)
	}
}

func TestPagarNoDosVeces(t *testing.T) {
	s, _, _ := nuevo(modelos.EstadoAprobado)
	if _, err := s.Pagar(7, 1, "4242", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pagar(7, 1, "4242", ""); !errors.Is(err, ErrPagoEnCurso) {
		t.Fatalf("err=%v", err)
	}
}

func TestPagarSinTarjeta(t *testing.T) {
	s, _, _ := nuevo(modelos.EstadoAprobado)
	if _, err := s.Pagar(7, 1, " ", ""); !errors.Is(err, ErrTarjeta) {
		t.Fatalf("err=%v", err)
	}
}

func TestResolverAprobadoDestacaSinModerador(t *testing.T) {
	s, r, _ := nuevo(modelos.EstadoAprobado)
	sol, _ := s.Pagar(7, 1, "4242", "")
	if err := s.ResolverPago(CobroResuelto{Clave: sol.Clave, Estado: modelos.PagoAprobado, MontoCobrado: 500}); err != nil {
		t.Fatal(err)
	}
	if r.c.Estado != modelos.EstadoDestacado || r.c.ModeradorID != nil {
		t.Fatalf("c=%+v", r.c)
	}
}

func TestResolverRechazadoNoDestaca(t *testing.T) {
	s, r, _ := nuevo(modelos.EstadoAprobado)
	sol, _ := s.Pagar(7, 1, "4000", "")
	_ = s.ResolverPago(CobroResuelto{Clave: sol.Clave, Estado: modelos.PagoRechazado, Motivo: "tarjeta rechazada"})
	if r.c.Estado != modelos.EstadoAprobado {
		t.Fatalf("estado=%s", r.c.Estado)
	}
}

func TestResolverDuplicadoEsIdempotente(t *testing.T) {
	s, r, _ := nuevo(modelos.EstadoAprobado)
	sol, _ := s.Pagar(7, 1, "4242", "")
	m := CobroResuelto{Clave: sol.Clave, Estado: modelos.PagoAprobado}
	_ = s.ResolverPago(m)
	r.c.Estado = modelos.EstadoAprobado // si se reaplicara, volvería a destacar
	if err := s.ResolverPago(m); err != nil || r.c.Estado != modelos.EstadoAprobado {
		t.Fatalf("err=%v estado=%s", err, r.c.Estado)
	}
}
