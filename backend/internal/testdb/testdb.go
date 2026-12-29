// Package testdb entrega a cada prueba una base PostgreSQL propia.
package testdb

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/tony0217/wallet-go/backend/internal/postgres"
)

const (
	maxConns    = 10
	dropTimeout = 10 * time.Second
)

// Open devuelve un pool conectado a una base nueva, que se borra al terminar la prueba.
func Open(t *testing.T) *sql.DB {
	t.Helper()

	pool, err := postgres.OpenPool(URL(t), maxConns, time.Minute)
	if err != nil {
		t.Fatalf("opening pool: %v", err)
	}
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Errorf("closing pool: %v", err)
		}
	})
	return pool
}

// URL crea una base copiando la que ya tiene las migraciones aplicadas.
func URL(t *testing.T) string {
	t.Helper()

	// Falla en lugar de omitirse: una prueba saltada parecería aprobada.
	templateURL := os.Getenv("TEST_DATABASE_URL")
	if templateURL == "" {
		t.Fatal("TEST_DATABASE_URL is not set")
	}
	parsed, err := url.Parse(templateURL)
	if err != nil {
		t.Fatalf("parsing TEST_DATABASE_URL: %v", err)
	}

	template := strings.TrimPrefix(parsed.Path, "/")
	name := template + "_" + uuid.New().String()

	// PostgreSQL no copia una plantilla con conexiones abiertas: se administra desde otra base.
	parsed.Path = "/postgres"
	adminURL := parsed.String()

	execute(t.Context(), t, adminURL,
		"CREATE DATABASE "+pgx.Identifier{name}.Sanitize()+" TEMPLATE "+pgx.Identifier{template}.Sanitize())
	t.Cleanup(func() {
		// t.Context() ya está cancelado durante la limpieza.
		ctx, cancel := context.WithTimeout(context.Background(), dropTimeout)
		defer cancel()
		execute(ctx, t, adminURL, "DROP DATABASE "+pgx.Identifier{name}.Sanitize())
	})

	parsed.Path = "/" + name
	return parsed.String()
}

func execute(ctx context.Context, t *testing.T, databaseURL, statement string) {
	t.Helper()

	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connecting to test server: %v", err)
	}
	defer func() {
		if err := conn.Close(ctx); err != nil {
			t.Errorf("closing connection: %v", err)
		}
	}()

	if _, err := conn.Exec(ctx, statement); err != nil {
		t.Fatalf("executing %q: %v", statement, err)
	}
}
