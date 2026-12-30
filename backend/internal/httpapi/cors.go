package httpapi

import (
	"net/http"
	"slices"
)

const preflightCacheSeconds = "600"

// allowFrontend permite que el navegador llame a la API desde los orígenes del frontend.
// No es un control de acceso: solo lo respetan los navegadores.
func (a *api) allowFrontend(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		// Evita que una caché entregue a un origen la respuesta de otro.
		header.Add("Vary", "Origin")

		origin := r.Header.Get("Origin")
		isAllowed := slices.Contains(a.AllowedOrigins, origin)
		if isAllowed {
			header.Set("Access-Control-Allow-Origin", origin)
			header.Set("Access-Control-Expose-Headers", "X-Request-ID, Retry-After")
		}

		isPreflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
		if !isPreflight {
			next.ServeHTTP(w, r)
			return
		}
		if isAllowed {
			header.Set("Access-Control-Allow-Methods", "GET, POST")
			header.Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key, X-Session-ID")
			header.Set("Access-Control-Max-Age", preflightCacheSeconds)
		} else {
			// El navegador no enviará la petición: sin esta línea, el rechazo no dejaría rastro.
			a.Logger.WarnContext(r.Context(), "origin not allowed", "origin", origin)
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
