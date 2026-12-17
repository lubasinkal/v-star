package rates

// DiscountFunc adapts a function to the DiscountFactor interface. It lets users
// supply a custom curve without defining a new type. The function is called
// verbatim, including for term <= 0.
type DiscountFunc func(term int) float64

// Discount implements DiscountFactor.
func (f DiscountFunc) Discount(term int) float64 {
	if f == nil {
		return 0
	}
	return f(term)
}

// NewDiscountFunc returns a DiscountFactor backed by fn.
func NewDiscountFunc(fn func(term int) float64) DiscountFunc {
	return DiscountFunc(fn)
}

var _ DiscountFactor = DiscountFunc(nil)
