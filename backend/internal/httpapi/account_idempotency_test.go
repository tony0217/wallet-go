package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"
)

func (a testAPI) createAccountWithKey(t *testing.T, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	return a.send(t.Context(), http.MethodPost, "/v1/accounts", body, idempotencyKey(key))
}

func TestAccountIdempotency_SimultaneousRequestsCreateOneAccount(t *testing.T) {
	const requests = 50
	api := newTestAPI(t)
	replicas := []testAPI{api, api.replica(t)}
	key := uuid.New().String()

	bodies := make([]string, requests)
	outcomes := inParallel(requests, func(i int) *httptest.ResponseRecorder {
		response := replicas[i%len(replicas)].createAccountWithKey(t, key, validAccount)
		bodies[i] = response.Body.String()
		return response
	})

	accounts := api.count(t, "SELECT count(*) FROM accounts")
	deposits := api.count(t, "SELECT count(*) FROM movements")
	t.Logf("%d simultaneous requests with the same key: %v, %d account and %d deposit saved", requests, outcomes, accounts, deposits)
	if len(outcomes) != 1 || outcomes["201"] != requests {
		t.Fatalf("outcomes = %v, want %d created", outcomes, requests)
	}
	for _, body := range bodies {
		if body != bodies[0] {
			t.Fatalf("responses differ: %s and %s", body, bodies[0])
		}
	}
	if accounts != 1 || deposits != 1 {
		t.Errorf("accounts = %d and deposits = %d, want 1 and 1", accounts, deposits)
	}
	api.assertMovementsMatch(t)
	replays := api.count(t, "SELECT count(*) FROM audit_events WHERE metadata->>'idempotent_replay' = 'true'")
	if events := api.count(t, "SELECT count(*) FROM audit_events"); events != requests || replays != requests-1 {
		t.Errorf("events = %d with %d replays, want %d with %d", events, replays, requests, requests-1)
	}
}

func TestAccountIdempotency_ReplayReturnsTheOriginalAccount(t *testing.T) {
	api := newTestAPI(t)
	key := uuid.New().String()
	first := api.createAccountWithKey(t, key, `{"name":"Ana","initial_balance_cents":100}`)
	created := decode[accountBody](t, first, http.StatusCreated)
	decode[transferBody](t, api.transfer(t.Context(), created.ID, api.openAccount(t, 0), 40), http.StatusCreated)

	// Otro orden y espacios, pero los mismos datos.
	second := api.createAccountWithKey(t, key, `{ "initial_balance_cents": 100, "name": " Ana " }`)

	if second.Code != http.StatusCreated || second.Body.String() != first.Body.String() {
		t.Errorf("replay = %d %s, want %d %s", second.Code, second.Body, first.Code, first.Body)
	}
	api.assertReplay(t, second, "success")
	api.assertBalance(t, created.ID, 60)
}

func TestAccountIdempotency_KeyWithDifferentDataIsRejected(t *testing.T) {
	api := newTestAPI(t)
	key := uuid.New().String()
	decode[accountBody](t, api.createAccountWithKey(t, key, validAccount), http.StatusCreated)

	for name, body := range map[string]string{
		"name":    `{"name":"Luis","initial_balance_cents":100}`,
		"balance": `{"name":"Ana","initial_balance_cents":101}`,
	} {
		t.Run(name, func(t *testing.T) {
			response := api.createAccountWithKey(t, key, body)
			if got := decode[errorBody](t, response, http.StatusUnprocessableEntity).Error.Code; got != "IDEMPOTENCY_KEY_REUSED" {
				t.Errorf("error code = %q, want IDEMPOTENCY_KEY_REUSED", got)
			}
		})
	}
	if got := api.count(t, "SELECT count(*) FROM accounts"); got != 1 {
		t.Errorf("accounts = %d, want 1", got)
	}
}

func TestIdempotency_SameKeyInAnotherOperationDoesNotCollide(t *testing.T) {
	api := newTestAPI(t)
	key := uuid.New().String()
	source := decode[accountBody](t, api.createAccountWithKey(t, key, validAccount), http.StatusCreated).ID
	destination := api.openAccount(t, 0)

	first := decode[transferBody](t, api.transferWithKey(t.Context(), key, source, destination, 30), http.StatusCreated)
	replay := decode[transferBody](t, api.transferWithKey(t.Context(), key, source, destination, 30), http.StatusCreated)

	if replay != first {
		t.Errorf("replay = %+v, want %+v", replay, first)
	}
	api.assertBalance(t, source, 70)
	again := decode[accountBody](t, api.createAccountWithKey(t, key, validAccount), http.StatusCreated)
	if again.ID != source {
		t.Errorf("account = %s, want the original %s", again.ID, source)
	}
}

func TestAccountIdempotency_KeyIsRequired(t *testing.T) {
	api := newTestAPI(t)

	for name, header := range map[string]http.Header{"missing": nil, "not a uuid": idempotencyKey("abc")} {
		t.Run(name, func(t *testing.T) {
			response := api.send(t.Context(), http.MethodPost, "/v1/accounts", validAccount, header)
			if got := decode[errorBody](t, response, http.StatusBadRequest).Error.Code; got != "IDEMPOTENCY_KEY_REQUIRED" {
				t.Errorf("error code = %q, want IDEMPOTENCY_KEY_REQUIRED", got)
			}
		})
	}
	if got := api.count(t, "SELECT count(*) FROM accounts"); got != 0 {
		t.Errorf("accounts = %d, want 0", got)
	}
}

// Rompe el último paso, el evento: si algo se hubiera confirmado antes, quedaría a la vista.
func TestAccountIdempotency_FailureSavesNothingAndKeepsTheKeyUsable(t *testing.T) {
	api := newTestAPI(t)
	key := uuid.New().String()
	api.execute(t, "ALTER TABLE audit_events ADD CONSTRAINT no_success CHECK (result <> 'success')")

	decode[errorBody](t, api.createAccountWithKey(t, key, validAccount), http.StatusInternalServerError)

	for _, table := range []string{"accounts", "movements", "idempotency_keys"} {
		if got := api.count(t, "SELECT count(*) FROM "+table); got != 0 {
			t.Errorf("%s = %d after the failure, want 0", table, got)
		}
	}

	api.execute(t, "ALTER TABLE audit_events DROP CONSTRAINT no_success")
	decode[accountBody](t, api.createAccountWithKey(t, key, validAccount), http.StatusCreated)
	if got := api.count(t, "SELECT count(*) FROM accounts"); got != 1 {
		t.Errorf("accounts = %d, want 1", got)
	}
}
