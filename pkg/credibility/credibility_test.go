package credibility

import (
	"math"
	"testing"
)

func TestLimitedFluctuation(t *testing.T) {
	z, _ := LimitedFluctuation(384, 1536)
	if math.Abs(z-0.5) > 1e-12 {
		t.Errorf("z=%v", z)
	}
	if z, _ := LimitedFluctuation(5000, 1536); z != 1 {
		t.Errorf("cap: %v", z)
	}
	if _, err := LimitedFluctuation(1, 0); err == nil {
		t.Error("expected error")
	}
}

func TestBuhlmannStraub(t *testing.T) {
	ones := func(r, c int) [][]float64 {
		o := make([][]float64, r)
		for i := range o {
			o[i] = make([]float64, c)
			for j := range o[i] {
				o[i][j] = 1
			}
		}
		return o
	}
	x := [][]float64{{1, 2, 3}, {5, 6, 7}, {9, 10, 11}}
	res, err := BuhlmannStraub(x, ones(3, 3))
	if err != nil {
		t.Fatal(err)
	}
	// Hand check: μ=6, ŝ²=1, X̄=(2,6,10): between=3·(16+0+16)=96, a=(96-2)/(9-3)=94/6.
	if math.Abs(res.Mu-6) > 1e-12 || math.Abs(res.EPV-1) > 1e-12 || math.Abs(res.VHM-94.0/6) > 1e-9 {
		t.Errorf("%+v", res)
	}
	if res.Premium[0] >= 2+1e-9 && res.Premium[0] <= 6 {
		// ok: shrunk toward the mean
	} else {
		t.Errorf("premium %v not shrunk", res.Premium[0])
	}
	if _, err := BuhlmannStraub(x[:1], ones(1, 3)); err == nil {
		t.Error("expected error")
	}
}
