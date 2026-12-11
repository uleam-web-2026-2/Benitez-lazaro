package reportes

import (
	"context"
	"errors"
)

// ConteoMedio es una fila del reporte de pagos: cuántos pagos hay con ese medio
// (tarjeta, efectivo o deuna) y cuántos quedaron aprobados.
type ConteoMedio struct {
	Medio     string
	Total     int
	Aprobados int
}

// FuentePagos es la parte de la fuente que sabe de pagos. Va en una interfaz aparte
// para no cambiar Fuente: quien no la implemente simplemente no tiene este reporte.
type FuentePagos interface {
	PagosPorMedio() ([]ConteoMedio, error)
}

var ErrSinReportePagos = errors.New("503: el reporte de pagos no está disponible")

// PagosPorMedio: como todo reporte, solo para el moderador.
func (s *Servicio) PagosPorMedio(q Quien) ([]ConteoMedio, error) {
	if err := q.exigir(); err != nil {
		return nil, err
	}
	f, ok := s.fuente.(FuentePagos)
	if !ok {
		return nil, ErrSinReportePagos
	}
	return f.PagosPorMedio()
}

// ---- la consulta pagosPorMedio, en GraphQL ----

func (r *raiz) PagosPorMedio(ctx context.Context) ([]*medioResolver, error) {
	filas, err := r.svc.PagosPorMedio(quienDe(ctx))
	if err != nil {
		return nil, err
	}
	salida := make([]*medioResolver, 0, len(filas))
	for _, f := range filas {
		salida = append(salida, &medioResolver{f})
	}
	return salida, nil
}

type medioResolver struct{ m ConteoMedio }

func (r *medioResolver) Medio() string    { return r.m.Medio }
func (r *medioResolver) Total() int32     { return int32(r.m.Total) }
func (r *medioResolver) Aprobados() int32 { return int32(r.m.Aprobados) }
