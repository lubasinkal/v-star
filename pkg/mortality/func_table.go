package mortality

import (
	"errors"
	"fmt"
	"math"
)

// NewFuncTable builds a Table by sampling a user-supplied qx function for
// ages 0..maxAge. The samples are taken once, at construction time, so the
// returned Table is immutable and safe to share. This is the smallest way to
// plug in a custom mortality law without implementing MortalityTable.
func NewFuncTable(name string, maxAge int, qx func(age int) float64) (*Table, error) {
	if maxAge < 0 || qx == nil {
		return nil, errors.New("mortality: need maxAge >= 0 and a qx function")
	}
	rates := make([]float64, maxAge+1)
	for age := range rates {
		q := qx(age)
		if math.IsNaN(q) || math.IsInf(q, 0) || q < 0 || q > 1 {
			return nil, fmt.Errorf("mortality: invalid qx at age %d: %v", age, q)
		}
		rates[age] = q
	}
	return NewTable(name, rates), nil
}
