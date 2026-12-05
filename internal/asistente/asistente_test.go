package asistente

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// modeloFalso responde lo que se le diga, o tarda, o falla.
type modeloFalso struct {
	respuesta string
	tarda     time.Duration
	err       error
	recibido  string
}

func (m *modeloFalso) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	m.recibido = instrucciones + "\n" + texto
	select {
	case <-time.After(m.tarda):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return m.respuesta, m.err
}

var temas = []Categoria{{1, "Dudas técnicas"}, {2, "Pagos y facturas"}, {3, "Uso de la app"}}

func TestSugerirUnBorradorBueno(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido": true, "categoria_id": 2, "texto": "¿Cuánto demora en verificarse una transferencia?"}`}
	s, err := Nuevo(m, temas, time.Second).Sugerir(context.Background(), "cuanto se demora la transferencia?")
	if err != nil {
		t.Fatal(err)
	}
	if s.CategoriaID != 2 || !strings.Contains(s.Texto, "transferencia") {
		t.Fatalf("sugerencia: %+v", s)
	}
}

func TestLoQueInventaElModeloNoPasa(t *testing.T) {
	casos := map[string]string{
		"no es JSON":      "Claro, aquí tiene su comentario",
		"no entendió":     `{"entendido": false}`,
		"tema inventado":  `{"entendido": true, "categoria_id": 9, "texto": "algo bien escrito"}`,
		"tema cero":       `{"entendido": true, "categoria_id": 0, "texto": "algo bien escrito"}`,
		"JSON incompleto": `{"entendido": true, "categoria_id": `,
	}
	for nombre, respuesta := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := Nuevo(&modeloFalso{respuesta: respuesta}, temas, time.Second).Sugerir(context.Background(), "un borrador cualquiera")
			if !errors.Is(err, ErrNoEntendio) {
				t.Fatalf("se esperaba ErrNoEntendio y llegó %v", err)
			}
		})
	}
}

func TestUnTextoEnormeSeDescartaPeroElTemaSirve(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido": true, "categoria_id": 1, "texto": "` + strings.Repeat("a", 2000) + `"}`}
	s, err := Nuevo(m, temas, time.Second).Sugerir(context.Background(), "mi router no enciende")
	if err != nil || s.CategoriaID != 1 || s.Texto != "" {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestElJSONEnvueltoEnCercasSeLee(t *testing.T) {
	m := &modeloFalso{respuesta: "```json\n{\"entendido\": true, \"categoria_id\": 3, \"texto\": \"Cómo cambio mi foto\"}\n```"}
	s, err := Nuevo(m, temas, time.Second).Sugerir(context.Background(), "como cambio mi foto")
	if err != nil || s.CategoriaID != 3 {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestBorradorVacioOMuyLargo(t *testing.T) {
	a := Nuevo(&modeloFalso{}, temas, time.Second)
	for _, b := range []string{"", "  ", "hola", strings.Repeat("x", 1001)} {
		if _, err := a.Sugerir(context.Background(), b); !errors.Is(err, ErrFraseInvalida) {
			t.Errorf("%q: %v", b[:min(len(b), 10)], err)
		}
	}
}

// Si el modelo tarda más que la espera, se corta: la respuesta llega a
// tiempo, con ErrNoDisponible.
func TestSiElModeloTardaSeCortaATiempo(t *testing.T) {
	m := &modeloFalso{tarda: 30 * time.Second}
	inicio := time.Now()
	_, err := Nuevo(m, temas, 200*time.Millisecond).Sugerir(context.Background(), "mi router no enciende")
	if !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("se esperaba ErrNoDisponible y llegó %v", err)
	}
	if time.Since(inicio) > time.Second {
		t.Fatalf("tardó %v: el tiempo límite no cortó", time.Since(inicio))
	}
}

func TestSiElModeloFallaNoEstaDisponible(t *testing.T) {
	m := &modeloFalso{err: errors.New("401 clave no válida")}
	if _, err := Nuevo(m, temas, time.Second).Sugerir(context.Background(), "mi router no enciende"); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("se esperaba ErrNoDisponible y llegó %v", err)
	}
}

func TestAlModeloVanLosTemasYSoloElBorrador(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido": false}`}
	Nuevo(m, temas, time.Second).Sugerir(context.Background(), "mi router no enciende")
	for _, debe := range []string{"2: Pagos y facturas", "JSON", "mi router no enciende"} {
		if !strings.Contains(m.recibido, debe) {
			t.Errorf("al modelo no le llegó %q", debe)
		}
	}
}
