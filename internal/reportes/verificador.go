package reportes

import (
	"time"

	miauth "COMUNITARIO/internal/auth"
)

// VerificarCon revisa el token con la misma firma y el mismo vencimiento que la API.
func VerificarCon(secreto []byte) Verificador {
	return func(token string) (Quien, error) {
		c, err := miauth.Verificar(token, secreto, time.Now())
		if err != nil {
			return Quien{}, err
		}
		return Quien{UsuarioID: uint(c.UsuarioID), Modera: c.Modera()}, nil
	}
}
