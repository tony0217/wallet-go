package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

type accountRow struct {
	ID           string `gorm:"primaryKey;default:gen_random_uuid()"`
	Name         string
	BalanceCents int64
	CreatedAt    time.Time `gorm:"autoCreateTime:false;default:now()"`
}

func (accountRow) TableName() string { return "accounts" }

func (r accountRow) toDomain() domain.Account {
	return domain.Account{
		ID:           r.ID,
		Name:         r.Name,
		BalanceCents: r.BalanceCents,
		CreatedAt:    r.CreatedAt.UTC(),
	}
}

type movementRow struct {
	ID          int64 `gorm:"primaryKey"`
	AccountID   string
	TransferID  *string
	Transfer    *transferRow `gorm:"foreignKey:TransferID"`
	Type        domain.MovementType
	AmountCents int64
	CreatedAt   time.Time `gorm:"autoCreateTime:false;default:clock_timestamp()"`
}

func (movementRow) TableName() string { return "movements" }

func (r movementRow) toDomain() domain.Movement {
	return domain.Movement{
		CounterpartyAccountID: r.counterparty(),
		ID:                    r.ID,
		Type:                  r.Type,
		AmountCents:           r.AmountCents,
		TransferID:            emptyIfNull(r.TransferID),
		CreatedAt:             r.CreatedAt.UTC(),
	}
}

func (r movementRow) counterparty() string {
	switch {
	case r.Transfer == nil:
		return ""
	case r.Transfer.SourceAccountID == r.AccountID:
		return r.Transfer.DestinationAccountID
	default:
		return r.Transfer.SourceAccountID
	}
}

// CreateAccount guarda la cuenta, su depósito inicial, la clave y el evento en una transacción.
func (s *Store) CreateAccount(ctx context.Context, idempotencyKey string, account domain.Account, record domain.AuditRecord) (domain.Account, error) {
	// Dos peticiones con la misma clave se esperan entre sí, así que también pueden agotar la espera.
	return retryConflicts(ctx, func(int) (domain.Account, error) {
		return s.tryCreateAccount(ctx, idempotencyKey, account, record)
	})
}

func (s *Store) tryCreateAccount(ctx context.Context, idempotencyKey string, account domain.Account, record domain.AuditRecord) (domain.Account, error) {
	key := operationKey{operation: record.Action, key: idempotencyKey, requestHash: account.Fingerprint()}
	var outcome operationOutcome

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := setLockTimeout(tx, s.lockTimeout); err != nil {
			return err
		}

		var isReplay bool
		var err error
		if outcome, isReplay, err = runOnce(tx, key, func() (operationOutcome, error) { return insertAccount(tx, account) }); err != nil {
			return err
		}

		record.Metadata.IdempotentReplay = isReplay
		record.ResourceID = outcome.AccountID
		return insertAuditRecord(tx, record)
	})
	if err != nil {
		return domain.Account{}, fmt.Errorf("creating account: %w", err)
	}

	// Una repetida devuelve la cuenta como se creó, aunque su saldo ya haya cambiado.
	account.ID = outcome.AccountID
	account.CreatedAt = outcome.CreatedAt
	return account, nil
}

// insertAccount guarda la cuenta y el movimiento que explica su saldo inicial.
func insertAccount(tx *gorm.DB, account domain.Account) (operationOutcome, error) {
	row := accountRow{Name: account.Name, BalanceCents: account.BalanceCents}
	if err := tx.Create(&row).Error; err != nil {
		return operationOutcome{}, fmt.Errorf("inserting account: %w", err)
	}

	if row.BalanceCents > 0 {
		deposit := movementRow{
			AccountID:   row.ID,
			Type:        domain.MovementInitialDeposit,
			AmountCents: row.BalanceCents,
		}
		if err := tx.Create(&deposit).Error; err != nil {
			return operationOutcome{}, fmt.Errorf("inserting initial deposit: %w", err)
		}
	}
	return operationOutcome{AccountID: row.ID, CreatedAt: row.CreatedAt.UTC()}, nil
}

// Account devuelve una cuenta o domain.ErrAccountNotFound.
func (s *Store) Account(ctx context.Context, id string) (domain.Account, error) {
	var row accountRow
	err := s.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, fmt.Errorf("querying account: %w", err)
	}
	return row.toDomain(), nil
}

// Accounts devuelve todas las cuentas, de la más vieja a la más nueva.
func (s *Store) Accounts(ctx context.Context) ([]domain.Account, error) {
	var rows []accountRow
	if err := s.db.WithContext(ctx).Order("created_at, id").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("querying accounts: %w", err)
	}

	accounts := make([]domain.Account, 0, len(rows))
	for _, row := range rows {
		accounts = append(accounts, row.toDomain())
	}
	return accounts, nil
}

// Movements devuelve una página del historial de una cuenta.
func (s *Store) Movements(ctx context.Context, accountID string, page domain.PageRequest) (domain.Page[domain.Movement], error) {
	var rows []movementRow
	// Preload trae las transferencias de la página en una sola consulta, no una por movimiento.
	query := s.db.WithContext(ctx).Preload("Transfer").Where("account_id = ?", accountID)
	if err := newestFirst(query, page).Find(&rows).Error; err != nil {
		return domain.Page[domain.Movement]{}, fmt.Errorf("querying movements: %w", err)
	}
	return toPage(rows, page.Limit, movementRow.toDomain, func(r movementRow) int64 { return r.ID }), nil
}
