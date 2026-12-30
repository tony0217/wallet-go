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

// CreateTransfer repite la transacción completa si choca con otra por los bloqueos.
func (s *Store) CreateTransfer(ctx context.Context, transfer domain.Transfer, record domain.AuditRecord) (domain.Transfer, error) {
	for attempt := 1; ; attempt++ {
		record.Metadata.Attempts = attempt

		created, err := s.tryTransfer(ctx, transfer, record)
		if !isRetryable(err) {
			return created, err
		}
		if attempt == maxAttempts {
			return domain.Transfer{}, &domain.RetriesExhaustedError{Attempts: attempt, Err: err}
		}
		if err := pauseBeforeRetry(ctx, attempt); err != nil {
			return domain.Transfer{}, err
		}
	}
}

func (s *Store) tryTransfer(ctx context.Context, transfer domain.Transfer, record domain.AuditRecord) (domain.Transfer, error) {
	var created domain.Transfer
	hasFunds := true

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		source, destination, err := s.lockAccounts(tx, transfer)
		if err != nil {
			return err
		}

		err = transfer.Apply(&source, &destination)
		if errors.Is(err, domain.ErrInsufficientFunds) {
			// Es un resultado de negocio: se confirma el rechazo sin mover dinero.
			hasFunds = false
			record.Result = domain.ResultRejected
			record.ErrorCode = domain.CodeInsufficientFunds
			return insertAuditRecord(tx, record)
		}
		if err != nil {
			return err
		}

		if created, err = insertTransfer(tx, transfer); err != nil {
			return err
		}
		if err := saveBalances(tx, source, destination); err != nil {
			return err
		}
		record.Result = domain.ResultSuccess
		record.ResourceID = created.ID
		return insertAuditRecord(tx, record)
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return domain.Transfer{}, fmt.Errorf("creating transfer: %w", err)
	}
	if !hasFunds {
		return domain.Transfer{}, domain.ErrInsufficientFunds
	}
	return created, nil
}

func (s *Store) lockAccounts(tx *gorm.DB, transfer domain.Transfer) (source, destination domain.Account, err error) {
	// El tercer argumento limita el valor a esta transacción: la conexión vuelve limpia al pool.
	lockTimeout := fmt.Sprintf("%dms", s.lockTimeout.Milliseconds())
	if err := tx.Exec("SELECT set_config('lock_timeout', ?, true)", lockTimeout).Error; err != nil {
		return source, destination, fmt.Errorf("setting lock timeout: %w", err)
	}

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
