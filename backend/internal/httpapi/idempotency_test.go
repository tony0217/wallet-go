package httpapi_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/tony0217/wallet-go/backend/internal/postgres"
)

func (a testAPI) assertReplay(t *testing.T, response *httptest.ResponseRecorder, wantResult string) {
	t.Helper()
	events := a.auditEvents(t, "?request_id="+response.Header().Get("X-Request-ID")).AuditEvents
	if len(events) != 1 || events[0].Result != wantResult || events[0].Metadata["idempotent_replay"] != true {
		t.Errorf("audit events = %+v, want one replay with result %s", events, wantResult)
	}
}

func TestIdempotency_SimultaneousRequestsTransferOnce(t *testing.T) {
	const requests = 50
	api := newTestAPI(t)
	replicas := []testAPI{api, api.replica(t)}
	source, destination := api.openAccount(t, 100_000), api.openAccount(t, 0)
	key := uuid.New().String()

	bodies := make([]string, requests)
	outcomes := inParallel(requests, func(i int) *httptest.ResponseRecorder {
		response := replicas[i%len(replicas)].transferWithKey(t.Context(), key, source, destination, 10_000)
		bodies[i] = response.Body.String()
		return response
	})

	t.Logf("%d simultaneous requests with the same key: %v, %d transfer saved", requests, outcomes, api.count(t, "SELECT count(*) FROM transfers"))
	if len(outcomes) != 1 || outcomes["201"] != requests {
		t.Fatalf("outcomes = %v, want %d created", outcomes, requests)
	}
	for _, body := range bodies {
		if body != bodies[0] {
			t.Fatalf("responses differ: %s and %s", body, bodies[0])
		}
	}
	if got := api.count(t, "SELECT count(*) FROM transfers"); got != 1 {
		t.Errorf("transfers = %d, want 1", got)
	}
	api.assertBalance(t, source, 90_000)
	api.assertBalance(t, destination, 10_000)
	api.assertMovementsMatch(t)

	total := api.countTransferEvents(t, "success")
	replays := api.count(t, "SELECT count(*) FROM audit_events WHERE metadata->>'idempotent_replay' = 'true'")
	if total != requests || replays != requests-1 {
		t.Errorf("events = %d with %d replays, want %d with %d", total, replays, requests, requests-1)
	}
}

func TestIdempotency_SameContentWithAnotherFormatIsAReplay(t *testing.T) {
	api := newTestAPI(t)
	source, destination := api.openAccount(t, 1000), api.openAccount(t, 0)
	key := uuid.New().String()
	first := api.transferWithKey(t.Context(), key, source, destination, 300)
	decode[transferBody](t, first, http.StatusCreated)

	reordered := fmt.Sprintf(`{ "amount_cents": 300, "destination_account_id": %q, "source_account_id": %q }`, destination, source)
	second := api.send(t.Context(), http.MethodPost, "/v1/transfers", reordered, idempotencyKey(key))

	if second.Code != first.Code || second.Body.String() != first.Body.String() {
		t.Errorf("replay = %d %s, want %d %s", second.Code, second.Body, first.Code, first.Body)
	}
	api.assertReplay(t, second, "success")
	api.assertBalance(t, source, 700)
}

func TestIdempotency_KeyWithDifferentContentIsRejected(t *testing.T) {
	api := newTestAPI(t)
	source, destination, other := api.openAccount(t, 1000), api.openAccount(t, 0), api.openAccount(t, 0)
	key := uuid.New().String()
	decode[transferBody](t, api.transferWithKey(t.Context(), key, source, destination, 300), http.StatusCreated)
	tests := []struct {
		name                string
		source, destination string
		amountCents         int64
	}{
		{"another amount", source, destination, 301},
		{"another destination", source, other, 300},
		{"opposite direction", destination, source, 300},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := api.transferWithKey(t.Context(), key, tt.source, tt.destination, tt.amountCents)

			if got := decode[errorBody](t, response, http.StatusUnprocessableEntity).Error.Code; got != "IDEMPOTENCY_KEY_REUSED" {
				t.Errorf("error code = %q, want IDEMPOTENCY_KEY_REUSED", got)
			}
			events := api.auditEvents(t, "?request_id="+response.Header().Get("X-Request-ID")).AuditEvents
			if len(events) != 1 || events[0].Result != "rejected" || events[0].Metadata["idempotent_replay"] != nil {
				t.Errorf("audit events = %+v, want one rejection that is not a replay", events)
			}
		})
	}
	api.assertBalance(t, source, 700)
	api.assertBalance(t, destination, 300)
	api.assertBalance(t, other, 0)
}

func TestIdempotency_InsufficientFundsIsRepeatedEvenWithNewBalance(t *testing.T) {
	api := newTestAPI(t)
	source, destination := api.openAccount(t, 100), api.openAccount(t, 1000)
	key := uuid.New().String()
	first := api.transferWithKey(t.Context(), key, source, destination, 500)
	decode[errorBody](t, first, http.StatusConflict)
	decode[transferBody](t, api.transfer(t.Context(), destination, source, 1000), http.StatusCreated)

	second := api.transferWithKey(t.Context(), key, source, destination, 500)

	if second.Code != http.StatusConflict || second.Body.String() != first.Body.String() {
		t.Errorf("replay = %d %s, want %d %s", second.Code, second.Body, first.Code, first.Body)
	}
	api.assertReplay(t, second, "rejected")
	api.assertBalance(t, source, 1100)

	decode[transferBody](t, api.transfer(t.Context(), source, destination, 500), http.StatusCreated)
	api.assertBalance(t, source, 600)
}

func TestIdempotency_KeyIsRequired(t *testing.T) {
	api := newTestAPI(t)
	source, destination := api.openAccount(t, 1000), api.openAccount(t, 0)

	for name, header := range map[string]http.Header{"missing": nil, "not a uuid": idempotencyKey("abc")} {
		t.Run(name, func(t *testing.T) {
			body := transferJSON(source, destination, 300)
			response := api.send(t.Context(), http.MethodPost, "/v1/transfers", body, header)

			if got := decode[errorBody](t, response, http.StatusBadRequest).Error.Code; got != "IDEMPOTENCY_KEY_REQUIRED" {
				t.Errorf("error code = %q, want IDEMPOTENCY_KEY_REQUIRED", got)
			}
		})
	}
	api.assertBalance(t, source, 1000)
	if got := api.countTransferEvents(t, "rejected"); got != 2 {
		t.Errorf("rejected events = %d, want 2", got)
	}
}

func TestIdempotency_FailureKeepsTheKeyUsable(t *testing.T) {
	const noCredit = "ALTER TABLE movements ADD CONSTRAINT no_credit CHECK (type <> 'transfer_credit')"
	tests := []struct {
		name       string
		wantStatus int
		// breakAPI provoca el fallo y devuelve cómo repararlo.
		breakAPI func(t *testing.T, api testAPI, source string) (repair func())
	}{
		{"unknown account", http.StatusNotFound, func(t *testing.T, api testAPI, _ string) func() {
			return func() {
				api.execute(t, "INSERT INTO accounts (id, name, balance_cents) VALUES ($1, 'Luis', 0)", unknownID)
			}
		}},
		{"unexpected error", http.StatusInternalServerError, func(t *testing.T, api testAPI, _ string) func() {
			api.execute(t, "INSERT INTO accounts (id, name, balance_cents) VALUES ($1, 'Luis', 0)", unknownID)
			api.execute(t, noCredit)
			return func() { api.execute(t, "ALTER TABLE movements DROP CONSTRAINT no_credit") }
		}},
		{"retries exhausted", http.StatusServiceUnavailable, func(t *testing.T, api testAPI, source string) func() {
			api.execute(t, "INSERT INTO accounts (id, name, balance_cents) VALUES ($1, 'Luis', 0)", unknownID)
			return lockAccount(t, api, source)
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newTestAPIWithLimits(t, postgres.Limits{LockTimeout: 50 * time.Millisecond, RequestTimeout: requestTimeout})
			source := api.openAccount(t, 1000)
			key := uuid.New().String()

			repair := tt.breakAPI(t, api, source)
			failed := api.transferWithKey(t.Context(), key, source, unknownID, 300)
			repair()
			decode[errorBody](t, failed, tt.wantStatus)

			decode[transferBody](t, api.transferWithKey(t.Context(), key, source, unknownID, 300), http.StatusCreated)
			api.assertBalance(t, source, 700)
		})
	}
}
