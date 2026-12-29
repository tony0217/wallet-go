package domain

import (
	"errors"
	"fmt"
)

// ErrAccountNotFound indica que no existe una cuenta con el ID pedido.
var ErrAccountNotFound = errors.New("account not found")

// ValidationError señala el campo que no cumple una regla. Message se muestra al usuario.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}
