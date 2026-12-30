package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

type transferRow struct {
	ID                   string `gorm:"primaryKey;default:gen_random_uuid()"`
	SourceAccountID      string
	DestinationAccountID string
	AmountCents          int64
	CreatedAt            time.Time `gorm:"autoCreateTime:false;default:clock_timestamp()"`
}

func (transferRow) TableName() string { return "transfers" }

func (r transferRow) toDomain() domain.Transfer {
	return domain.Transfer{
		ID:                   r.ID,
		SourceAccountID:      r.SourceAccountID,
		DestinationAccountID: r.DestinationAccountID,
		AmountCents:          r.AmountCents,
		CreatedAt:            r.CreatedAt.UTC(),
	}
}

// CreateTransfer mueve el dinero una sola vez por clave, o no cambia nada.
func (s *Store) CreateTransfer(ctx context.Context, idempotencyKey string, transfer domain.Transfer, record domain.AuditRecord) (domain.Transfer, error) {
	return retryConflicts(ctx, func(attempt int) (domain.Transfer, error) {
		record.Metadata.Attempts = attempt
		return s.tryTransfer(ctx, idempotencyKey, transfer, record)
	})
}

func (s *Store) tryTransfer(ctx context.Context, idempotencyKey string, transfer domain.Transfer, record domain.AuditRecord) (domain.Transfer, error) {
	key := operationKey{operation: record.Action, key: idempotencyKey, requestHash: transfer.Fingerprint()}
	var outcome operationOutcome

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := setLockTimeout(tx, s.lockTimeout); err != nil {
			return err
		}

		var isReplay bool
		var err error
		if outcome, isReplay, err = runOnce(tx, key, func() (operationOutcome, error) { return moveMoney(tx, transfer) }); err != nil {
			return err
		}

		record.Metadata.IdempotentReplay = isReplay
		record.ResourceID = outcome.TransferID
		record.ErrorCode = outcome.ErrorCode
		record.Result = domain.ResultSuccess
		if outcome.ErrorCode != "" {
			record.Result = domain.ResultRejected
		}
		return insertAuditRecord(tx, record)
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return domain.Transfer{}, fmt.Errorf("creating transfer: %w", err)
	}
	if outcome.ErrorCode == domain.CodeInsufficientFunds {
		return domain.Transfer{}, domain.ErrInsufficientFunds
	}

	transfer.ID = outcome.TransferID
	transfer.CreatedAt = outcome.CreatedAt
	return transfer, nil
}

// moveMoney trata el saldo insuficiente como un resultado y no como un error, para que se confirme.
func moveMoney(tx *gorm.DB, transfer domain.Transfer) (operationOutcome, error) {
	source, destination, err := lockAccounts(tx, transfer)
	if err != nil {
		return operationOutcome{}, err
	}

	err = transfer.Apply(&source, &destination)
	if errors.Is(err, domain.ErrInsufficientFunds) {
		return operationOutcome{ErrorCode: domain.CodeInsufficientFunds}, nil
	}
	if err != nil {
		return operationOutcome{}, err
	}

	created, err := insertTransfer(tx, transfer)
	if err != nil {
		return operationOutcome{}, err
	}
	if err := saveBalances(tx, source, destination); err != nil {
		return operationOutcome{}, err
	}
	return operationOutcome{TransferID: created.ID, CreatedAt: created.CreatedAt}, nil
}

func lockAccounts(tx *gorm.DB, transfer domain.Transfer) (source, destination domain.Account, err error) {
	var rows []accountRow
	if err := selectAccountsForUpdate(tx, transfer.SourceAccountID, transfer.DestinationAccountID).Find(&rows).Error; err != nil {
		return source, destination, fmt.Errorf("locking accounts: %w", err)
	}
	if len(rows) != 2 {
		return source, destination, domain.ErrAccountNotFound
	}

	if rows[0].ID == transfer.SourceAccountID {
		return rows[0].toDomain(), rows[1].toDomain(), nil
	}
	return rows[1].toDomain(), rows[0].toDomain(), nil
}

// selectAccountsForUpdate bloquea siempre por ID ascendente: así, dos transferencias
// cruzadas compiten por la misma cuenta primero y ninguna espera a la otra en círculo.
func selectAccountsForUpdate(tx *gorm.DB, ids ...string) *gorm.DB {
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id IN ?", ids).Order("id")
}

// insertTransfer guarda la transferencia y los dos movimientos que la explican.
func insertTransfer(tx *gorm.DB, transfer domain.Transfer) (domain.Transfer, error) {
	row := transferRow{
		SourceAccountID:      transfer.SourceAccountID,
		DestinationAccountID: transfer.DestinationAccountID,
		AmountCents:          transfer.AmountCents,
	}
	if err := tx.Create(&row).Error; err != nil {
		return domain.Transfer{}, fmt.Errorf("inserting transfer: %w", err)
	}

	movements := []movementRow{
		{AccountID: row.SourceAccountID, TransferID: &row.ID, Type: domain.MovementTransferDebit, AmountCents: -row.AmountCents},
		{AccountID: row.DestinationAccountID, TransferID: &row.ID, Type: domain.MovementTransferCredit, AmountCents: row.AmountCents},
	}
	if err := tx.Create(&movements).Error; err != nil {
		return domain.Transfer{}, fmt.Errorf("inserting movements: %w", err)
	}
	return row.toDomain(), nil
}

func saveBalances(tx *gorm.DB, accounts ...domain.Account) error {
	for _, account := range accounts {
		// Updates con un struct ignoraría un saldo de cero.
		result := tx.Model(&accountRow{}).Where("id = ?", account.ID).Update("balance_cents", account.BalanceCents)
		if result.Error != nil {
			return fmt.Errorf("updating balance: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("updating balance: %d rows changed, want 1", result.RowsAffected)
		}
	}
	return nil
}

// Transfer devuelve una transferencia o domain.ErrTransferNotFound.
func (s *Store) Transfer(ctx context.Context, id string) (domain.Transfer, error) {
	var row transferRow
	err := s.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Transfer{}, domain.ErrTransferNotFound
	}
	if err != nil {
		return domain.Transfer{}, fmt.Errorf("querying transfer: %w", err)
	}
	return row.toDomain(), nil
}
