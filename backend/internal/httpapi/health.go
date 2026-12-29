package httpapi

import (
	"context"
	"net/http"
	"time"
)

const healthCheckTimeout = 2 * time.Second

type pinger interface {
	PingContext(ctx context.Context) error
}

func (a *api) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthCheckTimeout)
	defer cancel()

	if err := a.Database.PingContext(ctx); err != nil {
		a.fail(w, r, apiError{
			status:  http.StatusServiceUnavailable,
			code:    "DATABASE_UNAVAILABLE",
			message: "La base de datos no está disponible",
			cause:   err,
		})
		return
	}
	a.writeJSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
}
