package mortality

import "errors"

// SelectTable is a select-and-ultimate mortality table. For the first
// SelectPeriod years after selection (e.g. underwriting) the rate depends on
// both the age at selection and the duration; afterwards the ultimate
// table applies on attained age:
//
//	q_[x]+s = Select[x][s]   for s < SelectPeriod
//	q_x+s   = Ultimate.Qx(x+s) otherwise
type SelectTable struct {
	SelectPeriod int
	// Select[x] holds the select rates for age at selection x
	// (index = age). Each row has SelectPeriod entries.
	Select   [][]float64
	Ultimate MortalityTable
}

// NewSelectTable validates and builds a select-and-ultimate table.
func NewSelectTable(period int, sel [][]float64, ult MortalityTable) (*SelectTable, error) {
	if period < 1 || ult == nil {
		return nil, errors.New("mortality: need period >= 1 and an ultimate table")
	}
	for _, row := range sel {
		if len(row) != period {
			return nil, errors.New("mortality: each select row needs `period` entries")
		}
	}
	return &SelectTable{SelectPeriod: period, Select: sel, Ultimate: ult}, nil
}

// Qx returns the death probability for a life selected at age x who is
// now `duration` years into the policy.
func (s *SelectTable) Qx(x, duration int) float64 {
	if duration < 0 {
		return 0
	}
	if duration < s.SelectPeriod && x >= 0 && x < len(s.Select) {
		return s.Select[x][duration]
	}
	return s.Ultimate.Qx(x + duration)
}

// Px returns the probability a life selected at age x, now at duration d,
// survives t more years: Π (1 − q_[x]+d+k) for k = 0..t-1.
func (s *SelectTable) Px(x, duration, t int) float64 {
	p := 1.0
	for k := 0; k < t; k++ {
		p *= 1 - s.Qx(x, duration+k)
	}
	return p
}
