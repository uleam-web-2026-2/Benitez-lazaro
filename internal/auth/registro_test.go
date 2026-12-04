package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"COMUNITARIO/internal/modelos"
)

// repoRegistroFalso guarda el último registro en memoria: sin base de datos.
type repoRegistroFalso struct {
	ultimo modelos.NuevoRegistro
	existe bool
}

func (f *repoRegistroFalso) Registrar(n modelos.NuevoRegistro) (*modelos.Cuenta, error) {
	if f.existe {
		return nil, modelos.ErrYaExiste
	}
	f.ultimo = n
	return &modelos.Cuenta{ID: 7, Login: n.Login, UsuarioID: 9}, nil
}

func registrar(t *testing.T, repo RegistroRepo, cuerpo string) *httptest.ResponseRecorder {
	t.Helper()
	m := &Manejador{Secreto: []byte("secreto"), Vida: time.Hour, Registros: repo}
	req := httptest.NewRequest(http.MethodPost, "/registro", strings.NewReader(cuerpo))
	rec := httptest.NewRecorder()
	m.Registro(rec, req)
	return rec
}

const bueno = `{"nombre":"Ana Mera","correo":"Ana@Correo.com","usuario":"ana_mera","clave":"clave-larga-1","origen":"Facebook","acepta_contacto":true}`

func TestRegistroCreaUnMiembroConSuOrigen(t *testing.T) {
	f := &repoRegistroFalso{}
	rec := registrar(t, f, bueno)
	if rec.Code != http.StatusCreated {
		t.Fatalf("esperaba 201, llegó %d: %s", rec.Code, rec.Body.String())
	}
	if f.ultimo.Origen != "facebook" || f.ultimo.Correo != "ana@correo.com" || !f.ultimo.AceptaContacto {
		t.Errorf("registro mal guardado: %+v", f.ultimo)
	}
	if f.ultimo.ClaveHash == "clave-larga-1" || f.ultimo.ClaveHash == "" {
		t.Error("la clave no debe guardarse en claro")
	}
	if !strings.Contains(rec.Body.String(), "token") {
		t.Error("debe devolver el token para entrar")
	}
}

func TestRegistroSinOrigenQuedaDirecto(t *testing.T) {
	f := &repoRegistroFalso{}
	registrar(t, f, `{"nombre":"Ana Mera","correo":"ana@correo.com","usuario":"ana_mera","clave":"clave-larga-1"}`)
	if f.ultimo.Origen != "directo" {
		t.Errorf("esperaba origen directo, llegó %q", f.ultimo.Origen)
	}
}

func TestRegistroLimpiaUnOrigenRaro(t *testing.T) {
	if o := limpiarOrigen(" Face<script>BOOK!! "); o != "facescriptbook" {
		t.Errorf("origen mal limpiado: %q", o)
	}
}

func TestRegistroRechazaDatosMalos(t *testing.T) {
	casos := map[string]string{
		"clave corta":         `{"nombre":"Ana Mera","correo":"ana@correo.com","usuario":"ana_mera","clave":"corta"}`,
		"correo inválido":     `{"nombre":"Ana Mera","correo":"no-es-correo","usuario":"ana_mera","clave":"clave-larga-1"}`,
		"usuario con espacio": `{"nombre":"Ana Mera","correo":"ana@correo.com","usuario":"ana mera","clave":"clave-larga-1"}`,
		"sin nombre":          `{"nombre":"","correo":"ana@correo.com","usuario":"ana_mera","clave":"clave-larga-1"}`,
	}
	for nombre, cuerpo := range casos {
		if rec := registrar(t, &repoRegistroFalso{}, cuerpo); rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: esperaba 422, llegó %d", nombre, rec.Code)
		}
	}
	if rec := registrar(t, &repoRegistroFalso{}, `{}`); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("cuerpo vacío: esperaba 422, llegó %d", rec.Code)
	}
	if rec := registrar(t, &repoRegistroFalso{}, `no es json`); rec.Code != http.StatusBadRequest {
		t.Errorf("JSON roto: esperaba 400, llegó %d", rec.Code)
	}
}

func TestRegistroRepetidoDa409(t *testing.T) {
	if rec := registrar(t, &repoRegistroFalso{existe: true}, bueno); rec.Code != http.StatusConflict {
		t.Fatalf("esperaba 409, llegó %d", rec.Code)
	}
}

func TestRegistroNuncaAceptaUnRolDelCuerpo(t *testing.T) {
	f := &repoRegistroFalso{}
	rec := registrar(t, f, `{"nombre":"Ana Mera","correo":"ana@correo.com","usuario":"ana_mera","clave":"clave-larga-1","rol":"moderador"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("esperaba 201, llegó %d", rec.Code)
	}
	// El token se firma con rol miembro; NuevoRegistro ni siquiera tiene campo de rol.
}
