package modelos

import (
	"errors"
	"time"
)

// ErrYaExiste lo devuelve el repositorio si el usuario o el correo ya están registrados.
var ErrYaExiste = errors.New("usuario o correo ya registrado")

// 9. Evento: el embudo de la llegada desde la red social. Una fila por usuario:
// de dónde llegó, cuándo llegó, cuándo se registró y cuándo completó la operación
// con el cupón (Operacion queda vacío hasta entonces).
type Evento struct {
	ID         uint      `gorm:"primaryKey"`
	UsuarioID  uint      `gorm:"not null;uniqueIndex"`
	Origen     string    `gorm:"not null;size:30;index"`
	Llego      time.Time `gorm:"not null"`
	Registrado time.Time `gorm:"not null"`
	Operacion  *time.Time
}

// NuevoRegistro es lo que el repositorio necesita para dar de alta a una persona.
// El rol no viaja aquí: quien se registra siempre es miembro.
type NuevoRegistro struct {
	Nombre         string
	Correo         string
	Login          string
	ClaveHash      string
	Origen         string
	AceptaContacto bool
	Llego          time.Time
	Registrado     time.Time
}
