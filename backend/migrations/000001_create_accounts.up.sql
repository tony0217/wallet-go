CREATE TABLE accounts (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT        NOT NULL,
    balance_cents BIGINT      NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT accounts_name_not_empty CHECK (name <> ''),
    CONSTRAINT accounts_balance_not_negative CHECK (balance_cents >= 0)
);
