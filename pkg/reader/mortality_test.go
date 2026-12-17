package reader

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func writeMortalityCSV(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func TestLoadMortalityTable_Qx(t *testing.T) {
	path := writeMortalityCSV(t, "table.csv", "age,qx\n0,0.001\n1,0.002\n2,0.005\n")
	table, err := LoadMortalityTable(path)
	if err != nil {
		t.Fatalf("LoadMortalityTable: %v", err)
	}
	if table.Name() != "table" {
		t.Errorf("Name() = %q, want table", table.Name())
	}
	if table.MaxAge() != 2 {
		t.Errorf("MaxAge() = %d, want 2", table.MaxAge())
	}
	for age, want := range []float64{0.001, 0.002, 1} {
		if got := table.Qx(age); math.Abs(got-want) > 1e-12 {
			t.Errorf("Qx(%d) = %g, want %g", age, got, want)
		}
	}
}

func TestLoadMortalityTable_PxIsCumulative(t *testing.T) {
	path := writeMortalityCSV(t, "table.csv", "age,px\n0,1.0\n1,0.999\n2,0.997\n")
	table, err := LoadMortalityTable(path)
	if err != nil {
		t.Fatalf("LoadMortalityTable: %v", err)
	}
	// q0 = 1 - px1/px0, q1 = 1 - px2/px1, and q2 = 1 (absorbing).
	wants := []float64{0.001, 1 - 0.997/0.999, 1}
	for age, want := range wants {
		if got := table.Qx(age); math.Abs(got-want) > 1e-12 {
			t.Errorf("Qx(%d) = %g, want %g", age, got, want)
		}
	}
}

func TestLoadMortalityTable_UnsortedRows(t *testing.T) {
	path := writeMortalityCSV(t, "table.csv", "age,qx\n2,0.005\n0,0.001\n1,0.002\n")
	table, err := LoadMortalityTable(path)
	if err != nil {
		t.Fatalf("LoadMortalityTable: %v", err)
	}
	if got := table.Qx(0); got != 0.001 {
		t.Errorf("Qx(0) = %g, want 0.001", got)
	}
}

func TestStreamMortalityCSV_Qx(t *testing.T) {
	path := writeMortalityCSV(t, "table.csv", "age,qx\n0,0.001\n1,0.002\n2,0.005\n")
	var ages []int
	err := StreamMortalityCSV(path, func(age int, _ float64) { ages = append(ages, age) })
	if err != nil {
		t.Fatalf("StreamMortalityCSV: %v", err)
	}
	if len(ages) != 3 || ages[0] != 0 || ages[2] != 2 {
		t.Errorf("ages = %v, want [0 1 2]", ages)
	}
}

func TestStreamMortalityCSV_Px(t *testing.T) {
	path := writeMortalityCSV(t, "table.csv", "age,px\n0,1.0\n1,0.999\n2,0.997\n")
	type pair struct {
		age int
		qx  float64
	}
	var got []pair
	err := StreamMortalityCSV(path, func(age int, qx float64) { got = append(got, pair{age, qx}) })
	if err != nil {
		t.Fatalf("StreamMortalityCSV: %v", err)
	}
	if len(got) != 3 || got[0].age != 0 || got[2].qx != 1 {
		t.Fatalf("pairs = %v", got)
	}
	if math.Abs(got[0].qx-0.001) > 1e-12 {
		t.Errorf("qx[0] = %g, want 0.001", got[0].qx)
	}
}

func TestLoadMortalityTable_Errors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		missing bool
	}{
		{"no age", "qx\n0.1\n", false},
		{"both columns", "age,qx,px\n0,0.1,1\n", false},
		{"no rows", "age,qx\n", false},
		{"missing file", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "table.csv")
			if !tt.missing {
				if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			_, err := LoadMortalityTable(path)
			if !errors.Is(err, ErrMortalityCSV) {
				t.Errorf("err = %v, want ErrMortalityCSV", err)
			}
		})
	}
}

func TestMortalityTableName(t *testing.T) {
	if got := mortalityTableName("/tmp/table.csv"); got != "table" {
		t.Errorf("mortalityTableName = %q, want table", got)
	}
	if got := mortalityTableName("C:\\tables\\foo.csv"); got != "foo" {
		t.Errorf("mortalityTableName = %q, want foo", got)
	}
}
