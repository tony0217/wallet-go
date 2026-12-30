package seed_test

import (
	"database/sql"
	"testing"

	"github.com/tony0217/wallet-go/backend/internal/seed"
	"github.com/tony0217/wallet-go/backend/internal/testdb"
)

const demoAccounts = 3

func queryInt(t *testing.T, pool *sql.DB, query string) int {
	t.Helper()
	var value int
	if err := pool.QueryRowContext(t.Context(), query).Scan(&value); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	return value
}

func runSeed(t *testing.T, pool *sql.DB, wantCreated int) {
	t.Helper()
	created, err := seed.Run(t.Context(), pool)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if created != wantCreated {
		t.Errorf("Run() created = %d, want %d", created, wantCreated)
	}
}

// snapshot describe todas las cuentas y movimientos, con sus ID y fechas.
func snapshot(t *testing.T, pool *sql.DB) string {
	t.Helper()
	var rows string
	err := pool.QueryRowContext(t.Context(), `
		SELECT (SELECT json_agg(a ORDER BY a.id)::text FROM accounts a) || (SELECT json_agg(m ORDER BY m.id)::text FROM movements m)`).Scan(&rows)
	if err != nil {
		t.Fatalf("reading accounts and movements: %v", err)
	}
	return rows
}

func TestRun_TwiceLeavesTheSameAccounts(t *testing.T) {
	pool := testdb.Open(t)

	runSeed(t, pool, demoAccounts)
	before := snapshot(t, pool)
	runSeed(t, pool, 0)

	if after := snapshot(t, pool); after != before {
		t.Errorf("after the second run = %s, want %s", after, before)
	}

	if got := queryInt(t, pool, "SELECT count(*) FROM accounts"); got != demoAccounts {
		t.Errorf("accounts = %d, want %d", got, demoAccounts)
	}
	if got := queryInt(t, pool, "SELECT count(*) FROM movements WHERE type = 'initial_deposit'"); got != demoAccounts {
		t.Errorf("initial deposits = %d, want %d", got, demoAccounts)
	}
}

func TestRun_MovementsExplainEveryBalance(t *testing.T) {
	pool := testdb.Open(t)

	runSeed(t, pool, demoAccounts)

	mismatches := queryInt(t, pool, `
		SELECT count(*) FROM accounts a
		WHERE a.balance_cents <> (SELECT coalesce(sum(m.amount_cents), 0) FROM movements m WHERE m.account_id = a.id)`)
	if mismatches != 0 {
		t.Errorf("accounts whose movements do not match the balance = %d, want 0", mismatches)
	}
}

func TestRun_KeepsExistingBalances(t *testing.T) {
	pool := testdb.Open(t)
	runSeed(t, pool, demoAccounts)
	if _, err := pool.ExecContext(t.Context(), "UPDATE accounts SET balance_cents = 1"); err != nil {
		t.Fatalf("changing balances: %v", err)
	}

	runSeed(t, pool, 0)

	if got := queryInt(t, pool, "SELECT count(*) FROM accounts WHERE balance_cents = 1"); got != demoAccounts {
		t.Errorf("accounts that kept their balance = %d, want %d", got, demoAccounts)
	}
}
