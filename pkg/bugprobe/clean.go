package bugprobe

import "errors"

// ErrBadPercent reports a discount percentage outside 0 to 100.
var ErrBadPercent = errors.New("bugprobe: percentage must be between 0 and 100")

// SafeDiscount returns price reduced by pct percent.
// Formula: price * (1 - pct/100).
func SafeDiscount(price, pct float64) (float64, error) {
	if pct < 0 || pct > 100 {
		return 0, ErrBadPercent
	}
	return price * (1 - pct/100), nil
}
