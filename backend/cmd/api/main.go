// Command api inicia el servicio HTTP de la billetera.
package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/tony0217/wallet-go/backend/internal/config"
	"github.com/tony0217/wallet-go/backend/internal/httpapi"
	"github.com/tony0217/wallet-go/backend/internal/postgres"
)

const readHeaderTimeout = 5 * time.Second

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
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

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           httpapi.NewHandler(pool),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	slog.Info("api listening", "port", cfg.Port)
	return fmt.Errorf("serving http: %w", server.ListenAndServe())
}
