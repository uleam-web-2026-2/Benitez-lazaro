package almacen

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"

	"pagos/db"
	"pagos/internal/cobros"
)

// Contra una base de verdad: la PRIMARY KEY es la que impide el segundo
// cobro. Corre solo si hay PRUEBA_PAGOS_URL (en la integración continua,
// con el PostgreSQL del flujo); si no, se salta.
func TestLaClaveRepetidaNoSeInsertaDosVeces(t *testing.T) {
	url := os.Getenv("PRUEBA_PAGOS_URL")
	if url == "" {
		t.Skip("sin PRUEBA_PAGOS_URL: esta prueba necesita PostgreSQL")
	}
	conexion, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer conexion.Close()
	ctx := context.Background()
	if _, err := conexion.ExecContext(ctx, db.Esquema); err != nil {
		t.Fatal(err)
	}
	clave := "prueba-" + t.Name()
	conexion.ExecContext(ctx, "DELETE FROM cobros WHERE clave = $1", clave)
	a := &Cobros{DB: conexion}
	c := cobros.Cobro{Clave: clave, ComentarioID: 1, Monto: 1500, MontoCobrado: 1500, TarjetaFinal: "4242", Estado: cobros.Procesando}

	_, nuevo1, err1 := a.Registrar(ctx, c)
	_, nuevo2, err2 := a.Registrar(ctx, c)

	if err1 != nil || err2 != nil || !nuevo1 || nuevo2 {
		t.Fatalf("primera: %v %v · segunda: %v %v", nuevo1, err1, nuevo2, err2)
	}
	var n int
	conexion.QueryRowContext(ctx, "SELECT count(*) FROM cobros WHERE clave = $1", clave).Scan(&n)
	if n != 1 {
		t.Fatalf("hay %d filas con la misma clave", n)
	}
}
