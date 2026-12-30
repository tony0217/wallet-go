package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/tony0217/wallet-go/backend/internal/postgres"
)

type transferBody struct {
	ID                   string    `json:"id"`
	SourceAccountID      string    `json:"source_account_id"`
	DestinationAccountID string    `json:"destination_account_id"`
	AmountCents          int64     `json:"amount_cents"`
	CreatedAt            time.Time `json:"created_at"`
}

func (a testAPI) openAccount(t *testing.T, balanceCents int64) string {
	t.Helper()
	body := fmt.Sprintf(`{"name":"Ana","initial_balance_cents":%d}`, balanceCents)
	return decode[accountBody](t, a.createAccount(t, body), http.StatusCreated).ID
}

func transferJSON(source, destination string, amountCents int64) string {
	return fmt.Sprintf(`{"source_account_id":%q,"destination_account_id":%q,"amount_cents":%d}`, source, destination, amountCents)
}

func idempotencyKey(key string) http.Header {
	return http.Header{"Idempotency-Key": {key}}
}

// transfer usa una clave nueva: cada llamada es otra transferencia.
func (a testAPI) transfer(ctx context.Context, source, destination string, amountCents int64) *httptest.ResponseRecorder {
	return a.transferWithKey(ctx, uuid.New().String(), source, destination, amountCents)
}

func (a testAPI) transferWithKey(ctx context.Context, key, source, destination string, amountCents int64) *httptest.ResponseRecorder {
	return a.send(ctx, http.MethodPost, "/v1/transfers", transferJSON(source, destination, amountCents), idempotencyKey(key))
}

func (a testAPI) assertBalance(t *testing.T, accountID string, want int64) {
	t.Helper()
	got := decode[accountBody](t, a.get(t, "/v1/accounts/"+accountID), http.StatusOK).BalanceCents
	if got != want {
		t.Errorf("balance of %s = %d, want %d", accountID, got, want)
	}
}

func (a testAPI) assertMovementsMatch(t *testing.T) {
	t.Helper()
	if got := a.count(t, `SELECT count(*) FROM accounts a WHERE a.balance_cents <>
		(SELECT coalesce(sum(m.amount_cents), 0) FROM movements m WHERE m.account_id = a.id)`); got != 0 {
		t.Errorf("accounts whose movements do not explain the balance = %d, want 0", got)
	}
	if got := a.count(t, `SELECT count(*) FROM transfers t WHERE
		(SELECT count(*) FROM movements m WHERE m.transfer_id = t.id) <> 2 OR
		(SELECT sum(m.amount_cents) FROM movements m WHERE m.transfer_id = t.id) <> 0`); got != 0 {
		t.Errorf("transfers without two movements that add up to zero = %d, want 0", got)
	}
}

func (a testAPI) countTransferEvents(t *testing.T, result string) int {
	t.Helper()
	return a.count(t, "SELECT count(*) FROM audit_events WHERE action = 'transfer.create' AND result = $1", result)
}

// inParallel lanza todas las peticiones a la vez y agrupa las respuestas por estado y código de error.
func inParallel(total int, request func(i int) *httptest.ResponseRecorder) map[string]int {
	responses := make([]*httptest.ResponseRecorder, total)
	start := make(chan struct{})
	var group sync.WaitGroup
	for i := range total {
		group.Go(func() {
			<-start
			responses[i] = request(i)
		})
	}
	close(start)
	group.Wait()

	outcomes := map[string]int{}
	for _, response := range responses {
		outcome := fmt.Sprint(response.Code)
		if response.Code != http.StatusCreated {
			outcome += " " + response.Body.String()
		}
		outcomes[outcome]++
	}
	return outcomes
}

const insufficientFunds = `409 {"error":{"code":"INSUFFICIENT_FUNDS","message":"Saldo insuficiente"}}` + "\n"

func TestTransfer_MovesMoneyAndLeavesTheTrail(t *testing.T) {
	api := newTestAPI(t)
	source, destination := api.openAccount(t, 1000), api.openAccount(t, 0)

	response := api.transfer(t.Context(), source, destination, 300)

	created := decode[transferBody](t, response, http.StatusCreated)
	if created.SourceAccountID != source || created.DestinationAccountID != destination || created.AmountCents != 300 {
		t.Errorf("transfer = %+v", created)
	}
	if stored := decode[transferBody](t, api.get(t, "/v1/transfers/"+created.ID), http.StatusOK); stored != created {
		t.Errorf("stored transfer = %+v, want %+v", stored, created)
	}
	api.assertBalance(t, source, 700)
	api.assertBalance(t, destination, 300)
	api.assertMovementsMatch(t)

	debit := decode[movementsBody](t, api.get(t, "/v1/accounts/"+source+"/movements"), http.StatusOK).Movements[0]
	if debit.Type != "transfer_debit" || debit.AmountCents != -300 || debit.TransferID == nil || *debit.TransferID != created.ID {
		t.Errorf("newest movement = %+v, want a debit of 300 for the transfer", debit)
	}

	for accountID, want := range map[string]string{source: destination, destination: source} {
		movement := decode[movementsBody](t, api.get(t, "/v1/accounts/"+accountID+"/movements"), http.StatusOK).Movements[0]
		if movement.Counterparty == nil || *movement.Counterparty != want {
			t.Errorf("counterparty of the newest movement of %s = %v, want %s", accountID, movement.Counterparty, want)
		}
	}

	for _, accountID := range []string{source, destination} {
		event := api.auditEvents(t, "?account_id="+accountID).AuditEvents[0]
		if event.Action != "transfer.create" || event.Result != "success" || event.ResourceID == nil || *event.ResourceID != created.ID {
			t.Errorf("newest event of %s = %+v, want the successful transfer", accountID, event)
		}
		if event.RequestID != response.Header().Get("X-Request-ID") {
			t.Errorf("event request_id = %s, want the X-Request-ID header", event.RequestID)
		}
		want := map[string]any{"source_account_id": source, "destination_account_id": destination, "amount_cents": 300.0, "attempts": 1.0}
		if fmt.Sprint(event.Metadata) != fmt.Sprint(want) {
			t.Errorf("metadata = %v, want %v", event.Metadata, want)
		}
	}
}

func TestTransfer_WholeBalanceIsStoredAsZero(t *testing.T) {
	api := newTestAPI(t)
	source, destination := api.openAccount(t, 1000), api.openAccount(t, 0)

	decode[transferBody](t, api.transfer(t.Context(), source, destination, 1000), http.StatusCreated)

	api.assertBalance(t, source, 0)
	api.assertBalance(t, destination, 1000)
	api.assertMovementsMatch(t)
}

func TestTransfer_InsufficientFundsIsAuditedOnce(t *testing.T) {
	api := newTestAPI(t)
	source, destination := api.openAccount(t, 100), api.openAccount(t, 0)

	failure := decode[errorBody](t, api.transfer(t.Context(), source, destination, 101), http.StatusConflict)

	if failure.Error.Code != "INSUFFICIENT_FUNDS" {
		t.Errorf("error code = %q, want INSUFFICIENT_FUNDS", failure.Error.Code)
	}
	api.assertBalance(t, source, 100)
	api.assertBalance(t, destination, 0)
	if got := api.count(t, "SELECT count(*) FROM transfers"); got != 0 {
		t.Errorf("transfers = %d, want 0", got)
	}
	if rejected, failed := api.countTransferEvents(t, "rejected"), api.countTransferEvents(t, "error"); rejected != 1 || failed != 0 {
		t.Errorf("events: %d rejected and %d error, want 1 and 0", rejected, failed)
	}
}

func TestTransfer_InvalidRequests(t *testing.T) {
	api := newTestAPI(t)
	source, destination := api.openAccount(t, 100), api.openAccount(t, 0)
	body := func(source, destination, amount string) string {
		return fmt.Sprintf(`{"source_account_id":%q,"destination_account_id":%q,"amount_cents":%s}`, source, destination, amount)
	}
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
		wantField  any
	}{
		{"malformed json", `{`, http.StatusBadRequest, "MALFORMED_JSON", nil},
		{"source is not a uuid", body("42", destination, "1"), http.StatusUnprocessableEntity, "INVALID_DATA", "source_account_id"},
		{"destination is not a uuid", body(source, "42", "1"), http.StatusUnprocessableEntity, "INVALID_DATA", "destination_account_id"},
		{"same account", body(source, source, "1"), http.StatusUnprocessableEntity, "INVALID_DATA", "destination_account_id"},
		{"zero amount", body(source, destination, "0"), http.StatusUnprocessableEntity, "INVALID_DATA", "amount_cents"},
		{"negative amount", body(source, destination, "-1"), http.StatusUnprocessableEntity, "INVALID_DATA", "amount_cents"},
		{"decimal amount", body(source, destination, "1.5"), http.StatusUnprocessableEntity, "INVALID_DATA", "amount_cents"},
		{"unknown source", body(unknownID, destination, "1"), http.StatusNotFound, "ACCOUNT_NOT_FOUND", nil},
		{"unknown destination", body(source, unknownID, "1"), http.StatusNotFound, "ACCOUNT_NOT_FOUND", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := api.send(t.Context(), http.MethodPost, "/v1/transfers", tt.body, idempotencyKey(uuid.New().String()))

			if got := decode[errorBody](t, response, tt.wantStatus).Error.Code; got != tt.wantCode {
				t.Errorf("error code = %q, want %q", got, tt.wantCode)
			}
			events := api.auditEvents(t, "?request_id="+response.Header().Get("X-Request-ID")).AuditEvents
			if len(events) != 1 || events[0].Result != "rejected" || events[0].Metadata["invalid_field"] != tt.wantField {
				t.Errorf("audit events = %+v, want one rejection with invalid_field %v", events, tt.wantField)
			}
		})
	}
	api.assertBalance(t, source, 100)
	api.assertBalance(t, destination, 0)
}

func TestGetTransfer_Unknown(t *testing.T) {
	api := newTestAPI(t)

	failure := decode[errorBody](t, api.get(t, "/v1/transfers/"+unknownID), http.StatusNotFound)

	if failure.Error.Code != "TRANSFER_NOT_FOUND" {
		t.Errorf("error code = %q, want TRANSFER_NOT_FOUND", failure.Error.Code)
	}
}

func TestTransfer_FailureHalfwayLeavesNoChanges(t *testing.T) {
	tests := []struct {
		name    string
		failure string
	}{
		{"after the debit", "ALTER TABLE movements ADD CONSTRAINT no_credit CHECK (type <> 'transfer_credit')"},
		{"while saving the audit event", "ALTER TABLE audit_events ADD CONSTRAINT no_transfer CHECK (NOT (action = 'transfer.create' AND result = 'success'))"},
		// Falla cuando ya se guardó todo: descubre un evento de éxito escrito fuera de la transacción.
		{"while committing", "CREATE CONSTRAINT TRIGGER fail_commit AFTER INSERT ON transfers DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION reject_row_change()"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newTestAPI(t)
			source, destination := api.openAccount(t, 1000), api.openAccount(t, 0)
			api.execute(t, tt.failure)

			decode[errorBody](t, api.transfer(t.Context(), source, destination, 300), http.StatusInternalServerError)

			api.assertBalance(t, source, 1000)
			api.assertBalance(t, destination, 0)
			if got := api.count(t, "SELECT (SELECT count(*) FROM transfers) + (SELECT count(*) FROM movements WHERE type <> 'initial_deposit')"); got != 0 {
				t.Errorf("transfers and their movements = %d, want 0", got)
			}
			if success, failed := api.countTransferEvents(t, "success"), api.countTransferEvents(t, "error"); success != 0 || failed != 1 {
				t.Errorf("events: %d success and %d error, want 0 and 1", success, failed)
			}
		})
	}
}

func TestTransfer_OnlyTheAvailableBalanceIsSpent(t *testing.T) {
	const transfers = 100
	api := newTestAPI(t)
	// Dos réplicas con su propio pool: un mutex en memoria no podría coordinarlas.
	replicas := []testAPI{api, api.replica(t)}
	source, destination := api.openAccount(t, 100_000), api.openAccount(t, 0)

	outcomes := inParallel(transfers, func(i int) *httptest.ResponseRecorder {
		return replicas[i%len(replicas)].transfer(t.Context(), source, destination, 10_000)
	})

	t.Logf("%d simultaneous transfers: %v", transfers, outcomes)
	if len(outcomes) != 2 || outcomes["201"] != 10 || outcomes[insufficientFunds] != 90 {
		t.Errorf("outcomes = %v, want exactly 10 created and 90 rejected for insufficient funds", outcomes)
	}
	api.assertBalance(t, source, 0)
	api.assertBalance(t, destination, 100_000)
	api.assertMovementsMatch(t)
	if success, rejected := api.countTransferEvents(t, "success"), api.countTransferEvents(t, "rejected"); success != 10 || rejected != 90 {
		t.Errorf("events: %d success and %d rejected, want 10 and 90", success, rejected)
	}
}

func TestTransfer_OppositeDirectionsDoNotDeadlock(t *testing.T) {
	const transfers = 200
	api := newTestAPI(t)
	replicas := []testAPI{api, api.replica(t)}
	first, second := api.openAccount(t, 100_000), api.openAccount(t, 100_000)

	outcomes := inParallel(transfers, func(i int) *httptest.ResponseRecorder {
		source, destination := first, second
		if i%2 == 1 {
			source, destination = second, first
		}
		return replicas[i/2%len(replicas)].transfer(t.Context(), source, destination, 100)
	})

	if len(outcomes) != 1 || outcomes["201"] != transfers {
		t.Errorf("outcomes = %v, want %d created", outcomes, transfers)
	}
	api.assertBalance(t, first, 100_000)
	api.assertBalance(t, second, 100_000)
	api.assertMovementsMatch(t)
	// Un reintento ocultaría un deadlock ya resuelto.
	if got := api.count(t, "SELECT count(*) FROM audit_events WHERE (metadata->>'attempts')::int > 1"); got != 0 {
		t.Errorf("transfers that needed a retry = %d, want 0", got)
	}
}

func lockAccount(t *testing.T, api testAPI, accountID string) (release func()) {
	t.Helper()
	tx, err := api.pool.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatalf("BeginTx() error = %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), "SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE", accountID); err != nil {
		t.Fatalf("locking account: %v", err)
	}
	return func() {
		if err := tx.Rollback(); err != nil {
			t.Errorf("Rollback() error = %v", err)
		}
	}
}

func TestTransfer_ExhaustedRetriesAskToTryLater(t *testing.T) {
	api := newTestAPIWithLimits(t, postgres.Limits{LockTimeout: 50 * time.Millisecond, RequestTimeout: requestTimeout})
	source, destination := api.openAccount(t, 1000), api.openAccount(t, 0)
	release := lockAccount(t, api, source)

	response := api.transfer(t.Context(), source, destination, 300)
	release()

	failure := decode[errorBody](t, response, http.StatusServiceUnavailable)
	if failure.Error.Code != "TEMPORARILY_UNAVAILABLE" || response.Header().Get("Retry-After") == "" {
		t.Errorf("code = %q and Retry-After = %q, want TEMPORARILY_UNAVAILABLE and a value",
			failure.Error.Code, response.Header().Get("Retry-After"))
	}
	api.assertBalance(t, source, 1000)
	events := api.auditEvents(t, "?account_id="+source+"&result=error").AuditEvents
	if len(events) != 1 || events[0].Metadata["attempts"] != 3.0 {
		t.Errorf("error events = %+v, want one with 3 attempts", events)
	}
}

func TestTransfer_RetriesUntilTheLockIsReleased(t *testing.T) {
	const lockTimeout = 300 * time.Millisecond
	api := newTestAPIWithLimits(t, postgres.Limits{LockTimeout: lockTimeout, RequestTimeout: requestTimeout})
	source, destination := api.openAccount(t, 1000), api.openAccount(t, 0)
	release := lockAccount(t, api, source)

	responses := make(chan *httptest.ResponseRecorder)
	go func() { responses <- api.transfer(t.Context(), source, destination, 300) }()
	for api.count(t, "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'") == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	// El primer intento ya agotó su espera, y todavía quedan otros dos.
	time.Sleep(lockTimeout + lockTimeout/3)
	release()

	decode[transferBody](t, <-responses, http.StatusCreated)
	api.assertBalance(t, source, 700)
	events := api.auditEvents(t, "?account_id="+destination+"&result=success").AuditEvents
	if attempts, _ := events[0].Metadata["attempts"].(float64); attempts < 2 {
		t.Errorf("attempts = %v, want at least 2", events[0].Metadata["attempts"])
	}
}

func TestTransfer_TimeoutLeavesNoChangesAndIsAudited(t *testing.T) {
	api := newTestAPI(t)
	source, destination := api.openAccount(t, 1000), api.openAccount(t, 0)
	release := lockAccount(t, api, source)
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()

	response := api.transfer(ctx, source, destination, 300)
	release()

	decode[errorBody](t, response, http.StatusServiceUnavailable)
	api.assertBalance(t, source, 1000)
	if got := api.countTransferEvents(t, "error"); got != 1 {
		t.Errorf("error events = %d, want 1", got)
	}
}
