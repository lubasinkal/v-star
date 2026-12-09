// Package credibility implements limited-fluctuation and Bühlmann /
// Bühlmann–Straub credibility.
package credibility

import (
	"errors"
	"math"
)

// LimitedFluctuation returns Z = min(1, √(n/nFull)) (square-root rule).
func LimitedFluctuation(n, nFull float64) (float64, error) {
	if n < 0 || nFull <= 0 || !isFinite(n) || !isFinite(nFull) {
		return 0, errors.New("credibility: need n >= 0 and nFull > 0")
	}
	return math.Min(1, math.Sqrt(n/nFull)), nil
}

// Result of a Bühlmann–Straub analysis.
type Result struct {
	Mu      float64   // collective mean μ̂
	EPV     float64   // expected process variance ŝ² = E[σ²(Θ)]
	VHM     float64   // variance of hypothetical means â = Var[μ(Θ)]
	K       float64   // ŝ²/â
	Z       []float64 // credibility factor per risk
	Premium []float64 // Z_i·X̄_i + (1−Z_i)·μ̂
}

// BuhlmannStraub estimates credibility premiums. x[i][j] is the observation
// for risk i in period j with exposure weight w[i][j] (> 0). Use unit
// weights for the classical Bühlmann model. Estimators:
//
//	ŝ² = Σ_i Σ_j w_ij (x_ij − X̄_i)² / Σ_i (n_i − 1)
//	â  = [Σ_i w_i (X̄_i − X̄)² − (r−1)ŝ²] / (w − Σ_i w_i²/w)
//	Z_i = w_i/(w_i + ŝ²/â),  P_i = Z_i X̄_i + (1−Z_i) X̄
//
// Premiums shrink toward the exposure-weighted overall mean X̄ (Mu).
// If â ≤ 0 (no detectable heterogeneity) Z is set to 0.
func BuhlmannStraub(x, w [][]float64) (Result, error) {
	r := len(x)
	if r < 2 || len(w) != r {
		return Result{}, errors.New("credibility: need >=2 risks and matching weights")
	}
	wi := make([]float64, r)
	xi := make([]float64, r)
	var wt, xw, ssq float64
	var dof int
	for i := range x {
		if len(x[i]) < 1 || len(w[i]) != len(x[i]) {
			return Result{}, errors.New("credibility: ragged or empty input")
		}
		for j := range x[i] {
			if w[i][j] <= 0 || !isFinite(w[i][j]) || !isFinite(x[i][j]) {
				return Result{}, errors.New("credibility: weights must be > 0 and all values finite")
			}
			wi[i] += w[i][j]
			xi[i] += w[i][j] * x[i][j]
		}
		xi[i] /= wi[i]
		for j := range x[i] {
			d := x[i][j] - xi[i]
			ssq += w[i][j] * d * d
		}
		dof += len(x[i]) - 1
		wt += wi[i]
		xw += wi[i] * xi[i]
	}
	if dof == 0 {
		return Result{}, errors.New("credibility: need at least two periods for some risk")
	}
	mu := xw / wt
	epv := ssq / float64(dof)
	var between, w2 float64
	for i := range x {
		d := xi[i] - mu
		between += wi[i] * d * d
		w2 += wi[i] * wi[i]
	}
	vhm := (between - float64(r-1)*epv) / (wt - w2/wt)
	res := Result{Mu: mu, EPV: epv, VHM: vhm, Z: make([]float64, r), Premium: make([]float64, r)}
	if vhm > 0 {
		res.K = epv / vhm
	} else {
		res.K = math.Inf(1)
	}
	for i := range x {
		if vhm > 0 {
			res.Z[i] = wi[i] / (wi[i] + res.K)
		}
		res.Premium[i] = res.Z[i]*xi[i] + (1-res.Z[i])*mu
	}
	return res, nil
}

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
