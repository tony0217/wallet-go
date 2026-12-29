package httpapi_test

import (
	"fmt"
	"net/http"
	"testing"
)

const unknownID = "11111111-1111-4111-8111-111111111111"

func TestCreateAccount_SavesBalanceMovementAndAuditEvent(t *testing.T) {
	api := newTestAPI(t)

	response := api.createAccount(t, `{"name":"Ana","initial_balance_cents":100000}`)

	created := decode[accountBody](t, response, http.StatusCreated)
	if created.Name != "Ana" || created.BalanceCents != 100_000 || created.CreatedAt.IsZero() {
		t.Errorf("created account = %+v", created)
	}

	stored := decode[accountBody](t, api.get(t, "/v1/accounts/"+created.ID), http.StatusOK)
	if stored != created {
		t.Errorf("stored account = %+v, want %+v", stored, created)
	}

	history := decode[movementsBody](t, api.get(t, "/v1/accounts/"+created.ID+"/movements"), http.StatusOK)
	if len(history.Movements) != 1 || history.Movements[0].Type != "initial_deposit" || history.Movements[0].AmountCents != 100_000 {
		t.Errorf("movements = %+v, want one initial_deposit of 100000", history.Movements)
	}

	events := api.auditEvents(t, "").AuditEvents
	if len(events) != 1 {
		t.Fatalf("audit events = %d, want 1", len(events))
	}
	event := events[0]
	if event.Action != "account.create" || event.Result != "success" || event.ResourceID == nil || *event.ResourceID != created.ID {
		t.Errorf("audit event = %+v, want a success for account %s", event, created.ID)
	}
	if want := response.Header().Get("X-Request-ID"); event.RequestID != want {
		t.Errorf("audit request_id = %q, want the X-Request-ID header %q", event.RequestID, want)
	}
	if len(event.Metadata) != 1 || event.Metadata["initial_balance_cents"] != float64(100_000) {
		t.Errorf("metadata = %v, want only initial_balance_cents", event.Metadata)
	}
}

func TestCreateAccount_WithoutBalanceHasNoMovements(t *testing.T) {
	api := newTestAPI(t)

	created := decode[accountBody](t, api.createAccount(t, `{"name":"Ana","initial_balance_cents":0}`), http.StatusCreated)

	history := decode[movementsBody](t, api.get(t, "/v1/accounts/"+created.ID+"/movements"), http.StatusOK)
	if history.Movements == nil || len(history.Movements) != 0 {
		t.Errorf("movements = %v, want an empty list", history.Movements)
	}
}

func TestCreateAccount_InvalidRequestIsRejectedAndAudited(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
		wantField  string
	}{
		{"malformed json", `{"name":`, http.StatusBadRequest, "MALFORMED_JSON", ""},
		{"empty body", ``, http.StatusBadRequest, "MALFORMED_JSON", ""},
		{"two json values", `{"name":"Ana","initial_balance_cents":1}{}`, http.StatusBadRequest, "MALFORMED_JSON", ""},
		{"unknown field", `{"name":"Ana","initial_balance_cents":1,"password":"x"}`, http.StatusBadRequest, "MALFORMED_JSON", ""},
		{"missing name", `{"initial_balance_cents":1}`, http.StatusUnprocessableEntity, "INVALID_DATA", "name"},
		{"missing balance", `{"name":"Ana"}`, http.StatusUnprocessableEntity, "INVALID_DATA", "initial_balance_cents"},
		{"negative balance", `{"name":"Ana","initial_balance_cents":-1}`, http.StatusUnprocessableEntity, "INVALID_DATA", "initial_balance_cents"},
		{"decimal balance", `{"name":"Ana","initial_balance_cents":10.5}`, http.StatusUnprocessableEntity, "INVALID_DATA", "initial_balance_cents"},
		{"balance larger than int64", `{"name":"Ana","initial_balance_cents":9223372036854775808}`, http.StatusUnprocessableEntity, "INVALID_DATA", "initial_balance_cents"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newTestAPI(t)

			failure := decode[errorBody](t, api.createAccount(t, tt.body), tt.wantStatus)

			if failure.Error.Code != tt.wantCode {
				t.Errorf("error code = %q, want %q", failure.Error.Code, tt.wantCode)
			}
			if got := api.count(t, "SELECT count(*) FROM accounts"); got != 0 {
				t.Errorf("accounts = %d, want 0", got)
			}
			events := api.auditEvents(t, "").AuditEvents
			if len(events) != 1 {
				t.Fatalf("audit events = %d, want 1", len(events))
			}
			event := events[0]
			if event.Result != "rejected" || event.ErrorCode == nil || *event.ErrorCode != tt.wantCode {
				t.Errorf("audit event = %+v, want rejected with %s", event, tt.wantCode)
			}
			field, hasField := event.Metadata["invalid_field"]
			if hasField != (tt.wantField != "") || (hasField && field != tt.wantField) {
				t.Errorf("metadata = %v, want invalid_field %q", event.Metadata, tt.wantField)
			}
		})
	}
}

func TestListAccounts(t *testing.T) {
	type listBody struct {
		Accounts []accountBody `json:"accounts"`
	}
	api := newTestAPI(t)

	if got := decode[listBody](t, api.get(t, "/v1/accounts"), http.StatusOK); got.Accounts == nil || len(got.Accounts) != 0 {
		t.Errorf("accounts = %v, want an empty list", got.Accounts)
	}

	first := decode[accountBody](t, api.createAccount(t, `{"name":"Ana","initial_balance_cents":1}`), http.StatusCreated)
	second := decode[accountBody](t, api.createAccount(t, `{"name":"Luis","initial_balance_cents":2}`), http.StatusCreated)

	got := decode[listBody](t, api.get(t, "/v1/accounts"), http.StatusOK).Accounts
	if len(got) != 2 || got[0] != first || got[1] != second {
		t.Errorf("accounts = %+v, want %+v and %+v", got, first, second)
	}
}

func TestReadAccount_Failures(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantCode   string
	}{
		{"unknown account", "/v1/accounts/" + unknownID, http.StatusNotFound, "ACCOUNT_NOT_FOUND"},
		{"id is not a uuid", "/v1/accounts/42", http.StatusUnprocessableEntity, "INVALID_DATA"},
		{"movements of unknown account", "/v1/accounts/" + unknownID + "/movements", http.StatusNotFound, "ACCOUNT_NOT_FOUND"},
		{"limit is zero", "/v1/accounts/" + unknownID + "/movements?limit=0", http.StatusUnprocessableEntity, "INVALID_DATA"},
		{"limit is too large", "/v1/accounts/" + unknownID + "/movements?limit=101", http.StatusUnprocessableEntity, "INVALID_DATA"},
		{"cursor is not a number", "/v1/accounts/" + unknownID + "/movements?cursor=abc", http.StatusUnprocessableEntity, "INVALID_DATA"},
	}

	api := newTestAPI(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			failure := decode[errorBody](t, api.get(t, tt.path), tt.wantStatus)
			if failure.Error.Code != tt.wantCode {
				t.Errorf("error code = %q, want %q", failure.Error.Code, tt.wantCode)
			}
		})
	}

	if got := api.count(t, "SELECT count(*) FROM audit_events"); got != 0 {
		t.Errorf("audit events = %d, want 0: reads are not audited", got)
	}
}

func TestMovements_PagesFromNewestWithoutGapsOrRepeats(t *testing.T) {
	api := newTestAPI(t)
	created := decode[accountBody](t, api.createAccount(t, `{"name":"Ana","initial_balance_cents":1}`), http.StatusCreated)
	api.execute(t, `INSERT INTO movements (account_id, type, amount_cents)
		SELECT $1, 'initial_deposit', n FROM generate_series(2, 5) n ORDER BY n`, created.ID)

	var amounts []int64
	pages := 0
	path := "/v1/accounts/" + created.ID + "/movements?limit=2"
	for next := path; next != ""; pages++ {
		page := decode[movementsBody](t, api.get(t, next), http.StatusOK)
		for _, movement := range page.Movements {
			amounts = append(amounts, movement.AmountCents)
		}
		next = ""
		if page.NextCursor != nil {
			next = fmt.Sprintf("%s&cursor=%d", path, *page.NextCursor)
		}
	}

	if got, want := fmt.Sprint(amounts), "[5 4 3 2 1]"; got != want {
		t.Errorf("amounts = %s, want %s", got, want)
	}
	if pages != 3 {
		t.Errorf("pages = %d, want 3", pages)
	}
}
