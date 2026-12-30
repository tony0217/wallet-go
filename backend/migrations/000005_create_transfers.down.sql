-- Falla si ya hay transferencias: revertirla borraría historial de dinero.
DROP INDEX audit_events_destination_account_idx;
DROP INDEX audit_events_source_account_idx;
ALTER TABLE audit_events ALTER COLUMN created_at SET DEFAULT now();
ALTER TABLE movements ALTER COLUMN created_at SET DEFAULT now();
ALTER TABLE movements
    DROP CONSTRAINT movements_transfer_matches_type,
    DROP CONSTRAINT movements_type_known,
    ADD CONSTRAINT movements_type_known CHECK (type IN ('initial_deposit')),
    DROP COLUMN transfer_id;
DROP TABLE transfers;
