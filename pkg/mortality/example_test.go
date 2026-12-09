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

func ExampleJointLife() {
	tbl, _ := mortality.TableFromLaw("dm", mortality.DeMoivre{Omega: 100}, 100)
	j, _ := mortality.NewJointLife(tbl, tbl, 60, 70, 0.03)
	fmt.Printf("both alive after 10y = %.4f\n", j.JointSurvival(10))
	// Output: both alive after 10y = 0.5000
}
