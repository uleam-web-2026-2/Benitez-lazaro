package reportes

import (
	"context"
	_ "embed"
	"strconv"

	graphql "github.com/graph-gophers/graphql-go"
)

// LimiteProfundidad: una consulta con más niveles de anidación que esto se rechaza
// antes de ejecutarse. Las consultas de la pantalla de reportes usan hasta 3.
const LimiteProfundidad = 6

//go:embed esquema.graphql
var textoEsquema string

// Esquema arma el esquema GraphQL con el límite de profundidad puesto en el código.
func Esquema(s *Servicio) (*graphql.Schema, error) {
	return graphql.ParseSchema(textoEsquema, &raiz{svc: s}, graphql.MaxDepth(LimiteProfundidad))
}

type claveQuien struct{}

// ConQuien guarda en el contexto a la persona que hace la petición.
func ConQuien(ctx context.Context, q Quien) context.Context {
	return context.WithValue(ctx, claveQuien{}, q)
}

func quienDe(ctx context.Context) Quien {
	q, _ := ctx.Value(claveQuien{}).(Quien) // sin dato: Quien vacío, que no modera
	return q
}

// ---- raíz (Query) ----

type raiz struct{ svc *Servicio }

func (r *raiz) ResumenPorEstado(ctx context.Context) ([]*conteoResolver, error) {
	filas, err := r.svc.PorEstado(quienDe(ctx))
	if err != nil {
		return nil, err
	}
	salida := make([]*conteoResolver, 0, len(filas))
	for _, f := range filas {
		salida = append(salida, &conteoResolver{f})
	}
	return salida, nil
}

func (r *raiz) TopAutores(ctx context.Context, args struct{ Limite int32 }) ([]*autorResolver, error) {
	filas, err := r.svc.TopAutores(quienDe(ctx), int(args.Limite))
	if err != nil {
		return nil, err
	}
	salida := make([]*autorResolver, 0, len(filas))
	for _, a := range filas {
		salida = append(salida, &autorResolver{svc: r.svc, a: a})
	}
	return salida, nil
}

// ---- ConteoEstado ----

type conteoResolver struct{ c ConteoEstado }

func (r *conteoResolver) Estado() string { return r.c.Estado }
func (r *conteoResolver) Total() int32   { return int32(r.c.Total) }

// ---- AutorReporte ----

type autorResolver struct {
	svc *Servicio
	a   Autor
}

func (r *autorResolver) UsuarioId() graphql.ID { return graphql.ID(strconv.Itoa(int(r.a.UsuarioID))) }
func (r *autorResolver) Nombre() string        { return r.a.Nombre }
func (r *autorResolver) Comentarios() int32    { return int32(r.a.Comentarios) }
func (r *autorResolver) Destacados() int32     { return int32(r.a.Destacados) }

func (r *autorResolver) Recientes(ctx context.Context, args struct{ Limite int32 }) ([]*comentarioResolver, error) {
	filas, err := r.svc.Recientes(quienDe(ctx), r.a.UsuarioID, int(args.Limite))
	if err != nil {
		return nil, err
	}
	salida := make([]*comentarioResolver, 0, len(filas))
	for _, c := range filas {
		salida = append(salida, &comentarioResolver{svc: r.svc, c: c})
	}
	return salida, nil
}

// ---- ComentarioReporte ----

type comentarioResolver struct {
	svc *Servicio
	c   Comentario
}

func (r *comentarioResolver) Id() graphql.ID { return graphql.ID(strconv.Itoa(int(r.c.ID))) }
func (r *comentarioResolver) Texto() string  { return r.c.Texto }
func (r *comentarioResolver) Estado() string { return r.c.Estado }

func (r *comentarioResolver) Autor(ctx context.Context) (*autorResolver, error) {
	a, err := r.svc.Autor(quienDe(ctx), r.c.UsuarioID)
	if err != nil {
		return nil, err
	}
	return &autorResolver{svc: r.svc, a: *a}, nil
}
