package cola

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func abrir(t *testing.T) *sql.DB {
	t.Helper()
	godotenv.Load("../../.env")
	if os.Getenv("DB_HOST") == "" {
		t.Skip("sin .env: se omite la prueba contra PostgreSQL")
	}
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"), os.Getenv("DB_PORT"))
	g, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Skip("PostgreSQL no disponible: ", err)
	}
	db, err := g.DB()
	if err != nil {
		t.Skip("sin conexión: ", err)
	}
	prepararCola(t, db)
	t.Cleanup(func() { db.Close() })
	return db
}

// temaNuevo da un tema único para no mezclarse con los mensajes reales, y al
// terminar marca como procesado lo que haya quedado pendiente.
func temaNuevo(t *testing.T, db *sql.DB) string {
	t.Helper()
	tema := fmt.Sprintf("t_%d_%d", time.Now().UnixNano(), contador.Add(1))
	t.Cleanup(func() {
		db.Exec("UPDATE cola.mensajes SET procesado_en = now() WHERE tema = $1 AND procesado_en IS NULL", tema)
	})
	return tema
}

func numero(cuerpo []byte) int {
	var m map[string]int
	json.Unmarshal(cuerpo, &m)
	return m["n"]
}

func TestUnMensajePublicadoSeAtiendeUnaSolaVez(t *testing.T) {
	db := abrir(t)
	ctx := context.Background()
	tema := temaNuevo(t, db)
	if err := Publicar(ctx, db, tema, map[string]int{"n": 7}); err != nil {
		t.Fatal(err)
	}
	recibido := 0
	hubo, err := tomarUno(ctx, db, tema, func(_ context.Context, c []byte) error {
		recibido = numero(c)
		return nil
	})
	if err != nil || !hubo || recibido != 7 {
		t.Fatalf("hubo=%v err=%v recibido=%d; se esperaba true, nil y 7", hubo, err, recibido)
	}
	hubo, err = tomarUno(ctx, db, tema, func(context.Context, []byte) error { return nil })
	if err != nil || hubo {
		t.Fatalf("el mensaje ya procesado volvió a entregarse (hubo=%v, err=%v)", hubo, err)
	}
}

func TestSiAtenderFallaElMensajeSeVuelveAEntregar(t *testing.T) {
	db := abrir(t)
	ctx := context.Background()
	tema := temaNuevo(t, db)
	if err := Publicar(ctx, db, tema, map[string]int{"n": 3}); err != nil {
		t.Fatal(err)
	}
	hubo, err := tomarUno(ctx, db, tema, func(context.Context, []byte) error { return errors.New("falló a mitad") })
	if err == nil || hubo {
		t.Fatalf("un atender fallido debe devolver error y no contar como atendido (hubo=%v, err=%v)", hubo, err)
	}
	recibido := 0
	hubo, err = tomarUno(ctx, db, tema, func(_ context.Context, c []byte) error {
		recibido = numero(c)
		return nil
	})
	if err != nil || !hubo || recibido != 3 {
		t.Fatalf("el mensaje no se reentregó: hubo=%v err=%v recibido=%d", hubo, err, recibido)
	}
}

func TestLosMensajesSalenEnOrdenDeLlegada(t *testing.T) {
	db := abrir(t)
	ctx := context.Background()
	tema := temaNuevo(t, db)
	for n := 1; n <= 3; n++ {
		if err := Publicar(ctx, db, tema, map[string]int{"n": n}); err != nil {
			t.Fatal(err)
		}
	}
	var orden []int
	for i := 0; i < 3; i++ {
		_, err := tomarUno(ctx, db, tema, func(_ context.Context, c []byte) error {
			orden = append(orden, numero(c))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if fmt.Sprint(orden) != "[1 2 3]" {
		t.Fatalf("orden %v; se esperaba [1 2 3]", orden)
	}
}

func TestUnTemaNoTomaLosMensajesDeOtro(t *testing.T) {
	db := abrir(t)
	ctx := context.Background()
	a, b := temaNuevo(t, db), temaNuevo(t, db)
	if err := Publicar(ctx, db, a, map[string]int{"n": 1}); err != nil {
		t.Fatal(err)
	}
	hubo, err := tomarUno(ctx, db, b, func(context.Context, []byte) error { return nil })
	if err != nil || hubo {
		t.Fatalf("el tema B tomó un mensaje del tema A (hubo=%v, err=%v)", hubo, err)
	}
	hubo, err = tomarUno(ctx, db, a, func(context.Context, []byte) error { return nil })
	if err != nil || !hubo {
		t.Fatalf("el mensaje del tema A se perdió (hubo=%v, err=%v)", hubo, err)
	}
}

// Tres copias del servicio leyendo a la vez: cada mensaje lo atiende una sola.
func TestTresLectoresNuncaTomanElMismoMensaje(t *testing.T) {
	db := abrir(t)
	ctx := context.Background()
	tema := temaNuevo(t, db)
	const total = 30
	for n := 1; n <= total; n++ {
		if err := Publicar(ctx, db, tema, map[string]int{"n": n}); err != nil {
			t.Fatal(err)
		}
	}
	var mu sync.Mutex
	vistos := map[int]int{}
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				hubo, err := tomarUno(ctx, db, tema, func(_ context.Context, c []byte) error {
					time.Sleep(5 * time.Millisecond)
					mu.Lock()
					vistos[numero(c)]++
					mu.Unlock()
					return nil
				})
				if err != nil {
					t.Error(err)
					return
				}
				if !hubo {
					return
				}
			}
		}()
	}
	wg.Wait()
	if len(vistos) != total {
		t.Fatalf("se atendieron %d mensajes distintos de %d", len(vistos), total)
	}
	for n, veces := range vistos {
		if veces != 1 {
			t.Fatalf("el mensaje %d se atendió %d veces", n, veces)
		}
	}
}

func TestEscucharAtiendeYSeDetieneAlCancelar(t *testing.T) {
	db := abrir(t)
	tema := temaNuevo(t, db)
	if err := Publicar(context.Background(), db, tema, map[string]int{"n": 1}); err != nil {
		t.Fatal(err)
	}
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	recibidos := make(chan int, 1)
	terminó := make(chan struct{})
	go func() {
		Escuchar(ctx, db, tema, 10*time.Millisecond, func(_ context.Context, c []byte) error {
			recibidos <- numero(c)
			return nil
		})
		close(terminó)
	}()
	select {
	case n := <-recibidos:
		if n != 1 {
			t.Fatalf("recibió %d; se esperaba 1", n)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Escuchar no atendió el mensaje")
	}
	cancelar()
	select {
	case <-terminó:
	case <-time.After(2 * time.Second):
		t.Fatal("Escuchar no terminó al cancelar el contexto")
	}
}

// prepararCola crea la cola como lo hace el servicio de migración, solo si la
// base no la tiene todavía.
func prepararCola(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, sentencia := range []string{
		`CREATE SCHEMA IF NOT EXISTS cola`,
		`CREATE TABLE IF NOT EXISTS cola.mensajes (
			id bigserial PRIMARY KEY,
			tema text NOT NULL,
			cuerpo jsonb NOT NULL,
			creado_en timestamptz NOT NULL DEFAULT now(),
			procesado_en timestamptz)`,
		`CREATE INDEX IF NOT EXISTS mensajes_pendientes ON cola.mensajes (tema, id) WHERE procesado_en IS NULL`,
	} {
		if _, err := db.Exec(sentencia); err != nil {
			t.Skip("no se pudo preparar cola.mensajes: ", err)
		}
	}
}

// contador evita que dos temas creados casi a la vez salgan con el mismo nombre
// (el reloj de algunos sistemas tiene una resolución gruesa).
var contador atomic.Int64
