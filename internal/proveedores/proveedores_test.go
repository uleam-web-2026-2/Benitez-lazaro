package proveedores

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Los proveedores falsos responden con la forma exacta de las APIs reales
// (copiada de su documentación, noviembre de 2026). Así se prueba el
// adaptador sin clave y sin internet.

const respuestaGemini = `{
  "candidates": [{
    "content": {"parts": [{"text": "{\"entendido\": true, \"categoria_id\": 2, \"texto\": \"Cuánto demora una transferencia\"}"}], "role": "model"},
    "finishReason": "STOP", "index": 0
  }],
  "usageMetadata": {"promptTokenCount": 180, "candidatesTokenCount": 30, "totalTokenCount": 210},
  "modelVersion": "gemini-3.5-flash-lite",
  "responseId": "abc123"
}`

const errorGemini = `{"error": {"code": 400, "message": "API key not valid. Please pass a valid API key.", "status": "INVALID_ARGUMENT",
  "details": [{"@type": "type.googleapis.com/google.rpc.ErrorInfo", "reason": "API_KEY_INVALID", "domain": "googleapis.com"}]}}`

func TestGeminiArmaLaPeticionYLeeLaRespuesta(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1beta/models/gemini-3.5-flash-lite:generateContent" {
			t.Errorf("ruta: %s", r.URL.Path)
		}
		if r.Header.Get("x-goog-api-key") != "clave-secreta-falsa" {
			t.Errorf("falta la clave en x-goog-api-key")
		}
		var c struct {
			SystemInstruction struct {
				Parts []struct{ Text string } `json:"parts"`
			} `json:"systemInstruction"`
			Contents []struct {
				Role  string                  `json:"role"`
				Parts []struct{ Text string } `json:"parts"`
			} `json:"contents"`
			GenerationConfig struct {
				ResponseMimeType string `json:"responseMimeType"`
			} `json:"generationConfig"`
		}
		json.NewDecoder(r.Body).Decode(&c)
		if c.SystemInstruction.Parts[0].Text != "instrucciones" || c.Contents[0].Role != "user" ||
			c.Contents[0].Parts[0].Text != "mi router no enciende" || c.GenerationConfig.ResponseMimeType != "application/json" {
			t.Errorf("cuerpo: %+v", c)
		}
		io.WriteString(w, respuestaGemini)
	}))
	defer srv.Close()
	g := Gemini{URL: srv.URL, Clave: "clave-secreta-falsa", Modelo: "gemini-3.5-flash-lite"}
	texto, err := g.Completar(context.Background(), "instrucciones", "mi router no enciende")
	if err != nil || !strings.Contains(texto, `"categoria_id": 2`) {
		t.Fatalf("texto %q, err %v", texto, err)
	}
}

func TestGeminiConClaveMalaDevuelveElError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, errorGemini)
	}))
	defer srv.Close()
	_, err := Gemini{URL: srv.URL, Clave: "mala", Modelo: "x"}.Completar(context.Background(), "i", "t")
	if err == nil || !strings.Contains(err.Error(), "400") || !strings.Contains(err.Error(), "API key not valid") {
		t.Fatalf("err %v", err)
	}
}

const respuestaGroq = `{
  "id": "chatcmpl-f51b2cd2-bef7-417e-964e-a08f0b513c22", "object": "chat.completion", "created": 1764000000,
  "model": "llama-3.3-70b-versatile",
  "choices": [{"index": 0, "message": {"role": "assistant",
    "content": "{\"entendido\": true, \"categoria_id\": 1, \"texto\": \"Mi router no enciende\"}"},
    "logprobs": null, "finish_reason": "stop"}],
  "usage": {"prompt_tokens": 180, "completion_tokens": 30, "total_tokens": 210},
  "system_fingerprint": "fp_c4a72fb330", "x_groq": {"id": "req_01jbd6g2qdfw2adyrt2az8hz4w"}
}`

const errorGroq = `{"error": {"message": "Invalid API Key", "type": "invalid_request_error", "code": "invalid_api_key"}}`

func TestGroqArmaLaPeticionYLeeLaRespuesta(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openai/v1/chat/completions" {
			t.Errorf("ruta: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer clave-secreta-falsa" {
			t.Errorf("Authorization: %q", r.Header.Get("Authorization"))
		}
		var c struct {
			Model    string `json:"model"`
			Messages []struct {
				Role, Content string
			} `json:"messages"`
			ResponseFormat struct{ Type string } `json:"response_format"`
		}
		json.NewDecoder(r.Body).Decode(&c)
		if c.Model != "llama-3.3-70b-versatile" || len(c.Messages) != 2 || c.Messages[0].Role != "system" ||
			c.Messages[1].Content != "mi router no enciende" || c.ResponseFormat.Type != "json_object" {
			t.Errorf("cuerpo: %+v", c)
		}
		io.WriteString(w, respuestaGroq)
	}))
	defer srv.Close()
	g := Groq{URL: srv.URL, Clave: "clave-secreta-falsa", Modelo: "llama-3.3-70b-versatile"}
	texto, err := g.Completar(context.Background(), "instrucciones", "mi router no enciende")
	if err != nil || !strings.Contains(texto, `"categoria_id": 1`) {
		t.Fatalf("texto %q, err %v", texto, err)
	}
}

func TestGroqConClaveMalaDevuelveElError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, errorGroq)
	}))
	defer srv.Close()
	_, err := Groq{URL: srv.URL, Clave: "mala", Modelo: "x"}.Completar(context.Background(), "i", "t")
	if err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "Invalid API Key") {
		t.Fatalf("err %v", err)
	}
}

func TestElegirConLaVariable(t *testing.T) {
	casos := map[string]string{"": "proveedores.Gemini", "gemini": "proveedores.Gemini", "groq": "proveedores.Groq"}
	for valor, tipo := range casos {
		m, err := Elegir(func(v string) string {
			if v == "PROVEEDOR_IA" {
				return valor
			}
			return ""
		})
		if err != nil || strings.TrimPrefix(tipoDe(m), "*") != tipo {
			t.Errorf("PROVEEDOR_IA=%q: %s, %v", valor, tipoDe(m), err)
		}
	}
	if _, err := Elegir(func(string) string { return "openai" }); err == nil {
		t.Error("un proveedor desconocido tenía que dar error")
	}
}

func tipoDe(v any) string { return fmt.Sprintf("%T", v) }
