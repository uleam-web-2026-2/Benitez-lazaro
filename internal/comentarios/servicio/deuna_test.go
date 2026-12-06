package servicio

import (
	"errors"
	"strings"
	"testing"
	"time"

	"COMUNITARIO/internal/modelos"
)

// Criterio 1 (y 2): al pagar con DeUna hay una referencia única y el pago queda por
// confirmar, sin cambiar el comentario. Solo el moderador confirma, con comprobante.
func TestCriterio2_SoloElNegocioConfirmaDeUnaConComprobante(t *testing.T) {
	e := nuevoEscenarioEfectivo()
	sol, err := e.s.PagarDeUna(7, 1)
	if err != nil || sol.Estado != modelos.PagoPendiente || sol.Medio != modelos.MedioDeUna {
		t.Fatalf("sol=%+v err=%v", sol, err)
	}
	if !strings.HasPrefix(sol.Clave, "DEUNA-") {
		t.Fatalf("la referencia debe empezar con DEUNA-: %s", sol.Clave)
	}
	if e.repo.c.Estado != modelos.EstadoAprobado {
		t.Fatalf("el comentario no debe cambiar todavía: %s", e.repo.c.Estado)
	}
	// El otro rol recibe 403 (ErrSinPermiso es el 403 del manejador).
	if _, err := e.s.ConfirmarDeUna(Quien{UsuarioID: 7}, 1, "COMP-1"); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("quien no modera no confirma: err=%v", err)
	}
	// Sin comprobante, el moderador tampoco confirma.
	if _, err := e.s.ConfirmarDeUna(moderador, 1, "  "); !errors.Is(err, ErrComprobante) {
		t.Fatalf("falta el comprobante: err=%v", err)
	}
	if e.repo.c.Estado != modelos.EstadoAprobado {
		t.Fatalf("sin confirmar no destaca: %s", e.repo.c.Estado)
	}
	got, err := e.s.ConfirmarDeUna(moderador, 1, "COMP-1")
	if err != nil || got.Estado != modelos.PagoAprobado || got.Comprobante != "COMP-1" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	if e.repo.c.Estado != modelos.EstadoDestacado {
		t.Fatalf("al confirmar queda destacado: %s", e.repo.c.Estado)
	}
}

// Criterio 4: un comentario ya pagado, por cualquier medio, no se puede volver a pagar.
func TestCriterio4_UnRegistroPagadoNoSePagaDeNuevo(t *testing.T) {
	e := nuevoEscenarioEfectivo()
	if _, err := e.s.PagarDeUna(7, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.ConfirmarDeUna(moderador, 1, "COMP-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.PagarDeUna(7, 1); !errors.Is(err, ErrNoAprobado) {
		t.Fatalf("DeUna otra vez: err=%v", err)
	}
	if _, err := e.s.PagarEfectivo(7, 1); !errors.Is(err, ErrNoAprobado) {
		t.Fatalf("efectivo: err=%v", err)
	}
	if _, err := e.s.Pagar(7, 1, "4242 4242 4242 4242", ""); !errors.Is(err, ErrNoAprobado) {
		t.Fatalf("tarjeta: err=%v", err)
	}
}

// Criterio 4, el otro lado: pagado con tarjeta, tampoco se paga con DeUna.
func TestCriterio4_PagadoConTarjetaNoSePagaConDeUna(t *testing.T) {
	e := nuevoEscenarioEfectivo()
	sol, err := e.s.Pagar(7, 1, "4242 4242 4242 4242", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.s.ResolverPago(CobroResuelto{Clave: sol.Clave, Estado: modelos.PagoAprobado, MontoCobrado: 500}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.PagarDeUna(7, 1); !errors.Is(err, ErrNoAprobado) {
		t.Fatalf("err=%v", err)
	}
}

// Criterios 5 y 6: a las 24 horas sin confirmar, se vence (sin esperar 24 horas), y el
// comentario queda libre para pagarse otra vez, con tarjeta o con DeUna.
func TestCriterio5_DeUnaSeVenceALas24Horas(t *testing.T) {
	e := nuevoEscenarioEfectivo()
	sol, err := e.s.PagarDeUna(7, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := sol.Vence.Sub(e.hora); got != 24*time.Hour {
		t.Fatalf("debe vencer en 24 horas, vence en %v", got)
	}
	e.hora = e.hora.Add(24*time.Hour - time.Second) // todavía a tiempo
	if _, err := e.s.PagarDeUna(7, 1); !errors.Is(err, ErrPagoEnCurso) {
		t.Fatalf("antes de las 24 horas sigue en curso: err=%v", err)
	}
	e.hora = e.hora.Add(time.Second) // ya pasaron las 24 horas
	if _, err := e.s.ConfirmarDeUna(moderador, 1, "COMP-1"); !errors.Is(err, ErrPagoNoPendiente) {
		t.Fatalf("vencido no se confirma: err=%v", err)
	}
	if sol.Estado != modelos.PagoVencido {
		t.Fatalf("estado=%s", sol.Estado)
	}
	if e.repo.c.Estado != modelos.EstadoAprobado {
		t.Fatalf("vencer no destaca: %s", e.repo.c.Estado)
	}
	// Criterio 6: libre otra vez, con DeUna y con tarjeta.
	nuevo, err := e.s.PagarDeUna(7, 1)
	if err != nil {
		t.Fatalf("libre para pagar con DeUna: err=%v", err)
	}
	if nuevo.Clave == sol.Clave {
		t.Fatal("la referencia nueva debe ser distinta")
	}
	e.hora = e.hora.Add(VigenciaDeUna)
	if _, err := e.s.Pagar(7, 1, "4242 4242 4242 4242", ""); err != nil {
		t.Fatalf("libre para pagar con tarjeta: err=%v", err)
	}
}

// Criterio 9 con DeUna: cancelar anula el pago, y una confirmación posterior da 409.
func TestCriterio9_CancelarAnulaElPagoDeUna(t *testing.T) {
	e := nuevoEscenarioEfectivo()
	sol, err := e.s.PagarDeUna(7, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.s.Borrar(1); err != nil {
		t.Fatal(err)
	}
	if sol.Estado != modelos.PagoAnulado {
		t.Fatalf("estado=%s", sol.Estado)
	}
	if _, err := e.s.ConfirmarDeUna(moderador, 1, "COMP-1"); !errors.Is(err, ErrPagoNoPendiente) {
		t.Fatalf("un pago anulado no se confirma: err=%v", err)
	}
}
