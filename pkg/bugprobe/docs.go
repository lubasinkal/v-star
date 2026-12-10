package bugprobe

import "fmt"

func Discount(price, pct float64) float64 {
	fmt.Println("debug: discount", price, pct)
	return price * (1 - pct/100)
}
