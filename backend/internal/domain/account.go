// Package domain contiene las reglas de negocio, sin conocer HTTP ni la base de datos.
package domain

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxAccountNameLength = 100

// Account es una cuenta en MXN. El saldo se expresa en centavos.
type Account struct {
	ID           string
	Name         string
	BalanceCents int64
	CreatedAt    time.Time
}

// NewAccount valida los datos de una cuenta que todavía no se ha guardado.
func NewAccount(name string, initialBalanceCents int64) (Account, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return Account{}, &ValidationError{Field: "name", Message: "El nombre es obligatorio"}
	}
	if utf8.RuneCountInString(name) > maxAccountNameLength {
		return Account{}, &ValidationError{Field: "name", Message: "El nombre admite hasta 100 caracteres"}
	}
	if strings.ContainsFunc(name, unicode.IsControl) {
		return Account{}, &ValidationError{Field: "name", Message: "El nombre contiene caracteres no permitidos"}
	}
	if initialBalanceCents < 0 {
		return Account{}, &ValidationError{Field: "initial_balance_cents", Message: "El saldo inicial no puede ser negativo"}
	}

	return Account{Name: name, BalanceCents: initialBalanceCents}, nil
}

// Fingerprint identifica los datos con que se pide la cuenta, ya validados. El nombre va
// al final porque puede contener el separador.
func (a Account) Fingerprint() []byte {
	hash := sha256.Sum256(fmt.Appendf(nil, "%d|%s", a.BalanceCents, a.Name))
	return hash[:]
}
