// Package db guarda el esquema dentro del binario: la imagen distroless
// no tiene archivos sueltos.
package db

import _ "embed"

//go:embed esquema.sql
var Esquema string
