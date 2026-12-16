// Package claims implements deterministic claims reserving on cumulative
// run-off triangles: chain-ladder and Bornhuetter–Ferguson.
//
// A triangle has one row per origin period and one column per development
// period. Row i holds len(t)-i observed cumulative values; the latest diagonal
// is the last element of each row. Results are validated against the
// Taylor–Ashe published triangle in the tests.
//
//	tri := claims.Triangle{{100, 150, 165}, {110, 168}, {120}}
//	result, err := claims.ChainLadder(tri)
package claims
