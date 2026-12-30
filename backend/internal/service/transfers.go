package service

import (
	"context"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

type transferStore interface {
	// CreateTransfer mueve el dinero y guarda el evento, o no cambia nada. Con saldo
	// insuficiente guarda el rechazo y devuelve domain.ErrInsufficientFunds.
	CreateTransfer(ctx context.Context, transfer domain.Transfer, record domain.AuditRecord) (domain.Transfer, error)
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

// Create transfiere dinero. Audita el éxito y el saldo insuficiente; los demás fallos los registra Audit.RecordFailure.
func (s *Transfers) Create(ctx context.Context, origin domain.Origin, sourceAccountID, destinationAccountID string, amountCents int64) (domain.Transfer, error) {
	transfer, err := domain.NewTransfer(sourceAccountID, destinationAccountID, amountCents)
	if err != nil {
		return domain.Transfer{}, err
	}

	return s.store.CreateTransfer(ctx, transfer, domain.AuditRecord{
		Origin:       origin,
		Action:       domain.ActionCreateTransfer,
		ResourceType: domain.ResourceTransfer,
		Metadata: domain.AuditMetadata{
			SourceAccountID:      sourceAccountID,
			DestinationAccountID: destinationAccountID,
			AmountCents:          amountCents,
		},
	})
}

// Get devuelve una transferencia o ErrTransferNotFound.
func (s *Transfers) Get(ctx context.Context, id string) (domain.Transfer, error) {
	return s.store.Transfer(ctx, id)
}
