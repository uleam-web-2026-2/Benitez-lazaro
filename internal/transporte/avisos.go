// Package transporte: la parte que habla WebSocket. El servicio no sabe nada de esto.
package transporte

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/comentarios/servicio"
)

// conexion es un WebSocket abierto: su canal y el rol con que se abrió.
type conexion struct {
	rol   string
	canal chan servicio.Aviso
}

// Avisos guarda, por persona, sus conexiones abiertas (el celular y la
// computadora, por ejemplo), cada una con el rol que traía su token.
type Avisos struct {
	secreto  []byte
	origen   string   // el front que puede abrir el WebSocket
	extra    []string // otros fronts que pueden abrir el WebSocket (el sitio publicado)
	rolAdmin string   // el rol que administra: lo decide main.go, no el servicio
	mu       sync.Mutex
	conex    map[string][]conexion
}

func NuevosAvisos(secreto []byte, origen, rolAdmin string) *Avisos {
	return &Avisos{secreto: secreto, origen: origen, rolAdmin: rolAdmin, conex: map[string][]conexion{}}
}

func (a *Avisos) Suscribir(quien, rol string) chan servicio.Aviso {
	c := make(chan servicio.Aviso, 8)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.conex[quien] = append(a.conex[quien], conexion{rol: rol, canal: c})
	return c
}

func (a *Avisos) Quitar(quien string, c chan servicio.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	lista := a.conex[quien]
	for i := range lista {
		if lista[i].canal == c {
			a.conex[quien] = append(lista[:i], lista[i+1:]...)
			return
		}
	}
}

func entregar(c chan servicio.Aviso, av servicio.Aviso) {
	select {
	case c <- av:
	default: // conexión lenta: se pierde este aviso
	}
}

// Enviar escribe solo en las conexiones de quien. Cumple servicio.Avisador.
func (a *Avisos) Enviar(quien string, av servicio.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, c := range a.conex[quien] {
		entregar(c.canal, av)
	}
}

// EnviarAAdministradores escribe solo en las conexiones del rol que administra.
// Cumple servicio.Avisador: el servicio no sabe cuál rol es.
func (a *Avisos) EnviarAAdministradores(av servicio.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, lista := range a.conex {
		for _, c := range lista {
			if c.rol == a.rolAdmin {
				entregar(c.canal, av)
			}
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
		OriginPatterns: append([]string{a.origen}, a.extra...), // el mismo origen que CORS
	})
	if err != nil {
		return // Accept ya respondió el error (403 si el origen no es el permitido)
	}
	defer conn.CloseNow()
	quien := servicio.LlaveAviso(c.UsuarioID)
	canal := a.Suscribir(quien, c.Rol) // el rol sale del token, firmado por el servidor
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

// PermitirOrigenes agrega los fronts que también pueden abrir el WebSocket (el sitio
// publicado). Se escriben como en ORIGENES_PERMITIDOS: con https:// y sin barra final.
func (a *Avisos) PermitirOrigenes(origenes ...string) {
	for _, o := range origenes {
		a.extra = append(a.extra, o, strings.TrimPrefix(strings.TrimPrefix(o, "https://"), "http://"))
	}
}
