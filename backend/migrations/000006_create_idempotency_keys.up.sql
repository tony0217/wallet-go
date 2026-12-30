CREATE TABLE idempotency_keys (
    key          UUID        PRIMARY KEY,
    request_hash BYTEA       NOT NULL,
    -- Se completa antes de confirmar la transacción que inserta la clave.
    response     JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
