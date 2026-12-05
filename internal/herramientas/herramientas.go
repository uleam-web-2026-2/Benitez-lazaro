// Package herramientas es el servidor MCP: la puerta por la que un asistente de IA usa
// el producto, con los permisos de la persona y nunca más.
//
// Es otra puerta, como handler: llama al servicio y jamás a la base. Por eso no importa
// gorm, database/sql ni el código de sqlc. Las reglas de permiso viven en el servicio
// (servicio.Quien); aquí no hay ningún «if» de roles.
package herramientas

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/comentarios/servicio"
	"COMUNITARIO/internal/modelos"
)

// Comentario es lo que ve el asistente.
type Comentario struct {
	ID          uint      `json:"id"`
	UsuarioID   uint      `json:"usuario_id"`
	CategoriaID *uint     `json:"categoria_id,omitempty"`
	Texto       string    `json:"texto"`
	Estado      string    `json:"estado"`
	Creado      time.Time `json:"creado"`
}

func deComentario(c *modelos.Comentario) Comentario {
	if c == nil {
		return Comentario{}
	}
	return Comentario{ID: c.ID, UsuarioID: c.UsuarioID, CategoriaID: c.CategoriaID, Texto: c.Texto, Estado: c.Estado, Creado: c.Creado}
}

// Los parámetros de cada herramienta. La etiqueta jsonschema es la descripción que lee
// el asistente: está escrita para él.
type (
	FiltroComentarios struct {
		Estado string `json:"estado,omitempty" jsonschema:"opcional: pendiente, aprobado o destacado"`
	}
	ConID struct {
		ID uint `json:"id" jsonschema:"el número del comentario"`
	}
	NuevoComentario struct {
		Texto       string `json:"texto" jsonschema:"el comentario, de 1 a 1000 letras"`
		CategoriaID uint   `json:"categoria_id,omitempty" jsonschema:"opcional: 1 Dudas técnicas, 2 Pagos y facturas, 3 Uso de la app"`
	}
	CambioDeEstado struct {
		ID     uint   `json:"id" jsonschema:"el número del comentario"`
		Estado string `json:"estado" jsonschema:"el estado nuevo: aprobado (desde pendiente) o destacado (desde aprobado)"`
	}
	ListaDeComentarios struct {
		Comentarios []Comentario `json:"comentarios"`
	}
)

// Nuevo arma el servidor MCP con sus herramientas.
func Nuevo(s *servicio.Servicio) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "ayudacomun", Version: "1.0.0"}, nil)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "mis_comentarios",
		Description: "Lista los comentarios que la persona puede ver: los suyos, o todos si es moderadora. Se puede filtrar por estado.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in FiltroComentarios) (*mcp.CallToolResult, ListaDeComentarios, error) {
		q := quien(req)
		lista, err := s.ListarPara(q, in.Estado, 1, 20)
		salida := ListaDeComentarios{Comentarios: []Comentario{}}
		for i := range lista {
			salida.Comentarios = append(salida.Comentarios, deComentario(&lista[i]))
		}
		return nil, salida, registrar("mis_comentarios", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "ver_comentario",
		Description: "Muestra un comentario por su número, si la persona lo puede ver (los pendientes de otras personas no).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ConID) (*mcp.CallToolResult, Comentario, error) {
		q := quien(req)
		c, err := s.VerPara(q, in.ID)
		return nil, deComentario(c), registrar("ver_comentario", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "escribir_comentario",
		Description: "Publica un comentario a nombre de la persona. Queda pendiente hasta que un moderador lo apruebe.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in NuevoComentario) (*mcp.CallToolResult, Comentario, error) {
		q := quien(req)
		var categoria *uint
		if in.CategoriaID != 0 {
			categoria = &in.CategoriaID
		}
		c, err := s.CrearPor(q, in.Texto, categoria)
		return nil, deComentario(c), registrar("escribir_comentario", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "cambiar_estado",
		Description: "Cambia el estado de un comentario: aprobarlo o destacarlo. Solo moderadores; a los demás les responde 403.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in CambioDeEstado) (*mcp.CallToolResult, Comentario, error) {
		q := quien(req)
		c, err := s.CambiarEstadoPor(q, in.ID, in.Estado)
		return nil, deComentario(c), registrar("cambiar_estado", q, err)
	})

	return srv
}

// quien sale del token que revisó el guardia (ver puerta.go). Es lo mismo que hace el
// handler HTTP con las claims: el asistente es la persona, nunca más.
func quien(req *mcp.CallToolRequest) servicio.Quien {
	c, _ := req.Extra.TokenInfo.Extra["claims"].(*auth.Claims)
	if c == nil {
		return servicio.Quien{} // sin identidad: sin permisos
	}
	return servicio.Quien{UsuarioID: c.UsuarioID, Modera: c.Modera()}
}

// registrar deja constancia de lo que hizo la IA, para quién y con qué resultado, y
// traduce el error del negocio a un mensaje con el mismo código que daría la API.
// Nunca se registra el token.
func registrar(herramienta string, q servicio.Quien, err error) error {
	resultado := "ok"
	if err != nil {
		resultado = err.Error()
	}
	slog.Info("mcp", "herramienta", herramienta, "usuario", q.UsuarioID, "resultado", resultado)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, servicio.ErrSinPermiso), errors.Is(err, servicio.ErrNoVisible), errors.Is(err, servicio.ErrSuscripcion):
		return errors.New("403: " + err.Error())
	case errors.Is(err, modelos.ErrNoEncontrado):
		return errors.New("404: " + err.Error())
	case errors.Is(err, servicio.ErrParametros), errors.Is(err, servicio.ErrEstadoFiltro):
		return errors.New("400: " + err.Error())
	case errors.Is(err, servicio.ErrTextoVacio), errors.Is(err, servicio.ErrTextoLargo),
		errors.Is(err, servicio.ErrUsuarioInvalido), errors.Is(err, servicio.ErrCategoria),
		errors.Is(err, servicio.ErrEstadoInvalido), errors.Is(err, servicio.ErrTransicion):
		return errors.New("422: " + err.Error())
	default:
		return errors.New("500: no se pudo completar la operación")
	}
}
