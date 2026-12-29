package postgres_test

import (
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/tony0217/wallet-go/backend/internal/postgres"
)

const testMaxConns = 5

func openTestPool(t *testing.T) *sql.DB {
	t.Helper()

	// Falla en lugar de omitirse: una prueba saltada parecería aprobada.
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("TEST_DATABASE_URL is not set")
	}

	pool, err := postgres.OpenPool(url, testMaxConns, time.Minute)
	if err != nil {
		t.Fatalf("OpenPool() error = %v", err)
	}
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Errorf("closing pool: %v", err)
		}
	})
	return pool
}

func TestOpenPool_ConnectsWithLimit(t *testing.T) {
	pool := openTestPool(t)

	if err := pool.PingContext(t.Context()); err != nil {
		t.Fatalf("PingContext() error = %v", err)
	}
	if got := pool.Stats().MaxOpenConnections; got != testMaxConns {
		t.Errorf("MaxOpenConnections = %d, want %d", got, testMaxConns)
	}
}

func TestOpenPool_InvalidURL(t *testing.T) {
	if _, err := postgres.OpenPool("postgres://localhost:not-a-port/wallet", testMaxConns, time.Minute); err == nil {
		t.Fatal("OpenPool() error = nil, want an error")
	}
}

func TestAccountsSchema_BalanceConstraint(t *testing.T) {
	tests := []struct {
		name           string
		balanceCents   int64
		wantConstraint string
	}{
		{"positive balance", 100_000, ""},
		{"zero balance", 0, ""},
		{"negative balance", -1, "accounts_balance_not_negative"},
	}

	pool := openTestPool(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx, err := pool.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatalf("BeginTx() error = %v", err)
			}
			// Con t.Cleanup sería tarde: t.Context() se cancela antes de ejecutarlo.
			defer func() {
				if err := tx.Rollback(); err != nil {
					t.Errorf("Rollback() error = %v", err)
				}
			}()

			_, err = tx.ExecContext(t.Context(),
				"INSERT INTO accounts (name, balance_cents) VALUES ($1, $2)", "Ana", tt.balanceCents)

			if tt.wantConstraint == "" {
				if err != nil {
					t.Fatalf("insert error = %v, want nil", err)
				}
				return
			}

			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) {
				t.Fatalf("insert error = %v, want a PostgreSQL error", err)
			}
			if pgErr.ConstraintName != tt.wantConstraint {
				t.Errorf("constraint = %q, want %q", pgErr.ConstraintName, tt.wantConstraint)
			}
		})
	}
}
