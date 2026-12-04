package cobros

import (
	"context"
	"errors"
	"testing"
)

// almacenFalso imita la tabla cobros: la clave es única, como la
// PRIMARY KEY de la tabla de verdad.
type almacenFalso struct {
	cobros map[string]Cobro
}

func (a *almacenFalso) Registrar(_ context.Context, c Cobro) (Cobro, bool, error) {
	if ya, ok := a.cobros[c.Clave]; ok {
		return ya, false, nil
	}
	a.cobros[c.Clave] = c
	return c, true, nil
}

func (a *almacenFalso) Terminar(_ context.Context, clave, estado, motivo string) error {
	c := a.cobros[clave]
	c.Estado, c.Motivo = estado, motivo
	a.cobros[clave] = c
	return nil
}

func (a *almacenFalso) Descuento(_ context.Context, cupon string) (int, error) {
	if cupon == "AYUDA20" {
		return 20, nil
	}
	return 0, nil
}

// pasarelaQueCuenta cuenta cuántas veces se cobró de verdad.
type pasarelaQueCuenta struct{ veces int }

func (p *pasarelaQueCuenta) Cobrar(ctx context.Context, clave, tarjeta string, monto int) (bool, string, error) {
	p.veces++
	return PasarelaSimulada{}.Cobrar(ctx, clave, tarjeta, monto)
}

type salidaFalsa struct{ publicados []Resultado }

func (s *salidaFalsa) Publicar(_ context.Context, r Resultado) error {
	s.publicados = append(s.publicados, r)
	return nil
}

func preparar() (*Servicio, *almacenFalso, *pasarelaQueCuenta, *salidaFalsa) {
	a, p, s := &almacenFalso{cobros: map[string]Cobro{}}, &pasarelaQueCuenta{}, &salidaFalsa{}
	return NuevoServicio(a, p, s), a, p, s
}

// La prueba que nombra la hoja del hito: el mismo pago, dos veces, se
// cobra una vez.
func TestMismoPagoDosVecesSeCobraUnaVez(t *testing.T) {
	srv, alm, pasarela, salida := preparar()
	pedido := Pedido{Clave: "clave-42", ComentarioID: 42, Monto: 1500, Tarjeta: TarjetaAprobada}

	for range 2 { // el mismo mensaje llega dos veces: pasa en toda cola
		if err := srv.Procesar(context.Background(), pedido); err != nil {
			t.Fatal(err)
		}
	}

	if pasarela.veces != 1 {
		t.Fatalf("se cobró %d veces; tenía que ser una", pasarela.veces)
	}
	if len(alm.cobros) != 1 || alm.cobros["clave-42"].Estado != Aprobado {
		t.Fatalf("en la tabla: %+v", alm.cobros)
	}
	// Las dos veces se responde, con lo mismo: si la primera respuesta
	// se perdió, la API recibe la segunda.
	if len(salida.publicados) != 2 || salida.publicados[0] != salida.publicados[1] {
		t.Fatalf("respuestas: %+v", salida.publicados)
	}
}

func TestLasDosTarjetasYElCupon(t *testing.T) {
	casos := []struct {
		nombre, tarjeta, cupon string
		estado                 string
		cobrado                int
	}{
		{"aprobada", "4242 4242 4242 4242", "", Aprobado, 3000},
		{"rechazada", "4000 0000 0000 0002", "", Rechazado, 0},
		{"con cupón", "4242424242424242", "ayuda20", Aprobado, 2400},
		{"cupón que no existe", "4242424242424242", "GRATIS", Aprobado, 3000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			srv, _, _, salida := preparar()
			p := Pedido{Clave: c.nombre, ComentarioID: 1, Monto: 3000, Cupon: c.cupon, Tarjeta: c.tarjeta}
			if err := srv.Procesar(context.Background(), p); err != nil {
				t.Fatal(err)
			}
			r := salida.publicados[0]
			if r.Estado != c.estado || r.MontoCobrado != c.cobrado {
				t.Fatalf("se esperaba %s por %d y llegó %+v", c.estado, c.cobrado, r)
			}
		})
	}
}

// Si otra copia lo está cobrando ahora, no se cobra en paralelo.
func TestCobroEnCursoNoSeCobraEnParalelo(t *testing.T) {
	srv, alm, pasarela, _ := preparar()
	alm.cobros["k"] = Cobro{Clave: "k", ComentarioID: 1, Monto: 1500, MontoCobrado: 1500, Estado: Procesando, Reciente: true}
	err := srv.Procesar(context.Background(), Pedido{Clave: "k", ComentarioID: 1, Monto: 1500, Tarjeta: TarjetaAprobada})
	if !errors.Is(err, ErrEnCurso) || pasarela.veces != 0 {
		t.Fatalf("err %v, pasarela %d", err, pasarela.veces)
	}
}

// Si el programa se cayó con el cobro en «procesando» hace más de un
// minuto, el reintento lo termina (la pasarela recibe la misma clave).
func TestCobroAMediasSeTermina(t *testing.T) {
	srv, alm, pasarela, _ := preparar()
	alm.cobros["k"] = Cobro{Clave: "k", ComentarioID: 1, Monto: 1500, MontoCobrado: 1500, Estado: Procesando}
	if err := srv.Procesar(context.Background(), Pedido{Clave: "k", ComentarioID: 1, Monto: 1500, Tarjeta: TarjetaAprobada}); err != nil {
		t.Fatal(err)
	}
	if alm.cobros["k"].Estado != Aprobado || pasarela.veces != 1 {
		t.Fatalf("quedó %+v, pasarela %d", alm.cobros["k"], pasarela.veces)
	}
}
