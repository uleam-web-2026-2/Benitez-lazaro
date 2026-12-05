package servicio_test

import (
	"testing"

	"COMUNITARIO/internal/comentarios/servicio"
	"COMUNITARIO/internal/modelos"
)

// avisadorFalso anota a quién se le avisó, sin WebSocket.
type avisadorFalso struct {
	quien  []string
	avisos []servicio.Aviso
	admin  []servicio.Aviso
}

func (a *avisadorFalso) Enviar(quien string, av servicio.Aviso) {
	a.quien = append(a.quien, quien)
	a.avisos = append(a.avisos, av)
}

// El comentario 2 es de jose (usuario 1) y está pendiente; luis (2) modera.
func TestCambiarEstadoAvisaAlDueno(t *testing.T) {
	s, _ := nuevo()
	av := &avisadorFalso{}
	s.AvisarCon(av)
	if _, err := s.CambiarEstado(2, 2, modelos.EstadoAprobado); err != nil {
		t.Fatal(err)
	}
	esperado := servicio.LlaveAviso(1)
	if len(av.quien) != 1 || av.quien[0] != esperado {
		t.Fatalf("se esperaba un aviso para %s (jose) y se avisó a %v", esperado, av.quien)
	}
	if av.avisos[0].ID != 2 || av.avisos[0].Tipo == "" {
		t.Fatalf("el aviso tiene que traer tipo e id: %+v", av.avisos[0])
	}
}

// El comentario 1 ya está destacado: de destacado a pendiente no se puede.
func TestTransicionProhibidaNoAvisa(t *testing.T) {
	s, _ := nuevo()
	av := &avisadorFalso{}
	s.AvisarCon(av)
	if _, err := s.CambiarEstado(2, 1, modelos.EstadoPendiente); err == nil {
		t.Fatal("de destacado a pendiente tenía que fallar")
	}
	if len(av.quien) != 0 {
		t.Fatalf("no cambió nada y se avisó a %v", av.quien)
	}
}

func (a *avisadorFalso) EnviarAAdministradores(av servicio.Aviso) {
	a.admin = append(a.admin, av)
}

// Crear un comentario avisa a quienes administran, y a nadie en particular.
func TestCrearAvisaALosQueAdministran(t *testing.T) {
	s, _ := nuevo()
	av := &avisadorFalso{}
	s.AvisarCon(av)
	c, err := s.Crear(1, "comentario nuevo", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(av.admin) != 1 || av.admin[0].Tipo != "comentario_nuevo" || av.admin[0].ID != c.ID {
		t.Fatalf("se esperaba un aviso comentario_nuevo del %d y llegó %+v", c.ID, av.admin)
	}
	if len(av.quien) != 0 {
		t.Fatalf("no se le debe avisar a nadie en particular: %v", av.quien)
	}
}
