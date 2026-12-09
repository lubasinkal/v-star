package claims

import (
	"math"
	"testing"
)

// Taylor & Ashe (1983) cumulative triangle, widely used reference data.
var taylorAshe = Triangle{
	{357848, 1124788, 1735330, 2218270, 2745596, 3319994, 3466336, 3606286, 3833515, 3901463},
	{352118, 1236139, 2170033, 3353322, 3799067, 4120063, 4647867, 4914039, 5339085},
	{290507, 1292306, 2218525, 3235179, 3985995, 4132918, 4628910, 4909315},
	{310608, 1418858, 2195047, 3757447, 4029929, 4381982, 4588268},
	{443160, 1136350, 2128333, 2897821, 3402672, 3873311},
	{396132, 1333217, 2180715, 2985752, 3691712},
	{440832, 1288463, 2419861, 3483130},
	{359480, 1421128, 2864498},
	{376686, 1363294},
	{344014},
}

func TestChainLadderTaylorAshe(t *testing.T) {
	r, err := ChainLadder(taylorAshe)
	if err != nil {
		t.Fatal(err)
	}
	// Published chain-ladder total reserve for this triangle ≈ 18,680,856.
	if got := r.Total(); math.Abs(got-18680856) > 1 {
		t.Errorf("total reserve = %.0f, want ≈18680856", got)
	}
	if r.Reserve[0] != 0 {
		t.Errorf("oldest origin reserve = %v", r.Reserve[0])
	}
}

func TestBF(t *testing.T) {
	ap := make([]float64, 10)
	for i := range ap {
		ap[i] = 5e6
	}
	r, err := BornhuetterFerguson(taylorAshe, ap)
	if err != nil {
		t.Fatal(err)
	}
	if r.Reserve[0] != 0 || r.Reserve[9] <= 0 {
		t.Errorf("unexpected reserves %v", r.Reserve)
	}
}

func TestInvalid(t *testing.T) {
	if _, err := ChainLadder(Triangle{{1, 2}, {1, 2}}); err == nil {
		t.Error("bad shape")
	}
	if _, err := BornhuetterFerguson(taylorAshe, []float64{1}); err == nil {
		t.Error("bad apriori")
	}
}
