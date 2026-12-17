package rates_test

import (
	"math"
	"testing"

	"github.com/lubasinkal/v-star/pkg/rates"
)

func TestDiscountFunc(t *testing.T) {
	disc := rates.NewDiscountFunc(func(term int) float64 {
		return math.Exp(-0.05 * float64(term))
	})
	if got, want := disc.Discount(10), math.Exp(-0.5); math.Abs(got-want) > 1e-12 {
		t.Errorf("Discount(10) = %v, want %v", got, want)
	}
	if got := disc.Discount(-1); got != math.Exp(0.05) {
		t.Errorf("Discount(-1) = %v, want custom function result", got)
	}
	if got := (rates.DiscountFunc(nil)).Discount(1); got != 0 {
		t.Errorf("nil DiscountFunc = %v, want 0", got)
	}
}
