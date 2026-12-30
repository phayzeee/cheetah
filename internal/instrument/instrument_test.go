package instrument

import (
	"errors"
	"testing"
)

func TestGet(t *testing.T) {
	got, err := Get("HBL")
	if err != nil {
		t.Fatal(err)
	}
	if got.Symbol != "HBL" || got.TickSize != 5 || got.LotSize != 50 {
		t.Errorf("Get(HBL) = %+v", got)
	}

	if _, err := Get("XYZ"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(XYZ) error = %v, want ErrNotFound", err)
	}
}
