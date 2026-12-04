package transporte

import "testing"

func TestPermitirOrigenesAgregaConYSinEsquema(t *testing.T) {
	a := NuevosAvisos([]byte("secreto"), "http://localhost:5173", "moderador")
	a.PermitirOrigenes("https://comunitario-web.onrender.com")
	if len(a.extra) != 2 || a.extra[0] != "https://comunitario-web.onrender.com" || a.extra[1] != "comunitario-web.onrender.com" {
		t.Fatalf("orígenes mal guardados: %v", a.extra)
	}
}
