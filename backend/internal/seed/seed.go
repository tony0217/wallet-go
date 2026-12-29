// Package seed crea datos de demostración para desarrollo local.
package seed

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
)

type account struct {
	id           string
	name         string
	balanceCents int64
}

// Los ID son fijos para reconocer las cuentas ya creadas en otra ejecución.
func demoAccounts() []account {
	return []account{
		{id: "00000000-0000-4000-8000-000000000001", name: "Ana (demo)", balanceCents: 100_000},
		{id: "00000000-0000-4000-8000-000000000002", name: "Luis (demo)", balanceCents: 50_000},
		{id: "00000000-0000-4000-8000-000000000003", name: "Marta (demo)", balanceCents: 25_000},
	}
}

// Run crea las cuentas que falten y devuelve cuántas creó. No modifica las existentes.
func Run(ctx context.Context, pool *sql.DB) (int, error) {
	tx, err := pool.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("starting transaction: %w", err)
	}
	defer func() {
		// Después de un Commit correcto, Rollback devuelve ErrTxDone y no hace nada.
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			slog.ErrorContext(ctx, "rolling back seed", "error", err)
		}
	}()

	created := 0
	for _, demo := range demoAccounts() {
		isNew, err := createAccount(ctx, tx, demo)
		if err != nil {
			return 0, fmt.Errorf("creating %s: %w", demo.name, err)
		}
		if isNew {
			created++
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("committing seed: %w", err)
	}
	return created, nil
}

func createAccount(ctx context.Context, tx *sql.Tx, demo account) (bool, error) {
	result, err := tx.ExecContext(ctx, `
		INSERT INTO accounts (id, name, balance_cents) VALUES ($1, $2, $3)
		ON CONFLICT (id) DO NOTHING`,
		demo.id, demo.name, demo.balanceCents)
	if err != nil {
		return false, fmt.Errorf("inserting account: %w", err)
	}

	inserted, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("counting inserted accounts: %w", err)
	}
	if inserted == 0 {
		return false, nil
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO movements (account_id, type, amount_cents) VALUES ($1, 'initial_deposit', $2)`,
		demo.id, demo.balanceCents)
	if err != nil {
		return false, fmt.Errorf("inserting initial deposit: %w", err)
	}
	return true, nil
}
