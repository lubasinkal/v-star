# v-star

[![CI](https://github.com/lubasinkal/v-star/actions/workflows/ci.yml/badge.svg)](https://github.com/lubasinkal/v-star/actions)
[![Go Reference](https://pkg.go.dev/badge/github.com/lubasinkal/v-star.svg)](https://pkg.go.dev/github.com/lubasinkal/v-star)
![License](https://img.shields.io/badge/License-MIT-green)

A library-first actuarial engine for Go: rates, mortality, annuities, reserves,
profit testing, claims, credibility, stochastic paths and risk measures. There
is no CLI and no binary release; an embeddable HTTP handler is available as an
optional package.

Go 1.27+, standard library only (`toolchain go1.27.4` in `go.mod`). `go.mod` has no `require` lines: there are no
runtime, test or example Go dependencies. Python/Node clients and `benchstat`
are optional external tools and are not needed to build or test the library.

```sh
go get github.com/lubasinkal/v-star@latest
```

## Quickstart

This complete program compiles with `go run`:

```go
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/lubasinkal/v-star/pkg/annuities"
	"github.com/lubasinkal/v-star/pkg/mortality"
	"github.com/lubasinkal/v-star/pkg/rates"
	"github.com/lubasinkal/v-star/pkg/reader"
)

func main() {
	conv := rates.NewRateConverter(0.05)
	fmt.Printf("PV: %.2f\n", conv.PresentValue(100000, 20))

	qx := make([]float64, 121)
	for i := range qx {
		qx[i] = 0.001
	}
	qx[120] = 1
	tbl := mortality.NewTable("example", qx)
	ann := annuities.NewAnnuityCalculator(conv, tbl)
	fmt.Printf("Term annuity: %.2f\n", ann.TermImmediate(30, 20, 1000))

	const census = "age,sex,policy_type,sum_assured,term\n30,M,term,100000,20\n45,F,whole,200000,10\n"
	total := 0.0
	err := reader.StreamCensusFromReader(strings.NewReader(census), reader.CSVOptions{Header: true},
		func(r reader.CensusRecord) { total += conv.PresentValue(r.SumAssured, r.Term) })
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total PV: %.2f\n", total)
}
```

More runnable programs live in [`examples/`](./examples):
`go run ./examples/quickstart`, `go run ./examples/csv_valuation`,
`go run ./examples/monte_carlo_risk`, and `go run ./examples/server`.

## Packages

| Package | Provides |
|---|---|
| `rates` | Discount factors, present value, v\*, annuities-certain, duration, convexity |
| `mortality` | Tables, multiple decrements, joint life, select tables, commutation functions, parametric laws |
| `annuities` | Life annuities and net single premiums |
| `reserves` | Net/gross premium, prospective and retrospective reserves |
| `profit` | Profit signature, IRR, payback year |
| `claims` | Chain-ladder and Bornhuetter–Ferguson |
| `credibility` | Limited fluctuation and Bühlmann–Straub |
| `stochastic` | GBM and Vasicek Monte Carlo paths |
| `risk` | VaR, CTE and full risk reports |
| `reader` | Census/generic CSV streaming, mmap and `io.Reader` sources, mortality CSV loading |
| `writer` | JSON, CSV and text report output |
| `concurrency` | Generic worker pool with context cancellation |
| `server` | Optional embeddable JSON API (`Handler()`) and graceful shutdown |
| `server/middleware` | CORS, logging, FIFO cache and concurrency limiter |

The dependency graph, design rules and pre-1.0 API policy are in
[`docs/ARCHITECTURE.md`](./docs/ARCHITECTURE.md). Calculation packages do no
file or network I/O; `reader` and `writer` own data access. Package paths and
the API shown in this README are intended to remain stable; other signatures
may still change before v1.0. Breaking changes are recorded in release tags and
commit history.

### Data access

| Use | When |
|---|---|
| `StreamCensus` | Census rows by callback; auto-detects columns; parallel/mmap on large files |
| `StreamCensusChunked` | Same parsing with batches of `ChunkSize` records |
| `StreamCensusFromReader` | Any `io.Reader`: stdin, HTTP body, in-memory CSV |
| `StreamCSV` / `StreamCSVRaw` | Generic layouts as strings or byte slices |
| `LoadMortalityTable` / `StreamMortalityCSV` | Mortality tables from `age,qx` or `age,px` CSV |
| `GetHeaders` | Inspect columns before choosing a parser |

**Streaming** reads sequentially with bounded memory. **mmap** maps the file
read-only; resident pages belong to the OS page cache, not the Go heap.
**Raw** fields are byte slices valid only during the callback — copy them if
they must outlive it. `px` columns are cumulative survival probabilities
(`l_x/l_0`), not one-year `p_x` values.

## Extending v-star

The intended usage is **your code around small v-star seams**, not a plugin
registry. There is no global mutable state and nothing to register. Complete
runnable example: `go run ./examples/custom_workflow`.

| You want to supply | Use |
|---|---|
| A custom discount curve | `rates.NewDiscountFunc` or any `rates.DiscountFactor` |
| A custom mortality law | `mortality.NewFuncTable` or any small package `MortalityView` |
| A custom stochastic model | Implement `stochastic.PathGenerator` |
| A custom projection/cashflow engine | Implement `profit.CashflowModel` and call `profit.RunModel` |
| A cancellable census pipeline | `reader.StreamCensusContext` / `StreamCensusFromReaderContext` |
| Custom census sources or sinks | `reader.CensusSource` / `writer.RecordWriter` |
| Custom HTTP endpoints or middleware | `server.WithRoute`, `WithMiddleware`, `WithLogger` |

`profit.Run`, `annuities.NewAnnuityCalculator`, `mortality.NewCommutation` and
the reserve functions all accept small consumer-owned views, so a test double
or your own type works without wrapping a framework base class. See
[`docs/ARCHITECTURE.md`](./docs/ARCHITECTURE.md) for the rules.

## Benchmarks

Measured on this runner: Linux/arm64, 2× Neoverse-N1 vCPUs, Go 1.27.4,
`CGO_ENABLED=1`, default `GOMAXPROCS=2`. Results are medians from ten
interleaved runs (`go test -count=10`) summarised with `benchstat`; the `±`
values from that run are quoted in the notes. Treat them as evidence for this
shared 2-vCPU machine only, not a ranking.

Fixture: `go run ./cmd/generate -rows 1000000 -seed 42 -out /tmp/census1m.csv`
writes 1,000,000 rows, 30,188,823 bytes,
`sha256=fb36f5c6c8f574cb7b499e60c94f0d6c20ce94dd32b1858daaaad1a8b7ddf018`.
The benchmarks generate the same bytes in a temp directory via
`internal/benchgen`; no checked-in multi-hundred-MB file is required.

Reproduce:

```sh
go install golang.org/x/perf/cmd/benchstat@latest
REPS=10 VSTAR_BENCH_OUT=/tmp/opencode/vstar-bench scripts/bench.sh
```

| Operation (benchmark) | Median | Allocations/op | What it measures |
|---|---:|---:|---|
| Census CSV, mmap + records (`StreamCensus`) | 261 ms ± 93% / 1M rows (~3.8M rows/s) | ~26 | Full parse and callback, no row limit |
| Census CSV, minimal callback (`StreamCensusNoStore`) | 147 ms ± 7% / 1M rows (~6.8M rows/s) | ~26 | Parsing only |
| Generic CSV (`StreamCSV`) | 289 ms ± 10% / 1M rows (~3.5M rows/s) | 6.0M | Quoted-aware fields copied for callbacks |
| Present value (`PresentValue`) | 2.95 ns ± 1% (~339M/s) | 0 | Table lookup + multiply, one policy |
| Present value with v\* (`PresentValueStar`) | 23.5 ns ± 2% (~43M/s) | 0 | `(v*)^term` via `math.Pow` |
| Whole life annuity (`WholeLifeImmediate`) | 627 ns ± 2% (~1.6M/s) | 0 | 90 survival-weighted terms |
| Whole life NSP (`WholeLifeNSP`) | 689 ns ± 3% (~1.5M/s) | 0 | 91 survival-weighted death terms |
| Batch PV, serial (`PresentValueBatch`) | 35.2 µs ± 2% / 10k policies (~284M/s) | 0 | Loop over 10k policies |
| Batch PV, worker pool (`PresentValueWorkerPool`) | 45.0 µs ± 25% / 10k policies (~222M/s) | 6 | Same loop through `concurrency` |
| Risk report (`ComputeReport`) | 0.56 ms ± 17% / 100k losses (~178M/s) | 0 | Mean, variance, sort, VaR and CTE |
| GBM paths, serial (`GeneratePaths100k`) | 35.7 ms ± 5% / 100k paths (~2.8M paths/s) | 2 | 100k paths × 10 steps |
| GBM paths, parallel (`GeneratePathsParallel100k`) | 20.9 ms ± 12% / 100k paths (~4.8M paths/s) | 11 | Same size with worker-local RNGs |

Notes:

- `-benchmem` reports Go heap bytes and allocations. For mmap runs, mapped
  file pages are OS page cache and are deliberately **not** counted as process
  memory; comparing that number with a dataframe library's resident set is
  invalid. The mmap median has a wide spread on this shared 2-vCPU runner, so
  the minimal-callback row is the more stable parsing signal. The worker pool
  is slower than the serial loop at 10k policies here; the parallel number is
  shown for honesty, not as a win.
- Earlier README claims such as "272M policies/s valuation", "237M losses/s",
  "12.6M rows/s" and single-run Polars/pandas comparisons were not
  reproducible from this tree and were removed. `/valuation` does batch PV plus
  optional reserves; the benchmark above measures only the PV loop.
- Optional cross-tool comparison requires installing external packages first;
  this repository does not install or vendor them:

  ```sh
  python3 -m pip install polars pandas
  python3 scripts/bench_csv_python.py /tmp/census1m.csv
  ```

  The script prints package versions, five-run median/min/max and peak process
  RSS. No Polars/pandas numbers are quoted here because they were not measured
  in the reported environment.

## HTTP API

The server is optional. Embed `Handler()` in your own `http.Server`, or call
`StartWithGracefulShutdown()` from a small `main`:

```go
srv := server.New(":8080", server.WithCacheSize(500))
http.ListenAndServe(":8080", srv.Handler())
```

`go run ./examples/server` starts it on port 8080. All endpoints return JSON.

| Endpoint | Method | Description |
|---|---|---|
| `/health` | GET | Health check |
| `/value` | POST | Batch present values, optional v\* and workers |
| `/simulate` | POST | GBM or Vasicek paths plus risk metrics |
| `/annuity` | POST | Life annuities and net single premiums |
| `/reserve` | POST | Net/gross/premium/prospective/retrospective reserves |
| `/profit` | POST | Profit testing (signature, IRR, payback) |
| `/valuation` | POST | Batch PV plus optional per-record reserves |

```sh
curl -s -X POST http://localhost:8080/value \
  -H 'Content-Type: application/json' \
  -d '{"interest_rate":0.05,"records":[{"sum_assured":100000,"term":20}]}'

curl -s -X POST http://localhost:8080/simulate \
  -H 'Content-Type: application/json' \
  -d '{"num_paths":10000,"steps":10,"initial_rate":0.05,"drift":0.02,"volatility":0.15}'

curl -s -X POST http://localhost:8080/annuity \
  -H 'Content-Type: application/json' \
  -d '{"interest_rate":0.05,"qxs":[0.001,0.002,0.003,0.004,1],"age":2,"amount":1000,"computation":"whole_life_immediate"}'

curl -s -X POST http://localhost:8080/reserve \
  -H 'Content-Type: application/json' \
  -d '{"interest_rate":0.05,"qxs":[0.001,0.002,0.003,0.004,1],"age":2,"term":2,"sum_assured":100000,"method":"net_premium"}'

curl -s -X POST http://localhost:8080/profit \
  -H 'Content-Type: application/json' \
  -d '{"earned_rate":0.05,"discount_rate":0.08,"qxs":[0.01,0.01,0.01],"age":2,"term":2,"sum_assured":100000,"premium":5000}'

curl -s -X POST http://localhost:8080/valuation \
  -H 'Content-Type: application/json' \
  -d '{"interest_rate":0.05,"records":[{"age":30,"sum_assured":100000,"term":20}]}'
```

Python example (the `/simulate` response also includes `mean`, `std_dev` and
`processing_ms`; `paths` is present only with `"include_paths":true`):

```python
import requests

resp = requests.post("http://localhost:8080/simulate", json={
    "num_paths": 10000, "steps": 10,
    "initial_rate": 0.05, "drift": 0.02, "volatility": 0.15,
})
data = resp.json()
print(data["var_95"], data["cte_95"])
```

Runnable clients: [`examples/api-clients/example.py`](./examples/api-clients/example.py)
(Python, `requests`), [`example.js`](./examples/api-clients/example.js)
(JavaScript, Node 18+) and [`curl.sh`](./examples/api-clients/curl.sh).

## Development

```sh
go fmt ./...
go vet ./...
go test ./...                 # includes race in CI
go test -race ./...
scripts/bench.sh              # optional, deterministic
```

Contributions are welcome: see [`.github/CONTRIBUTING.md`](./.github/CONTRIBUTING.md).
Add a table-driven test with a reference value or algebraic identity for every
formula change, and a failing regression test before fixing a calculation bug.
See [`docs/ARCHITECTURE.md`](./docs/ARCHITECTURE.md) for the design rules.
Security reports go through [`SECURITY.md`](./SECURITY.md).

MIT licensed; see [LICENSE](./LICENSE).
