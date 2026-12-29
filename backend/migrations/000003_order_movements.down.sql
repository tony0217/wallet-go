DROP INDEX movements_account_id_id_idx;
ALTER TABLE movements DROP COLUMN id;
ALTER TABLE movements ADD COLUMN id UUID PRIMARY KEY DEFAULT gen_random_uuid();
CREATE INDEX movements_account_id_idx ON movements (account_id);
