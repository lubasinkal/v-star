package reader

import (
	"strings"
	"testing"
)

// FuzzStreamCensusFromReader checks that arbitrary input never panics.
func FuzzStreamCensusFromReader(f *testing.F) {
	f.Add("age,sex,sum_assured\n40,M,100000\n")
	f.Add("")
	f.Add("age\n\"unterminated")
	f.Fuzz(func(t *testing.T, input string) {
		_ = StreamCensusFromReader(strings.NewReader(input), CSVOptions{Header: true, Delimiter: ','}, func(CensusRecord) {})
	})
}
