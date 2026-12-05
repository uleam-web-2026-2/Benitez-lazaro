// Package reportes sirve los reportes del moderador por GraphQL. Este archivo es el
// servicio: aquí se decide quién puede ver qué. No importa ninguna librería de base de datos; los
// datos le llegan por la interfaz Fuente (su implementación está en reportes/fuente).
package reportes

import (
	"errors"
)

// Quien es la persona que pide el reporte, tal como la dejó el token.
type Quien struct {
	UsuarioID uint
	Modera    bool
}

var (
	ErrSinPermiso   = errors.New("403: solo el moderador puede ver los reportes")
	ErrNoValido     = errors.New("422: el límite debe estar entre 1 y 20")
	ErrNoEncontrado = errors.New("404: no existe")
)

// ConteoEstado, Autor y Comentario son las filas de los reportes.
type ConteoEstado struct {
	Estado string
	Total  int
}

type Autor struct {
	UsuarioID   uint
	Nombre      string
	Comentarios int
	Destacados  int
}

type Comentario struct {
	ID        uint
	UsuarioID uint
	Texto     string
	Estado    string
}

// Fuente es lo que el servicio necesita para armar los reportes.
type Fuente interface {
	ComentariosPorEstado() ([]ConteoEstado, error)
	TopAutores(limite int) ([]Autor, error)
	Autor(id uint) (*Autor, error)
	Recientes(usuarioID uint, limite int) ([]Comentario, error)
}

type Servicio struct{ fuente Fuente }

func Nuevo(f Fuente) *Servicio { return &Servicio{fuente: f} }

// exigir es la regla de rol: todo reporte pasa por aquí antes de leer un dato.
func (q Quien) exigir() error {
	if !q.Modera {
		return ErrSinPermiso
	}
	return nil
}

func limiteValido(n int) error {
	if n < 1 || n > 20 {
		return ErrNoValido
	}
	return nil
}

func (s *Servicio) PorEstado(q Quien) ([]ConteoEstado, error) {
	if err := q.exigir(); err != nil {
		return nil, err
	}
	return s.fuente.ComentariosPorEstado()
}

func (s *Servicio) TopAutores(q Quien, limite int) ([]Autor, error) {
	if err := q.exigir(); err != nil {
		return nil, err
	}
	if err := limiteValido(limite); err != nil {
		return nil, err
	}
	return s.fuente.TopAutores(limite)
}

func (s *Servicio) Autor(q Quien, id uint) (*Autor, error) {
	if err := q.exigir(); err != nil {
		return nil, err
	}
	return s.fuente.Autor(id)
}

func (s *Servicio) Recientes(q Quien, usuarioID uint, limite int) ([]Comentario, error) {
	if err := q.exigir(); err != nil {
		return nil, err
	}
	if err := limiteValido(limite); err != nil {
		return nil, err
	}
	return s.fuente.Recientes(usuarioID, limite)
}
