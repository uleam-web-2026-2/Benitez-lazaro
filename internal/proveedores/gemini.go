// Package proveedores tiene un adaptador por proveedor de IA. Cada uno cumple
// asistente.Modelo: el negocio no sabe cuál está usando.
package proveedores

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Gemini habla con la API de Google (generateContent, por REST).
type Gemini struct {
	URL    string // https://generativelanguage.googleapis.com (en las pruebas, la de httptest)
	Clave  string // GEMINI_API_KEY: un secreto, nunca en el código
	Modelo string // por ejemplo, gemini-3.5-flash-lite
}

func (g Gemini) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	type parte struct {
		Text string `json:"text"`
	}
	type contenido struct {
		Role  string  `json:"role,omitempty"`
		Parts []parte `json:"parts"`
	}
	cuerpo := map[string]any{
		"systemInstruction": contenido{Parts: []parte{{instrucciones}}},
		"contents":          []contenido{{Role: "user", Parts: []parte{{texto}}}},
		// Que responda JSON, no un párrafo.
		"generationConfig": map[string]any{"responseMimeType": "application/json"},
	}
	url := g.URL + "/v1beta/models/" + g.Modelo + ":generateContent"
	var r struct {
		Candidates []struct {
			Content contenido `json:"content"`
		} `json:"candidates"`
	}
	err := enviar(ctx, url, map[string]string{"x-goog-api-key": g.Clave}, cuerpo, &r)
	if err != nil {
		return "", fmt.Errorf("gemini: %w", err)
	}
	if len(r.Candidates) == 0 {
		return "", fmt.Errorf("gemini: la respuesta no trae candidatos")
	}
	var b strings.Builder
	for _, p := range r.Candidates[0].Content.Parts {
		b.WriteString(p.Text)
	}
	return b.String(), nil
}

// enviar hace el POST con JSON y lee la respuesta. Si el proveedor
// responde un error, lo devuelve con su código y su mensaje (para el
// registro, no para el usuario).
func enviar(ctx context.Context, url string, cabeceras map[string]string, cuerpo, destino any) error {
	datos, err := json.Marshal(cuerpo)
	if err != nil {
		return err
	}
	pet, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(datos))
	if err != nil {
		return err
	}
	pet.Header.Set("Content-Type", "application/json")
	for k, v := range cabeceras {
		pet.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(pet) // el tiempo límite viene en ctx
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&e) // Gemini y Groq usan la misma forma
		return fmt.Errorf("respondió %d: %s", resp.StatusCode, e.Error.Message)
	}
	return json.NewDecoder(resp.Body).Decode(destino)
}
