package fuente

import (
	"COMUNITARIO/internal/modelos"
	"COMUNITARIO/internal/reportes"
)

var _ reportes.FuentePagos = (*Gorm)(nil)

// PagosPorMedio cuenta los pagos por medio y cuántos quedaron aprobados.
func (g *Gorm) PagosPorMedio() ([]reportes.ConteoMedio, error) {
	var filas []struct {
		Medio     string
		Total     int
		Aprobados int
	}
	err := g.db.Model(&modelos.SolicitudPago{}).
		Select("medio, COUNT(*) AS total, COALESCE(SUM(CASE WHEN estado = 'aprobado' THEN 1 ELSE 0 END), 0) AS aprobados").
		Group("medio").Order("medio").
		Scan(&filas).Error
	if err != nil {
		return nil, err
	}
	salida := make([]reportes.ConteoMedio, 0, len(filas))
	for _, f := range filas {
		salida = append(salida, reportes.ConteoMedio{Medio: f.Medio, Total: f.Total, Aprobados: f.Aprobados})
	}
	return salida, nil
}
