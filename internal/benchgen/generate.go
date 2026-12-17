// Package benchgen writes deterministic census CSV fixtures used by
// benchmarks and the cmd/generate tool. It is internal to this module.
package benchgen

import (
	"bufio"
	"fmt"
	"io"
)

// DefaultSeed makes the fixture byte-for-byte reproducible.
const DefaultSeed uint64 = 42

type xorshift struct{ state uint64 }

func (x *xorshift) next() uint64 {
	v := x.state
	v ^= v << 13
	v ^= v >> 7
	v ^= v << 17
	x.state = v
	return v
}

// Census writes rows census rows with the default column layout
// (age,sex,policy_type,sum_assured,term). The same seed and row count always
// produce the same bytes, so benchmarks can quote a fixed file size.
func Census(w io.Writer, rows int, seed uint64) error {
	bw := bufio.NewWriterSize(w, 1<<20)
	if _, err := bw.WriteString("age,sex,policy_type,sum_assured,term\n"); err != nil {
		return err
	}
	if seed == 0 {
		seed = DefaultSeed
	}
	rng := xorshift{state: seed}
	sexes := [...]string{"male", "female"}
	policies := [...]string{"term", "whole_life", "endowment"}
	for range rows {
		age := 18 + int(rng.next()%60)
		sex := sexes[rng.next()%2]
		policy := policies[rng.next()%3]
		sum := float64(10000 + rng.next()%500000)
		term := 1 + int(rng.next()%30)
		if _, err := fmt.Fprintf(bw, "%d,%s,%s,%.2f,%d\n", age, sex, policy, sum, term); err != nil {
			return err
		}
	}
	return bw.Flush()
}
