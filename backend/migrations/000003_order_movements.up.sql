-- Un número creciente refleja el orden real de los movimientos y sirve de cursor para paginar.
DROP INDEX movements_account_id_idx;
ALTER TABLE movements DROP COLUMN id;
ALTER TABLE movements ADD COLUMN id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY;
CREATE INDEX movements_account_id_id_idx ON movements (account_id, id DESC);
