package servicio

import "strconv"

// Aviso es lo que se le cuenta a una persona cuando cambia algo suyo.
// Sale como JSON por el WebSocket: el hito 3 pide al menos tipo e id.
type Aviso struct {
	Tipo   string `json:"tipo"`
	ID     uint   `json:"id"`
	Estado string `json:"estado"`
}

// Avisador es lo que el servicio necesita para avisar. El servicio no sabe
// si el aviso sale por WebSocket, por SSE o por correo: solo dice a quién y qué.
type Avisador interface {
	Enviar(quien string, av Aviso)
	// EnviarAAdministradores avisa a quienes administran. El servicio no sabe qué
	// rol es ese ni cómo llega el aviso: eso lo decide quien implementa Avisador.
	EnviarAAdministradores(av Aviso)
}

// AvisarCon conecta los avisos. Sin llamarla, el servicio funciona igual, sin
// avisar: por eso las pruebas anteriores no cambian.
func (s *Servicio) AvisarCon(a Avisador) { s.avisos = a }

// LlaveAviso es la llave del mapa de avisos: el id del usuario, como texto.
// La usan los dos lados (el servicio, con el dueño del comentario, y la ruta
// /ws, con el id del token), así que no pueden desencontrarse.
func LlaveAviso(usuarioID uint) string { return strconv.FormatUint(uint64(usuarioID), 10) }
