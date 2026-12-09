// Package claims implements deterministic claims reserving on cumulative
// run-off triangles: chain-ladder and Bornhuetter–Ferguson.
//
// A triangle has one row per origin period and one column per development
// period. Row i holds len(t)-i observed cumulative values (the latest
// diagonal is the last element of each row).
package claims

import (
	"errors"
	"math"
)

// Triangle is a cumulative run-off triangle; row i has len(t)-i entries.
type Triangle [][]float64

// ErrShape is returned when a triangle is not upper-left triangular.
var ErrShape = errors.New("claims: triangle must have row i of length n-i")

// Errors returned by this package. Test for them with errors.Is.
var (
	ErrEmpty      = errors.New("claims: empty triangle")
	ErrNonFinite  = errors.New("claims: non-finite value")
	ErrBadFactor  = errors.New("claims: development factors must be positive")
	ErrAprioriLen = errors.New("claims: apriori length must equal origin count")
)

// Validate checks shape and that all values are finite.
func (t Triangle) Validate() error {
	n := len(t)
	if n == 0 {
		return ErrEmpty
	}
	for i, row := range t {
		if len(row) != n-i {
			return ErrShape
		}
		for _, v := range row {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return ErrNonFinite
			}
		}
	}
	return nil
}

// Factors returns the volume-weighted age-to-age development factors
//
//	f_j = Σ_i C_{i,j+1} / Σ_i C_{i,j}
//
// where sums run over origins with both observations. Length is n-1.
func (t Triangle) Factors() ([]float64, error) {
	if err := t.Validate(); err != nil {
		return nil, err
	}
	n := len(t)
	f := make([]float64, n-1)
	for j := 0; j < n-1; j++ {
		var num, den float64
		for i := 0; i < n-j-1; i++ {
			num += t[i][j+1]
			den += t[i][j]
		}
		if den == 0 {
			return nil, errors.New("claims: zero column sum")
		}
		f[j] = num / den
		if f[j] <= 0 {
			return nil, ErrBadFactor
		}
	}
	return f, nil
}

// Result holds per-origin projections.
type Result struct {
	Latest   []float64 // latest observed cumulative value
	Ultimate []float64 // projected ultimate
	Reserve  []float64 // Ultimate − Latest (IBNR/outstanding)
}

// Total returns the summed reserve.
func (r Result) Total() float64 {
	s := 0.0
	for _, v := range r.Reserve {
		s += v
	}
	return s
}

// cdf returns cumulative development factors to ultimate:
// cdf[j] = Π_{k≥j} f_k, with cdf[n-1] = 1.
func cdf(f []float64) []float64 {
	c := make([]float64, len(f)+1)
	c[len(f)] = 1
	for j := len(f) - 1; j >= 0; j-- {
		c[j] = c[j+1] * f[j]
	}
	return c
}

// ChainLadder projects ultimates as Ĉ_{i,n} = C_{i,latest} · Π_{k≥latest} f_k.
func ChainLadder(t Triangle) (Result, error) {
	f, err := t.Factors()
	if err != nil {
		return Result{}, err
	}
	c := cdf(f)
	n := len(t)
	r := Result{make([]float64, n), make([]float64, n), make([]float64, n)}
	for i := range t {
		last := n - i - 1
		r.Latest[i] = t[i][last]
		r.Ultimate[i] = r.Latest[i] * c[last]
		r.Reserve[i] = r.Ultimate[i] - r.Latest[i]
	}
	return r, nil
}

// BornhuetterFerguson projects ultimates as
//
//	Ult_i = C_{i,latest} + (1 − 1/CDF_latest) · apriori_i
//
// where apriori holds the a-priori expected ultimate per origin.
func BornhuetterFerguson(t Triangle, apriori []float64) (Result, error) {
	f, err := t.Factors()
	if err != nil {
		return Result{}, err
	}
	if len(apriori) != len(t) {
		return Result{}, ErrAprioriLen
	}
	for _, a := range apriori {
		if math.IsNaN(a) || math.IsInf(a, 0) {
			return Result{}, ErrNonFinite
		}
	}
	c := cdf(f)
	n := len(t)
	r := Result{make([]float64, n), make([]float64, n), make([]float64, n)}
	for i := range t {
		last := n - i - 1
		r.Latest[i] = t[i][last]
		r.Reserve[i] = (1 - 1/c[last]) * apriori[i]
		r.Ultimate[i] = r.Latest[i] + r.Reserve[i]
	}
	return r, nil
}
