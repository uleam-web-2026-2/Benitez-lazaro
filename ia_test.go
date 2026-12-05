package main

import "testing"

func TestMontarIALeeLasVariables(t *testing.T) {
	casos := []struct {
		nombre string
		env    map[string]string
		ok     bool
	}{
		{"por defecto", map[string]string{}, true},
		{"groq", map[string]string{"PROVEEDOR_IA": "groq"}, true},
		{"proveedor desconocido", map[string]string{"PROVEEDOR_IA": "openai"}, false},
		{"límite de 20", map[string]string{"LIMITE_IA_POR_HORA": "20"}, true},
		{"límite de 21", map[string]string{"LIMITE_IA_POR_HORA": "21"}, false},
		{"límite no numérico", map[string]string{"LIMITE_IA_POR_HORA": "muchos"}, false},
		{"espera de 11 s", map[string]string{"TIEMPO_IA_SEGUNDOS": "11"}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := montarIA(func(v string) string { return c.env[v] })
			if (err == nil) != c.ok {
				t.Fatalf("err = %v, se esperaba ok=%v", err, c.ok)
			}
		})
	}
}
