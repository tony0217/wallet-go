// Package httpapi expone el servicio por HTTP.
package httpapi

import "net/http"

// NewHandler registra las rutas de la API.
func NewHandler(database pinger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth(database))
	return mux
}
