// Package credibility implements limited-fluctuation and Bühlmann /
// Bühlmann–Straub credibility.
//
// Use LimitedFluctuation for the square-root rule and BuhlmannStraub for
// exposure-weighted credibility premiums. Inputs are finite observations and
// positive exposure weights; invalid inputs return errors.
//
//	r, err := credibility.BuhlmannStraub([][]float64{{1, 2, 3}, {5, 6, 7}},
//		[][]float64{{1, 1, 1}, {1, 1, 1}})
package credibility
