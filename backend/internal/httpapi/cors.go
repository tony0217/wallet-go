package httpapi

import "net/http"

const preflightCacheSeconds = "600"

// allowFrontend permite que el navegador llame a la API desde el origen del frontend.
// No es un control de acceso: solo lo respetan los navegadores.
func (a *api) allowFrontend(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		// Evita que una caché entregue a un origen la respuesta de otro.
		header.Add("Vary", "Origin")

		isAllowed := r.Header.Get("Origin") == a.AllowedOrigin
		if isAllowed {
			header.Set("Access-Control-Allow-Origin", a.AllowedOrigin)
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
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
