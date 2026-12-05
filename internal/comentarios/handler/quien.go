package handler

import (
	"net/http"

	"COMUNITARIO/internal/auth"
	"COMUNITARIO/internal/comentarios/servicio"
)

// quien arma, desde el token, lo único que el negocio necesita saber de la persona.
func quien(r *http.Request) servicio.Quien {
	c := auth.ClaimsDe(r)
	return servicio.Quien{UsuarioID: c.UsuarioID, Modera: c.Modera()}
}
