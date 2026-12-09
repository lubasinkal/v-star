package credibility_test

import (
	"fmt"

	"github.com/lubasinkal/v-star/pkg/credibility"
)

func ExampleBuhlmannStraub() {
	claims := [][]float64{{1, 2, 3}, {5, 6, 7}, {9, 10, 11}}
	weights := [][]float64{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}
	r, _ := credibility.BuhlmannStraub(claims, weights)
	fmt.Printf("Z = %.4f, premium of risk 1 = %.4f\n", r.Z[0], r.Premium[0])
	// Output: Z = 0.9792, premium of risk 1 = 2.0833
}
