// Package instrument holds the instruments that can be traded and their rules.
package instrument

import (
	"errors"

	"github.com/phayzeee/cheetah/internal/money"
)

type Instrument struct {
	Name     string
	Symbol   string
	TickSize money.Paisa
	LotSize  int64
}

var (
	ErrNotFound = errors.New("instrument not found")
)

var instruments = map[string]Instrument{
	"OGDC": {Symbol: "OGDC", Name: "Oil & Gas Development Company", TickSize: 1, LotSize: 100},
	"HBL":  {Symbol: "HBL", Name: "Habib Bank Limited", TickSize: 5, LotSize: 50},
	"LUCK": {Symbol: "LUCK", Name: "Lucky Cement", TickSize: 100, LotSize: 10},
}

func Get(symbol string) (Instrument, error) {
	ins, ok := instruments[symbol]
	if !ok {
		return Instrument{}, ErrNotFound
	}
	return ins, nil
}
