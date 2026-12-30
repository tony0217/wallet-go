package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/tony0217/wallet-go/backend/internal/httpapi"
)

type logEntry struct {
	Level     string `json:"level"`
	Message   string `json:"msg"`
	RequestID string `json:"request_id"`
	Status    int    `json:"status"`
	Error     string `json:"error"`
	Stack     string `json:"stack"`
}

func logEntries(t *testing.T, logs *bytes.Buffer) []logEntry {
	t.Helper()
	var entries []logEntry
	for line := range strings.Lines(logs.String()) {
		var entry logEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line %q is not JSON: %v", line, err)
		}
		entries = append(entries, entry)
	}
	return entries
}

func TestCanceledRequest_IsNotReportedAsAServerFailure(t *testing.T) {
	api := newTestAPI(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	response := api.send(ctx, http.MethodPost, "/v1/accounts", validAccount, idempotencyKey(uuid.New().String()))

	const clientClosedRequest = 499
	decode[errorBody](t, response, clientClosedRequest)

	for _, entry := range logEntries(t, api.logs) {
		if entry.Level == slog.LevelError.String() {
			t.Errorf("error logged for a request the client gave up on: %+v", entry)
		}
	}
	events := api.count(t, `SELECT count(*) FROM audit_events WHERE result = 'error' AND error_code = 'REQUEST_CANCELED'`)
	if events != 1 {
		t.Errorf("REQUEST_CANCELED events = %d, want 1", events)
	}
	if accounts := api.count(t, `SELECT count(*) FROM accounts`); accounts != 0 {
		t.Errorf("accounts = %d, want 0", accounts)
	}
}

type panickingDatabase struct{}

func (panickingDatabase) PingContext(context.Context) error {
	panic("broken invariant")
}

func TestPanic_IsAnsweredAndLoggedWithTheRequestID(t *testing.T) {
	logs := &bytes.Buffer{}
	handler := httpapi.NewHandler(httpapi.Dependencies{
		Logger:         slog.New(slog.NewJSONHandler(logs, nil)),
		Database:       panickingDatabase{},
		RequestTimeout: requestTimeout,
	})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil))

	if response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), "INTERNAL_ERROR") {
		t.Errorf("response = %d %s, want 500 INTERNAL_ERROR", response.Code, response.Body)
	}
	if strings.Contains(response.Body.String(), "broken invariant") {
		t.Errorf("body = %s, want no internal details", response.Body)
	}
	entries := logEntries(t, logs)
	if len(entries) != 2 {
		t.Fatalf("log entries = %+v, want the panic and the completed request", entries)
	}
	requestID := response.Header().Get("X-Request-ID")
	failure, completed := entries[0], entries[1]
	if failure.RequestID != requestID || !strings.Contains(failure.Error, "broken invariant") || !strings.Contains(failure.Stack, "PingContext") {
		t.Errorf("panic entry = %+v, want its request_id, cause and stack", failure)
	}
	if completed.RequestID != requestID || completed.Status != http.StatusInternalServerError {
		t.Errorf("completed entry = %+v, want request %s with status 500", completed, requestID)
	}
}
