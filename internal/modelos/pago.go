package modelos

import "time"

// Los estados de una solicitud de pago, como los ve el cliente.
const (
	PagoPendiente = "pendiente" // en la cola, o pagos todavía no responde
	PagoAprobado  = "aprobado"
	PagoRechazado = "rechazado"
	PagoVencido   = "vencido" // nadie lo confirmó a tiempo
	PagoAnulado   = "anulado" // se canceló el comentario mientras estaba por confirmar
)

// Los medios de pago.
const (
	MedioTarjeta  = "tarjeta"
	MedioEfectivo = "efectivo"
	MedioDeUna    = "deuna"
)

// 10. SolicitudPago: lo que la API recuerda de cada cobro que pidió. Su tabla es de
// la API: pagos nunca la lee. La Clave es la clave de idempotencia del cobro.
type SolicitudPago struct {
	ID           uint       `gorm:"primaryKey"`
	ComentarioID uint       `gorm:"not null;index"`
	Clave        string     `gorm:"not null;uniqueIndex"`
	Monto        int        `gorm:"not null"` // centavos, antes del cupón
	Cupon        string     `gorm:"not null;default:''"`
	Estado       string     `gorm:"not null;index"`     // pendiente, aprobado, rechazado, vencido o anulado
	MontoCobrado int        `gorm:"not null;default:0"` // centavos, lo que respondió pagos
	Motivo       string     `gorm:"not null;default:''"`
	Medio        string     `gorm:"not null;default:tarjeta"` // tarjeta, efectivo o deuna
	Vence        *time.Time // hasta cuándo se puede confirmar; vacío si no vence
	Comprobante  string     `gorm:"not null;default:''"` // número de comprobante de DeUna, cuando lo confirman
	Creada       time.Time  `gorm:"not null"`
}

func (SolicitudPago) TableName() string { return "solicitudes_pago" }
