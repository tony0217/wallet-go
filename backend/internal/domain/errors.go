package domain

import (
	"errors"
	"fmt"
)

// Resultados de negocio que impiden una operación.
var (
	ErrAccountNotFound   = errors.New("account not found")
	ErrTransferNotFound  = errors.New("transfer not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	// ErrIdempotencyKeyReused indica que la clave ya se usó con otros datos.
	ErrIdempotencyKeyReused = errors.New("idempotency key reused with different data")
)

// CodeInsufficientFunds es el código que ven el cliente y la auditoría.
const CodeInsufficientFunds = "INSUFFICIENT_FUNDS"

// RetriesExhaustedError indica que otras operaciones retuvieron las cuentas demasiado tiempo.
type RetriesExhaustedError struct {
	Attempts int
	Err      error
}

func (e *RetriesExhaustedError) Error() string {
	return fmt.Sprintf("gave up after %d attempts: %v", e.Attempts, e.Err)
}

func (e *RetriesExhaustedError) Unwrap() error { return e.Err }

// ValidationError señala el campo que no cumple una regla. Message se muestra al usuario.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}
