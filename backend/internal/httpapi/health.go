package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

const healthCheckTimeout = 2 * time.Second

type pinger interface {
	PingContext(ctx context.Context) error
}

func handleHealth(database pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), healthCheckTimeout)
		defer cancel()

		if err := database.PingContext(ctx); err != nil {
			slog.ErrorContext(ctx, "health check failed", "error", err)
			writeError(w, http.StatusServiceUnavailable,
				"DATABASE_UNAVAILABLE", "La base de datos no está disponible")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}
