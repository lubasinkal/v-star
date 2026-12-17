package reader_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lubasinkal/v-star/pkg/reader"
)

func writeExampleFile(content string) string {
	path := filepath.Join(os.TempDir(), "vstar-example-census.csv")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		panic(err)
	}
	return path
}

func ExampleStreamCensusFromReader() {
	input := "age,sex,policy_type,sum_assured,term\n30,M,term,100000,20\n25,F,whole,50000,10\n"
	total := 0
	err := reader.StreamCensusFromReader(strings.NewReader(input), reader.CSVOptions{Header: true},
		func(r reader.CensusRecord) { total += r.Age })
	if err != nil {
		panic(err)
	}
	fmt.Println(total)
	// Output: 55
}

func ExampleLoadMortalityTable() {
	path := writeExampleFile("age,qx\n0,0.001\n1,0.002\n2,1\n")
	table, err := reader.LoadMortalityTable(path)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s %.3f\n", table.Name(), table.Qx(1))
	// Output: vstar-example-census 0.002
}

func ExampleGetHeaders() {
	const csv = "age,sex,policy_type,sum_assured,term\n30,M,term,100000,20\n"
	path := writeExampleFile(csv)
	headers, err := reader.GetHeaders(path, ',')
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Join(headers, "|"))
	// Output: age|sex|policy_type|sum_assured|term
}
