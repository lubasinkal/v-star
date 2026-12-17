package writer_test

import (
	"fmt"
	"strings"

	"github.com/lubasinkal/v-star/pkg/writer"
)

func ExampleGenerateTextReport() {
	report, err := writer.GenerateTextReport(writer.ReportData{
		Title:             "Demo",
		InterestRate:      0.05,
		RecordCount:       1,
		TotalPresentValue: 100,
	})
	fmt.Println(strings.HasPrefix(report, "Demo"), err)
	// Output: true <nil>
}
