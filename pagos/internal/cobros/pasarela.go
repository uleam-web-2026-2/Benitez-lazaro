package cobros

import (
	"context"
	"strings"
	"time"
)

// PasarelaSimulada simula la pasarela de pago: decide el resultado sin conectarse a ningún banco.
// Solo dos tarjetas están definidas en esta demostración.
type PasarelaSimulada struct {
	Espera time.Duration // lo que tarda, como una pasarela real
}

const (
	TarjetaAprobada  = "4242424242424242"
	TarjetaRechazada = "4000000000000002"
)

func (p PasarelaSimulada) Cobrar(ctx context.Context, clave, tarjeta string, monto int) (bool, string, error) {
	select {
	case <-time.After(p.Espera):
	case <-ctx.Done():
		return false, "", ctx.Err()
	}
	switch strings.ReplaceAll(tarjeta, " ", "") {
	case TarjetaAprobada:
		return true, "", nil
	case TarjetaRechazada:
		return false, "la tarjeta fue rechazada", nil
	default:
		return false, "esa tarjeta no es válida", nil
	}
}
