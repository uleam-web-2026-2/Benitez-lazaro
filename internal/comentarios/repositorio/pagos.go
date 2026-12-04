package repositorio

import (
	"encoding/json"

	"COMUNITARIO/internal/comentarios/servicio"
	"COMUNITARIO/internal/modelos"

	"gorm.io/gorm"
)

// Pagos guarda las solicitudes de pago y deja el pedido en la cola.
type Pagos struct{ DB *gorm.DB }

func NuevoPagos(db *gorm.DB) *Pagos { return &Pagos{DB: db} }

// PedirCobro guarda la solicitud y publica el pedido en cola.mensajes en la MISMA
// transacción: o quedan las dos cosas o ninguna. No hay llamada HTTP a pagos.
func (p *Pagos) PedirCobro(s *modelos.SolicitudPago, pedido servicio.PedidoCobro) error {
	cuerpo, err := json.Marshal(pedido)
	if err != nil {
		return err
	}
	return p.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(s).Error; err != nil {
			return err
		}
		return tx.Exec("INSERT INTO cola.mensajes (tema, cuerpo) VALUES (?, ?::jsonb)",
			servicio.TemaCobroPedido, string(cuerpo)).Error
	})
}

func (p *Pagos) UltimaSolicitud(comentarioID uint) (*modelos.SolicitudPago, error) {
	var s modelos.SolicitudPago
	err := p.DB.Where("comentario_id = ?", comentarioID).Order("id desc").First(&s).Error
	if err != nil {
		return nil, traducir(err)
	}
	return &s, nil
}

// ResolverSolicitud solo cambia una solicitud que sigue pendiente. Si ya estaba
// resuelta (mensaje repetido) o no existe, devuelve nil, nil y no cambia nada.
func (p *Pagos) ResolverSolicitud(clave string, aprobado bool, montoCobrado int, motivo string) (*modelos.SolicitudPago, error) {
	estado := modelos.PagoRechazado
	if aprobado {
		estado = modelos.PagoAprobado
	}
	res := p.DB.Model(&modelos.SolicitudPago{}).
		Where("clave = ? AND estado = ?", clave, modelos.PagoPendiente).
		Updates(map[string]any{"estado": estado, "monto_cobrado": montoCobrado, "motivo": motivo})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, nil
	}
	var s modelos.SolicitudPago
	if err := p.DB.Where("clave = ?", clave).First(&s).Error; err != nil {
		return nil, traducir(err)
	}
	return &s, nil
}
