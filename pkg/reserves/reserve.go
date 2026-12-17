package reserves

import (
	"github.com/lubasinkal/v-star/pkg/annuities"
	"github.com/lubasinkal/v-star/pkg/rates"
)

// MortalityView is the consumer-owned slice of mortality data needed by this
// package. It is deliberately smaller than mortality.MortalityTable so users
// can supply their own survival model without extra methods.
type MortalityView interface {
	Qx(age int) float64
	Px(age int, term int) float64
	MaxAge() int
}

// PolicySpec defines the parameters for a life insurance policy.
type PolicySpec struct {
	Age        int
	Term       int
	SumAssured float64
	Premium    float64
}

// NetPremiumReserve returns the net premium reserve at the end of the first
// policy year, per policy in force. The net level premium is derived from the
// equivalence principle; PolicySpec.Premium is ignored.
//
// Use NetPremiumReserveAt for an explicit valuation date.
func NetPremiumReserve(policy PolicySpec, discount rates.DiscountFactor, mort MortalityView) float64 {
	return NetPremiumReserveAt(policy, 1, discount, mort)
}

// NetPremiumReserveAt returns the prospective net premium reserve at integer
// duration t (0 <= t < term). The net level premium is
//
//	P = SA · A¹_{x:n} / ä_{x:n}
//
// and the reserve at t is
//
//	V_t = SA · A¹_{x+t:n-t} − P · ä_{x+t:n-t}
//
// where A¹ is the term-insurance NSP and ä is the annuity-due. At t = 0 the
// equivalence principle gives V_0 = 0.
func NetPremiumReserveAt(policy PolicySpec, duration int, discount rates.DiscountFactor, mort MortalityView) float64 {
	age, term, sa := policy.Age, policy.Term, policy.SumAssured
	if age < 0 || term <= 0 || sa <= 0 || duration < 0 || duration >= term {
		return 0
	}

	calc := annuities.NewAnnuityCalculator(discount, mort)
	due := calc.TermDue(age, term, 1)
	if due <= 0 {
		return 0
	}
	netPremium := calc.TermNSP(age, term, sa) / due

	return ProspectiveReserve(PolicySpec{
		Age:        age + duration,
		Term:       term - duration,
		SumAssured: sa,
		Premium:    netPremium,
	}, discount, mort)
}

// GrossPremiumReserve calculates the gross premium reserve (NPR + expense reserve).
func GrossPremiumReserve(policy PolicySpec, expenses float64, discount rates.DiscountFactor, mort MortalityView) float64 {
	npr := NetPremiumReserve(policy, discount, mort)

	annuityCalc := annuities.NewAnnuityCalculator(discount, mort)
	expenseAnnuity := annuityCalc.TermImmediate(policy.Age, policy.Term, expenses)
	expenseReserve := expenseAnnuity - expenses

	return npr + expenseReserve
}

// ProspectiveReserve calculates the reserve as future benefits minus future premiums.
//
// Uses the term insurance NSP (death benefit weighted by mortality probability)
// for benefits and a term annuity-due (payments at start of year) for premiums.
func ProspectiveReserve(policy PolicySpec, discount rates.DiscountFactor, mort MortalityView) float64 {
	age := policy.Age
	term := policy.Term
	sa := policy.SumAssured
	prem := policy.Premium

	if age < 0 || term <= 0 || sa <= 0 || prem <= 0 {
		return 0
	}

	calc := annuities.NewAnnuityCalculator(discount, mort)

	futureBenefits := calc.TermNSP(age, term, sa)
	futurePremiums := calc.TermDue(age, term, prem)

	return futureBenefits - futurePremiums
}

// RetrospectiveReserve calculates the reserve using the retrospective (Fackler) method.
//
// The reserve is built year by year using the recursive formula:
//
//	V_t = [(V_{t-1} + P) * (1+i) - SA * qx] / px
//
// Each year: premiums collected, interest earned, death claims paid,
// then the remaining assets are spread across survivors.
func RetrospectiveReserve(policy PolicySpec, discount rates.DiscountFactor, mort MortalityView) float64 {
	age := policy.Age
	term := policy.Term
	sa := policy.SumAssured
	prem := policy.Premium

	if age < 0 || term <= 0 || sa <= 0 || prem <= 0 {
		return 0
	}

	v1 := discount.Discount(1) // v = 1/(1+i)
	accFactor := 1 / v1        // (1+i)

	V := 0.0
	currentAge := age
	for y := 1; y <= term; y++ {
		qx := mort.Qx(currentAge)
		px := mort.Px(currentAge, 1)
		if px <= 0 {
			break
		}
		// V_t = [(V_{t-1} + P) * (1+i) - SA * qx] / px
		V = ((V+prem)*accFactor - sa*qx) / px
		currentAge++
	}
	return V
}
