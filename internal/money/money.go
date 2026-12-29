package money

import (
	"errors"
)

type Paisa int64

var (
	ErrInvalidAmount = errors.New("amount must have atmost two decimals")
	ErrOverflow      = errors.New("amount is too large")
)
