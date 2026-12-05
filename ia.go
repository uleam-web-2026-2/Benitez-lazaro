package main

import (
	"fmt"
	"strconv"
	"time"

	"COMUNITARIO/internal/asistente"
	"COMUNITARIO/internal/comentarios/handler"
	"COMUNITARIO/internal/proveedores"
)

// montarIA arma la función de IA con lo que dicen las variables de entorno.
// Este archivo es el único lugar que conoce a la vez el negocio (asistente) y los
// adaptadores (proveedores): el negocio no sabe si hay Gemini o Groq detrás.
//
//	PROVEEDOR_IA        gemini (por defecto) o groq
//	GEMINI_API_KEY      secreto; sin valor, el proveedor falla y la API responde 503
//	GROQ_API_KEY        secreto
//	TIEMPO_IA_SEGUNDOS  cuánto se espera al modelo (1 a 10; por defecto 4)
//	LIMITE_IA_POR_HORA  llamadas por usuario y por hora (1 a 20; por defecto 10)
func montarIA(leer func(string) string) (*handler.Sugeridor, error) {
	modelo, err := proveedores.Elegir(leer)
	if err != nil {
		return nil, err
	}
	limite, err := entero(leer("LIMITE_IA_POR_HORA"), 10, 1, 20, "LIMITE_IA_POR_HORA")
	if err != nil {
		return nil, err
	}
	segundos, err := entero(leer("TIEMPO_IA_SEGUNDOS"), 4, 1, 10, "TIEMPO_IA_SEGUNDOS")
	if err != nil {
		return nil, err
	}
	// Los temas son los de la semilla (y los del formulario del cliente).
	temas := []asistente.Categoria{{ID: 1, Nombre: "Dudas técnicas"}, {ID: 2, Nombre: "Pagos y facturas"}, {ID: 3, Nombre: "Uso de la app"}}
	return &handler.Sugeridor{
		Asistente: asistente.Nuevo(modelo, temas, time.Duration(segundos)*time.Second),
		Limite:    limite,
	}, nil
}

func entero(valor string, porDefecto, min, max int, nombre string) (int, error) {
	if valor == "" {
		return porDefecto, nil
	}
	n, err := strconv.Atoi(valor)
	if err != nil || n < min || n > max {
		return 0, fmt.Errorf("%s debe ser un entero de %d a %d, llegó %q", nombre, min, max, valor)
	}
	return n, nil
}
