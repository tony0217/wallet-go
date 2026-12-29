package postgres_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/tony0217/wallet-go/backend/internal/testdb"
)

func TestSchema_BalanceIsNeverNegative(t *testing.T) {
	tests := []struct {
		name           string
		balanceCents   int64
		wantConstraint string
	}{
		{"positive balance", 100_000, ""},
		{"zero balance", 0, ""},
		{"negative balance", -1, "accounts_balance_not_negative"},
	}

	pool := testdb.Open(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := pool.ExecContext(t.Context(),
				"INSERT INTO accounts (name, balance_cents) VALUES ($1, $2)", "Ana", tt.balanceCents)

			if tt.wantConstraint == "" {
				if err != nil {
					t.Fatalf("insert error = %v, want nil", err)
				}
				return
			}
			pgErr, ok := errors.AsType[*pgconn.PgError](err)
			if !ok {
				t.Fatalf("insert error = %v, want a PostgreSQL error", err)
			}
			if pgErr.ConstraintName != tt.wantConstraint {
				t.Errorf("constraint = %q, want %q", pgErr.ConstraintName, tt.wantConstraint)
			}
		})
	}
}

func TestSchema_HistoryIsAppendOnly(t *testing.T) {
	pool := testdb.Open(t)
	const insertHistory = `
		WITH account AS (INSERT INTO accounts (name, balance_cents) VALUES ('Ana', 100) RETURNING id),
		movement AS (INSERT INTO movements (account_id, type, amount_cents) SELECT id, 'initial_deposit', 100 FROM account)
		INSERT INTO audit_events (request_id, action, resource_type, result, duration_ms, metadata)
		VALUES (gen_random_uuid(), 'account.create', 'account', 'success', 1, '{}')`
	if _, err := pool.ExecContext(t.Context(), insertHistory); err != nil {
		t.Fatalf("inserting history: %v", err)
	}

	for _, statement := range []string{
		"UPDATE movements SET amount_cents = 1",
		"DELETE FROM movements",
		"UPDATE audit_events SET result = 'error'",
		"DELETE FROM audit_events",
	} {
		t.Run(statement, func(t *testing.T) {
			_, err := pool.ExecContext(t.Context(), statement)
			if err == nil || !strings.Contains(err.Error(), "append-only") {
				t.Errorf("error = %v, want the append-only trigger to reject it", err)
			}
		})
	}
}
