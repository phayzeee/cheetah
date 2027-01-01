// Package order holds the order type and its validation rules.
package order

import (
	"crypto/rand"
	"errors"

	"github.com/phayzeee/cheetah/internal/instrument"
	"github.com/phayzeee/cheetah/internal/money"
)

type Side string

const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

type Type string

const (
	TypeMarket Type = "market"
	TypeLimit  Type = "limit"
)

type Status string

const (
	StatusNew Status = "new"
)

type Order struct {
	ID        string
	AccountID string
	Symbol    string
	Side      Side
	Type      Type
	Quantity  int64
	Price     money.Paisa
	Status    Status
}

var (
	ErrMissingAccount  = errors.New("account is required")
	ErrInvalidQuantity = errors.New("quantity must be greater than zero")
	ErrInvalidLot      = errors.New("quantity must be a multiple of the lot size")
)

func New(accountID, symbol string, side Side, typ Type, quantity int64, price money.Paisa) (Order, error) {
	if accountID == "" {
		return Order{}, ErrMissingAccount
	}

	ins, err := instrument.Get(symbol)
	if err != nil {
		return Order{}, err
	}

	if quantity <= 0 {
		return Order{}, ErrInvalidQuantity
	}

	if quantity%ins.LotSize != 0 {
		return Order{}, ErrInvalidLot
	}

	return Order{
		ID:        rand.Text(),
		AccountID: accountID,
		Symbol:    symbol,
		Side:      side,
		Type:      typ,
		Quantity:  quantity,
		Price:     price,
		Status:    StatusNew,
	}, nil
}
