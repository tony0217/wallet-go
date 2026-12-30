-- La versión anterior solo conoce las transferencias, y ahí la clave sola vuelve a ser única.
DELETE FROM idempotency_keys WHERE operation <> 'transfer.create';
ALTER TABLE idempotency_keys DROP CONSTRAINT idempotency_keys_pkey;
ALTER TABLE idempotency_keys ADD PRIMARY KEY (key);
ALTER TABLE idempotency_keys DROP COLUMN operation;
