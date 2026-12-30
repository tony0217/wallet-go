// Package service coordina los casos de uso.
package service

import (
	"context"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

type accountStore interface {
	// CreateAccount guarda la cuenta, su depósito inicial, la clave y el evento, o nada. Si la clave ya
	// se usó con los mismos datos, devuelve la cuenta original; con otros, domain.ErrIdempotencyKeyReused.
	CreateAccount(ctx context.Context, idempotencyKey string, account domain.Account, record domain.AuditRecord) (domain.Account, error)
	Account(ctx context.Context, id string) (domain.Account, error)
	Accounts(ctx context.Context) ([]domain.Account, error)
	Movements(ctx context.Context, accountID string, page domain.PageRequest) (domain.Page[domain.Movement], error)
}

// Accounts reúne los casos de uso de las cuentas.
type Accounts struct {
	store accountStore
}

// NewAccounts crea el servicio de cuentas.
func NewAccounts(store accountStore) *Accounts {
	return &Accounts{store: store}
}

// Create abre una cuenta. Audita el éxito; los fallos los registra Audit.RecordFailure.
func (s *Accounts) Create(ctx context.Context, origin domain.Origin, idempotencyKey, name string, initialBalanceCents int64) (domain.Account, error) {
	account, err := domain.NewAccount(name, initialBalanceCents)
	if err != nil {
		return domain.Account{}, err
	}

	return s.store.CreateAccount(ctx, idempotencyKey, account, domain.AuditRecord{
		Origin:       origin,
		Action:       domain.ActionCreateAccount,
		ResourceType: domain.ResourceAccount,
		Result:       domain.ResultSuccess,
		Metadata:     domain.AuditMetadata{InitialBalanceCents: &initialBalanceCents},
	})
}

// Get devuelve una cuenta o ErrAccountNotFound.
func (s *Accounts) Get(ctx context.Context, id string) (domain.Account, error) {
	return s.store.Account(ctx, id)
}

// List devuelve todas las cuentas, de la más vieja a la más nueva.
func (s *Accounts) List(ctx context.Context) ([]domain.Account, error) {
	return s.store.Accounts(ctx)
}

// Movements devuelve el historial de una cuenta o ErrAccountNotFound.
func (s *Accounts) Movements(ctx context.Context, accountID string, page domain.PageRequest) (domain.Page[domain.Movement], error) {
	// Sin esta consulta, una cuenta inexistente parecería una cuenta sin movimientos.
	if _, err := s.store.Account(ctx, accountID); err != nil {
		return domain.Page[domain.Movement]{}, err
	}
	return s.store.Movements(ctx, accountID, page)
}
