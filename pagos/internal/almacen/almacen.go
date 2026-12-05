// Package almacen es lo único de pagos que habla con SU base de datos.
package almacen

import (
	"context"
	"database/sql"
	"errors"

	"pagos/internal/cobros"
)

type Cobros struct {
	DB *sql.DB
}

var _ cobros.Almacen = (*Cobros)(nil)

// Registrar: ON CONFLICT (clave) DO NOTHING. Si la clave ya estaba, la
// base no inserta nada y RETURNING no devuelve filas: ahí se sabe que es
// un mensaje repetido. Lo decide la PRIMARY KEY, no un if del programa:
// funciona aunque dos copias de pagos reciban el mismo mensaje a la vez.
func (a *Cobros) Registrar(ctx context.Context, c cobros.Cobro) (cobros.Cobro, bool, error) {
	err := a.DB.QueryRowContext(ctx, `INSERT INTO cobros
		(clave, comentario_id, monto, cupon, monto_cobrado, tarjeta_final, estado)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (clave) DO NOTHING RETURNING clave`,
		c.Clave, c.ComentarioID, c.Monto, c.Cupon, c.MontoCobrado, c.TarjetaFinal, c.Estado,
	).Scan(&c.Clave)
	if err == nil {
		return c, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return c, false, err
	}
	var ya cobros.Cobro
	err = a.DB.QueryRowContext(ctx, `SELECT clave, comentario_id, monto, cupon,
		monto_cobrado, tarjeta_final, estado, motivo,
		estado = 'procesando' AND creado_en > now() - interval '1 minute'
		FROM cobros WHERE clave = $1`, c.Clave,
	).Scan(&ya.Clave, &ya.ComentarioID, &ya.Monto, &ya.Cupon, &ya.MontoCobrado,
		&ya.TarjetaFinal, &ya.Estado, &ya.Motivo, &ya.Reciente)
	return ya, false, err
}

func (a *Cobros) Terminar(ctx context.Context, clave, estado, motivo string) error {
	_, err := a.DB.ExecContext(ctx,
		"UPDATE cobros SET estado = $2, motivo = $3 WHERE clave = $1", clave, estado, motivo)
	return err
}

func (a *Cobros) Descuento(ctx context.Context, cupon string) (int, error) {
	if cupon == "" {
		return 0, nil
	}
	var d int
	err := a.DB.QueryRowContext(ctx,
		"SELECT descuento FROM cupones WHERE codigo = $1 AND activo", cupon).Scan(&d)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil // un cupón que no existe no descuenta, pero no impide pagar
	}
	return d, err
}
