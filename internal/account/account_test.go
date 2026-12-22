package account

import (
	"errors"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name            string
		owner, currency string
		wantErr         error
	}{
		{"valid", "Ali", "PKR", nil},
		{"blank owner", "  ", "PKR", ErrInvalidOwner},
		{"empty currency", "Ali", "", ErrInvalidCurrency},
		{"lowercase currency", "Ali", "pkr", ErrInvalidCurrency},
		{"long currency", "Ali", "PKRS", ErrInvalidCurrency},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := New(tc.owner, tc.currency)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("New error = %v, want %v", err, tc.wantErr)
			}
			if err == nil && got.ID == "" {
				t.Error("New returned an empty ID")
			}
		})
	}
}

func TestNewTrimsOwner(t *testing.T) {
	got, err := New("  Ali ", "PKR")
	if err != nil {
		t.Fatal(err)
	}
	if got.Owner != "Ali" {
		t.Errorf("Owner = %q, want %q", got.Owner, "Ali")
	}
}
