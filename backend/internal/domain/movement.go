package domain

import "time"

// MovementType indica qué originó un movimiento.
type MovementType string

// MovementInitialDeposit registra el saldo con el que se abre una cuenta.
const MovementInitialDeposit MovementType = "initial_deposit"

// Movement es un cambio de saldo. Un monto positivo suma y uno negativo resta.
type Movement struct {
	ID          int64
	Type        MovementType
	AmountCents int64
	CreatedAt   time.Time
}
