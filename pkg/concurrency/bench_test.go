package concurrency

import (
	"testing"

	"github.com/lubasinkal/v-star/pkg/rates"
)

type pvRecord struct {
	sum  float64
	term int
}

func benchmarkPVRecords() []pvRecord {
	records := make([]pvRecord, 10000)
	for i := range records {
		records[i] = pvRecord{sum: 100000 + float64(i), term: 1 + i%30}
	}
	return records
}

// BenchmarkPresentValueBatch measures a serial present-value loop over 10k
// policies; it is the baseline for the worker-pool benchmark.
func BenchmarkPresentValueBatch(b *testing.B) {
	records := benchmarkPVRecords()
	conv := rates.NewRateConverter(0.05)
	var sink float64
	for b.Loop() {
		total := 0.0
		for _, r := range records {
			total += conv.PresentValue(r.sum, r.term)
		}
		sink = total
	}
	if sink == 0 {
		b.Fatal("unexpected zero total")
	}
	b.ReportMetric(float64(len(records)), "pv/op")
}

// BenchmarkPresentValueWorkerPool measures parallel present values through the
// exported worker pool API.
func BenchmarkPresentValueWorkerPool(b *testing.B) {
	records := benchmarkPVRecords()
	conv := rates.NewRateConverter(0.05)
	wp := NewWorkerPool(0, func(r pvRecord) float64 {
		return conv.PresentValue(r.sum, r.term)
	})
	var sink float64
	for b.Loop() {
		sink = wp.ProcessBatch(records)
	}
	if sink == 0 {
		b.Fatal("unexpected zero total")
	}
	b.ReportMetric(float64(len(records)), "pv/op")
}
