// Command custom_workflow shows how user-owned types plug into v-star:
// a custom discount curve, mortality law, profit cashflow model, census sink,
// server route and middleware. It runs to completion without opening a port.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/lubasinkal/v-star/pkg/annuities"
	"github.com/lubasinkal/v-star/pkg/mortality"
	"github.com/lubasinkal/v-star/pkg/profit"
	"github.com/lubasinkal/v-star/pkg/rates"
	"github.com/lubasinkal/v-star/pkg/reader"
	"github.com/lubasinkal/v-star/pkg/server"
)

type myCashflows struct{}

func (myCashflows) Term() int { return 2 }

func (myCashflows) At(t int) profit.Cashflow {
	if t == 0 {
		return profit.Cashflow{Premium: 1000, Expenses: 200}
	}
	return profit.Cashflow{Premium: 800, Expenses: 100, Claims: 300, Survival: 0.5}
}

func main() {
	// 1. Custom calculation inputs — no new types required.
	curve := rates.NewDiscountFunc(func(t int) float64 {
		return math.Exp(-0.05 * float64(t))
	})
	mort, err := mortality.NewFuncTable("my-law", 110, func(age int) float64 {
		return math.Min(0.5, 0.0005*math.Exp(0.07*float64(age)))
	})
	if err != nil {
		log.Fatal(err)
	}
	ann := annuities.NewAnnuityCalculator(curve, mort)
	fmt.Printf("Custom annuity: %.2f\n", ann.WholeLifeImmediate(40, 1000))

	// 2. User-owned cashflow model.
	results, err := profit.RunModel(myCashflows{}, 0.05, 0.08)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Custom model PV: %.2f (margin %.2f%%)\n", results.PVOfProfits, results.ProfitMargin*100)

	// 3. Context-aware streaming into user code.
	const census = "age,sex,policy_type,sum_assured,term\n30,M,term,100000,20\n45,F,whole,200000,10\n"
	var ages []int
	err = reader.StreamCensusFromReaderContext(context.Background(), strings.NewReader(census),
		reader.CSVOptions{Header: true}, func(r reader.CensusRecord) error {
			ages = append(ages, r.Age)
			return nil
		})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Streamed ages: %v\n", ages)

	// 4. Custom server route and middleware around built-in endpoints.
	custom := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello from my code"))
	})
	tag := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Custom", "yes")
			next.ServeHTTP(w, r)
		})
	}
	srv := server.New(":0",
		server.WithRoute("GET /custom", custom),
		server.WithMiddleware(tag),
		server.WithLogger(log.New(io.Discard, "", 0)),
	)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/custom", nil))
	fmt.Printf("Custom route: %d %q (X-Custom=%s)\n", rec.Code, rec.Body.String(), rec.Header().Get("X-Custom"))
}
