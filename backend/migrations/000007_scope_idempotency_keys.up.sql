-- Las claves que ya existen son de transferencias, la única operación que las usaba.
ALTER TABLE idempotency_keys ADD COLUMN operation TEXT NOT NULL DEFAULT 'transfer.create';
ALTER TABLE idempotency_keys ALTER COLUMN operation DROP DEFAULT;

-- La misma clave en dos operaciones distintas no choca.
ALTER TABLE idempotency_keys DROP CONSTRAINT idempotency_keys_pkey;
ALTER TABLE idempotency_keys ADD PRIMARY KEY (operation, key);
