package claims_test

import (
	"fmt"

	"github.com/lubasinkal/v-star/pkg/claims"
)

func ExampleChainLadder() {
	// Cumulative paid claims: 3 origin years, 3 development years.
	tri := claims.Triangle{
		{100, 150, 165},
		{110, 168},
		{120},
	}
	r, _ := claims.ChainLadder(tri)
	fmt.Printf("total reserve = %.2f\n", r.Total())
	// Output: total reserve = 96.69
}
