// Package fuente es la parte de reportes que habla con la base de datos (GORM).
// El servicio de reportes solo ve la interfaz reportes.Fuente.
package fuente

import (
	"COMUNITARIO/internal/modelos"
	"COMUNITARIO/internal/reportes"

	"gorm.io/gorm"
)

type Gorm struct{ db *gorm.DB }

func Nueva(db *gorm.DB) *Gorm { return &Gorm{db: db} }

// Los comentarios borrados (columna eliminado con fecha) no cuentan en ningún reporte.
const (
	sqlAutores = `SELECT u.id AS usuario_id, u.nombre AS nombre, COUNT(*) AS comentarios,
		COALESCE(SUM(CASE WHEN c.estado = 'destacado' THEN 1 ELSE 0 END), 0) AS destacados
		FROM comentarios c JOIN usuarios u ON u.id = c.usuario_id
		WHERE c.eliminado IS NULL`
	sqlAgrupar    = ` GROUP BY u.id, u.nombre ORDER BY comentarios DESC, u.nombre LIMIT ?`
	sqlTopAutores = sqlAutores + sqlAgrupar
	sqlUnAutor    = sqlAutores + " AND u.id = ?" + sqlAgrupar
)

type filaAutor struct {
	UsuarioID   uint
	Nombre      string
	Comentarios int
	Destacados  int
}

func (f filaAutor) aAutor() reportes.Autor {
	return reportes.Autor{UsuarioID: f.UsuarioID, Nombre: f.Nombre, Comentarios: f.Comentarios, Destacados: f.Destacados}
}

func (g *Gorm) ComentariosPorEstado() ([]reportes.ConteoEstado, error) {
	var filas []struct {
		Estado string
		Total  int
	}
	err := g.db.Model(&modelos.Comentario{}).
		Select("estado, COUNT(*) AS total").Group("estado").Order("estado").
		Scan(&filas).Error
	if err != nil {
		return nil, err
	}
	salida := make([]reportes.ConteoEstado, 0, len(filas))
	for _, f := range filas {
		salida = append(salida, reportes.ConteoEstado{Estado: f.Estado, Total: f.Total})
	}
	return salida, nil
}

func (g *Gorm) TopAutores(limite int) ([]reportes.Autor, error) {
	var filas []filaAutor
	if err := g.db.Raw(sqlTopAutores, limite).Scan(&filas).Error; err != nil {
		return nil, err
	}
	salida := make([]reportes.Autor, 0, len(filas))
	for _, f := range filas {
		salida = append(salida, f.aAutor())
	}
	return salida, nil
}

func (g *Gorm) Autor(id uint) (*reportes.Autor, error) {
	var filas []filaAutor
	if err := g.db.Raw(sqlUnAutor, id, 1).Scan(&filas).Error; err != nil {
		return nil, err
	}
	if len(filas) == 0 {
		return nil, reportes.ErrNoEncontrado
	}
	a := filas[0].aAutor()
	return &a, nil
}

func (g *Gorm) Recientes(usuarioID uint, limite int) ([]reportes.Comentario, error) {
	var filas []modelos.Comentario // GORM deja fuera los borrados por sí solo
	err := g.db.Where("usuario_id = ?", usuarioID).Order("creado DESC").Limit(limite).Find(&filas).Error
	if err != nil {
		return nil, err
	}
	salida := make([]reportes.Comentario, 0, len(filas))
	for _, c := range filas {
		salida = append(salida, reportes.Comentario{ID: c.ID, UsuarioID: c.UsuarioID, Texto: c.Texto, Estado: c.Estado})
	}
	return salida, nil
}
