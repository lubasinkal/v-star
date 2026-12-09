package mortality

import (
	"math"
	"testing"
)

func TestCommutationIdentities(t *testing.T) {
	law := Makeham{A: 0.0007, B: 0.00005, C: 1.1}
	tbl, err := TableFromLaw("makeham", law, 110)
	if err != nil {
		t.Fatal(err)
	}
	const i = 0.04
	c, err := NewCommutation(tbl, i)
	if err != nil {
		t.Fatal(err)
	}
	d := i / (1 + i)
	for _, x := range []int{0, 30, 45, 65, 90} {
		// A_x = 1 − d·ä_x
		if got, want := c.WholeLifeAssurance(x), 1-d*c.WholeLifeAnnuityDue(x); math.Abs(got-want) > 1e-9 {
			t.Errorf("x=%d: A=%v, 1-d*a=%v", x, got, want)
		}
		// ä_x = ä_{x:n} + n|ä_x
		n := 10
		if got, want := c.WholeLifeAnnuityDue(x), c.TermAnnuityDue(x, n)+c.DeferredAnnuityDue(x, n); math.Abs(got-want) > 1e-9 {
			t.Errorf("x=%d: split %v vs %v", x, got, want)
		}
		// endowment = 1 − d·ä_{x:n}
		if got, want := c.EndowmentAssurance(x, n), 1-d*c.TermAnnuityDue(x, n); math.Abs(got-want) > 1e-9 {
			t.Errorf("x=%d: endowment %v vs %v", x, got, want)
		}
	}
	if p := c.WholeLifePremium(40); p <= 0 || p >= 1 {
		t.Errorf("premium out of range: %v", p)
	}
	// Woolhouse m-thly is below annual due annuity.
	if c.WholeLifeAnnuityDueThly(40, 12) >= c.WholeLifeAnnuityDue(40) {
		t.Error("thly annuity should be < annual")
	}
}

func TestCommutationErrors(t *testing.T) {
	if _, err := NewCommutation(nil, 0.04); err == nil {
		t.Error("nil table")
	}
	tbl, _ := TableFromLaw("dm", DeMoivre{Omega: 100}, 100)
	if _, err := NewCommutation(tbl, -1); err == nil {
		t.Error("bad rate")
	}
}

func TestDeMoivreAnnuity(t *testing.T) {
	// i=0, de Moivre ω=100: ä_x is Σ_{k=0}^{ω-x-1}(ω-x-k)/(ω-x) = (ω-x+1)/2.
	tbl, _ := TableFromLaw("dm", DeMoivre{Omega: 100}, 100)
	c, _ := NewCommutation(tbl, 0)
	if got := c.WholeLifeAnnuityDue(60); math.Abs(got-20.5) > 1e-9 {
		t.Errorf("got %v want 20.5", got)
	}
}

func TestLaws(t *testing.T) {
	g := Gompertz{B: 0.0001, C: 1.1}
	// numerical check of survival vs integral of mu
	sum := 0.0
	const n = 100000
	h := 10.0 / n
	for k := 0; k < n; k++ {
		sum += g.Mu(50+(float64(k)+0.5)*h) * h
	}
	if got := g.Survival(50, 10); math.Abs(got-math.Exp(-sum)) > 1e-9 {
		t.Errorf("gompertz %v vs %v", got, math.Exp(-sum))
	}
	if _, err := TableFromLx("x", []float64{100, 120}); err == nil {
		t.Error("increasing lx should fail")
	}
	tb, err := TableFromLx("x", []float64{100, 90, 50, 0})
	if err != nil || math.Abs(tb.Qx(0)-0.1) > 1e-12 {
		t.Errorf("lx table: %v %v", tb, err)
	}
}

func TestTableFromLxZeros(t *testing.T) {
	tb, err := TableFromLx("x", []float64{100, 0, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	for age := 0; age <= tb.MaxAge(); age++ {
		if math.IsNaN(tb.Ex(age)) {
			t.Errorf("Ex(%d) is NaN", age)
		}
	}
	if _, err := TableFromLx("x", []float64{math.Inf(1)}); err == nil {
		t.Error("Inf lx should fail")
	}
}
