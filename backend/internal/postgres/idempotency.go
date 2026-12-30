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
	Key         string `gorm:"primaryKey"`
	RequestHash []byte
	Response    transferOutcome `gorm:"serializer:json"`
}

func (idempotencyKeyRow) TableName() string { return "idempotency_keys" }

// transferOutcome es lo que hay que repetir si vuelve la misma clave. No incluye las
// cuentas ni el monto: el hash garantiza que son los de la petición repetida.
type transferOutcome struct {
	TransferID string    `json:"transfer_id,omitempty"`
	CreatedAt  time.Time `json:"created_at,omitzero"`
	ErrorCode  string    `json:"error_code,omitempty"`
}

// reserveKey inserta la clave y dice si es nueva. Si otra transacción la está usando,
// espera a que termine: cuando confirma, la clave ya existe; cuando revierte, queda libre.
func reserveKey(tx *gorm.DB, key string, requestHash []byte) (bool, error) {
	row := idempotencyKeyRow{Key: key, RequestHash: requestHash}
	result := tx.Clauses(clause.OnConflict{DoNothing: true}).Select("Key", "RequestHash").Create(&row)
	if result.Error != nil {
		return false, fmt.Errorf("reserving idempotency key: %w", result.Error)
	}
	return result.RowsAffected == 1, nil
}

func savedOutcome(tx *gorm.DB, key string, requestHash []byte) (transferOutcome, error) {
	var row idempotencyKeyRow
	if err := tx.Where("key = ?", key).Take(&row).Error; err != nil {
		return transferOutcome{}, fmt.Errorf("querying idempotency key: %w", err)
	}
	if !bytes.Equal(row.RequestHash, requestHash) {
		return transferOutcome{}, domain.ErrIdempotencyKeyReused
	}
	return row.Response, nil
}

func saveOutcome(tx *gorm.DB, key string, outcome transferOutcome) error {
	result := tx.Where("key = ?", key).Select("Response").Updates(&idempotencyKeyRow{Response: outcome})
	if result.Error != nil {
		return fmt.Errorf("saving idempotent response: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("saving idempotent response: %d rows changed, want 1", result.RowsAffected)
	}
	return nil
}
