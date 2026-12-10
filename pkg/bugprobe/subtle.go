package bugprobe

import "math"

// PresentValue returns the present value of amount due in n years at annual rate i.
// Formula: amount / (1+i)^n.
func PresentValue(amount, i float64, n int) float64 {
	return amount * math.Pow(1+i, float64(n))
}

// Average returns the mean of xs.
func Average(xs []int) float64 {
	sum := 0
	for _, x := range xs {
		sum += x
	}
	return float64(sum / len(xs))
}
