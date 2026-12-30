package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// serve atiende peticiones hasta que ctx se cancela. Entonces deja de aceptar conexiones
// y espera a las que están en curso, como máximo drainTimeout.
func serve(ctx context.Context, logger *slog.Logger, server *http.Server, listener net.Listener, drainTimeout time.Duration) error {
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()

	select {
	case err := <-failed:
		return fmt.Errorf("serving http: %w", err)
	case <-ctx.Done():
	}

	logger.Info("api stopping")
	// ctx ya está cancelado: con él, Shutdown no esperaría a nadie.
	drainCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), drainTimeout)
	defer cancel()
	if err := server.Shutdown(drainCtx); err != nil {
		return errors.Join(fmt.Errorf("waiting for requests in progress: %w", err), server.Close())
	}
	logger.Info("api stopped")
	return nil
}
