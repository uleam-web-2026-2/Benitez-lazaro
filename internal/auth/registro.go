package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"COMUNITARIO/internal/modelos"
)

// RegistroRepo: lo que el registro necesita de la base de datos.
// Crea el usuario, su cuenta y su evento en UNA transacción.
type RegistroRepo interface {
	Registrar(n modelos.NuevoRegistro) (*modelos.Cuenta, error)
}

var (
	reLogin  = regexp.MustCompile(`^[a-z0-9_]{3,30}$`)
	reOrigen = regexp.MustCompile(`[^a-z0-9_-]`)
)

type entradaRegistro struct {
	Nombre         string `json:"nombre"`
	Correo         string `json:"correo"`
	Usuario        string `json:"usuario"`
	Clave          string `json:"clave"`
	Origen         string `json:"origen"`
	Llego          string `json:"llego"` // cuándo entró por el enlace (ISO 8601), lo manda el cliente
	AceptaContacto bool   `json:"acepta_contacto"`
}

// validarRegistro devuelve un mensaje para la persona, o "" si todo está bien.
func validarRegistro(in *entradaRegistro) string {
	in.Nombre = strings.TrimSpace(in.Nombre)
	in.Correo = strings.ToLower(strings.TrimSpace(in.Correo))
	in.Usuario = strings.ToLower(strings.TrimSpace(in.Usuario))
	if n := len([]rune(in.Nombre)); n < 2 || n > 80 {
		return "Escribe tu nombre (entre 2 y 80 letras)"
	}
	if a, err := mail.ParseAddress(in.Correo); err != nil || a.Address != in.Correo || len(in.Correo) > 120 {
		return "Escribe un correo válido, por ejemplo nombre@correo.com"
	}
	if !reLogin.MatchString(in.Usuario) {
		return "El usuario va en minúsculas, sin espacios, de 3 a 30 letras, números o guion bajo"
	}
	if len(in.Clave) < 8 || len(in.Clave) > 72 {
		return "La clave debe tener entre 8 y 72 caracteres"
	}
	return ""
}

// limpiarOrigen deja solo letras minúsculas, números, guion y guion bajo (máximo 30).
func limpiarOrigen(o string) string {
	o = reOrigen.ReplaceAllString(strings.ToLower(strings.TrimSpace(o)), "")
	if len(o) > 30 {
		o = o[:30]
	}
	if o == "" {
		return "directo"
	}
	return o
}

// POST /registro → 201 { "token": "..." }. Crea un miembro, guarda de dónde llegó y entra.
func (m *Manejador) Registro(w http.ResponseWriter, r *http.Request) {
	if m.Registros == nil {
		http.Error(w, "El registro no está disponible", http.StatusNotImplemented)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var in entradaRegistro
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if msg := validarRegistro(&in); msg != "" {
		http.Error(w, msg, http.StatusUnprocessableEntity)
		return
	}
	ahora := time.Now()
	llego := ahora
	if t, err := time.Parse(time.RFC3339, in.Llego); err == nil && !t.After(ahora) && ahora.Sub(t) < 60*24*time.Hour {
		llego = t
	}
	hash, err := HashClave(in.Clave)
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	cuenta, err := m.Registros.Registrar(modelos.NuevoRegistro{
		Nombre: in.Nombre, Correo: in.Correo, Login: in.Usuario, ClaveHash: hash,
		Origen: limpiarOrigen(in.Origen), AceptaContacto: in.AceptaContacto,
		Llego: llego, Registrado: ahora,
	})
	if errors.Is(err, modelos.ErrYaExiste) {
		http.Error(w, "Ese usuario o ese correo ya están registrados", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	token, err := Firmar(Claims{
		CuentaID: cuenta.ID, UsuarioID: cuenta.UsuarioID, Login: cuenta.Login,
		Rol: modelos.RolMiembro, Expira: ahora.Add(m.Vida).Unix(),
	}, m.Secreto)
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
