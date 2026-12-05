package proveedores

import (
	"context"
	"fmt"
)

// Groq habla con la API de Groq, que tiene la misma forma que la de OpenAI
// (chat/completions).
type Groq struct {
	URL    string // https://api.groq.com
	Clave  string // GROQ_API_KEY
	Modelo string // por ejemplo, llama-3.3-70b-versatile
}

func (g Groq) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	type mensaje struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	cuerpo := map[string]any{
		"model": g.Modelo,
		"messages": []mensaje{
			{"system", instrucciones},
			{"user", texto},
		},
		// Modo JSON: las instrucciones tienen que decir «JSON» (lo dicen).
		"response_format": map[string]string{"type": "json_object"},
		"temperature":     0,
	}
	var r struct {
		Choices []struct {
			Message mensaje `json:"message"`
		} `json:"choices"`
	}
	err := enviar(ctx, g.URL+"/openai/v1/chat/completions",
		map[string]string{"Authorization": "Bearer " + g.Clave}, cuerpo, &r)
	if err != nil {
		return "", fmt.Errorf("groq: %w", err)
	}
	if len(r.Choices) == 0 {
		return "", fmt.Errorf("groq: la respuesta no trae opciones")
	}
	return r.Choices[0].Message.Content, nil
}
