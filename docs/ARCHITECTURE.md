# Architecture and decisions

v-star is a Go library for actuarial calculations. There is no CLI and no
binary release. Users import packages directly; the HTTP server is an optional
leaf package that exposes the same calculations as JSON.

## Package dependency graph

Arrows mean "imports". Every arrow points outward from a calculation package
toward either another calculation package or a leaf adapter.

```text
rates             (no internal deps)
mortality         (no internal deps)
stochastic        (no internal deps)
risk              (no internal deps)
claims            (no internal deps)
credibility       (no internal deps)
concurrency       (no internal deps)

annuities         -> rates, mortality
reserves          -> annuities, rates, mortality
profit            -> rates, mortality

reader            -> mortality        (I/O: CSV -> Table)
writer            -> risk             (I/O: records -> JSON/CSV/report)
middleware        (stdlib only)

server            -> annuities, concurrency, mortality, profit, rates,
                     reserves, risk, stochastic, middleware
```

Calculation packages contain no file/network I/O and never import `server`.
CSV loading lives in `reader`; output lives in `writer`. The server is
embeddable: `server.New(addr, opts...).Handler()` is an ordinary `http.Handler`.

## Design rules

- Keep `go.mod` free of `require`. Every runtime dependency needs a written
  justification; there are currently none. Python/Node clients and `benchstat`
  are optional tools outside the Go library.
- Accept interfaces defined by the consumer when useful; return concrete
  types. Existing exported interfaces (`DiscountFactor`, `MortalityTable`,
  `PathGenerator`, `ContingencyCalculator`, `RecordWriter`, `CensusSource`)
  describe calculations or sinks, not servers.
- Optional configuration is added with functional options (`server.Option`).
  Existing struct options (`reader.CSVOptions`, `reader.StreamOptions`) remain
  for source compatibility.
- Long-running/cancellable work takes a `context.Context` (`WorkerPool`,
  `Server.StartWithGracefulShutdown`).
- Errors are wrapped with `fmt.Errorf("%w")`; testable failures use exported
  sentinels (for example `reader.ErrMortalityCSV`, `claims.ErrShape`).
- No global mutable state or import-time side effects. Interest table growth
  is per `RateConverter` instance; callers sharing one across goroutines
  should precompute terms with `NewRateConverter`.

## Extension seams

Users compose their own code with explicit, small contracts; there is no global
registry, reflection or required base type.

- `rates.NewDiscountFunc` adapts a `func(int) float64` to `DiscountFactor`.
- `mortality.NewFuncTable` samples a user-owned `qx(age)` function once and
  returns an immutable `Table`.
- Consumer-owned views: `annuities.MortalityView`, `reserves.MortalityView`,
  `profit.MortalityView` and `mortality.CommutationSource` require only the
  methods each calculation actually uses.
- `profit.CashflowModel` + `profit.RunModel` let users own the projection;
  `profit.Run` is the default model expressed through the same seam.
- `reader.StreamCensusContext` and `StreamCensusFromReaderContext` propagate
  cancellation and callback errors into user pipelines.
- `server.WithRoute`, `WithMiddleware` and `WithLogger` let users host their
  own endpoints and cross-cutting behaviour around built-in routes.

The complete composition example is `examples/custom_workflow/main.go`.

## Pre-1.0 API policy

- Stable: package paths and the primary API shown in `README.md` (`New*` *
  constructors, calculation functions, reader/writer entry points, HTTP
  endpoints and JSON field names).
- Changeable before v1.0: additional options, error wording, internal
  packages, performance details and signatures not shown in the README.
- Deprecated symbols stay for one minor release with a doc comment saying what
  to use instead. Breaking changes are listed under `Changed`/`Removed` in
  `CHANGELOG.md`.
- Full exported surface is available with `go doc ./pkg/...`; this note and
  the README supersede the old, stale `API_FREEZE_AUDIT.md`.

## Recorded decisions

1. **Library first.** The CLI and Zig port were removed. A standalone process
   is just a small `main` embedding `server.Handler()`.
2. **Standard library only.** Reproducible builds and a tiny audit surface
   outweigh third-party conveniences.
3. **I/O at the edges.** CSV loading was moved from `mortality` into `reader`
   so every calculation package remains pure.
4. **Honest benchmarks.** Benchmarks use a seeded, byte-for-byte deterministic
   fixture (`internal/benchgen`, `cmd/generate`), full operation names, no row
   limit, `-benchmem`, five independent runs and `benchstat`. Go heap
   allocations from `-benchmem` are process memory; OS page cache behind mmap
   is explicitly not counted as Go heap. Cross-tool comparisons require their
   own reproducible scripts and versions; unverified numbers are not published.
5. **Formula changes need proof.** A regression test demonstrating the wrong
   result lands before the fix. Two bugs were found this way:
   `annuities.WholeLifeNSP` omitted the survival factor (caught against
   `Commutation.WholeLifeAssurance`), and `reserves.NetPremiumReserve` violated
   the prospective reserve identity (caught against `ProspectiveReserve`).
