// Command api inicia el servicio HTTP de la billetera.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tony0217/wallet-go/backend/internal/config"
	"github.com/tony0217/wallet-go/backend/internal/httpapi"
	"github.com/tony0217/wallet-go/backend/internal/postgres"
	"github.com/tony0217/wallet-go/backend/internal/service"
)

const (
	readHeaderTimeout = 5 * time.Second
	// Lo que puede tardar una petición después de agotar su tiempo: auditar el fallo y responder.
	drainMargin = 3 * time.Second
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Docker detiene el contenedor con SIGTERM; Ctrl+C envía Interrupt.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// Tras la primera señal, una segunda detiene el proceso sin esperar.
	context.AfterFunc(ctx, stop)

	if err := run(ctx, logger); err != nil {
		logger.Error("api failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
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
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
	listener, err := new(net.ListenConfig).Listen(ctx, "tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		return fmt.Errorf("opening port: %w", err)
	}

	logger.Info("api listening", "port", cfg.Port)
	return serve(ctx, logger, server, listener, cfg.RequestTimeout+drainMargin)
}
