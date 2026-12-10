package bugprobe

import (
	"errors"
	"math"
	"testing"
)

func TestSafeDiscount(t *testing.T) {
	tests := []struct {
		name    string
		price   float64
		pct     float64
		want    float64
		wantErr error
	}{
		{"none", 100, 0, 100, nil},
		{"quarter", 200, 25, 150, nil},
		{"all", 50, 100, 0, nil},
		{"negative", 10, -1, 0, ErrBadPercent},
		{"over", 10, 101, 0, ErrBadPercent},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SafeDiscount(tc.price, tc.pct)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
