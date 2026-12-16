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

// FuzzParseFields checks that the CSV field splitter never panics on arbitrary
// bytes, including quotes, escapes and delimiters.
func FuzzParseFields(f *testing.F) {
	f.Add([]byte("30,male,term,100000.50,20"), byte(','))
	f.Add([]byte(`30,"male,intersex",term,100000,20`), byte(','))
	f.Add([]byte(`"escaped ""quote""",x`), byte('|'))
	f.Add([]byte(""), byte(','))
	f.Fuzz(func(t *testing.T, line []byte, delim byte) {
		_ = parseFields(line, delim)
		_ = parseFieldsRaw(line, delim)
	})
}
