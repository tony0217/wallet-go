package service

import (
	"context"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

type transferStore interface {
	// CreateTransfer mueve el dinero y guarda la clave y el evento, o no cambia nada. Con saldo
	// insuficiente guarda el rechazo y devuelve domain.ErrInsufficientFunds. Si la clave ya se
	// usó con los mismos datos, repite el resultado; con otros, domain.ErrIdempotencyKeyReused.
	CreateTransfer(ctx context.Context, idempotencyKey string, transfer domain.Transfer, record domain.AuditRecord) (domain.Transfer, error)
	Transfer(ctx context.Context, id string) (domain.Transfer, error)
}

// Transfers reúne los casos de uso de las transferencias.
type Transfers struct {
	store transferStore
}

// NewTransfers crea el servicio de transferencias.
func NewTransfers(store transferStore) *Transfers {
	return &Transfers{store: store}
}

// TransferRequest son los datos que envía quien pide la transferencia.
type TransferRequest struct {
	IdempotencyKey       string
	SourceAccountID      string
	DestinationAccountID string
	AmountCents          int64
}

// Create transfiere dinero. Audita el éxito y el saldo insuficiente; los demás fallos los registra Audit.RecordFailure.
func (s *Transfers) Create(ctx context.Context, origin domain.Origin, request TransferRequest) (domain.Transfer, error) {
	transfer, err := domain.NewTransfer(request.SourceAccountID, request.DestinationAccountID, request.AmountCents)
	if err != nil {
		return domain.Transfer{}, err
	}

	return s.store.CreateTransfer(ctx, request.IdempotencyKey, transfer, domain.AuditRecord{
		Origin:       origin,
		Action:       domain.ActionCreateTransfer,
		ResourceType: domain.ResourceTransfer,
		Metadata: domain.AuditMetadata{
			SourceAccountID:      transfer.SourceAccountID,
			DestinationAccountID: transfer.DestinationAccountID,
			AmountCents:          transfer.AmountCents,
		},
	})
}

// Get devuelve una transferencia o ErrTransferNotFound.
func (s *Transfers) Get(ctx context.Context, id string) (domain.Transfer, error) {
	return s.store.Transfer(ctx, id)
}
