// Package asistente es la función del negocio que usa un modelo de IA: lee el
// borrador de un comentario y sugiere en qué tema va y una redacción más clara.
// La persona revisa y decide; la IA no guarda nada.
//
// No sabe qué proveedor hay detrás: habla con la interfaz Modelo. Tampoco
// importa net/http ni los adaptadores.
package asistente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Modelo es lo único que el negocio sabe de la IA: recibe las instrucciones y
// el texto, y devuelve el texto que respondió. Cada proveedor (Gemini, Groq) es
// un adaptador que la cumple.
type Modelo interface {
	Completar(ctx context.Context, instrucciones, texto string) (string, error)
}

var (
	ErrNoEntendio    = errors.New("no se entendió el borrador")
	ErrNoDisponible  = errors.New("el asistente no está disponible")
	ErrFraseInvalida = errors.New("el borrador está vacío o es muy largo")
)

const (
	minLetras = 5
	maxLetras = 1000 // lo mismo que admite un comentario
)

// Categoria es un tema posible, como lo conoce el formulario.
type Categoria struct {
	ID     uint
	Nombre string
}

// Sugerencia es lo que la persona ve en el formulario, para aceptar o ignorar.
type Sugerencia struct {
	CategoriaID uint   `json:"categoria_id"`
	Texto       string `json:"texto"` // una redacción más clara; vacía si no hay mejora
}

type Asistente struct {
	modelo     Modelo
	categorias []Categoria
	espera     time.Duration // cuánto se espera al modelo, como máximo
}

func Nuevo(m Modelo, categorias []Categoria, espera time.Duration) *Asistente {
	return &Asistente{modelo: m, categorias: categorias, espera: espera}
}

// Sugerir pide al modelo el tema y la redacción para el borrador.
func (a *Asistente) Sugerir(ctx context.Context, borrador string) (Sugerencia, error) {
	borrador = strings.TrimSpace(borrador)
	if n := len([]rune(borrador)); n < minLetras || n > maxLetras {
		return Sugerencia{}, ErrFraseInvalida
	}
	// El tiempo límite: si el modelo tarda más, se corta y se responde igual.
	ctx, cancelar := context.WithTimeout(ctx, a.espera)
	defer cancelar()
	// Al modelo va solo el borrador: ni el nombre ni el correo de la persona.
	texto, err := a.modelo.Completar(ctx, a.instrucciones(), borrador)
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	return a.leer(texto)
}

func (a *Asistente) instrucciones() string {
	var b strings.Builder
	b.WriteString("Eres el asistente de una comunidad de ayuda entre vecinos y negocios en Ecuador. ")
	b.WriteString("Recibes el borrador de un comentario y decides en qué tema va.\n")
	b.WriteString("Temas:\n")
	for _, c := range a.categorias {
		fmt.Fprintf(&b, "- %d: %s\n", c.ID, c.Nombre)
	}
	b.WriteString(`Responde solo un objeto JSON con estas claves:
"entendido": true si el borrador es un comentario o una pregunta, false si no;
"categoria_id": el número del tema de la lista que mejor le corresponde;
"texto": el mismo comentario, con la misma idea, mejor escrito y más claro, en español y con menos de 1000 letras. Si ya está claro, repítelo igual.`)
	return b.String()
}

// leer revisa lo que respondió el modelo. Lo que dice el modelo no se cree sin
// revisar: puede inventar un tema que no existe o devolver un texto enorme.
func (a *Asistente) leer(texto string) (Sugerencia, error) {
	// Algunos modelos envuelven el JSON en ```json … ```: se toma lo de adentro.
	if i, j := strings.Index(texto, "{"), strings.LastIndex(texto, "}"); i >= 0 && j > i {
		texto = texto[i : j+1]
	}
	var r struct {
		Entendido   bool   `json:"entendido"`
		CategoriaID uint   `json:"categoria_id"`
		Texto       string `json:"texto"`
	}
	if err := json.Unmarshal([]byte(texto), &r); err != nil || !r.Entendido {
		return Sugerencia{}, ErrNoEntendio
	}
	if !a.existe(r.CategoriaID) {
		return Sugerencia{}, ErrNoEntendio // un tema inventado no se acepta
	}
	claro := strings.TrimSpace(r.Texto)
	if n := len([]rune(claro)); n < minLetras || n > maxLetras {
		claro = "" // sin mejora útil: solo el tema
	}
	return Sugerencia{CategoriaID: r.CategoriaID, Texto: claro}, nil
}

func (a *Asistente) existe(id uint) bool {
	for _, c := range a.categorias {
		if c.ID == id {
			return true
		}
	}
	return false
}
