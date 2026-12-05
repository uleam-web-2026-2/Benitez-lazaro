package proveedores

import (
	"fmt"

	"COMUNITARIO/internal/asistente"
)

// Elegir arma el adaptador que dice PROVEEDOR_IA. Cambiar de proveedor es
// cambiar esa variable: el negocio no se toca. leer es os.Getenv (en las
// pruebas, un mapa).
func Elegir(leer func(string) string) (asistente.Modelo, error) {
	conDefecto := func(variable, porDefecto string) string {
		if v := leer(variable); v != "" {
			return v
		}
		return porDefecto
	}
	switch proveedor := conDefecto("PROVEEDOR_IA", "gemini"); proveedor {
	case "gemini":
		return Gemini{
			URL:    conDefecto("GEMINI_URL", "https://generativelanguage.googleapis.com"),
			Clave:  leer("GEMINI_API_KEY"),
			Modelo: conDefecto("GEMINI_MODELO", "gemini-3.5-flash-lite"),
		}, nil
	case "groq":
		return Groq{
			URL:    conDefecto("GROQ_URL", "https://api.groq.com"),
			Clave:  leer("GROQ_API_KEY"),
			Modelo: conDefecto("GROQ_MODELO", "llama-3.3-70b-versatile"),
		}, nil
	default:
		return nil, fmt.Errorf("PROVEEDOR_IA no conocido: %q (gemini o groq)", proveedor)
	}
}
