package herramientas

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	miauth "COMUNITARIO/internal/auth"
)

// Manejador es la ruta /mcp: el guardia del SDK (RequireBearerToken) con el mismo token
// de la API, y el transporte Streamable HTTP.
func Manejador(srv *mcp.Server, secreto []byte) http.Handler {
	verificar := func(_ context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		c, err := miauth.Verificar(token, secreto, time.Now()) // la misma firma y el mismo vencimiento que la API
		if err != nil {
			return nil, auth.ErrInvalidToken // 401
		}
		return &auth.TokenInfo{
			UserID: strconv.Itoa(int(c.UsuarioID)),
			Extra:  map[string]any{"claims": c},
		}, nil
	}
	guardia := auth.RequireBearerToken(verificar, &auth.RequireBearerTokenOptions{
		AllowMissingExpiration: true, // Verificar ya revisó el vencimiento
	})
	transporte := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv },
		&mcp.StreamableHTTPOptions{
			// Sin sesiones guardadas en memoria: cada petición trae su token y se
			// atiende sola. Si Render reinicia el servicio, nada se pierde.
			Stateless: true,
			// En Render, la petición llega desde un proxy en la misma máquina (::1) con el
			// Host público: la protección de DNS rebinding del SDK la rechazaría con 403.
			// Aquí cada petición lleva su token, que es lo que esa protección suple.
			DisableLocalhostProtection: true,
		})
	return tokenEnLaDireccion(guardia(transporte))
}

// tokenEnLaDireccion acepta también …/mcp?token=<token>, porque el plan gratuito del
// asistente no siempre deja poner cabeceras. Si la petición no trae Authorization,
// copia el token de la dirección a la cabecera, y el guardia lo revisa igual.
func tokenEnLaDireccion(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if t := r.URL.Query().Get("token"); t != "" && r.Header.Get("Authorization") == "" {
			r = r.Clone(r.Context())
			r.Header.Set("Authorization", "Bearer "+t)
		}
		siguiente.ServeHTTP(w, r)
	})
}
