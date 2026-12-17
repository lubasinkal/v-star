package reader

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/lubasinkal/v-star/pkg/mortality"
)

// ErrMortalityCSV is returned when a mortality CSV has an invalid layout or
// invalid values. Callers can test for it with errors.Is.
var ErrMortalityCSV = errors.New("reader: invalid mortality CSV")

// mortalityRow is one parsed row of a mortality CSV. The px value is the
// cumulative survival probability l_x/l_0, not the one-year probability p_x.
type mortalityRow struct {
	age   int
	value float64
	qx    bool
}

// LoadMortalityTable loads a Table from a CSV with an "age" column and either
// a "qx" column (one-year death probability) or a "px" column (cumulative
// survival probability l_x/l_0). The final age is absorbing (qx = 1).
func LoadMortalityTable(filepath string) (*mortality.Table, error) {
	rows, err := readMortalityRows(filepath)
	if err != nil {
		return nil, err
	}
	return mortality.NewTable(mortalityTableName(filepath), rowsToQx(rows)), nil
}

// StreamMortalityCSV calls fn for each age/qx pair in a mortality CSV.
// Columns and px interpretation are the same as for LoadMortalityTable.
func StreamMortalityCSV(filepath string, fn func(age int, qx float64)) error {
	rows, err := readMortalityRows(filepath)
	if err != nil {
		return err
	}
	for age, qx := range rowsToQx(rows) {
		fn(age, qx)
	}
	return nil
}

func readMortalityRows(path string) ([]mortalityRow, error) {
	headers, err := GetHeaders(path, ',')
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMortalityCSV, err)
	}
	col := make(map[string]int, len(headers))
	for i, h := range headers {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	ageIdx, hasAge := col["age"]
	qxIdx, hasQx := col["qx"]
	pxIdx, hasPx := col["px"]
	if !hasAge {
		return nil, fmt.Errorf("%w: age column required", ErrMortalityCSV)
	}
	if hasQx == hasPx {
		return nil, fmt.Errorf("%w: need exactly one of qx or px columns", ErrMortalityCSV)
	}

	valueIdx := qxIdx
	if hasPx {
		valueIdx = pxIdx
	}

	var rows []mortalityRow
	err = StreamCSV(path, CSVOptions{Header: true}, func(fields []string) {
		if ageIdx >= len(fields) || valueIdx >= len(fields) {
			return
		}
		age, errA := strconv.Atoi(strings.TrimSpace(fields[ageIdx]))
		value, errV := strconv.ParseFloat(strings.TrimSpace(fields[valueIdx]), 64)
		if errA != nil || errV != nil || age < 0 || !isFinite(value) || value < 0 || value > 1 {
			return
		}
		rows = append(rows, mortalityRow{age: age, value: value, qx: hasQx})
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMortalityCSV, err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%w: no valid rows", ErrMortalityCSV)
	}

	slices.SortFunc(rows, func(a, b mortalityRow) int { return a.age - b.age })
	// A later row for the same age wins; this makes parsing deterministic.
	unique := rows[:0]
	for _, row := range rows {
		if len(unique) > 0 && unique[len(unique)-1].age == row.age {
			unique[len(unique)-1] = row
			continue
		}
		unique = append(unique, row)
	}
	return unique, nil
}

func rowsToQx(rows []mortalityRow) []float64 {
	maxAge := rows[len(rows)-1].age
	qx := make([]float64, maxAge+1)
	if rows[0].qx {
		for _, row := range rows {
			qx[row.age] = row.value
		}
		qx[maxAge] = 1
		return qx
	}

	// px is cumulative survival l_x/l_0: q_x = 1 - px[x+1]/px[x].
	for i, row := range rows[:len(rows)-1] {
		next := rows[i+1]
		if row.value > 0 {
			qx[row.age] = 1 - next.value/row.value
		}
	}
	qx[maxAge] = 1
	return qx
}

func mortalityTableName(path string) string {
	// Accept both native and Windows separators so table names are portable.
	name := strings.ReplaceAll(path, "\\", "/")
	name = filepath.Base(name)
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
