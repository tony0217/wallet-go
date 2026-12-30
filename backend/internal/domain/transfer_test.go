package domain_test

import (
	"errors"
	"math"
	"testing"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

func TestNewTransfer(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		destination string
		amountCents int64
		wantInvalid string
	}{
		{"valid", "a", "b", 1, ""},
		{"zero amount", "a", "b", 0, "amount_cents"},
		{"negative amount", "a", "b", -1, "amount_cents"},
		{"same account", "a", "a", 1, "destination_account_id"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := domain.NewTransfer(tt.source, tt.destination, tt.amountCents)
			assertInvalidField(t, err, tt.wantInvalid)
		})
	}
}

func TestTransfer_Apply(t *testing.T) {
	tests := []struct {
		name                          string
		source, destination, amount   int64
		wantSource, wantDestination   int64
		wantInsufficient, wantInvalid bool
	}{
		{name: "part of the balance", source: 100, destination: 50, amount: 30, wantSource: 70, wantDestination: 80},
		{name: "whole balance", source: 100, destination: 0, amount: 100, wantSource: 0, wantDestination: 100},
		{name: "one cent more than the balance", source: 100, destination: 0, amount: 101, wantSource: 100, wantInsufficient: true},
		{name: "destination would overflow", source: 100, destination: math.MaxInt64, amount: 1, wantSource: 100, wantDestination: math.MaxInt64, wantInvalid: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := domain.Account{BalanceCents: tt.source}
			destination := domain.Account{BalanceCents: tt.destination}

			err := domain.Transfer{AmountCents: tt.amount}.Apply(&source, &destination)

			if got := errors.Is(err, domain.ErrInsufficientFunds); got != tt.wantInsufficient {
				t.Errorf("Apply() error = %v, want insufficient funds: %t", err, tt.wantInsufficient)
			}
			if _, got := errors.AsType[*domain.ValidationError](err); got != tt.wantInvalid {
				t.Errorf("Apply() error = %v, want validation error: %t", err, tt.wantInvalid)
			}
			if source.BalanceCents != tt.wantSource || destination.BalanceCents != tt.wantDestination {
				t.Errorf("balances = %d and %d, want %d and %d",
					source.BalanceCents, destination.BalanceCents, tt.wantSource, tt.wantDestination)
			}
		})
	}
}

func assertInvalidField(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("error = %v, want nil", err)
		}
		return
	}
	invalid, ok := errors.AsType[*domain.ValidationError](err)
	if !ok {
		t.Fatalf("error = %v, want a ValidationError", err)
	}
	if invalid.Field != want {
		t.Errorf("invalid field = %q, want %q", invalid.Field, want)
	}
}
