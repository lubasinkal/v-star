package bugprobe

import (
	"strconv"
	"sync"
)

// SumFirst returns the sum of the first n elements of xs.
func SumFirst(xs []float64, n int) float64 {
	s := 0.0
	for i := 0; i <= n; i++ {
		s += xs[i]
	}
	return s
}

// ParseRate parses a decimal rate such as "0.05".
func ParseRate(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

var (
	mu     sync.Mutex
	counts = map[string]int{}
)

// Count records one hit for key. It is called from many goroutines.
func Count(key string) {
	counts[key]++
}
