package mortality

// MortalityTable defines the interface for mortality data access.
// Implementations provide mortality rates (qx), survival probabilities (px),
// curtate life expectancy (ex), survivor count (lx), and the maximum age.
// The interface contains calculations only; loading data from CSV is the
// responsibility of pkg/reader.
type MortalityTable interface {
	Qx(age int) float64
	Px(age int, term int) float64
	MaxAge() int
	Ex(age int) float64
	Lx(age int) float64
}

// Table implements MortalityTable using slices of mortality rates.
// Uses radix 100000 for lx (survival count) calculations.
type Table struct {
	name   string
	qx     []float64
	lx     []float64
	ex     []float64
	maxAge int
}

// NewTable constructs a Table from a slice of qx (probability of death) values.
// Computes lx internally using radix 100000. Index 0 corresponds to age 0.
// Pre-computes curtate expectation of life ex via recurrence.
// Returns a Table with maxAge -1 if qx is nil or empty.
func NewTable(name string, qx []float64) *Table {
	maxAge := -1
	if len(qx) > 0 {
		maxAge = len(qx) - 1
	}
	lx := make([]float64, max(len(qx), 1))
	lx[0] = 100000
	for i := 1; i < len(qx); i++ {
		lx[i] = lx[i-1] * (1 - qx[i-1])
	}
	ex := make([]float64, len(lx))
	for age := maxAge - 1; age >= 0; age-- {
		if lx[age] == 0 {
			continue // nobody alive at this age, so ex stays 0
		}
		p := lx[age+1] / lx[age]
		ex[age] = p * (1 + ex[age+1])
	}
	return &Table{
		name:   name,
		qx:     qx,
		lx:     lx,
		ex:     ex,
		maxAge: maxAge,
	}
}

// Qx returns the probability of death between age x and x+1.
// Returns 0 for out-of-range ages or nil table.
func (t *Table) Qx(age int) float64 {
	if t == nil || age < 0 || age > t.maxAge {
		return 0
	}
	if age >= len(t.qx) {
		return 0
	}
	return t.qx[age]
}

// Px returns the cumulative survival probability over term years from age.
// Returns 1 for term <= 0, and 0 when age + term exceeds maxAge.
// Uses pre-computed lx table for O(1) lookup instead of O(term) iteration.
func (t *Table) Px(age int, term int) float64 {
	if t == nil || age < 0 || term <= 0 {
		return 1
	}
	endAge := age + term
	if endAge > t.maxAge || t.lx[age] == 0 {
		return 0
	}
	return t.lx[endAge] / t.lx[age]
}

// Ex returns the curtate expectation of life at the given age.
// Uses a pre-computed table computed via recurrence at construction time.
func (t *Table) Ex(age int) float64 {
	if t == nil || age < 0 || age > t.maxAge {
		return 0
	}
	return t.ex[age]
}

// MaxAge returns the maximum age defined in the table.
func (t *Table) MaxAge() int {
	if t == nil {
		return -1
	}
	return t.maxAge
}

// Name returns the table name.
func (t *Table) Name() string {
	if t == nil {
		return ""
	}
	return t.name
}

// Lx returns the number of lives surviving to the given age from radix 100000.
func (t *Table) Lx(age int) float64 {
	if t == nil || age < 0 || age > t.maxAge {
		return 0
	}
	return t.lx[age]
}

// compile-time check: *Table satisfies MortalityTable
var _ MortalityTable = (*Table)(nil)
