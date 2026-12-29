package httpapi

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

type originKey struct{}

// trackRequest identifica la petición, limita su duración y la registra al terminar.
func (a *api) trackRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := domain.Origin{
			RequestID: uuid.New().String(),
			SessionID: sessionID(r),
			StartedAt: time.Now(),
		}
		w.Header().Set("X-Request-ID", origin.RequestID)

		ctx, cancel := context.WithTimeout(r.Context(), a.RequestTimeout)
		defer cancel()
		ctx = context.WithValue(ctx, originKey{}, origin)

		response := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(response, r.WithContext(ctx))

		a.Logger.InfoContext(ctx, "request completed",
			"request_id", origin.RequestID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", response.status,
			"duration_ms", time.Since(origin.StartedAt).Milliseconds())
	})
}

// sessionID descarta lo que no sea un UUID, para no guardar datos personales por error.
func sessionID(r *http.Request) string {
	id, err := uuid.Parse(r.Header.Get("X-Session-ID"))
	if err != nil {
		return ""
	}
	return id.String()
}

func originFrom(ctx context.Context) domain.Origin {
	origin, _ := ctx.Value(originKey{}).(domain.Origin)
	return origin
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
