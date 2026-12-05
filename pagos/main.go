// El microservicio de pagos: lee los pedidos de cobro de la cola, cobra
// con la pasarela simulada y deja la respuesta en la misma cola.
// Por HTTP solo responde GET /salud.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"pagos/db"
	"pagos/internal/almacen"
	"pagos/internal/cobros"
	"pagos/internal/cola"
)

// enLaCola publica los resultados en la tabla de pendientes.
type enLaCola struct{ db *sql.DB }

func (e enLaCola) Publicar(ctx context.Context, r cobros.Resultado) error {
	return cola.Publicar(ctx, e.db, "cobro_resuelto", r)
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	baseDePagos := abrir("DATABASE_URL") // la base de pagos, solo suya
	laCola := abrir("COLA_URL")          // la base de la API, con el usuario pagos_cola
	if _, err := baseDePagos.Exec(db.Esquema); err != nil {
		salir("no se pudo preparar la base de pagos", err)
	}

	servicio := cobros.NuevoServicio(&almacen.Cobros{DB: baseDePagos},
		cobros.PasarelaSimulada{Espera: time.Second}, enLaCola{laCola})
	go cola.Escuchar(context.Background(), laCola, "cobro_pedido", 2*time.Second,
		atenderPedidos(servicio))

	http.HandleFunc("GET /salud", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	puerto := os.Getenv("PORT") // el que pone Render
	if puerto == "" {
		puerto = "8091"
	}
	slog.Info("pagos escuchando", "puerto", puerto)
	salir("el servidor se detuvo", http.ListenAndServe(":"+puerto, nil))
}

// atenderPedidos es la puerta de la cola: convierte el mensaje y llama al
// negocio, como haría un manejador HTTP.
func atenderPedidos(s *cobros.Servicio) cola.Atender {
	return func(ctx context.Context, cuerpo []byte) error {
		var p cobros.Pedido
		if err := json.Unmarshal(cuerpo, &p); err != nil {
			slog.Warn("cobro_pedido descartado", "motivo", "JSON roto")
			return nil
		}
		err := s.Procesar(ctx, p)
		if errors.Is(err, cobros.ErrPedido) {
			slog.Warn("cobro_pedido descartado", "clave", p.Clave, "motivo", err.Error())
			return nil
		}
		if err == nil {
			slog.Info("cobro_pedido atendido", "clave", p.Clave, "comentario", p.ComentarioID)
		}
		return err
	}
}

func abrir(variable string) *sql.DB {
	url := os.Getenv(variable)
	if url == "" {
		salir("falta la variable "+variable, nil)
	}
	conexion, err := sql.Open("pgx", url)
	if err != nil {
		salir("no se pudo abrir "+variable, err)
	}
	return conexion
}

func salir(mensaje string, err error) {
	if err != nil {
		mensaje += ": " + err.Error()
	}
	slog.Error(mensaje)
	os.Exit(1)
}
