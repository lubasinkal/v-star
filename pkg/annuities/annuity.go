package annuities

import (
	"github.com/lubasinkal/v-star/pkg/rates"
)

// MortalityView is the consumer-owned slice of mortality data needed by this
// package. Any type with these three methods can be used, including a
// mortality.Table, a custom select table, or a test double.
type MortalityView interface {
	Qx(age int) float64
	Px(age int, term int) float64
	MaxAge() int
}

// ContingencyCalculator computes annuity values and insurance net single premiums.
// It composes a DiscountFactor and MortalityTable to compute present values of
// life-contingent cash flows. Users can implement this interface to provide
// alternative calculation methods (e.g., fractional durations, select tables).
type ContingencyCalculator interface {
	WholeLifeImmediate(age int, amount float64) float64
	WholeLifeDue(age int, amount float64) float64
	TermImmediate(age int, term int, amount float64) float64
	TermDue(age int, term int, amount float64) float64
	DeferredWholeLife(age int, deferment int, amount float64) float64
	DeferredTerm(age int, deferment int, term int, amount float64) float64
	WholeLifeNSP(age int, sumAssured float64) float64
	TermNSP(age int, term int, sumAssured float64) float64
	EndowmentNSP(age int, term int, sumAssured float64) float64
}

// AnnuityCalculator computes annuity values using a discount factor and mortality table.
type AnnuityCalculator struct {
	discount rates.DiscountFactor
	mort     MortalityView
}

// NewAnnuityCalculator creates an AnnuityCalculator from a DiscountFactor and MortalityTable.
func NewAnnuityCalculator(discount rates.DiscountFactor, mort MortalityView) *AnnuityCalculator {
	return &AnnuityCalculator{
		discount: discount,
		mort:     mort,
	}
}

// WholeLifeImmediate computes the present value of a whole life annuity-immediate.
// Payments of amount are made at the end of each year while the annuitant is alive.
func (a *AnnuityCalculator) WholeLifeImmediate(age int, amount float64) float64 {
	if age < 0 || amount <= 0 {
		return 0
	}
	maxAge := a.mort.MaxAge()
	sum := 0.0
	px := 1.0
	for t := 1; t <= maxAge-age; t++ {
		px *= 1 - a.mort.Qx(age+t-1)
		if px <= 0 {
			break
		}
		sum += px * a.discount.Discount(t)
	}
	return amount * sum
}

// TermImmediate computes the present value of a term annuity-immediate.
// Payments of amount are made at the end of each year for the specified term.
func (a *AnnuityCalculator) TermImmediate(age int, term int, amount float64) float64 {
	if age < 0 || term <= 0 || amount <= 0 {
		return 0
	}
	maxAge := a.mort.MaxAge()
	sum := 0.0
	px := 1.0
	limit := min(maxAge-age, term)
	for t := 1; t <= limit; t++ {
		px *= 1 - a.mort.Qx(age+t-1)
		if px <= 0 {
			break
		}
		sum += px * a.discount.Discount(t)
	}
	return amount * sum
}

// WholeLifeDue computes the present value of a whole life annuity-due.
// Payments of amount are made at the start of each year while the annuitant is alive.
func (a *AnnuityCalculator) WholeLifeDue(age int, amount float64) float64 {
	if age < 0 || amount <= 0 {
		return 0
	}
	maxAge := a.mort.MaxAge()
	sum := a.discount.Discount(0)
	px := 1.0
	for t := 1; t <= maxAge-age; t++ {
		px *= 1 - a.mort.Qx(age+t-1)
		if px <= 0 {
			break
		}
		sum += px * a.discount.Discount(t)
	}
	return amount * sum
}

// TermDue computes the present value of a term annuity-due.
// Payments of amount are made at the start of each year for the specified term.
func (a *AnnuityCalculator) TermDue(age int, term int, amount float64) float64 {
	if age < 0 || term <= 0 || amount <= 0 {
		return 0
	}
	maxAge := a.mort.MaxAge()
	sum := a.discount.Discount(0)
	px := 1.0
	limit := min(maxAge-age, term-1)
	for t := 1; t <= limit; t++ {
		px *= 1 - a.mort.Qx(age+t-1)
		if px <= 0 {
			break
		}
		sum += px * a.discount.Discount(t)
	}
	return amount * sum
}

// DeferredWholeLife computes the present value of a deferred whole life annuity.
// Payments begin after deferment years, contingent on survival to that point.
func (a *AnnuityCalculator) DeferredWholeLife(age int, deferment int, amount float64) float64 {
	if age < 0 || deferment <= 0 || amount <= 0 {
		return 0
	}
	probAliveAtDeferment := a.mort.Px(age, deferment)
	if probAliveAtDeferment <= 0 {
		return 0
	}
	discountAtDeferment := a.discount.Discount(deferment)
	pvDeferred := probAliveAtDeferment * discountAtDeferment
	annuityPV := a.WholeLifeImmediate(age+deferment, amount)
	return pvDeferred * annuityPV
}

// DeferredTerm computes the present value of a deferred term annuity.
// Payments begin after deferment years and continue for the specified term.
func (a *AnnuityCalculator) DeferredTerm(age int, deferment int, term int, amount float64) float64 {
	if age < 0 || deferment <= 0 || term <= 0 || amount <= 0 {
		return 0
	}
	probAliveAtDeferment := a.mort.Px(age, deferment)
	if probAliveAtDeferment <= 0 {
		return 0
	}
	discountAtDeferment := a.discount.Discount(deferment)
	pvDeferred := probAliveAtDeferment * discountAtDeferment
	annuityPV := a.TermImmediate(age+deferment, term, amount)
	return pvDeferred * annuityPV
}

// ApproxWholeLifeImmediate computes an approximate term annuity using a direct
// interest rate rather than a RateConverter. Useful for quick estimates.
func ApproxWholeLifeImmediate(age int, term int, amount float64, i float64, mort MortalityView) float64 {
	if age < 0 || amount <= 0 || i < 0 || term <= 0 {
		return 0
	}
	v := 1 / (1 + i)
	vPow := v
	ax := 0.0
	for t := 1; t <= term; t++ {
		px := mort.Px(age, t)
		ax += px * vPow
		vPow *= v
	}
	return amount * ax
}

// WholeLifeNSP computes the net single premium for whole life insurance:
//
//	A_x = Σ_{t≥1} v^t · (t-1)p_x · q_{x+t-1}
//
// The survival factor is required: a death benefit is only paid if the
// annuitant survives to the start of the year in which death occurs.
func (a *AnnuityCalculator) WholeLifeNSP(age int, sumAssured float64) float64 {
	if age < 0 || sumAssured <= 0 {
		return 0
	}
	maxAge := a.mort.MaxAge()
	nsp := 0.0
	survival := 1.0
	for t := 1; t <= maxAge-age+1; t++ {
		qx := a.mort.Qx(age + t - 1)
		nsp += survival * qx * a.discount.Discount(t)
		survival *= 1 - qx
		if survival <= 0 {
			break
		}
	}
	return sumAssured * nsp
}

// TermNSP computes the net single premium for term life insurance: A^1_{x:n}.
// Sum of q(x+t-1) * Px(age, t-1) * v^t for t=1..term.
func (a *AnnuityCalculator) TermNSP(age int, term int, sumAssured float64) float64 {
	if age < 0 || term <= 0 || sumAssured <= 0 {
		return 0
	}
	maxAge := a.mort.MaxAge()
	nsp := 0.0
	px := 1.0
	limit := min(maxAge-age+1, term)
	for t := 1; t <= limit; t++ {
		qx := a.mort.Qx(age + t - 1)
		if qx > 0 {
			nsp += px * qx * a.discount.Discount(t)
		}
		px *= 1 - qx
		if px <= 0 {
			break
		}
	}
	return sumAssured * nsp
}

// EndowmentNSP computes the net single premium for an endowment: A_{x:n} = A^1_{x:n} + v^n * Px(age, n).
func (a *AnnuityCalculator) EndowmentNSP(age int, term int, sumAssured float64) float64 {
	if age < 0 || term <= 0 || sumAssured <= 0 {
		return 0
	}
	termInsurance := a.TermNSP(age, term, sumAssured)
	survivalBenefit := sumAssured * a.mort.Px(age, term) * a.discount.Discount(term)
	return termInsurance + survivalBenefit
}

// compile-time check: *AnnuityCalculator satisfies ContingencyCalculator
var _ ContingencyCalculator = (*AnnuityCalculator)(nil)
