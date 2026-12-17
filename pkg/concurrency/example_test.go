package concurrency_test

import (
	"context"
	"fmt"

	"github.com/lubasinkal/v-star/pkg/concurrency"
)

func ExampleWorkerPool_ProcessBatch() {
	wp := concurrency.NewWorkerPool(2, func(x int) float64 { return float64(x * x) })
	fmt.Printf("%.0f\n", wp.ProcessBatch([]int{1, 2, 3}))
	// Output: 14
}

func ExampleWorkerPool_ProcessBatchContext() {
	wp := concurrency.NewWorkerPool(1, func(x int) float64 { return float64(x) })
	total, err := wp.ProcessBatchContext(context.Background(), []int{1, 2, 3})
	fmt.Printf("%.0f %v\n", total, err)
	// Output: 6 <nil>
}
