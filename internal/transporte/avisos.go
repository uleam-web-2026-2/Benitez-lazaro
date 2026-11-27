// Package transporte: la parte que habla WebSocket. El servicio no sabe nada de esto.
package transporte

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/comentarios/servicio"
)

// Avisos guarda, por persona, los canales de sus conexiones abiertas.
// Una persona puede tener varias: el celular y la computadora.
type Avisos struct {
	secreto []byte
	origen  string // el front que puede abrir el WebSocket
	mu      sync.Mutex
	canales map[string][]chan servicio.Aviso
}

func NuevosAvisos(secreto []byte, origen string) *Avisos {
	return &Avisos{secreto: secreto, origen: origen, canales: map[string][]chan servicio.Aviso{}}
}

func (a *Avisos) Suscribir(quien string) chan servicio.Aviso {
	c := make(chan servicio.Aviso, 8)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.canales[quien] = append(a.canales[quien], c)
	return c
}

func (a *Avisos) Quitar(quien string, c chan servicio.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	lista := a.canales[quien]
	for i := range lista {
		if lista[i] == c {
			a.canales[quien] = append(lista[:i], lista[i+1:]...)
			return
		}
	}
}

// Enviar escribe solo en los canales de quien. Cumple servicio.Avisador.
func (a *Avisos) Enviar(quien string, av servicio.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, c := range a.canales[quien] {
		select {
		case c <- av:
		default: // conexión lenta: se pierde este aviso
		}
	}
}

// Conectar: GET /ws?token=… Va FUERA del guardia: el navegador no deja poner
// Authorization en un WebSocket, así que el token se revisa aquí, antes de Accept.
func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	c, err := auth.Verificar(r.URL.Query().Get("token"), a.secreto, time.Now())
	if err != nil {
		http.Error(w, "sin sesión: falta el token o no es válido", http.StatusUnauthorized)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{a.origen}, // el mismo origen que CORS
	})
	if err != nil {
		return // Accept ya respondió el error (403 si el origen no es el permitido)
	}
	defer conn.CloseNow()
	quien := servicio.LlaveAviso(c.UsuarioID)
	canal := a.Suscribir(quien)
	defer a.Quitar(quien, canal)
	ctx := conn.CloseRead(context.Background()) // este WebSocket solo envía
	for {
		select {
		case <-ctx.Done():
			return // cerró la pestaña
		case av := <-canal:
			if err := wsjson.Write(ctx, conn, av); err != nil {
				return
			}
		}
	}
}
