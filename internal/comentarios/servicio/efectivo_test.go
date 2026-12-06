package servicio

import (
	"errors"
	"testing"
	"time"

	"COMUNITARIO/internal/modelos"
)

// repoConBorrado es el repositorio falso de pago_test.go, que además sabe «borrar».
type repoConBorrado struct {
	*repoPagoFalso
	borrado bool
}

func (r *repoConBorrado) BorrarComentario(uint) error { r.borrado = true; return nil }

// medioFalso es pagosFalso más lo que pide RepositorioMedios: vencer y anular
// pendientes. Así se prueba el servicio sin base de datos.
type medioFalso struct{ *pagosFalso }

func (m medioFalso) CrearSolicitud(s *modelos.SolicitudPago) error { m.sol = s; return nil }

func (m medioFalso) GuardarComprobante(_, comprobante string) error {
	if m.sol != nil && m.sol.Estado == modelos.PagoPendiente {
		m.sol.Comprobante = comprobante
	}
	return nil
}

func (m medioFalso) VencerPendientes(_ uint, ahora time.Time) error {
	if m.sol != nil && m.sol.Estado == modelos.PagoPendiente && m.sol.Vence != nil && !ahora.Before(*m.sol.Vence) {
		m.sol.Estado = modelos.PagoVencido
	}
	return nil
}

func (m medioFalso) AnularPendientes(uint) error {
	if m.sol != nil && m.sol.Estado == modelos.PagoPendiente {
		m.sol.Estado = modelos.PagoAnulado
	}
	return nil
}

// escenarioEfectivo: un comentario aprobado de la persona 7, y un reloj que la
// prueba mueve a mano (así no se espera dos horas de verdad).
type escenarioEfectivo struct {
	s     *Servicio
	repo  *repoConBorrado
	hora  time.Time
	pagos *pagosFalso
}

func nuevoEscenarioEfectivo() *escenarioEfectivo {
	e := &escenarioEfectivo{hora: time.Unix(1000, 0), pagos: &pagosFalso{}}
	e.repo = &repoConBorrado{repoPagoFalso: &repoPagoFalso{c: &modelos.Comentario{ID: 1, UsuarioID: 7, Estado: modelos.EstadoAprobado}}}
	e.s = Nuevo(e.repo)
	e.s.Ahora = func() time.Time { return e.hora }
	e.s.PagarCon(medioFalso{e.pagos})
	return e
}

var moderador = Quien{UsuarioID: 2, Modera: true}

// Criterio 8: el pago en efectivo lo confirma solo el moderador, sin comprobante.
func TestCriterio8_EfectivoLoConfirmaElModeradorSinComprobante(t *testing.T) {
	e := nuevoEscenarioEfectivo()
	sol, err := e.s.PagarEfectivo(7, 1)
	if err != nil || sol.Estado != modelos.PagoPendiente || sol.Medio != modelos.MedioEfectivo || sol.Vence == nil {
		t.Fatalf("sol=%+v err=%v", sol, err)
	}
	if e.repo.c.Estado != modelos.EstadoAprobado {
		t.Fatalf("el comentario no debe cambiar todavía: %s", e.repo.c.Estado)
	}
	if _, err := e.s.ConfirmarEfectivo(Quien{UsuarioID: 7}, 1); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("quien no modera no confirma: err=%v", err)
	}
	if _, err := e.s.ConfirmarEfectivo(moderador, 1); err != nil {
		t.Fatalf("el moderador confirma: err=%v", err)
	}
	if e.repo.c.Estado != modelos.EstadoDestacado {
		t.Fatalf("al confirmar queda destacado: %s", e.repo.c.Estado)
	}
	// Criterio 4: ya pagado, no se paga otra vez.
	if _, err := e.s.PagarEfectivo(7, 1); !errors.Is(err, ErrNoAprobado) {
		t.Fatalf("un comentario ya pagado no se paga de nuevo: err=%v", err)
	}
}

// Criterio 8: si nadie lo confirma en 2 horas, se vence (sin esperar 2 horas).
func TestCriterio8_EfectivoSeVenceALas2Horas(t *testing.T) {
	e := nuevoEscenarioEfectivo()
	sol, err := e.s.PagarEfectivo(7, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := sol.Vence.Sub(e.hora); got != 2*time.Hour {
		t.Fatalf("debe vencer en 2 horas, vence en %v", got)
	}
	e.hora = e.hora.Add(2*time.Hour - time.Second) // todavía a tiempo
	if _, err := e.s.PagarEfectivo(7, 1); !errors.Is(err, ErrPagoEnCurso) {
		t.Fatalf("antes de las 2 horas sigue en curso: err=%v", err)
	}
	e.hora = e.hora.Add(time.Second) // ya pasaron las 2 horas
	if _, err := e.s.ConfirmarEfectivo(moderador, 1); !errors.Is(err, ErrPagoNoPendiente) {
		t.Fatalf("vencido no se confirma: err=%v", err)
	}
	if sol.Estado != modelos.PagoVencido {
		t.Fatalf("estado=%s", sol.Estado)
	}
	if e.repo.c.Estado != modelos.EstadoAprobado {
		t.Fatalf("vencer no destaca: %s", e.repo.c.Estado)
	}
}

// Criterios 6 y 8: un pago vencido deja el comentario libre, con efectivo o con tarjeta.
func TestCriterio8_VencidoQuedaLibreParaPagarOtraVez(t *testing.T) {
	e := nuevoEscenarioEfectivo()
	if _, err := e.s.PagarEfectivo(7, 1); err != nil {
		t.Fatal(err)
	}
	e.hora = e.hora.Add(VigenciaEfectivo)
	if _, err := e.s.PagarEfectivo(7, 1); err != nil {
		t.Fatalf("libre para pagar en efectivo otra vez: err=%v", err)
	}
	e.hora = e.hora.Add(VigenciaEfectivo)
	if _, err := e.s.Pagar(7, 1, "4242 4242 4242 4242", ""); err != nil {
		t.Fatalf("libre para pagar con tarjeta: err=%v", err)
	}
}

// Criterio 9: cancelar (borrar) con el pago por confirmar anula el pago, y si después
// llega la confirmación, no se acepta (la API responde 409).
func TestCriterio9_CancelarAnulaElPagoPorConfirmar(t *testing.T) {
	e := nuevoEscenarioEfectivo()
	sol, err := e.s.PagarEfectivo(7, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.s.Borrar(1); err != nil {
		t.Fatal(err)
	}
	if !e.repo.borrado || sol.Estado != modelos.PagoAnulado {
		t.Fatalf("borrado=%v estado=%s", e.repo.borrado, sol.Estado)
	}
	if _, err := e.s.ConfirmarEfectivo(moderador, 1); !errors.Is(err, ErrPagoNoPendiente) {
		t.Fatalf("un pago anulado no se confirma: err=%v", err)
	}
	if !e.repo.borrado {
		t.Fatal("el comentario sigue cancelado")
	}
}

// Criterio 9: vale por cualquier medio, también con tarjeta.
func TestCriterio9_CancelarAnulaTambienElPagoConTarjeta(t *testing.T) {
	e := nuevoEscenarioEfectivo()
	sol, err := e.s.Pagar(7, 1, "4242 4242 4242 4242", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.s.Borrar(1); err != nil {
		t.Fatal(err)
	}
	if sol.Estado != modelos.PagoAnulado {
		t.Fatalf("estado=%s", sol.Estado)
	}
	// El aviso de pagos que llega tarde ya no encuentra nada pendiente: no destaca.
	_ = e.s.ResolverPago(CobroResuelto{Clave: sol.Clave, Estado: modelos.PagoAprobado})
	if e.repo.c.Estado != modelos.EstadoAprobado {
		t.Fatalf("un pago anulado no destaca: %s", e.repo.c.Estado)
	}
}
