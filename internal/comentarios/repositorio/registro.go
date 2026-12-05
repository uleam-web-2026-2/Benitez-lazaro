package repositorio

import (
	"strings"

	"COMUNITARIO/internal/modelos"

	"gorm.io/gorm"
)

// Registros da de alta a las personas que llegan por el enlace de la publicación.
type Registros struct{ db *gorm.DB }

func NuevoRegistros(db *gorm.DB) *Registros { return &Registros{db: db} }

// Registrar crea el usuario (siempre miembro, en el primer negocio), su cuenta y su
// evento del embudo en UNA transacción: o quedan los tres o no queda ninguno.
func (r *Registros) Registrar(n modelos.NuevoRegistro) (*modelos.Cuenta, error) {
	var cuenta modelos.Cuenta
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var neg modelos.Negocio
		if err := tx.Order("id").First(&neg).Error; err != nil {
			return err
		}
		u := modelos.Usuario{
			NegocioID: neg.ID, Nombre: n.Nombre, Correo: n.Correo, Rol: modelos.RolMiembro,
			Origen: n.Origen, AceptaContacto: n.AceptaContacto, Creado: n.Registrado,
		}
		if err := tx.Create(&u).Error; err != nil {
			return err
		}
		cuenta = modelos.Cuenta{Login: n.Login, ClaveHash: n.ClaveHash, UsuarioID: u.ID, Persona: u}
		if err := tx.Omit("Persona").Create(&cuenta).Error; err != nil {
			return err
		}
		ev := modelos.Evento{UsuarioID: u.ID, Origen: n.Origen, Llego: n.Llego, Registrado: n.Registrado}
		return tx.Create(&ev).Error
	})
	if err != nil {
		// 23505 es "unique_violation" de PostgreSQL: el usuario o el correo ya existen.
		if strings.Contains(err.Error(), "23505") || strings.Contains(err.Error(), "duplicate key") {
			return nil, modelos.ErrYaExiste
		}
		return nil, err
	}
	return &cuenta, nil
}
