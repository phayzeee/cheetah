package order

import (
	"errors"
	"testing"

	"github.com/phayzeee/cheetah/internal/instrument"
	"github.com/phayzeee/cheetah/internal/money"
)

func TestNew(t *testing.T) {
	got, err := New("acc-1", "HBL", SideBuy, TypeLimit, 100, 500)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == "" {
		t.Error("ID is empty")
	}

	want := Order{
		ID:        got.ID,
		AccountID: "acc-1",
		Symbol:    "HBL",
		Side:      SideBuy,
		Type:      TypeLimit,
		Quantity:  100,
		Price:     500,
		Status:    StatusNew,
	}
	if got != want {
		t.Errorf("New() = %+v, want %+v", got, want)
	}
}

func TestNewErrors(t *testing.T) {
	tests := []struct {
		name      string
		accountID string
		symbol    string
		side      Side
		typ       Type
		quantity  int64
		price     money.Paisa
		want      error
	}{
		{"missing account", "", "HBL", SideBuy, TypeLimit, 50, 100, ErrMissingAccount},
		{"unknown symbol", "acc-1", "XYZ", SideBuy, TypeLimit, 50, 100, instrument.ErrNotFound},
		{"zero quantity", "acc-1", "HBL", SideBuy, TypeLimit, 0, 100, ErrInvalidQuantity},
		{"negative quantity", "acc-1", "HBL", SideBuy, TypeLimit, -50, 100, ErrInvalidQuantity},
		{"quantity not a multiple of lot", "acc-1", "HBL", SideBuy, TypeLimit, 75, 100, ErrInvalidLot},
		{"quantity smaller than lot", "acc-1", "HBL", SideBuy, TypeLimit, 25, 100, ErrInvalidLot},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.accountID, tt.symbol, tt.side, tt.typ, tt.quantity, tt.price)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}
