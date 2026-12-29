// Command seed carga cuentas de demostración en la base local.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/tony0217/wallet-go/backend/internal/config"
	"github.com/tony0217/wallet-go/backend/internal/postgres"
	"github.com/tony0217/wallet-go/backend/internal/seed"
)

const seedTimeout = 30 * time.Second

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	pool, err := postgres.OpenPool(cfg.DatabaseURL, cfg.DBMaxConns, cfg.DBConnMaxLifetime)
	if err != nil {
		return fmt.Errorf("opening database pool: %w", err)
	}
	defer func() {
		if err := pool.Close(); err != nil {
			slog.Error("closing database pool", "error", err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), seedTimeout)
	defer cancel()

	created, err := seed.Run(ctx, pool)
	if err != nil {
		return fmt.Errorf("seeding accounts: %w", err)
	}

	slog.Info("seed finished", "accounts_created", created)
	return nil
}
