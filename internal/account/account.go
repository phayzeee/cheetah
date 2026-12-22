// Package account holds the account domain: the type, its rules and its errors.
// It knows nothing about HTTP or storage.
package account

import (
	"crypto/rand"
	"errors"
	"strings"
)

var (
	ErrNotFound        = errors.New("account not found")
	ErrAlreadyExists   = errors.New("account already exists")
	ErrInvalidOwner    = errors.New("owner must not be blank")
	ErrInvalidCurrency = errors.New("currency must be three uppercase letters, such as PKR")
)

// Account is a customer's account in a single currency.
type Account struct {
	ID       string
	Owner    string
	Currency string
}

// New validates its input and returns an account with a random ID.
func New(owner, currency string) (Account, error) {
	owner = strings.TrimSpace(owner)
	if owner == "" {
		return Account{}, ErrInvalidOwner
	}
	if !validCurrency(currency) {
		return Account{}, ErrInvalidCurrency
	}
	return Account{ID: rand.Text(), Owner: owner, Currency: currency}, nil
}

func validCurrency(s string) bool {
	if len(s) != 3 {
		return false
	}
	for _, c := range s {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}
