package postgres

import (
	"bytes"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

type idempotencyKeyRow struct {
	Operation   domain.AuditAction `gorm:"primaryKey"`
	Key         string             `gorm:"primaryKey"`
	RequestHash []byte
	Response    operationOutcome `gorm:"serializer:json"`
}

func (idempotencyKeyRow) TableName() string { return "idempotency_keys" }

// operationKey es única por operación: la misma clave puede crear una cuenta y una transferencia.
type operationKey struct {
	operation   domain.AuditAction
	key         string
	requestHash []byte
}

// operationOutcome es lo que hay que repetir si vuelve la misma clave. No incluye los
// datos de la petición: el hash garantiza que son los mismos.
type operationOutcome struct {
	AccountID  string    `json:"account_id,omitempty"`
	TransferID string    `json:"transfer_id,omitempty"`
	CreatedAt  time.Time `json:"created_at,omitzero"`
	ErrorCode  string    `json:"error_code,omitempty"`
}

// runOnce ejecuta la operación la primera vez que llega la clave. Después solo devuelve lo que
// pasó. La clave y el resultado se confirman en la misma transacción que la operación.
func runOnce(tx *gorm.DB, key operationKey, operation func() (operationOutcome, error)) (outcome operationOutcome, isReplay bool, err error) {
	isNew, err := reserveKey(tx, key)
	if err != nil {
		return operationOutcome{}, false, err
	}
	if !isNew {
		outcome, err = savedOutcome(tx, key)
		return outcome, true, err
	}

	if outcome, err = operation(); err != nil {
		return operationOutcome{}, false, err
	}
	return outcome, false, saveOutcome(tx, key, outcome)
}

// reserveKey inserta la clave y dice si es nueva. Si otra transacción la está usando,
// espera a que termine: cuando confirma, la clave ya existe; cuando revierte, queda libre.
func reserveKey(tx *gorm.DB, key operationKey) (bool, error) {
	row := idempotencyKeyRow{Operation: key.operation, Key: key.key, RequestHash: key.requestHash}
	result := tx.Clauses(clause.OnConflict{DoNothing: true}).Select("Operation", "Key", "RequestHash").Create(&row)
	if result.Error != nil {
		return false, fmt.Errorf("reserving idempotency key: %w", result.Error)
	}
	return result.RowsAffected == 1, nil
}

func savedOutcome(tx *gorm.DB, key operationKey) (operationOutcome, error) {
	var row idempotencyKeyRow
	if err := tx.Where("operation = ? AND key = ?", key.operation, key.key).Take(&row).Error; err != nil {
		return operationOutcome{}, fmt.Errorf("querying idempotency key: %w", err)
	}
	if !bytes.Equal(row.RequestHash, key.requestHash) {
		return operationOutcome{}, domain.ErrIdempotencyKeyReused
	}
	return row.Response, nil
}

func saveOutcome(tx *gorm.DB, key operationKey, outcome operationOutcome) error {
	result := tx.Where("operation = ? AND key = ?", key.operation, key.key).Select("Response").Updates(&idempotencyKeyRow{Response: outcome})
	if result.Error != nil {
		return fmt.Errorf("saving idempotent response: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("saving idempotent response: %d rows changed, want 1", result.RowsAffected)
	}
	return nil
}
