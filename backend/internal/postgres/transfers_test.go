package postgres

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

func newOfflineStore(t *testing.T, limits Limits) (*Store, error) {
	t.Helper()
	pool, err := OpenPool("postgres://unused@localhost/unused", 1, time.Minute)
	if err != nil {
		t.Fatalf("OpenPool() error = %v", err)
	}
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Errorf("closing pool: %v", err)
		}
	})
	return NewStore(pool, limits)
}

func TestSelectAccountsForUpdate_LocksInOrder(t *testing.T) {
	store, err := newOfflineStore(t, Limits{LockTimeout: time.Second, RequestTimeout: time.Minute})
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}

	var rows []accountRow
	dryRun := store.db.Session(&gorm.Session{DryRun: true})
	sql := selectAccountsForUpdate(dryRun, "b", "a").Find(&rows).Statement.SQL.String()

	t.Log(sql)
	if !strings.HasSuffix(sql, "ORDER BY id FOR UPDATE") {
		t.Errorf("sql = %q, want it to end with ORDER BY id FOR UPDATE", sql)
	}
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"deadlock", &pgconn.PgError{Code: "40P01"}, true},
		{"lock timeout", &pgconn.PgError{Code: "55P03"}, true},
		{"wrapped deadlock", fmt.Errorf("locking accounts: %w", &pgconn.PgError{Code: "40P01"}), true},
		{"check violation", &pgconn.PgError{Code: "23514"}, false},
		{"not a database error", errors.New("boom"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRetryable(tt.err); got != tt.want {
				t.Errorf("isRetryable() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestNewStore_RetriesMustFitInRequestTimeout(t *testing.T) {
	tests := []struct {
		name           string
		requestTimeout time.Duration
		wantErr        bool
	}{
		// Tres intentos con hasta tres esperas de 1 s suman 9 s, más las pausas.
		{"enough time", 10 * time.Second, false},
		{"no time left for the pauses", 9 * time.Second, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newOfflineStore(t, Limits{LockTimeout: time.Second, RequestTimeout: tt.requestTimeout})
			if (err != nil) != tt.wantErr {
				t.Errorf("NewStore() error = %v, want error: %t", err, tt.wantErr)
			}
		})
	}
}
