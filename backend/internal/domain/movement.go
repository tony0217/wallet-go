package domain

import "time"

// MovementType indica qué originó un movimiento.
type MovementType string

// Tipos de movimiento. Cada transferencia deja un débito y un crédito que suman cero.
const (
	MovementInitialDeposit MovementType = "initial_deposit"
	MovementTransferDebit  MovementType = "transfer_debit"
	MovementTransferCredit MovementType = "transfer_credit"
)

// Movement es un cambio de saldo. Un monto positivo suma y uno negativo resta.
type Movement struct {
	ID          int64
	Type        MovementType
	AmountCents int64
	// TransferID está vacío en el depósito inicial.
	TransferID string
	// CounterpartyAccountID es la otra cuenta de la transferencia.
	CounterpartyAccountID string
	CreatedAt             time.Time
}
