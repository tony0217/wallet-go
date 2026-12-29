// Package postgres contiene el acceso a la base de datos.
package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// OpenPool prepara el pool sin conectarse todavía: la primera consulta abre la conexión.
func OpenPool(databaseURL string, maxConns int, connMaxLifetime time.Duration) (*sql.DB, error) {
	connConfig, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parsing database url: %w", err)
	}

	pool := stdlib.OpenDB(*connConfig)
	pool.SetMaxOpenConns(maxConns)
	// Con menos conexiones inactivas que abiertas, cada pico las cerraría y reabriría.
	pool.SetMaxIdleConns(maxConns)
	pool.SetConnMaxLifetime(connMaxLifetime)
	return pool, nil
}
