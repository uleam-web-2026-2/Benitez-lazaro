package servicio

import (
	"errors"
	"fmt"

	"COMUNITARIO/internal/modelos"
)

// Hito 3 · Las reglas de permiso, en el negocio. Hasta aquí, «solo el moderador cambia
// el estado» vivía en el enrutador HTTP (RequiereRol). El servidor MCP es otra puerta y
// no pasa por ese enrutador: si la regla se queda ahí, la IA se la salta. Por eso baja
// al servicio, y las dos puertas la usan.

// Quien es la persona que pide algo, como la ve el negocio: no sabe de roles ni de
// tokens, solo quién es y si modera.
type Quien struct {
	UsuarioID uint
	Modera    bool // ve todos los comentarios y cambia su estado
}

var (
	ErrSinPermiso = errors.New("sin permiso")
	ErrNoVisible  = errors.New("ese comentario no está disponible para ti")
)

const (
	tamPagina  = 20 // lo que admite Listar por página
	maxPaginas = 50 // tope de seguridad al recorrer
)

// ListarPara: quien modera ve todos; los demás, solo los suyos.
func (s *Servicio) ListarPara(q Quien, estado string, page, limit int) ([]modelos.Comentario, error) {
	if q.Modera {
		return s.Listar(estado, page, limit)
	}
	if page < 1 || limit < 1 || limit > tamPagina {
		return nil, ErrParametros
	}
	// Se recorre la lista por páginas y se quedan los suyos, hasta tener los que pide.
	quiero := page * limit
	var suyos []modelos.Comentario
	for p := 1; p <= maxPaginas && len(suyos) < quiero; p++ {
		lote, err := s.Listar(estado, p, tamPagina)
		if err != nil {
			return nil, err
		}
		for _, c := range lote {
			if c.UsuarioID == q.UsuarioID {
				suyos = append(suyos, c)
			}
		}
		if len(lote) < tamPagina {
			break
		}
	}
	desde := (page - 1) * limit
	if desde >= len(suyos) {
		return []modelos.Comentario{}, nil
	}
	return suyos[desde:min(desde+limit, len(suyos))], nil
}

// VerPara: un comentario pendiente de otra persona no se muestra a quien no modera.
func (s *Servicio) VerPara(q Quien, id uint) (*modelos.Comentario, error) {
	c, err := s.Obtener(id)
	if err != nil {
		return nil, err
	}
	if !q.Modera && c.UsuarioID != q.UsuarioID && c.Estado == modelos.EstadoPendiente {
		return nil, ErrNoVisible
	}
	return c, nil
}

// CrearPor: el comentario es de quien lo pide, diga lo que diga el pedido.
func (s *Servicio) CrearPor(q Quien, texto string, categoriaID *uint) (*modelos.Comentario, error) {
	return s.Crear(q.UsuarioID, texto, categoriaID)
}

// CambiarEstadoPor: solo quien modera cambia el estado. Después, la máquina de
// estados de siempre (el 422).
func (s *Servicio) CambiarEstadoPor(q Quien, id uint, nuevo string) (*modelos.Comentario, error) {
	if !q.Modera {
		return nil, fmt.Errorf("%w: solo un moderador cambia el estado", ErrSinPermiso)
	}
	return s.CambiarEstado(q.UsuarioID, id, nuevo)
}
