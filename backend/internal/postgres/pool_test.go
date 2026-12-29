package postgres_test

import (
	"testing"
	"time"

	"github.com/tony0217/wallet-go/backend/internal/postgres"
	"github.com/tony0217/wallet-go/backend/internal/testdb"
)

const testMaxConns = 5

func TestOpenPool_ConnectsWithLimit(t *testing.T) {
	pool, err := postgres.OpenPool(testdb.URL(t), testMaxConns, time.Minute)
	if err != nil {
		t.Fatalf("OpenPool() error = %v", err)
	}
	defer func() {
		if err := pool.Close(); err != nil {
			t.Errorf("closing pool: %v", err)
		}
	}()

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
