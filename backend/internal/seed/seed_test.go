package seed_test

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/tony0217/wallet-go/backend/internal/postgres"
	"github.com/tony0217/wallet-go/backend/internal/seed"
)

const demoAccounts = 3

func openEmptyDatabase(t *testing.T) *sql.DB {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("TEST_DATABASE_URL is not set")
	}
	pool, err := postgres.OpenPool(url, 5, time.Minute)
	if err != nil {
		t.Fatalf("OpenPool() error = %v", err)
	}
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Errorf("closing pool: %v", err)
		}
	})
	if _, err := pool.ExecContext(t.Context(), "TRUNCATE accounts, movements"); err != nil {
		t.Fatalf("emptying database: %v", err)
	}
	return pool
}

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

func TestRun_TwiceDoesNotDuplicate(t *testing.T) {
	pool := openEmptyDatabase(t)

	runSeed(t, pool, demoAccounts)
	runSeed(t, pool, 0)

	if got := queryInt(t, pool, "SELECT count(*) FROM accounts"); got != demoAccounts {
		t.Errorf("accounts = %d, want %d", got, demoAccounts)
	}
	if got := queryInt(t, pool, "SELECT count(*) FROM movements WHERE type = 'initial_deposit'"); got != demoAccounts {
		t.Errorf("initial deposits = %d, want %d", got, demoAccounts)
	}
}

func TestRun_MovementsExplainEveryBalance(t *testing.T) {
	pool := openEmptyDatabase(t)

	runSeed(t, pool, demoAccounts)

	mismatches := queryInt(t, pool, `
		SELECT count(*) FROM accounts a
		WHERE a.balance_cents <> (SELECT coalesce(sum(m.amount_cents), 0) FROM movements m WHERE m.account_id = a.id)`)
	if mismatches != 0 {
		t.Errorf("accounts whose movements do not match the balance = %d, want 0", mismatches)
	}
}

func TestRun_KeepsExistingBalances(t *testing.T) {
	pool := openEmptyDatabase(t)
	runSeed(t, pool, demoAccounts)
	if _, err := pool.ExecContext(t.Context(), "UPDATE accounts SET balance_cents = 1"); err != nil {
		t.Fatalf("changing balances: %v", err)
	}

	runSeed(t, pool, 0)

	if got := queryInt(t, pool, "SELECT count(*) FROM accounts WHERE balance_cents = 1"); got != demoAccounts {
		t.Errorf("accounts that kept their balance = %d, want %d", got, demoAccounts)
	}
}
