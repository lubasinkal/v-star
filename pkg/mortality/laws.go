package mortality

import (
	"errors"
	"math"
)

// Law is a parametric survival model defined by its force of mortality.
type Law interface {
	// Mu returns the force of mortality μ_x.
	Mu(x float64) float64
	// Survival returns _t p_x, the probability a life aged x survives t years.
	Survival(x, t float64) float64
}

// Gompertz is the law μ_x = B·c^x, with
// _t p_x = exp(−B·c^x·(c^t − 1)/ln c).
type Gompertz struct{ B, C float64 }

// Mu implements Law.
func (g Gompertz) Mu(x float64) float64 { return g.B * math.Pow(g.C, x) }

// Survival implements Law.
func (g Gompertz) Survival(x, t float64) float64 {
	return makehamSurvival(0, g.B, g.C, x, t)
}

// Makeham is the law μ_x = A + B·c^x, with
// _t p_x = exp(−A·t − B·c^x·(c^t − 1)/ln c).
type Makeham struct{ A, B, C float64 }

// Mu implements Law.
func (m Makeham) Mu(x float64) float64 { return m.A + m.B*math.Pow(m.C, x) }

// Survival implements Law.
func (m Makeham) Survival(x, t float64) float64 {
	return makehamSurvival(m.A, m.B, m.C, x, t)
}

func makehamSurvival(a, b, c, x, t float64) float64 {
	if t <= 0 {
		return 1
	}
	var integral float64
	if c == 1 {
		integral = b * t
	} else {
		lnc := math.Log(c)
		integral = b * math.Pow(c, x) * math.Expm1(t*lnc) / lnc
	}
	return math.Exp(-a*t - integral)
}

// DeMoivre is the uniform law μ_x = 1/(ω − x) for x < ω.
type DeMoivre struct{ Omega float64 }

// Mu implements Law.
func (d DeMoivre) Mu(x float64) float64 {
	if x >= d.Omega {
		return math.Inf(1)
	}
	return 1 / (d.Omega - x)
}

// Survival implements Law: _t p_x = (ω − x − t)/(ω − x).
func (d DeMoivre) Survival(x, t float64) float64 {
	if t <= 0 {
		return 1
	}
	if x+t >= d.Omega {
		return 0
	}
	return (d.Omega - x - t) / (d.Omega - x)
}

// TableFromLaw tabulates one-year death probabilities q_x = 1 − _1 p_x
// for ages 0..maxAge. The final age has q = 1.
func TableFromLaw(name string, law Law, maxAge int) (*Table, error) {
	if law == nil || maxAge < 0 {
		return nil, errors.New("mortality: invalid law or maxAge")
	}
	qx := make([]float64, maxAge+1)
	for x := 0; x < maxAge; x++ {
		qx[x] = 1 - law.Survival(float64(x), 1)
	}
	qx[maxAge] = 1
	return NewTable(name, qx), nil
}

// TableFromLx builds a Table from a survivors column l_x (index = age).
// The l_x values must be finite, non-negative and non-increasing, and
// lx[0] must be positive. Only the ratios matter: the table is rescaled
// to a radix of 100000, so Lx() will not return your exact numbers.
func TableFromLx(name string, lx []float64) (*Table, error) {
	if len(lx) == 0 {
		return nil, errors.New("mortality: empty lx")
	}
	qx := make([]float64, len(lx))
	for i := range lx {
		if lx[i] < 0 || math.IsNaN(lx[i]) || math.IsInf(lx[i], 0) || (i > 0 && lx[i] > lx[i-1]) {
			return nil, errors.New("mortality: lx must be finite and non-increasing")
		}
		if i == 0 && lx[0] == 0 {
			return nil, errors.New("mortality: lx[0] must be positive")
		}
		switch {
		case i == len(lx)-1:
			qx[i] = 1
		case lx[i] == 0:
			qx[i] = 1
		default:
			qx[i] = 1 - lx[i+1]/lx[i]
		}
	}
	return NewTable(name, qx), nil
}
