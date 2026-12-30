package httpapi

import (
	"net/http"
	"time"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

type createAccountRequest struct {
	Name string `json:"name"`
	// Es un puntero para distinguir un saldo de cero de uno que no se envió.
	InitialBalanceCents *int64 `json:"initial_balance_cents"`
}

type accountResponse struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	BalanceCents int64     `json:"balance_cents"`
	CreatedAt    time.Time `json:"created_at"`
}

func toAccountResponse(account domain.Account) accountResponse {
	return accountResponse{
		ID:           account.ID,
		Name:         account.Name,
		BalanceCents: account.BalanceCents,
		CreatedAt:    account.CreatedAt,
	}
}

type accountsResponse struct {
	Accounts []accountResponse `json:"accounts"`
}

type movementResponse struct {
	ID                    int64               `json:"id"`
	Type                  domain.MovementType `json:"type"`
	AmountCents           int64               `json:"amount_cents"`
	TransferID            *string             `json:"transfer_id"`
	CounterpartyAccountID *string             `json:"counterparty_account_id"`
	CreatedAt             time.Time           `json:"created_at"`
}

type movementsResponse struct {
	Movements  []movementResponse `json:"movements"`
	NextCursor *int64             `json:"next_cursor"`
}

func (a *api) createAccount(w http.ResponseWriter, r *http.Request) {
	account, err := a.openAccount(w, r)
	if err != nil {
		failure := toAPIError(err)
		a.recordFailure(r, domain.ActionCreateAccount, domain.ResourceAccount, domain.AuditMetadata{}, failure)
		a.fail(w, r, failure)
		return
	}
	a.writeJSON(w, r, http.StatusCreated, toAccountResponse(account))
}

func (a *api) openAccount(w http.ResponseWriter, r *http.Request) (domain.Account, error) {
	key, err := readIdempotencyKey(r)
	if err != nil {
		return domain.Account{}, err
	}
	var body createAccountRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return domain.Account{}, err
	}
	if body.InitialBalanceCents == nil {
		return domain.Account{}, &domain.ValidationError{Field: "initial_balance_cents", Message: "El saldo inicial es obligatorio"}
	}
	return a.Accounts.Create(r.Context(), originFrom(r.Context()), key, body.Name, *body.InitialBalanceCents)
}

func (a *api) listAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := a.Accounts.List(r.Context())
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}

	response := accountsResponse{Accounts: make([]accountResponse, 0, len(accounts))}
	for _, account := range accounts {
		response.Accounts = append(response.Accounts, toAccountResponse(account))
	}
	a.writeJSON(w, r, http.StatusOK, response)
}

func (a *api) getAccount(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID("id", r.PathValue("id"))
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}

	account, err := a.Accounts.Get(r.Context(), id)
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}
	a.writeJSON(w, r, http.StatusOK, toAccountResponse(account))
}

func (a *api) listMovements(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID("id", r.PathValue("id"))
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}
	pageRequest, err := parsePage(r.URL.Query())
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}

	page, err := a.Accounts.Movements(r.Context(), id, pageRequest)
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}

	response := movementsResponse{
		Movements:  make([]movementResponse, 0, len(page.Items)),
		NextCursor: nullIfZero(page.NextCursor),
	}
	for _, movement := range page.Items {
		response.Movements = append(response.Movements, movementResponse{
			ID:                    movement.ID,
			Type:                  movement.Type,
			AmountCents:           movement.AmountCents,
			TransferID:            nullIfZero(movement.TransferID),
			CounterpartyAccountID: nullIfZero(movement.CounterpartyAccountID),
			CreatedAt:             movement.CreatedAt,
		})
	}
	a.writeJSON(w, r, http.StatusOK, response)
}
