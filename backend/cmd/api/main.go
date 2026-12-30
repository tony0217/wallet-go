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
	"github.com/tony0217/wallet-go/backend/internal/service"
)

const readHeaderTimeout = 5 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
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
			logger.Error("closing database pool", "error", err)
		}
	}()

	store, err := postgres.NewStore(pool, postgres.Limits{
		LockTimeout:    cfg.LockTimeout,
		RequestTimeout: cfg.RequestTimeout,
	})
	if err != nil {
		return fmt.Errorf("creating store: %w", err)
	}

	handler := httpapi.NewHandler(httpapi.Dependencies{
		Logger:         logger,
		Accounts:       service.NewAccounts(store),
		Transfers:      service.NewTransfers(store),
		Audit:          service.NewAudit(store),
		Database:       pool,
		RequestTimeout: cfg.RequestTimeout,
		AllowedOrigins: cfg.AllowedOrigins,
	})
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	logger.Info("api listening", "port", cfg.Port)
	return fmt.Errorf("serving http: %w", server.ListenAndServe())
}
