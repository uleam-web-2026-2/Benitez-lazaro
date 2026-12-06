package reportes

import (
	"errors"
	"strings"
	"testing"
)

// fuenteConPagos es la fuente falsa de reportes_test.go con el reporte de pagos.
type fuenteConPagos struct{ fuenteFalsa }

func (fuenteConPagos) PagosPorMedio() ([]ConteoMedio, error) {
	return []ConteoMedio{{"deuna", 2, 1}, {"efectivo", 1, 1}, {"tarjeta", 5, 4}}, nil
}

// Criterio 7: el reporte distingue el medio de pago, y solo lo ve el moderador.
func TestCriterio7_ElReporteDistingueElMedioDePago(t *testing.T) {
	esquema, err := Esquema(Nuevo(fuenteConPagos{}))
	if err != nil {
		t.Fatal(err)
	}
	h := Manejador(esquema, func(token string) (Quien, error) {
		switch token {
		case "moderador":
			return Quien{UsuarioID: 2, Modera: true}, nil
		case "miembro":
			return Quien{UsuarioID: 1}, nil
		}
		return Quien{}, errors.New("token inválido")
	})
	c, cuerpo := pedir(t, h, "moderador", "{ pagosPorMedio { medio total aprobados } }")
	for _, medio := range []string{`"deuna"`, `"efectivo"`, `"tarjeta"`} {
		if c != 200 || !strings.Contains(cuerpo, medio) {
			t.Fatalf("falta %s: %d %s", medio, c, cuerpo)
		}
	}
	if c, cuerpo := pedir(t, h, "miembro", "{ pagosPorMedio { medio } }"); c != 403 || strings.Contains(cuerpo, "deuna") {
		t.Fatalf("el miembro no ve el reporte: %d %s", c, cuerpo)
	}
}
