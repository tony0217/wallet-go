package httpapi_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tony0217/wallet-go/backend/internal/httpapi"
	"github.com/tony0217/wallet-go/backend/internal/postgres"
	"github.com/tony0217/wallet-go/backend/internal/service"
	"github.com/tony0217/wallet-go/backend/internal/testdb"
)

const (
	requestTimeout = 10 * time.Second
	lockTimeout    = time.Second
	maxConns       = 10
	allowedOrigin  = "http://localhost:3000"
	// Mismo equipo, pero para el navegador es otro origen.
	otherAllowedOrigin = "http://127.0.0.1:3000"
)

// testAPI es la API completa conectada a una base real.
type testAPI struct {
	handler     http.Handler
	pool        *sql.DB
	logs        *bytes.Buffer
	databaseURL string
	limits      postgres.Limits
}

func newTestAPI(t *testing.T) testAPI {
	t.Helper()
	return newTestAPIWithLimits(t, postgres.Limits{LockTimeout: lockTimeout, RequestTimeout: requestTimeout})
}

func newTestAPIWithLimits(t *testing.T, limits postgres.Limits) testAPI {
	t.Helper()
	return connectAPI(t, testdb.URL(t), limits)
}

// replica es otra instancia de la API, con su propio pool, sobre la misma base.
func (a testAPI) replica(t *testing.T) testAPI {
	t.Helper()
	return connectAPI(t, a.databaseURL, a.limits)
}

func connectAPI(t *testing.T, databaseURL string, limits postgres.Limits) testAPI {
	t.Helper()

	pool, err := postgres.OpenPool(databaseURL, maxConns, time.Minute)
	if err != nil {
		t.Fatalf("OpenPool() error = %v", err)
	}
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Errorf("closing pool: %v", err)
		}
	})
	store, err := postgres.NewStore(pool, limits)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	logs := &bytes.Buffer{}
	handler := httpapi.NewHandler(httpapi.Dependencies{
		Logger:         slog.New(slog.NewJSONHandler(logs, nil)),
		Accounts:       service.NewAccounts(store),
		Transfers:      service.NewTransfers(store),
		Audit:          service.NewAudit(store),
		Database:       pool,
		RequestTimeout: limits.RequestTimeout,
		AllowedOrigins: []string{allowedOrigin, otherAllowedOrigin},
	})
	return testAPI{handler: handler, pool: pool, logs: logs, databaseURL: databaseURL, limits: limits}
}

func (a testAPI) send(ctx context.Context, method, path, body string, header http.Header) *httptest.ResponseRecorder {
	request := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
	for name, values := range header {
		request.Header[name] = values
	}
	response := httptest.NewRecorder()
	a.handler.ServeHTTP(response, request)
	return response
}

func (a testAPI) get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	return a.send(t.Context(), http.MethodGet, path, "", nil)
}

// createAccount usa una clave nueva: cada llamada es otra cuenta.
func (a testAPI) createAccount(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	return a.createAccountWithKey(t, uuid.New().String(), body)
}

func (a testAPI) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var count int
	if err := a.pool.QueryRowContext(t.Context(), query, args...).Scan(&count); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	return count
}

func (a testAPI) execute(t *testing.T, statement string, args ...any) {
	t.Helper()
	if _, err := a.pool.ExecContext(t.Context(), statement, args...); err != nil {
		t.Fatalf("executing %q: %v", statement, err)
	}
}

func decode[T any](t *testing.T, response *httptest.ResponseRecorder, wantStatus int) T {
	t.Helper()
	if response.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, wantStatus, response.Body)
	}
	var body T
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decoding %s: %v", response.Body, err)
	}
	return body
}

type accountBody struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	BalanceCents int64     `json:"balance_cents"`
	CreatedAt    time.Time `json:"created_at"`
}

type movementsBody struct {
	Movements []struct {
		ID           int64   `json:"id"`
		Type         string  `json:"type"`
		AmountCents  int64   `json:"amount_cents"`
		TransferID   *string `json:"transfer_id"`
		Counterparty *string `json:"counterparty_account_id"`
	} `json:"movements"`
	NextCursor *int64 `json:"next_cursor"`
}

type auditEventBody struct {
	ID           int64          `json:"id"`
	RequestID    string         `json:"request_id"`
	SessionID    *string        `json:"session_id"`
	Action       string         `json:"action"`
	ResourceType string         `json:"resource_type"`
	ResourceID   *string        `json:"resource_id"`
	Result       string         `json:"result"`
	ErrorCode    *string        `json:"error_code"`
	Metadata     map[string]any `json:"metadata"`
}

type auditBody struct {
	AuditEvents []auditEventBody `json:"audit_events"`
	NextCursor  *int64           `json:"next_cursor"`
}

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (a testAPI) auditEvents(t *testing.T, query string) auditBody {
	t.Helper()
	return decode[auditBody](t, a.get(t, "/v1/audit-events"+query), http.StatusOK)
}
