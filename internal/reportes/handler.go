package reportes

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	graphql "github.com/graph-gophers/graphql-go"
)

// Verificador convierte el token en la persona que lo manda (o falla si no vale).
type Verificador func(token string) (Quien, error)

// Manejador es la ruta POST /graphql. Sin token válido: 401. El rol lo revisa el
// servicio en cada reporte: un miembro recibe 403. Una consulta más profunda que
// LimiteProfundidad (o mal escrita) recibe 400 sin ejecutarse.
func Manejador(esquema *graphql.Schema, verificar Verificador) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			responder(w, http.StatusMethodNotAllowed, mensaje("405: use POST con un cuerpo JSON"))
			return
		}
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			responder(w, http.StatusUnauthorized, mensaje("401: hace falta iniciar sesión"))
			return
		}
		quien, err := verificar(token)
		if err != nil {
			responder(w, http.StatusUnauthorized, mensaje("401: la sesión no es válida o venció"))
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		var p struct {
			Query         string         `json:"query"`
			OperationName string         `json:"operationName"`
			Variables     map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || strings.TrimSpace(p.Query) == "" {
			responder(w, http.StatusBadRequest, mensaje(`400: mande un JSON con el campo "query"`))
			return
		}

		resp := esquema.Exec(ConQuien(r.Context(), quien), p.Query, p.OperationName, p.Variables)
		estado := estadoDe(resp)
		slog.Info("graphql", "usuario", quien.UsuarioID, "modera", quien.Modera, "estado", estado, "errores", len(resp.Errors))
		responder(w, estado, resp)
	})
}

// estadoDe elige el código HTTP: 403 si el servicio negó el rol, 400 si la consulta
// no pasó la validación (sintaxis, campo que no existe, demasiada profundidad).
func estadoDe(resp *graphql.Response) int {
	for _, e := range resp.Errors {
		if errors.Is(e.ResolverError, ErrSinPermiso) {
			return http.StatusForbidden
		}
	}
	if len(resp.Errors) > 0 && len(resp.Errors[0].Path) == 0 && !hayDatos(resp.Data) {
		return http.StatusBadRequest
	}
	return http.StatusOK
}

func hayDatos(d json.RawMessage) bool {
	s := strings.TrimSpace(string(d))
	return s != "" && s != "null"
}

func mensaje(texto string) map[string]any {
	return map[string]any{"errors": []map[string]string{{"message": texto}}}
}

func responder(w http.ResponseWriter, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	json.NewEncoder(w).Encode(cuerpo)
}
