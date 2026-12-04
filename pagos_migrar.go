package main

import (
	"fmt"
	"log/slog"
	"strings"

	"gorm.io/gorm"
)

// crearCola crea la tabla de pendientes en su propio esquema. La API y pagos se
// pasan mensajes por aquí, sin llamarse por HTTP.
func crearCola(db *gorm.DB) error {
	ordenes := []string{
		"CREATE SCHEMA IF NOT EXISTS cola",
		`CREATE TABLE IF NOT EXISTS cola.mensajes (
			id           bigserial primary key,
			tema         text not null,
			cuerpo       jsonb not null,
			creado_en    timestamptz not null default now(),
			procesado_en timestamptz
		)`,
		"CREATE INDEX IF NOT EXISTS mensajes_pendientes ON cola.mensajes (tema, id) WHERE procesado_en IS NULL",
	}
	for _, o := range ordenes {
		if err := db.Exec(o).Error; err != nil {
			return err
		}
	}
	return nil
}

// darPermisosPagos da al usuario de la API lo que necesita para los pagos y, si el
// rol pagos_cola ya existe, le da SOLO la cola (no ve comentarios ni solicitudes).
func darPermisosPagos(db *gorm.DB, usuario string) error {
	u := ident(usuario)
	sentencias := []string{
		"GRANT SELECT, INSERT, UPDATE ON solicitudes_pago TO " + u,
		"GRANT USAGE ON SCHEMA cola TO " + u,
		"GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO " + u,
		"GRANT USAGE ON ALL SEQUENCES IN SCHEMA cola TO " + u,
		"GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO " + u,
	}
	var existe int64
	db.Raw("SELECT count(*) FROM pg_roles WHERE rolname = 'pagos_cola'").Scan(&existe)
	if existe > 0 {
		sentencias = append(sentencias,
			"GRANT USAGE ON SCHEMA cola TO pagos_cola",
			"GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO pagos_cola",
			"GRANT USAGE ON ALL SEQUENCES IN SCHEMA cola TO pagos_cola")
	} else {
		slog.Info("el rol pagos_cola todavía no existe: se dará permiso cuando exista")
	}
	for _, s := range sentencias {
		if err := db.Exec(s).Error; err != nil {
			return fmt.Errorf("%s: %w", strings.Fields(s)[0], err)
		}
	}
	return nil
}
