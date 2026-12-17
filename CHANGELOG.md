# Changelog

All notable changes to v-star are documented here. Format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow
Semantic Versioning. For future work, see the README and `docs/ARCHITECTURE.md`.
For the current reproducible benchmark method, see the README.

## [Unreleased]

### Added

- Deterministic benchmark fixture generator (`cmd/generate`, `internal/benchgen`)
  and a five-run `benchstat` harness (`scripts/bench.sh`).
- Package docs for every package and an architecture note with the dependency
  graph and pre-1.0 API policy (`docs/ARCHITECTURE.md`).
- Functional options for the optional HTTP server (`WithCacheSize`,
  `WithTimeouts`), including a graceful-shutdown path that no longer races
  server construction.
- CSV fuzz coverage for field splitting and census streaming.
- Extension seams: `rates.NewDiscountFunc`, `mortality.NewFuncTable`,
  consumer-owned `MortalityView`/`CommutationSource` interfaces,
  `profit.CashflowModel` with `RunModel`, context-aware census streaming,
  and server options for custom routes, middleware and loggers.
- Runnable composition example: `examples/custom_workflow`.

### Changed

- CSV loading moved out of calculation packages: use `reader.LoadMortalityTable`
  and `reader.StreamMortalityCSV`; `mortality` is now I/O-free.
- `StreamCensusChunked` now delegates to `StreamCensus`, so limits, chunk sizes
  and returned counts agree with row-by-row streaming.
- `profit.Run` now builds the default cashflow model and delegates to
  `profit.RunModel`; existing results are unchanged.
- `go.mod` still has no `require` lines; documentation now states this precisely.
- Benchmarks report the operation actually measured; "valuation" claims were
  replaced with named present-value, batch-PV, annuity, Monte Carlo and risk
  measurements.

### Fixed

- `annuities.WholeLifeNSP` now includes the survival probability
  `(t-1)p_x`; proven first with a failing test against commutation functions.
- `reserves.NetPremiumReserve` now follows the prospective identity
  `V_t = SA·A¹_{x+t:n-t} − P·ä_{x+t:n-t}` with `P = SA·A¹_{x:n}/ä_{x:n}`.
  The old recurrence returned millions for a 100k policy; a failing test
  against `ProspectiveReserve` was committed before the fix. The new
  `NetPremiumReserveAt` accepts an explicit duration.
- `reader` CSV parsing now handles quoted delimiters, chunk boundaries at line
  starts, files without a trailing newline and pooled-buffer field lifetime;
  px mortality columns are converted deterministically.
- `server` HTTP table and examples cover `/profit` and `/valuation`; the cache
  middleware no longer uses `net/http/httptest` in production code.
- Stale CLI, Dockerfile and single-run benchmark claims were removed from the
  README and project page.

### Removed

- Stale `docs/DESIGN.md` (an unrelated visual design document),
  `docs/adr/API_FREEZE_AUDIT.md`, `ROADMAP.md` and a duplicate API client README.
  The README is now the single user-facing source of truth.

## [0.9.5] - 2026-05-29

### Changed

- Maintenance tag on the library-only tree; no exported API change.

## [0.9.0] - 2026-05-29

### Added

- `POST /profit`, exported `Server.Handler()`, response caching and per-route
  concurrency limits. Deployment examples shipped with this tag were later
  removed from the tree.

## [0.8.0] - 2026-05-27

### Added

- `pkg/profit`, reserve methods, `CensusSource`, `StreamCensusFromReader`,
  `Ex`/`Lx` on mortality tables, multi-language API client examples.

### Changed

- Unified `Record` type replaced `JSONRecord`/`CSVRecord` aliases (kept as
  aliases). Performance figures published at this time were single-run
  observations and are superseded by the current README benchmarks.

## [0.7.0] - 2026-05-01

### Added

- Parallel Monte Carlo path generation and version injection via `ldflags`.

## [0.6.0] - 2026-04-24

### Added

- Memory-mapped CSV parsing, dynamic discount table, O(n) reserve recurrence,
  flat Monte Carlo buffers and commutation functions. Historical throughput
  numbers in this release were not reproducible from the current tree.

## [0.5.2] - 2026-04-20

### Added

- Multiple-decrement tables, Vasicek model, risk report confidence intervals,
  HTTP API with CORS/logging/graceful shutdown, generic worker pool with
  context support, deferred annuities and NSP helpers.

## [0.5.0] - 2026-04-18

### Added

- CLI help and Python API client (the CLI was removed in 0.9.x lineage).

## [0.4.0] - 2026-04-16

### Added

- First HTTP API endpoints and website documentation.

## [0.3.0] - 2026-04-16

### Added

- godoc coverage and example tests.

### Fixed

- VaR 95% percentile calculation.

## [0.2.0] - 2026-03-27

### Added

- Risk measures, full risk reports and GitHub Actions CI.

## [0.1.0] - 2026-01-01

### Added

- Core rates, annuities, reserves and mortality tables, parallel CSV streaming
  and the original CLI (all later replaced or removed).
