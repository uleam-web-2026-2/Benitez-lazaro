package servicio

import (
	"errors"
	"testing"

	"COMUNITARIO/internal/modelos"
)

// repoVarios guarda unos cuantos comentarios en memoria; lo demás no se usa.
type repoVarios struct {
	Repositorio
	todos []modelos.Comentario
}

func (r *repoVarios) ListarComentarios(estado string, page, limit int) ([]modelos.Comentario, error) {
	var filtrados []modelos.Comentario
	for _, c := range r.todos {
		if estado == "" || c.Estado == estado {
			filtrados = append(filtrados, c)
		}
	}
	desde := (page - 1) * limit
	if desde >= len(filtrados) {
		return nil, nil
	}
	return filtrados[desde:min(desde+limit, len(filtrados))], nil
}
func (r *repoVarios) ObtenerComentario(id uint) (*modelos.Comentario, error) {
	for i := range r.todos {
		if r.todos[i].ID == id {
			c := r.todos[i]
			return &c, nil
		}
	}
	return nil, modelos.ErrNoEncontrado
}
func (r *repoVarios) GuardarComentario(c *modelos.Comentario) error {
	for i := range r.todos {
		if r.todos[i].ID == c.ID {
			r.todos[i] = *c
		}
	}
	return nil
}
func (r *repoVarios) EnTransaccion(fn func(Repositorio) error) error { return fn(r) }

var (
	qJose = Quien{UsuarioID: 1}
	qEva  = Quien{UsuarioID: 2}
	qLuis = Quien{UsuarioID: 9, Modera: true}
)

func tresComentarios() (*Servicio, *repoVarios) {
	r := &repoVarios{todos: []modelos.Comentario{
		{ID: 1, UsuarioID: 1, Estado: modelos.EstadoPendiente},
		{ID: 2, UsuarioID: 2, Estado: modelos.EstadoAprobado},
		{ID: 3, UsuarioID: 2, Estado: modelos.EstadoPendiente},
	}}
	return Nuevo(r), r
}

func TestCadaQuienVeLoSuyo(t *testing.T) {
	s, _ := tresComentarios()
	suyos, err := s.ListarPara(qJose, "", 1, 20)
	if err != nil || len(suyos) != 1 || suyos[0].ID != 1 {
		t.Fatalf("qJose ve %v (%v)", suyos, err)
	}
	todos, _ := s.ListarPara(qLuis, "", 1, 20)
	if len(todos) != 3 {
		t.Fatalf("el moderador ve %d", len(todos))
	}
	// Uno publicado de otra persona sí se puede abrir; uno pendiente de otra, no.
	if _, err := s.VerPara(qJose, 2); err != nil {
		t.Fatalf("qJose no pudo ver uno publicado: %v", err)
	}
	if _, err := s.VerPara(qJose, 3); !errors.Is(err, ErrNoVisible) {
		t.Fatalf("qJose no tenía que ver el pendiente de qEva: %v", err)
	}
	if _, err := s.VerPara(qLuis, 3); err != nil {
		t.Fatalf("el moderador sí: %v", err)
	}
}

func TestListarParaRespetaLosParametros(t *testing.T) {
	s, _ := tresComentarios()
	for _, p := range [][2]int{{0, 10}, {1, 0}, {1, 21}} {
		if _, err := s.ListarPara(qEva, "", p[0], p[1]); !errors.Is(err, ErrParametros) {
			t.Errorf("page %d limit %d: %v", p[0], p[1], err)
		}
	}
	dos, _ := s.ListarPara(qEva, "", 1, 1)
	otra, _ := s.ListarPara(qEva, "", 2, 1)
	if len(dos) != 1 || len(otra) != 1 || dos[0].ID == otra[0].ID {
		t.Fatalf("paginación de los suyos: %v %v", dos, otra)
	}
}

func TestSoloQuienModeraCambiaElEstado(t *testing.T) {
	s, r := tresComentarios()
	if _, err := s.CambiarEstadoPor(qJose, 1, modelos.EstadoAprobado); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("qJose: %v", err)
	}
	if r.todos[0].Estado != modelos.EstadoPendiente {
		t.Fatal("el comentario cambió sin permiso")
	}
	c, err := s.CambiarEstadoPor(qLuis, 1, modelos.EstadoAprobado)
	if err != nil || c.Estado != modelos.EstadoAprobado || c.ModeradorID == nil || *c.ModeradorID != 9 {
		t.Fatalf("luis: %+v %v", c, err)
	}
	// La máquina de estados de siempre: de aprobado no se vuelve a pendiente.
	if _, err := s.CambiarEstadoPor(qLuis, 1, modelos.EstadoPendiente); !errors.Is(err, ErrTransicion) {
		t.Fatalf("transición prohibida: %v", err)
	}
}
