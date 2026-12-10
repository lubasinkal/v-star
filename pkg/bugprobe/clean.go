package bugprobe

// SafeDiscount returns price minus the percentage pct, without debug output.
func SafeDiscount(price, pct float64) float64 {
	return price * (1 - pct/100)
}
