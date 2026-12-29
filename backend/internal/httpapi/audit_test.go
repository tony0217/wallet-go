package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

const validAccount = `{"name":"Ana","initial_balance_cents":100}`

// Hace fallar solo los eventos de éxito, para provocar un error real a mitad de la transacción.
const rejectSuccessEvents = "ALTER TABLE audit_events ADD CONSTRAINT no_success CHECK (result <> 'success')"

func TestCreateAccount_IsUndoneWhenItsAuditEventFails(t *testing.T) {
	api := newTestAPI(t)
	api.execute(t, rejectSuccessEvents)

	response := api.createAccount(t, validAccount)

	failure := decode[errorBody](t, response, http.StatusInternalServerError)
	if failure.Error.Code != "INTERNAL_ERROR" || strings.Contains(response.Body.String(), "no_success") {
		t.Errorf("body = %s, want INTERNAL_ERROR without internal details", response.Body)
	}
	if got := api.count(t, "SELECT (SELECT count(*) FROM accounts) + (SELECT count(*) FROM movements)"); got != 0 {
		t.Errorf("accounts and movements = %d, want 0", got)
	}
	events := api.auditEvents(t, "").AuditEvents
	if len(events) != 1 || events[0].Result != "error" || events[0].ResourceID != nil {
		t.Errorf("audit events = %+v, want a single error without resource", events)
	}
}

func TestCreateAccount_CanceledRequestIsStillAudited(t *testing.T) {
	api := newTestAPI(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	response := api.send(ctx, http.MethodPost, "/v1/accounts", validAccount, nil)

	decode[errorBody](t, response, http.StatusInternalServerError)
	if got := api.count(t, "SELECT count(*) FROM accounts"); got != 0 {
		t.Errorf("accounts = %d, want 0", got)
	}
	if got := api.count(t, "SELECT count(*) FROM audit_events WHERE result = 'error'"); got != 1 {
		t.Errorf("error events = %d, want 1", got)
	}
}

func TestCreateAccount_ResponseIsKeptWhenFailureCannotBeAudited(t *testing.T) {
	api := newTestAPI(t)
	api.execute(t, "ALTER TABLE audit_events RENAME TO audit_events_unavailable")

	response := api.createAccount(t, `{"name":""}`)

	decode[errorBody](t, response, http.StatusUnprocessableEntity)
	if !strings.Contains(api.logs.String(), "audit event not recorded") {
		t.Errorf("logs = %s, want the audit failure", api.logs)
	}
}

func TestAuditEvents_SessionID(t *testing.T) {
	const sessionID = "22222222-2222-4222-8222-222222222222"
	tests := []struct {
		name   string
		header string
		want   string
	}{
		{"valid", sessionID, sessionID},
		{"missing", "", ""},
		{"not a uuid", "ana@example.com", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newTestAPI(t)

			response := api.send(t.Context(), http.MethodPost, "/v1/accounts", validAccount,
				http.Header{"X-Session-Id": {tt.header}})

			decode[accountBody](t, response, http.StatusCreated)
			got := api.auditEvents(t, "").AuditEvents[0].SessionID
			if (got == nil) != (tt.want == "") || (got != nil && *got != tt.want) {
				t.Errorf("session_id = %v, want %q", got, tt.want)
			}
		})
	}
}

func TestAuditEvents_Filters(t *testing.T) {
	api := newTestAPI(t)
	createdResponse := api.createAccount(t, validAccount)
	created := decode[accountBody](t, createdResponse, http.StatusCreated)
	createdRequest := createdResponse.Header().Get("X-Request-ID")
	rejectedRequest := api.createAccount(t, `{"name":""}`).Header().Get("X-Request-ID")

	hourAgo := url.QueryEscape(time.Now().Add(-time.Hour).Format(time.RFC3339))
	inAnHour := url.QueryEscape(time.Now().Add(time.Hour).Format(time.RFC3339))
	tests := []struct {
		name         string
		query        string
		wantRequests []string
	}{
		{"no filters, newest first", "", []string{rejectedRequest, createdRequest}},
		{"by account", "?account_id=" + created.ID, []string{createdRequest}},
		{"by result", "?result=rejected", []string{rejectedRequest}},
		{"by request", "?request_id=" + createdRequest, []string{createdRequest}},
		{"inside the date range", "?from=" + hourAgo + "&to=" + inAnHour, []string{rejectedRequest, createdRequest}},
		{"after the date range", "?from=" + inAnHour, nil},
		{"before the date range", "?to=" + hourAgo, nil},
		{"combined filters", "?account_id=" + created.ID + "&result=rejected", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests []string
			for _, event := range api.auditEvents(t, tt.query).AuditEvents {
				requests = append(requests, event.RequestID)
			}
			if fmt.Sprint(requests) != fmt.Sprint(tt.wantRequests) {
				t.Errorf("requests = %v, want %v", requests, tt.wantRequests)
			}
		})
	}
}

func TestAuditEvents_InvalidFilters(t *testing.T) {
	api := newTestAPI(t)

	for _, query := range []string{
		"?account_id=42", "?request_id=42", "?result=unknown", "?from=yesterday", "?to=yesterday", "?limit=-1", "?cursor=0",
	} {
		t.Run(query, func(t *testing.T) {
			failure := decode[errorBody](t, api.get(t, "/v1/audit-events"+query), http.StatusUnprocessableEntity)
			if failure.Error.Code != "INVALID_DATA" {
				t.Errorf("error code = %q, want INVALID_DATA", failure.Error.Code)
			}
		})
	}
}

func TestAuditEvents_Pages(t *testing.T) {
	api := newTestAPI(t)
	for range 3 {
		decode[accountBody](t, api.createAccount(t, validAccount), http.StatusCreated)
	}

	first := api.auditEvents(t, "?limit=2")
	if len(first.AuditEvents) != 2 || first.NextCursor == nil {
		t.Fatalf("first page = %+v, want 2 events and a cursor", first)
	}
	second := api.auditEvents(t, fmt.Sprintf("?limit=2&cursor=%d", *first.NextCursor))
	if len(second.AuditEvents) != 1 || second.NextCursor != nil {
		t.Fatalf("second page = %+v, want 1 event and no cursor", second)
	}
	if second.AuditEvents[0].ID >= first.AuditEvents[1].ID {
		t.Errorf("second page starts at %d, want an event older than %d", second.AuditEvents[0].ID, first.AuditEvents[1].ID)
	}
}
