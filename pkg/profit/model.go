package profit

import (
	"errors"
	"fmt"
	"math"

	"github.com/lubasinkal/v-star/pkg/rates"
)

// Cashflow is one year of a user-supplied profit model. Time is the 0-based
// year index. Premium, Expenses and Claims are per policy in force at the
// start of the year; profit is (Premium − Expenses) accumulated one year at
// the earned rate, minus Claims.
//
// Survival is the probability that the policy is in force at the start of the
// year. Zero means "not supplied" and is treated as 1; a death benefit or
// lapse effect should instead be represented in Claims/Expenses.
type Cashflow struct {
	Time     int
	Premium  float64
	Expenses float64
	Claims   float64
	Survival float64
}

// CashflowModel is the hook for user-defined cashflow projections. Term is the
// number of years and At returns the cashflow for year t in [0, Term).
type CashflowModel interface {
	Term() int
	At(t int) Cashflow
}

// CashflowSlice adapts a static slice to CashflowModel.
type CashflowSlice []Cashflow

// Term implements CashflowModel.
func (m CashflowSlice) Term() int { return len(m) }

// At implements CashflowModel. Out-of-range years return a zero Cashflow.
func (m CashflowSlice) At(t int) Cashflow {
	if t < 0 || t >= len(m) {
		return Cashflow{}
	}
	return m[t]
}

// RunModel projects profit from a user-supplied cashflow model. It returns
// the same Results type as Run, but the caller controls every cashflow.
func RunModel(model CashflowModel, earnedRate, discountRate float64) (Results, error) {
	if model == nil {
		return Results{}, errors.New("profit: nil cashflow model")
	}
	term := model.Term()
	if term <= 0 {
		return Results{}, errors.New("profit: cashflow model must have positive term")
	}
	if !validRate(earnedRate) || !validRate(discountRate) {
		return Results{}, errors.New("profit: rates must be finite and greater than -1")
	}

	disc := rates.NewRateConverter(discountRate)
	growth := 1 + earnedRate
	signature := make([]float64, term)
	vector := make([]float64, term)
	cumulative := make([]float64, term)
	pvProfits, pvPremiums := 0.0, 0.0

	for t := range term {
		cf := model.At(t)
		survival := cf.Survival
		if survival == 0 {
			survival = 1
		}
		if survival < 0 || survival > 1 || !isFinite(survival) {
			return Results{}, fmt.Errorf("profit: invalid survival at t=%d: %v", t, cf.Survival)
		}

		endProfit := (cf.Premium-cf.Expenses)*growth - cf.Claims
		weighted := endProfit * survival
		vector[t] = endProfit
		signature[t] = weighted
		if t == 0 {
			cumulative[t] = weighted
		} else {
			cumulative[t] = cumulative[t-1] + weighted
		}
		pvProfits += weighted * disc.Discount(t+1)
		pvPremiums += cf.Premium * survival * disc.Discount(t)
	}

	margin := 0.0
	if pvPremiums > 0 {
		margin = pvProfits / pvPremiums
	}
	payback := 0
	cumDiscounted := 0.0
	for t := range term {
		cumDiscounted += signature[t] * disc.Discount(t+1)
		if cumDiscounted > 0 && payback == 0 {
			payback = t + 1
		}
	}

	return Results{
		ProfitSignature:  signature,
		CumulativeProfit: cumulative,
		ProfitVector:     vector,
		PVOfProfits:      pvProfits,
		PVOfPremiums:     pvPremiums,
		ProfitMargin:     margin,
		IRR:              findIRR(signature, discountRate),
		PaybackYear:      payback,
	}, nil
}

func validRate(rate float64) bool {
	return isFinite(rate) && rate > -1
}

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
