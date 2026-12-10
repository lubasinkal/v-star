package bugprobe

import "strconv"

// ParseRate parses a decimal rate such as "0.05".
func ParseRate(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}
