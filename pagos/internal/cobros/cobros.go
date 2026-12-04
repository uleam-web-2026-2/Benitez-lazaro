// Package cobros es el negocio del microservicio de pagos: decide si se
// cobra, cuánto y cuántas veces (una). No sabe de HTTP, de la cola ni de
// PostgreSQL: los recibe como interfaces.
package cobros

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

// Pedido es el mensaje «cobro_pedido» (lo publica la API).
type Pedido struct {
	Clave        string `json:"clave"`
	ComentarioID uint   `json:"comentario_id"`
	Monto        int    `json:"monto"`
	Cupon        string `json:"cupon"`
	Tarjeta      string `json:"tarjeta"`
}

// Resultado es el mensaje «cobro_resuelto» (lo publica pagos).
type Resultado struct {
	Clave        string `json:"clave"`
	ComentarioID uint   `json:"comentario_id"`
	Estado       string `json:"estado"`
	MontoCobrado int    `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}

// Los estados de un cobro: los mismos de una pasarela real.
const (
	Procesando = "procesando"
	Aprobado   = "aprobado"
	Rechazado  = "rechazado"
)

// Cobro es una fila de la tabla cobros. Su clave es la de idempotencia.
type Cobro struct {
	Clave        string
	ComentarioID uint
	Monto        int
	Cupon        string
	MontoCobrado int
	TarjetaFinal string // solo los cuatro últimos dígitos
	Estado       string
	Motivo       string
	Reciente     bool // en «procesando» desde hace menos de un minuto (lo calcula la base)
}

// Almacen es lo que el negocio necesita de la base de pagos.
type Almacen interface {
	// Registrar guarda el cobro en «procesando» si su clave es nueva.
	// Si la clave ya estaba, no guarda nada y devuelve el que había,
	// con nuevo en false.
	Registrar(ctx context.Context, c Cobro) (guardado Cobro, nuevo bool, err error)
	// Terminar pasa el cobro a aprobado o rechazado.
	Terminar(ctx context.Context, clave, estado, motivo string) error
	// Descuento devuelve el porcentaje del cupón, o 0 si no vale.
	Descuento(ctx context.Context, cupon string) (int, error)
}

// Pasarela es quien de verdad cobra. Aquí, la simulada.
type Pasarela interface {
	Cobrar(ctx context.Context, clave, tarjeta string, monto int) (aprobado bool, motivo string, err error)
}

// Publicador deja el resultado en la cola.
type Publicador interface {
	Publicar(ctx context.Context, r Resultado) error
}

type Servicio struct {
	almacen  Almacen
	pasarela Pasarela
	salida   Publicador
}

func NuevoServicio(a Almacen, p Pasarela, s Publicador) *Servicio {
	return &Servicio{almacen: a, pasarela: p, salida: s}
}

var (
	ErrPedido  = errors.New("pedido no válido")
	ErrEnCurso = errors.New("otro proceso está cobrando esta clave: se reintenta después")
)

// Procesar atiende un pedido de cobro. Si el mismo pedido llega dos veces,
// la segunda no vuelve a cobrar: repite la respuesta que ya se dio.
func (s *Servicio) Procesar(ctx context.Context, p Pedido) error {
	if p.Clave == "" || p.Monto <= 0 || len(p.Tarjeta) < 4 {
		return fmt.Errorf("%w: %+v", ErrPedido, p.Clave)
	}
	descuento, err := s.almacen.Descuento(ctx, strings.ToUpper(p.Cupon))
	if err != nil {
		return err
	}
	c, nuevo, err := s.almacen.Registrar(ctx, Cobro{
		Clave: p.Clave, ComentarioID: p.ComentarioID, Monto: p.Monto, Cupon: p.Cupon,
		MontoCobrado: p.Monto * (100 - descuento) / 100,
		TarjetaFinal: p.Tarjeta[len(p.Tarjeta)-4:],
		Estado:       Procesando,
	})
	if err != nil {
		return err
	}
	if !nuevo && c.Estado != Procesando {
		// Ya se cobró (o se rechazó) con esta clave: no se cobra otra vez.
		// Se vuelve a publicar la respuesta, por si la primera se perdió.
		slog.Info("cobro repetido: no se cobra otra vez", "clave", c.Clave, "estado", c.Estado)
		return s.salida.Publicar(ctx, resultadoDe(c))
	}
	if !nuevo && c.Reciente {
		// Otra copia de pagos lo está cobrando ahora mismo: no se cobra
		// en paralelo. El mensaje vuelve a la cola y se atiende después,
		// cuando ya tenga su resultado.
		return ErrEnCurso
	}
	// Nuevo, o quedó a medias hace más de un minuto porque el programa se
	// cayó en «procesando».
	// La pasarela recibe la misma clave: una pasarela real tampoco cobra
	// dos veces la misma clave.
	aprobado, motivo, err := s.pasarela.Cobrar(ctx, c.Clave, p.Tarjeta, c.MontoCobrado)
	if err != nil {
		return err // la pasarela no respondió: el mensaje se reintenta
	}
	c.Estado, c.Motivo = Rechazado, motivo
	if aprobado {
		c.Estado = Aprobado
	}
	if err := s.almacen.Terminar(ctx, c.Clave, c.Estado, c.Motivo); err != nil {
		return err
	}
	return s.salida.Publicar(ctx, resultadoDe(c))
}

func resultadoDe(c Cobro) Resultado {
	r := Resultado{Clave: c.Clave, ComentarioID: c.ComentarioID, Estado: c.Estado, Motivo: c.Motivo}
	if c.Estado == Aprobado {
		r.MontoCobrado = c.MontoCobrado
	}
	return r
}
