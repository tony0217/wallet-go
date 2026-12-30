package httpapi

import (
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/tony0217/wallet-go/backend/internal/domain"
	"github.com/tony0217/wallet-go/backend/internal/service"
)

type createTransferRequest struct {
	SourceAccountID      string `json:"source_account_id"`
	DestinationAccountID string `json:"destination_account_id"`
	AmountCents          int64  `json:"amount_cents"`
}

type transferResponse struct {
	ID                   string    `json:"id"`
	SourceAccountID      string    `json:"source_account_id"`
	DestinationAccountID string    `json:"destination_account_id"`
	AmountCents          int64     `json:"amount_cents"`
	CreatedAt            time.Time `json:"created_at"`
}

func (a *api) createTransfer(w http.ResponseWriter, r *http.Request) {
	request, err := readTransferRequest(w, r)
	if err != nil {
		a.failTransfer(w, r, service.TransferRequest{}, err)
		return
	}

	transfer, err := a.Transfers.Create(r.Context(), originFrom(r.Context()), request)
	if err != nil {
		a.failTransfer(w, r, request, err)
		return
	}
	a.writeJSON(w, r, http.StatusCreated, transferResponse(transfer))
}

// readTransferRequest devuelve los ID ya normalizados, o un error y ningún dato.
func readTransferRequest(w http.ResponseWriter, r *http.Request) (service.TransferRequest, error) {
	key, err := uuid.Parse(r.Header.Get("Idempotency-Key"))
	if err != nil {
		return service.TransferRequest{}, errIdempotencyKeyRequired
	}
	var body createTransferRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return service.TransferRequest{}, err
	}
	source, err := parseUUID("source_account_id", body.SourceAccountID)
	if err != nil {
		return service.TransferRequest{}, err
	}
	destination, err := parseUUID("destination_account_id", body.DestinationAccountID)
	if err != nil {
		return service.TransferRequest{}, err
	}
	return service.TransferRequest{
		IdempotencyKey:       key.String(),
		SourceAccountID:      source,
		DestinationAccountID: destination,
		AmountCents:          body.AmountCents,
	}, nil
}

func (a *api) failTransfer(w http.ResponseWriter, r *http.Request, request service.TransferRequest, err error) {
	failure := toAPIError(err)
	// El rechazo por saldo ya se guardó en la transacción que lo decidió.
	if !errors.Is(err, domain.ErrInsufficientFunds) {
		metadata := domain.AuditMetadata{
			SourceAccountID:      request.SourceAccountID,
			DestinationAccountID: request.DestinationAccountID,
			AmountCents:          request.AmountCents,
		}
		if exhausted, ok := errors.AsType[*domain.RetriesExhaustedError](err); ok {
			metadata.Attempts = exhausted.Attempts
		}
		a.recordFailure(r, domain.ActionCreateTransfer, domain.ResourceTransfer, metadata, failure)
	}
	a.fail(w, r, failure)
}

func (a *api) getTransfer(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID("id", r.PathValue("id"))
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}

	transfer, err := a.Transfers.Get(r.Context(), id)
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}
	a.writeJSON(w, r, http.StatusOK, transferResponse(transfer))
}
