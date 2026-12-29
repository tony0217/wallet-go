package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

func TestNewAccount(t *testing.T) {
	tests := []struct {
		name         string
		accountName  string
		balanceCents int64
		wantName     string
		wantInvalid  string
	}{
		{name: "with balance", accountName: "Ana", balanceCents: 100_000, wantName: "Ana"},
		{name: "without balance", accountName: "Ana", balanceCents: 0, wantName: "Ana"},
		{name: "surrounding spaces are removed", accountName: "  Ana  ", wantName: "Ana"},
		{name: "longest name counts characters, not bytes", accountName: strings.Repeat("ñ", 100), wantName: strings.Repeat("ñ", 100)},
		{name: "empty name", accountName: "", wantInvalid: "name"},
		{name: "blank name", accountName: "   ", wantInvalid: "name"},
		{name: "name too long", accountName: strings.Repeat("ñ", 101), wantInvalid: "name"},
		{name: "name with control characters", accountName: "Ana\x00", wantInvalid: "name"},
		{name: "negative balance", accountName: "Ana", balanceCents: -1, wantInvalid: "initial_balance_cents"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := domain.NewAccount(tt.accountName, tt.balanceCents)

			if tt.wantInvalid != "" {
				invalid, ok := errors.AsType[*domain.ValidationError](err)
				if !ok {
					t.Fatalf("NewAccount() error = %v, want a ValidationError", err)
				}
				if invalid.Field != tt.wantInvalid {
					t.Errorf("invalid field = %q, want %q", invalid.Field, tt.wantInvalid)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewAccount() error = %v", err)
			}
			if account.Name != tt.wantName || account.BalanceCents != tt.balanceCents {
				t.Errorf("NewAccount() = %+v, want name %q and balance %d", account, tt.wantName, tt.balanceCents)
			}
		})
	}
}
