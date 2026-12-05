-- Las tablas de pagos, en SU base. La API nunca las lee ni las escribe.
-- Los nombres no se repiten con los de la API (cobros, no pagos).
CREATE TABLE IF NOT EXISTS cupones (
    codigo    text PRIMARY KEY,
    descuento int  NOT NULL CHECK (descuento BETWEEN 1 AND 100), -- porcentaje
    activo    boolean NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS cobros (
    clave         text PRIMARY KEY, -- la clave de idempotencia: un cobro por clave
    comentario_id    bigint NOT NULL,
    monto         int  NOT NULL CHECK (monto > 0),  -- centavos, antes del cupón
    cupon         text NOT NULL DEFAULT '',
    monto_cobrado int  NOT NULL,                    -- centavos, después del cupón
    tarjeta_final text NOT NULL,                    -- solo los cuatro últimos dígitos
    estado        text NOT NULL CHECK (estado IN ('procesando', 'aprobado', 'rechazado')),
    motivo        text NOT NULL DEFAULT '',
    creado_en     timestamptz NOT NULL DEFAULT now()
);

-- El cupón de ejemplo: 20 % para quien llega por la red social (Facebook).
INSERT INTO cupones (codigo, descuento) VALUES ('AYUDA20', 20)
ON CONFLICT (codigo) DO NOTHING;
