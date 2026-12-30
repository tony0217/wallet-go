package domain

import (
	"crypto/sha256"
	"fmt"
	"math"
	"time"
)

// Transfer mueve dinero entre dos cuentas. El monto se expresa en centavos.
type Transfer struct {
	ID                   string
	SourceAccountID      string
	DestinationAccountID string
	AmountCents          int64
	CreatedAt            time.Time
}

// NewTransfer valida los datos de una transferencia que todavía no se ha hecho.
func NewTransfer(sourceAccountID, destinationAccountID string, amountCents int64) (Transfer, error) {
	if amountCents <= 0 {
		return Transfer{}, &ValidationError{Field: "amount_cents", Message: "El monto debe ser mayor que cero"}
	}
	if sourceAccountID == destinationAccountID {
		return Transfer{}, &ValidationError{Field: "destination_account_id", Message: "La cuenta de destino debe ser distinta de la de origen"}
	}

	return Transfer{
		SourceAccountID:      sourceAccountID,
		DestinationAccountID: destinationAccountID,
		AmountCents:          amountCents,
	}, nil
}

// Fingerprint identifica los datos de la transferencia. Usa los datos ya validados y no el
// JSON recibido, para que un espacio o el orden de los campos no la hagan parecer distinta.
func (t Transfer) Fingerprint() []byte {
	hash := sha256.Sum256(fmt.Appendf(nil, "%s|%s|%d", t.SourceAccountID, t.DestinationAccountID, t.AmountCents))
	return hash[:]
}

// Apply pasa el monto de una cuenta a la otra. Si devuelve un error, no cambia ningún saldo.
func (t Transfer) Apply(source, destination *Account) error {
	if source.BalanceCents < t.AmountCents {
		return ErrInsufficientFunds
	}
	// En Go, una suma que excede int64 no falla: da un número negativo.
	if destination.BalanceCents > math.MaxInt64-t.AmountCents {
		return &ValidationError{Field: "amount_cents", Message: "El monto excede lo que admite la cuenta de destino"}
	}

	source.BalanceCents -= t.AmountCents
	destination.BalanceCents += t.AmountCents
	return nil
}
