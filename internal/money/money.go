package money

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// 100 Paisa make one rupee
type Paisa int64

var (
	ErrInvalidAmount = errors.New("amount must be a number with at most two decimals, such as 150.50")
	ErrOverflow      = errors.New("amount is too large")
)

func Parse(s string) (Paisa, error) {
	rupees, paisa, hasDot := strings.Cut(s, ".")
	if !allDigits(rupees) {
		return 0, ErrInvalidAmount
	}
	if hasDot {
		if !allDigits(paisa) || len(paisa) > 2 {
			return 0, ErrInvalidAmount
		}
	}
	for len(paisa) < 2 {
		paisa += "0"
	}
	n, err := strconv.ParseInt(rupees+paisa, 10, 64)

	if err != nil {
		return 0, ErrOverflow
	}
	return Paisa(n), nil
}

func (p Paisa) String() string {
	sign := ""
	if p < 0 {
		sign = "-"
		p = -p
	}
	return fmt.Sprintf("%s%d.%02d", sign, p/100, p%100)
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}

	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
