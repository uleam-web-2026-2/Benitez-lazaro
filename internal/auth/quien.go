package auth

import "COMUNITARIO/internal/modelos"

// Modera dice si quien trae el token es moderador. El negocio no sabe de tokens ni de
// roles: recibe solo ese dato (servicio.Quien).
func (c *Claims) Modera() bool { return c != nil && c.Rol == modelos.RolModerador }
