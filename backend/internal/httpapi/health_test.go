package httpapi_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tony0217/wallet-go/backend/internal/httpapi"
)

type fakeDatabase struct {
	pingErr error
}

func (f fakeDatabase) PingContext(context.Context) error {
	return f.pingErr
}

func TestHealthz(t *testing.T) {
	tests := []struct {
		name       string
		pingErr    error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "database available",
			wantStatus: http.StatusOK,
			wantBody:   `{"status":"ok"}`,
		},
		{
			name:       "database unavailable",
			pingErr:    errors.New("dial tcp 10.0.0.5:5432: connection refused"),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   `{"error":{"code":"DATABASE_UNAVAILABLE","message":"La base de datos no está disponible"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := httpapi.NewHandler(httpapi.Dependencies{
				Logger:         slog.New(slog.DiscardHandler),
				Database:       fakeDatabase{pingErr: tt.pingErr},
				RequestTimeout: requestTimeout,
			})
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", response.Code, tt.wantStatus)
			}
			if got := response.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if got := strings.TrimSpace(response.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}
