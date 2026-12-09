package mortality_test

import (
	"fmt"

	"github.com/lubasinkal/v-star/pkg/mortality"
)

func ExampleNewCommutation() {
	tbl, _ := mortality.TableFromLaw("makeham", mortality.Makeham{A: 0.0007, B: 0.00005, C: 1.1}, 110)
	c, _ := mortality.NewCommutation(tbl, 0.04)
	fmt.Printf("a65 = %.4f\n", c.WholeLifeAnnuityDue(65))
	fmt.Printf("P40 = %.5f\n", c.WholeLifePremium(40))
	// Output:
	// a65 = 10.4961
	// P40 = 0.01595
}
