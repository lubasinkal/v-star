package mortality_test

import (
	"math"
	"testing"

	"github.com/lubasinkal/v-star/pkg/mortality"
)

func TestNewFuncTable(t *testing.T) {
	tbl, err := mortality.NewFuncTable("custom", 3, func(age int) float64 {
		return 0.01 * float64(age+1)
	})
	if err != nil {
		t.Fatal(err)
	}
	for age, want := range []float64{0.01, 0.02, 0.03, 0.04} {
		if got := tbl.Qx(age); math.Abs(got-want) > 1e-12 {
			t.Errorf("Qx(%d) = %v, want %v", age, got, want)
		}
	}
	if tbl.MaxAge() != 3 {
		t.Errorf("MaxAge() = %d, want 3", tbl.MaxAge())
	}
}

func TestNewFuncTable_Errors(t *testing.T) {
	if _, err := mortality.NewFuncTable("bad", 2, nil); err == nil {
		t.Error("expected error for nil qx function")
	}
	if _, err := mortality.NewFuncTable("bad", -1, func(int) float64 { return 0 }); err == nil {
		t.Error("expected error for negative maxAge")
	}
	if _, err := mortality.NewFuncTable("bad", 2, func(age int) float64 {
		if age == 1 {
			return math.NaN()
		}
		return 0
	}); err == nil {
		t.Error("expected error for NaN qx")
	}
	if _, err := mortality.NewFuncTable("bad", 2, func(int) float64 { return 1.5 }); err == nil {
		t.Error("expected error for qx > 1")
	}
}
