CREATE TABLE transfers (
    id                     UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    source_account_id      UUID        NOT NULL REFERENCES accounts (id),
    destination_account_id UUID        NOT NULL REFERENCES accounts (id),
    amount_cents           BIGINT      NOT NULL,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),

    CONSTRAINT transfers_amount_positive CHECK (amount_cents > 0),
    CONSTRAINT transfers_accounts_differ CHECK (source_account_id <> destination_account_id)
);

ALTER TABLE movements
    ADD COLUMN transfer_id UUID REFERENCES transfers (id),
    DROP CONSTRAINT movements_type_known,
    ADD CONSTRAINT movements_type_known
        CHECK (type IN ('initial_deposit', 'transfer_debit', 'transfer_credit')),
    ADD CONSTRAINT movements_transfer_matches_type
        CHECK ((type = 'initial_deposit') = (transfer_id IS NULL));

-- now() es la hora en que empezó la transacción. Si esperó un bloqueo, quedaría
-- antes que movimientos que en realidad ocurrieron primero.
ALTER TABLE movements ALTER COLUMN created_at SET DEFAULT clock_timestamp();
ALTER TABLE audit_events ALTER COLUMN created_at SET DEFAULT clock_timestamp();

CREATE INDEX audit_events_source_account_idx ON audit_events ((metadata ->> 'source_account_id'));
CREATE INDEX audit_events_destination_account_idx ON audit_events ((metadata ->> 'destination_account_id'));
