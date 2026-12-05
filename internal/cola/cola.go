// Package cola es la tabla de pendientes: los mensajes entre la API y
// pagos viven en cola.mensajes, y cada servicio revisa los suyos.
// El mismo archivo está en pagos/internal/cola: cada servicio tiene su
// copia, porque no comparten código, solo el contrato de los mensajes.
package cola

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"time"
)

// Publicar deja un mensaje en la cola y vuelve enseguida.
func Publicar(ctx context.Context, db *sql.DB, tema string, mensaje any) error {
	cuerpo, err := json.Marshal(mensaje)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx,
		"INSERT INTO cola.mensajes (tema, cuerpo) VALUES ($1, $2)", tema, string(cuerpo))
	return err
}

// Atender procesa un mensaje. Si devuelve un error, el mensaje se queda
// en la cola y se vuelve a entregar en la siguiente vuelta.
type Atender func(ctx context.Context, cuerpo []byte) error

// Escuchar revisa la cola cada «cada» y atiende los mensajes de un tema,
// uno por uno, hasta que ctx se cancele.
func Escuchar(ctx context.Context, db *sql.DB, tema string, cada time.Duration, atender Atender) {
	for {
		for { // vacía lo pendiente antes de esperar
			hubo, err := tomarUno(ctx, db, tema, atender)
			if err != nil {
				slog.Warn("cola", "tema", tema, "error", err.Error())
				break
			}
			if !hubo {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(cada):
		}
	}
}

// tomarUno toma el mensaje pendiente más antiguo del tema. FOR UPDATE
// SKIP LOCKED: si hay dos copias del servicio, no toman el mismo. El
// mensaje se marca procesado en la misma transacción, solo si atender
// terminó bien. Si el programa se cae en medio, la transacción se
// deshace y el mensaje se entrega otra vez: por eso hace falta la
// clave de idempotencia.
func tomarUno(ctx context.Context, db *sql.DB, tema string, atender Atender) (bool, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var id int64
	var cuerpo []byte
	err = tx.QueryRowContext(ctx, `SELECT id, cuerpo FROM cola.mensajes
		WHERE tema = $1 AND procesado_en IS NULL
		ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`, tema).Scan(&id, &cuerpo)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := atender(ctx, cuerpo); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE cola.mensajes SET procesado_en = now() WHERE id = $1", id); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
