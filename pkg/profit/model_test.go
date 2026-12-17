package profit_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/lubasinkal/v-star/pkg/profit"
)

type customModel struct{}

func (customModel) Term() int { return 2 }

func (customModel) At(t int) profit.Cashflow {
	if t == 0 {
		return profit.Cashflow{Time: 0, Premium: 1000, Expenses: 200, Survival: 1}
	}
	return profit.Cashflow{Time: 1, Premium: 800, Expenses: 100, Claims: 300, Survival: 0.5}
}

func TestRunModel(t *testing.T) {
	got, err := profit.RunModel(customModel{}, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ProfitSignature) != 2 || got.ProfitSignature[0] != 800 || got.ProfitSignature[1] != 200 {
		t.Errorf("signature = %v, want [800 200]", got.ProfitSignature)
	}
	if math.Abs(got.PVOfProfits-1000) > 1e-12 || math.Abs(got.PVOfPremiums-1400) > 1e-12 {
		t.Errorf("PVs = %v / %v", got.PVOfProfits, got.PVOfPremiums)
	}
	if math.Abs(got.ProfitMargin-1000.0/1400.0) > 1e-12 {
		t.Errorf("margin = %v", got.ProfitMargin)
	}
	if got.PaybackYear != 1 {
		t.Errorf("payback = %d, want 1", got.PaybackYear)
	}
}

func TestRunModel_Errors(t *testing.T) {
	if _, err := profit.RunModel(nil, 0, 0); err == nil {
		t.Error("expected error for nil model")
	}
	if _, err := profit.RunModel(profit.CashflowSlice{}, 0, 0); err == nil {
		t.Error("expected error for empty model")
	}
	if _, err := profit.RunModel(customModel{}, -2, 0); err == nil {
		t.Error("expected error for earned rate <= -1")
	}
	bad := profit.CashflowSlice{{Premium: 100, Survival: -1}}
	if _, err := profit.RunModel(bad, 0, 0); err == nil {
		t.Error("expected error for negative survival")
	}
}

func ExampleRunModel() {
	// Users can supply their own year-by-year cashflows.
	model := profit.CashflowSlice{
		{Premium: 1000, Expenses: 200},
		{Premium: 800, Expenses: 100, Claims: 300, Survival: 0.5},
	}
	results, err := profit.RunModel(model, 0, 0)
	fmt.Printf("PV: %.2f margin: %.4f %v\n", results.PVOfProfits, results.ProfitMargin, err)
	// Output: PV: 1000.00 margin: 0.7143 <nil>
}

var _ profit.CashflowModel = customModel{}
