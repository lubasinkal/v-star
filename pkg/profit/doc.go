// Package profit provides profit testing and cashflow projection for a life
// insurance policy.
//
// Run projects the annual profit signature, its present value at the risk
// discount rate, profit margin, IRR and payback year. Mortality data and CSV
// loading stay separate: use reader.LoadMortalityTable to build a table.
//
//	mort, err := reader.LoadMortalityTable("qx.csv")
//	assumptions := profit.Assumptions{
//	    Mortality: mort, EarnedRate: 0.05, DiscountRate: 0.08,
//	    Expenses: 500, RenewalExpense: 50, CommissionRate: 0.05,
//	}
//	policy := profit.Policy{Age: 30, Term: 20, SumAssured: 100000, Premium: 5000}
//	results := profit.Run(policy, assumptions)
//
// To own the projection instead, implement CashflowModel and call RunModel;
// Run is the default model expressed through that same seam.
package profit
