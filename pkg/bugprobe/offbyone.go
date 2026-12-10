package bugprobe

// SumFirst returns the sum of the first n elements of xs.
func SumFirst(xs []float64, n int) float64 {
	s := 0.0
	for i := 0; i <= n; i++ {
		s += xs[i]
	}
	return s
}
