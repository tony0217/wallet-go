CREATE TABLE movements (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id   UUID        NOT NULL REFERENCES accounts (id),
    type         TEXT        NOT NULL,
    amount_cents BIGINT      NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT movements_type_known CHECK (type IN ('initial_deposit')),
    CONSTRAINT movements_amount_not_zero CHECK (amount_cents <> 0)
);

CREATE INDEX movements_account_id_idx ON movements (account_id);
