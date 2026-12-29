package money

import (
	"errors"
	"math"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    Paisa
		wantErr error
	}{
		{"two decimals", "150.50", 15050, nil},
		{"no decimals", "150", 15000, nil},
		{"one decimal", "150.5", 15050, nil},
		{"only paisa", "0.05", 5, nil},
		{"zero", "0", 0, nil},
		{"largest", "92233720368547758.07", math.MaxInt64, nil},

		{"empty", "", 0, ErrInvalidAmount},
		{"only a dot", ".", 0, ErrInvalidAmount},
		{"nothing after the dot", "150.", 0, ErrInvalidAmount},
		{"nothing before the dot", ".50", 0, ErrInvalidAmount},
		{"negative", "-5", 0, ErrInvalidAmount},
		{"negative paisa", "5.-5", 0, ErrInvalidAmount},
		{"plus sign", "+5", 0, ErrInvalidAmount},
		{"exponent", "1e3", 0, ErrInvalidAmount},
		{"three decimals", "1.234", 0, ErrInvalidAmount},
		{"two dots", "1.2.3", 0, ErrInvalidAmount},
		{"space", " 5", 0, ErrInvalidAmount},
		{"comma", "1,000", 0, ErrInvalidAmount},
		{"letters", "abc", 0, ErrInvalidAmount},
		{"non-ASCII digits", "١٥٠", 0, ErrInvalidAmount},

		{"one paisa too many", "92233720368547758.08", 0, ErrOverflow},
		{"one rupee too many", "92233720368547759", 0, ErrOverflow},
		// Fits in an int64 as rupees, but not once multiplied by 100.
		{"overflows as paisa", "9223372036854775807", 0, ErrOverflow},
		{"overflows as rupees", "9223372036854775808", 0, ErrOverflow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Parse(%q) error = %v, want %v", tc.in, err, tc.wantErr)
			}
			// Compare as int64, so that a bug in String cannot confuse the message.
			if got != tc.want {
				t.Errorf("Parse(%q) = %d, want %d", tc.in, int64(got), int64(tc.want))
			}
		})
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		in   Paisa
		want string
	}{
		{0, "0.00"},
		{5, "0.05"},
		{50, "0.50"},
		{15000, "150.00"},
		{15050, "150.50"},
		{math.MaxInt64, "92233720368547758.07"},
		// Parse rejects negatives, but subtraction can produce them.
		{-5, "-0.05"},
		{-15050, "-150.50"},
	}
	for _, tc := range tests {
		t.Run(tc.want, func(t *testing.T) {
			if got := tc.in.String(); got != tc.want {
				t.Errorf("Paisa(%d).String() = %q, want %q", int64(tc.in), got, tc.want)
			}
		})
	}
}
