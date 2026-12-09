# v-star

[![CI](https://github.com/lubasinkal/v-star/actions/workflows/ci.yml/badge.svg)](https://github.com/lubasinkal/v-star/actions)
[![Go Reference](https://pkg.go.dev/badge/github.com/lubasinkal/v-star.svg)](https://pkg.go.dev/github.com/lubasinkal/v-star)
![License](https://img.shields.io/badge/License-MIT-green)

A fast, zero-dependency actuarial library for Go. Standard library only, Go 1.24+.

```
go get github.com/lubasinkal/v-star@latest
```

## Quickstart

```go
tbl, _ := mortality.TableFromLaw("makeham", mortality.Makeham{A: 0.0007, B: 0.00005, C: 1.1}, 110)
c, _ := mortality.NewCommutation(tbl, 0.04)
fmt.Println(c.WholeLifeAnnuityDue(65), c.WholeLifePremium(40))
```

## Packages

| Package | Provides |
|---|---|
| `rates` | Present value, discount factors, v\*, parallel valuation |
| `mortality` | Tables, multiple decrements, **commutation functions**, Gompertz / Makeham / de Moivre laws |
| `annuities` | Whole life, term, deferred annuities |
| `reserves` | Net / gross premium, prospective, retrospective reserves |
| `profit` | Profit testing and cashflow projection |
| `claims` | Chain-ladder and Bornhuetter–Ferguson reserving |
| `credibility` | Limited-fluctuation, Bühlmann–Straub |
| `stochastic` | GBM and Vasicek Monte Carlo |
| `risk` | VaR, CTE, expected shortfall |
| `reader` / `writer` | Streaming CSV/JSON census I/O |
| `server` | Optional embeddable HTTP handler (`Server.Handler()`) |

`v-star` is a library only: the CLI was removed in favour of a focused API. Correctness is checked against published references (e.g. the Taylor–Ashe triangle) and algebraic identities (A_x = 1 − d·ä_x).

## Speed

Benchmarked on an Intel i5-8250U laptop (1.6-3.4 GHz, 8 cores, NVMe SSD). Plugged in.

| Benchmark | Time | Throughput |
|-----------|------|------------|
| **CSV Parsing** (10M rows, 288 MB) | 0.80s | **12.6M rows/s** |
| **Present Value** (single call, direct) | 2.6 ns | **380M / second** |
| **Present Value** (single call, constructor) | 22.8 ns | **44M / second** |
| **Annuity** (whole life, 90 terms) | 512 ns | **2M / second** |
| **Monte Carlo** (100k paths, 10 steps) | 27 ms | **3.7M paths/sec** |
| **Risk Report** (VaR + CTE, 100k losses) | 0.42 ms | **237M losses/sec** |
| **Valuation** (10M policies, parallel) | 37 ms | **272M policies/sec** |

### CSV Comparison (10M Rows)

| Tool | Time | Memory |
|------|------|--------|
| **v-star** (mmap) | **0.80s** | **1.3 GB (OS page cache)** |
| **v-star** (streaming) | 1.12s | ~0.2 MB |
| Polars | ~535ms | ~500 MB |
| Pandas | ~30s | >2 GB |

*v-star uses memory-mapped I/O for zero-copy parsing. The mmap path uses OS page cache (lazily paged, released to OS under memory pressure). The streaming path keeps memory constant regardless of file size.*

### Monte Carlo (100k Paths)

| Tool | Time | VaR/CTE |
|------|------|---------|
| **v-star** | **27ms** | ✓ (with confidence intervals) |
| Python/Numpy | ~2s | ✓ |
| R | ~5s | ✓ |

---

## Code Examples

### For Actuarial Students & Professionals

You already know the math:

```go
package main

import (
    "fmt"
    "log"

    "github.com/lubasinkal/v-star/pkg/annuities"
    "github.com/lubasinkal/v-star/pkg/mortality"
    "github.com/lubasinkal/v-star/pkg/rates"
    "github.com/lubasinkal/v-star/pkg/reserves"
)

func main() {
    // Present value — like Excel's =PV(0.05, 20, 0, -100000)
    converter := rates.NewRateConverter(0.05)
    pv := converter.PresentValue(100000, 20)
    fmt.Printf("PV: %.2f\n", pv) // 37,688.95

    // Build a mortality table inline
    qx := []float64{0, 0.01, 0.02, 0.03, 0.04, 0.05, 0.06, 0.07, 0.08, 0.09, 0.10}
    mort := mortality.NewTable("example", qx)

    // Annuity with mortality table
    ann := annuities.NewAnnuityCalculator(converter, mort)
    pv = ann.WholeLifeImmediate(65, 1000)
    fmt.Printf("Annuity PV: %.2f\n", pv)

    // Reserve calculation
    policy := reserves.PolicySpec{Age: 50, Term: 20, SumAssured: 100000}
    reserve := reserves.NetPremiumReserve(policy, converter, mort)
    fmt.Printf("Reserve: %.2f\n", reserve)

    // Multiple decrements (death + lapse combined)
    death := mortality.NewTable("death", []float64{0, 0.01, 0.02})
    lapse := mortality.NewTable("lapse", []float64{0, 0.05, 0.10})
    dt := mortality.NewDecrementTable([]*mortality.Table{death, lapse}, nil)
    fmt.Printf("Total qx at age 1: %.4f\n", dt.Qx(1))
    fmt.Printf("Death cause qx at age 1: %.4f\n", dt.QxByCause(1, 0))
}
```

### For Developers

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/lubasinkal/v-star/pkg/concurrency"
    "github.com/lubasinkal/v-star/pkg/rates"
    "github.com/lubasinkal/v-star/pkg/reader"
    "github.com/lubasinkal/v-star/pkg/risk"
    "github.com/lubasinkal/v-star/pkg/stochastic"
    "github.com/lubasinkal/v-star/pkg/writer"
)

func main() {
    converter := rates.NewRateConverter(0.05)

    // Vasicek mean-reverting rates (instead of GBM)
    vg := stochastic.NewVasicekGenerator(0.05, 0.04, 0.5, 0.02)
    path := vg.GeneratePath(10, 1.0)
    fmt.Println("Vasicek final rate:", path[10])

    // Monte Carlo + VaR with confidence intervals
    rg := stochastic.NewRateGeneratorWithSeed(0.05, 0.02, 0.15, 42)
    paths := rg.GeneratePaths(100000, 10, 1.0)
    losses := make([]float64, len(paths))
    for i, p := range paths {
        losses[i] = 1000000 * (0.05/p[10] - 1)
        if losses[i] < 0 {
            losses[i] = 0
        }
    }
    report := risk.ComputeReport(losses)
    fmt.Printf("VaR 95%%: %.2f, CTE 95%%: %.2f\n", report.VaR95, report.CTE95)

    // Stream census records (simulating from memory)
    records := []reader.CensusRecord{
        {Age: 30, Sex: "M", PolicyType: "term", SumAssured: 100000, Term: 20},
        {Age: 45, Sex: "F", PolicyType: "whole", SumAssured: 200000, Term: 15},
    }

    // Generic parallel worker pool with context cancellation
    wp := concurrency.NewWorkerPool(4, func(r reader.CensusRecord) float64 {
        return converter.PresentValue(r.SumAssured, r.Term)
    })
    totalPV := wp.ProcessBatch(records)
    fmt.Printf("Total PV: %.2f\n", totalPV)

    ctx := context.Background()
    result, err := wp.ProcessBatchContext(ctx, records)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Context result: %.2f\n", result)

    // Monte Carlo parallel — concrete types satisfy PathGenerator implicitly
    gen := stochastic.NewRateGenerator(0.05, 0.02, 0.15)
    paths = gen.GeneratePathsParallel(100000, 10, 0, 1.0)
    fmt.Printf("Generated %d paths in parallel\n", len(paths))

    // Pick output format at runtime
    w := writer.NewRecordWriter(os.Stdout, "json")
    defer w.Close()
    w.WriteRecord(writer.Record{
        Age: 30, Sex: "M", SumAssured: 100000, Term: 20, PresentValue: 37688.95,
    })
}
```

### CSV Reader — Which one to use

| Function | When to use |
|----------|-------------|
| `StreamCensus` | Process an actuarial census CSV row by row (auto-detects columns); accumulate your own metrics |
| `StreamCensusChunked` | Batch processing (database inserts, API calls) |
| `StreamCensusFromReader` | Stream census data from any `io.Reader` (stdin, HTTP body, in-memory) |
| `StreamCSV` | Generic CSV with string fields (non-standard column layout) |
| `StreamCSVRaw` | Generic CSV with zero-allocation byte slices |
| `GetHeaders` | Inspect column headers before deciding parsing strategy |

**All standard library. Zero external dependencies.**

---

## HTTP API

Embed the handler in your own program:

```go
srv := server.New(":8080")
http.ListenAndServe(":8080", srv.Handler())
```

All endpoints return JSON. The server includes CORS (cross-origin), request logging, and graceful shutdown on Ctrl+C.

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | Health check |
| `/value` | POST | Present value calculation (batch records) |
| `/simulate` | POST | Stochastic simulation — GBM or Vasicek + risk metrics (VaR, CTE) |
| `/annuity` | POST | Life-contingent annuity and net single premium calculations |
| `/reserve` | POST | Policy reserve calculations (net/gross/premium/prospective/retrospective) |

### Examples

```bash
# Present value
curl -s -X POST http://localhost:8080/value \
  -H "Content-Type: application/json" \
  -d '{"interest_rate":0.05,"records":[{"sum_assured":100000,"term":20}]}'

# Monte Carlo
curl -s -X POST http://localhost:8080/simulate \
  -H "Content-Type: application/json" \
  -d '{"num_paths":10000,"steps":10,"initial_rate":0.05,"drift":0.02,"volatility":0.15}'

# Annuity
curl -s -X POST http://localhost:8080/annuity \
  -H "Content-Type: application/json" \
  -d '{"interest_rate":0.05,"qxs":[0.001],"age":30,"amount":1000,"computation":"whole_life_immediate"}'

# Reserve
curl -s -X POST http://localhost:8080/reserve \
  -H "Content-Type: application/json" \
  -d '{"interest_rate":0.05,"qxs":[0.001],"age":30,"term":20,"sum_assured":100000,"method":"net_premium"}'
```

### Python

```python
import requests

# Present value
resp = requests.post("http://localhost:8080/value", json={
    "interest_rate": 0.05,
    "records": [{"sum_assured": 100000, "term": 20}]
})
print(resp.json())

# Monte Carlo
resp = requests.post("http://localhost:8080/simulate", json={
    "num_paths": 100000, "steps": 10,
    "initial_rate": 0.05, "drift": 0.02, "volatility": 0.15
})
print(resp.json())  # {"var_95": ..., "cte_95": ...}

```

**v-star's HTTP API works from any language** — Python, R, JavaScript,
TypeScript, Excel VBA, Julia, Rust, etc. See
[examples/api-clients/](./examples/api-clients/) for full examples in
Python, R, JavaScript, TypeScript, and cURL.

---

## Contributing

PRs welcome. See [CONTRIBUTING.md](./CONTRIBUTING.md). Found a bug? [Open an issue](https://github.com/lubasinkal/v-star/issues).

---

## License

MIT — do whatever you want with it. See [LICENSE](./LICENSE).
