package reader

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/lubasinkal/v-star/internal/benchgen"
)

const (
	benchRows = 1_000_000
	benchSeed = benchgen.DefaultSeed
)

var (
	benchOnce  sync.Once
	benchPath  string
	benchBytes int64
	benchErr   error
)

// benchmarkCensusFile generates the same bytes as
// `go run ./cmd/generate -rows 1000000 -seed 42` once per test binary.
func benchmarkCensusFile(b *testing.B) (string, int64) {
	b.Helper()
	benchOnce.Do(func() {
		dir, err := os.MkdirTemp("", "vstar-bench-")
		if err != nil {
			benchErr = err
			return
		}
		benchPath = filepath.Join(dir, "census.csv")
		f, err := os.Create(benchPath)
		if err != nil {
			benchErr = err
			return
		}
		if err := benchgen.Census(f, benchRows, benchSeed); err != nil {
			f.Close()
			benchErr = err
			return
		}
		info, err := f.Stat()
		f.Close()
		if err != nil {
			benchErr = err
			return
		}
		benchBytes = info.Size()
	})
	if benchErr != nil {
		b.Fatal(benchErr)
	}
	return benchPath, benchBytes
}

// BenchmarkStreamCensus measures parsing of the full deterministic fixture,
// including record construction in the callback. No row limit is applied.
func BenchmarkStreamCensus(b *testing.B) {
	path, size := benchmarkCensusFile(b)
	b.SetBytes(size)
	var sink int
	for b.Loop() {
		count := 0
		if err := StreamCensus(path, CSVOptions{Header: true}, func(CensusRecord) { count++ }); err != nil {
			b.Fatal(err)
		}
		sink = count
	}
	if sink != benchRows {
		b.Fatalf("parsed %d rows, want %d", sink, benchRows)
	}
	b.ReportMetric(benchRows, "rows/op")
}

// BenchmarkStreamCensusNoStore measures parsing with a minimal callback.
func BenchmarkStreamCensusNoStore(b *testing.B) {
	path, size := benchmarkCensusFile(b)
	b.SetBytes(size)
	for b.Loop() {
		if err := StreamCensus(path, CSVOptions{Header: true}, func(r CensusRecord) { _ = r.Age }); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(benchRows, "rows/op")
}

// BenchmarkStreamCSV measures generic CSV parsing into strings.
func BenchmarkStreamCSV(b *testing.B) {
	path, size := benchmarkCensusFile(b)
	b.SetBytes(size)
	var sink int
	for b.Loop() {
		count := 0
		if err := StreamCSV(path, CSVOptions{Header: true}, func([]string) { count++ }); err != nil {
			b.Fatal(err)
		}
		sink = count
	}
	if sink != benchRows {
		b.Fatalf("parsed %d rows, want %d", sink, benchRows)
	}
	b.ReportMetric(benchRows, "rows/op")
}

// BenchmarkStreamCSVRaw measures generic CSV parsing into byte slices.
func BenchmarkStreamCSVRaw(b *testing.B) {
	path, size := benchmarkCensusFile(b)
	b.SetBytes(size)
	var sink int
	for b.Loop() {
		count := 0
		if err := StreamCSVRaw(path, CSVOptions{Header: true}, func([][]byte) { count++ }); err != nil {
			b.Fatal(err)
		}
		sink = count
	}
	if sink != benchRows {
		b.Fatalf("parsed %d rows, want %d", sink, benchRows)
	}
	b.ReportMetric(benchRows, "rows/op")
}

// BenchmarkParseCensusFastBytes measures the zero-allocation census line parser.
func BenchmarkParseCensusFastBytes(b *testing.B) {
	line := []byte("30,male,term,100000.50,20")
	for b.Loop() {
		_, _ = parseCensusFastBytes(line, ',')
	}
}

// BenchmarkParseFields measures generic field splitting.
func BenchmarkParseFields(b *testing.B) {
	line := []byte("30,male,term,100000.50,20")
	for b.Loop() {
		_ = parseFields(line, ',')
	}
}

func TestParseCensusFastBytesCorrectness(t *testing.T) {
	tests := []struct {
		line  string
		sex   string
		pType string
		age   int
		sum   float64
		term  int
	}{
		{"30,male,term,100000.50,20", "male", "term", 30, 100000.50, 20},
		{"25,female,endowment,50000.00,10", "female", "endowment", 25, 50000.00, 10},
		{"65,male,whole,75000.75,5", "male", "whole", 65, 75000.75, 5},
		{"40,female,term,1234567.89,30", "female", "term", 40, 1234567.89, 30},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			record, err := parseCensusFastBytes([]byte(tt.line), ',')
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if record.Age != tt.age || record.Sex != tt.sex || record.PolicyType != tt.pType ||
				record.SumAssured != tt.sum || record.Term != tt.term {
				t.Errorf("record = %+v", record)
			}
		})
	}
}

func TestParseFieldsCorrectness(t *testing.T) {
	fields := parseFields([]byte("30,male,term,100000.50,20"), ',')
	want := []string{"30", "male", "term", "100000.50", "20"}
	if len(fields) != len(want) {
		t.Fatalf("got %d fields, want %d: %v", len(fields), len(want), fields)
	}
	for i := range want {
		if fields[i] != want[i] {
			t.Errorf("field %d = %q, want %q", i, fields[i], want[i])
		}
	}
}

func TestParseFieldsQuoted(t *testing.T) {
	fields := parseFields([]byte(`30,"male,intersex",term,100000.50,20`), ',')
	if len(fields) != 5 {
		t.Fatalf("got %d fields, want 5: %v", len(fields), fields)
	}
	if fields[1] != `"male,intersex"` {
		t.Errorf("field 1 = %q", fields[1])
	}
}
