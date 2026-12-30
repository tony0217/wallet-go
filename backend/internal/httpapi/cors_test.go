package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
)

const otherOrigin = "http://evil.example"

func TestCORS_PreflightAllowsOnlyTheFrontend(t *testing.T) {
	api := newTestAPI(t)
	tests := []struct {
		origin    string
		wantAllow string
	}{
		{allowedOrigin, allowedOrigin},
		{otherAllowedOrigin, otherAllowedOrigin},
		{otherOrigin, ""},
		{allowedOrigin + ".evil.example", ""},
	}

	for _, tt := range tests {
		t.Run(tt.origin, func(t *testing.T) {
			response := api.send(t.Context(), http.MethodOptions, "/v1/transfers", "", http.Header{
				"Origin":                        {tt.origin},
				"Access-Control-Request-Method": {http.MethodPost},
			})

			if got := response.Header().Get("Access-Control-Allow-Origin"); got != tt.wantAllow {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, tt.wantAllow)
			}
			allowed := response.Header().Get("Access-Control-Allow-Headers")
			for _, name := range []string{"Content-Type", "Idempotency-Key", "X-Session-ID"} {
				if got := strings.Contains(allowed, name); got != (tt.wantAllow != "") {
					t.Errorf("Access-Control-Allow-Headers = %q, contains %s: %t", allowed, name, got)
				}
			}
		})
	}
}

func TestCORS_RejectedOriginIsLogged(t *testing.T) {
	api := newTestAPI(t)

	api.send(t.Context(), http.MethodOptions, "/v1/accounts", "", http.Header{
		"Origin":                        {otherOrigin},
		"Access-Control-Request-Method": {http.MethodGet},
	})

	if logs := api.logs.String(); !strings.Contains(logs, "origin not allowed") || !strings.Contains(logs, otherOrigin) {
		t.Errorf("logs = %s, want the rejected origin", logs)
	}
}

func TestCORS_FrontendCanReadTheRequestID(t *testing.T) {
	api := newTestAPI(t)

	response := api.send(t.Context(), http.MethodGet, "/v1/accounts", "", http.Header{"Origin": {allowedOrigin}})

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if got := response.Header().Get("Access-Control-Allow-Origin"); got != allowedOrigin {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, allowedOrigin)
	}
	if got := response.Header().Get("Access-Control-Expose-Headers"); !strings.Contains(got, "X-Request-ID") {
		t.Errorf("Access-Control-Expose-Headers = %q, want X-Request-ID", got)
	}
}
