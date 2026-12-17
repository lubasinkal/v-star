package mortality

import (
	"errors"
	"math"
)

// CommutationSource is the consumer-owned slice of mortality data needed to
// build commutation columns. Table, DecrementTable and custom lx providers
// satisfy it.
type CommutationSource interface {
	Lx(age int) float64
	MaxAge() int
}

// Commutation holds pre-computed commutation functions for a mortality table
// at a fixed annual effective interest rate i, with v = 1/(1+i):
//
//	D_x = v^x · l_x          N_x = Σ_{k≥x} D_k
//	C_x = v^(x+1) · d_x      M_x = Σ_{k≥x} C_k
//
// All annuity and assurance values are O(1) lookups.
type Commutation struct {
	i          float64
	maxAge     int
	d, n, c, m []float64
}

// NewCommutation builds commutation columns for t at interest rate i.
// It returns an error if t is nil/empty or i <= -1 or not finite.
func NewCommutation(t CommutationSource, i float64) (*Commutation, error) {
	if t == nil || t.MaxAge() < 0 {
		return nil, errors.New("mortality: empty table")
	}
	if math.IsNaN(i) || math.IsInf(i, 0) || i <= -1 {
		return nil, errors.New("mortality: invalid interest rate")
	}
	w := t.MaxAge()
	v := 1 / (1 + i)
	c := &Commutation{i: i, maxAge: w,
		d: make([]float64, w+2), n: make([]float64, w+2),
		c: make([]float64, w+2), m: make([]float64, w+2)}
	for x := 0; x <= w; x++ {
		vx := math.Pow(v, float64(x))
		c.d[x] = vx * t.Lx(x)
		dx := t.Lx(x) - t.Lx(x+1) // lx beyond table is 0: all die at MaxAge
		c.c[x] = vx * v * dx
	}
	for x := w; x >= 0; x-- {
		c.n[x] = c.n[x+1] + c.d[x]
		c.m[x] = c.m[x+1] + c.c[x]
	}
	return c, nil
}

func (c *Commutation) ok(x int) bool { return x >= 0 && x <= c.maxAge && c.d[x] > 0 }

// D returns D_x = v^x · l_x.
func (c *Commutation) D(x int) float64 { return c.at(c.d, x) }

// N returns N_x = Σ_{k≥x} D_k.
func (c *Commutation) N(x int) float64 { return c.at(c.n, x) }

// C returns C_x = v^(x+1) · d_x.
func (c *Commutation) C(x int) float64 { return c.at(c.c, x) }

// M returns M_x = Σ_{k≥x} C_k.
func (c *Commutation) M(x int) float64 { return c.at(c.m, x) }

func (c *Commutation) at(s []float64, x int) float64 {
	if x < 0 || x > c.maxAge {
		return 0
	}
	return s[x]
}

// WholeLifeAnnuityDue returns ä_x = N_x / D_x.
func (c *Commutation) WholeLifeAnnuityDue(x int) float64 {
	if !c.ok(x) {
		return 0
	}
	return c.n[x] / c.d[x]
}

// TermAnnuityDue returns ä_{x:n} = (N_x − N_{x+n}) / D_x.
func (c *Commutation) TermAnnuityDue(x, n int) float64 {
	if !c.ok(x) || n <= 0 {
		return 0
	}
	return (c.n[x] - c.at(c.n, x+n)) / c.d[x]
}

// DeferredAnnuityDue returns the n-year deferred annuity-due
// n|ä_x = N_{x+n} / D_x.
func (c *Commutation) DeferredAnnuityDue(x, n int) float64 {
	if !c.ok(x) || n < 0 {
		return 0
	}
	return c.at(c.n, x+n) / c.d[x]
}

// WholeLifeAssurance returns A_x = M_x / D_x (benefit paid at end of year of death).
func (c *Commutation) WholeLifeAssurance(x int) float64 {
	if !c.ok(x) {
		return 0
	}
	return c.m[x] / c.d[x]
}

// TermAssurance returns A¹_{x:n} = (M_x − M_{x+n}) / D_x.
func (c *Commutation) TermAssurance(x, n int) float64 {
	if !c.ok(x) || n <= 0 {
		return 0
	}
	return (c.m[x] - c.at(c.m, x+n)) / c.d[x]
}

// PureEndowment returns nE_x = D_{x+n} / D_x.
func (c *Commutation) PureEndowment(x, n int) float64 {
	if !c.ok(x) || n < 0 {
		return 0
	}
	return c.at(c.d, x+n) / c.d[x]
}

// EndowmentAssurance returns A_{x:n} = A¹_{x:n} + nE_x.
func (c *Commutation) EndowmentAssurance(x, n int) float64 {
	return c.TermAssurance(x, n) + c.PureEndowment(x, n)
}

// WholeLifePremium returns the annual net level premium P_x = A_x / ä_x.
func (c *Commutation) WholeLifePremium(x int) float64 {
	a := c.WholeLifeAnnuityDue(x)
	if a == 0 {
		return 0
	}
	return c.WholeLifeAssurance(x) / a
}

// TermPremium returns the annual net level premium P¹_{x:n} = A¹_{x:n} / ä_{x:n}.
func (c *Commutation) TermPremium(x, n int) float64 {
	a := c.TermAnnuityDue(x, n)
	if a == 0 {
		return 0
	}
	return c.TermAssurance(x, n) / a
}

// WholeLifeAnnuityDueThly returns the m-thly annuity-due using the
// Woolhouse two-term approximation:
//
//	ä_x^(m) ≈ ä_x − (m−1)/(2m) − (m²−1)/(12m²) · (δ + μ_x)
//
// μ_x is estimated as the average of −ln(p_{x-1}) and −ln(p_x), command -v is
// centred on age x. At age 0 only −ln(p_x) is used. Past the end of the
// table the correction uses μ = 0.
func (c *Commutation) WholeLifeAnnuityDueThly(x, m int) float64 {
	if !c.ok(x) || m < 1 {
		return 0
	}
	fm := float64(m)
	delta := math.Log1p(c.i)
	mu := 0.0
	if c.ok(x + 1) {
		mu = c.logForce(x)
		if x > 0 {
			mu = (mu + c.logForce(x-1)) / 2
		}
	}
	return c.WholeLifeAnnuityDue(x) - (fm-1)/(2*fm) - (fm*fm-1)/(12*fm*fm)*(delta+mu)
}

// logForce returns −ln(p_x), a one-year estimate of the force of mortality.
func (c *Commutation) logForce(x int) float64 {
	px := c.d[x+1] * (1 + c.i) / c.d[x]
	return -math.Log(px)
}
