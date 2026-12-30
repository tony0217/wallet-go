// Package httpapi expone el servicio por HTTP.
package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/tony0217/wallet-go/backend/internal/service"
)

// Dependencies reúne lo que necesita la API para atender peticiones.
type Dependencies struct {
	Logger         *slog.Logger
	Accounts       *service.Accounts
	Transfers      *service.Transfers
	Audit          *service.Audit
	Database       pinger
	RequestTimeout time.Duration
	// AllowedOrigins son las direcciones exactas del frontend, por ejemplo http://localhost:3000.
	AllowedOrigins []string
}

type api struct {
	Dependencies
}

// NewHandler registra las rutas de la API.
func NewHandler(dependencies Dependencies) http.Handler {
	a := &api{Dependencies: dependencies}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("POST /v1/accounts", a.createAccount)
	mux.HandleFunc("GET /v1/accounts", a.listAccounts)
	mux.HandleFunc("GET /v1/accounts/{id}", a.getAccount)
	mux.HandleFunc("GET /v1/accounts/{id}/movements", a.listMovements)
	mux.HandleFunc("POST /v1/transfers", a.createTransfer)
	mux.HandleFunc("GET /v1/transfers/{id}", a.getTransfer)
	mux.HandleFunc("GET /v1/audit-events", a.listAuditEvents)
	return a.allowFrontend(a.trackRequest(mux))
}
