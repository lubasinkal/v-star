# AGENTS.md — v-star

Library-first actuarial engine in Go. Go 1.27+, Go standard library only, no
runtime or test dependencies. The CLI was removed; an embeddable HTTP handler
is optional.

## Commands

`go build ./...`, `go vet ./...`, `go test ./...`, `go fmt ./...`.
Required before committing: `go fmt ./... && go vet ./... && go test ./...`.
Benchmarks: `scripts/bench.sh` (deterministic fixture; `REPS=10` for reported figures).

## Layout

- `pkg/` — calculation packages plus `reader`, `writer`, `server`, `server/middleware`
- `cmd/generate/` — deterministic benchmark CSV generator
- `internal/benchgen/` — shared fixture generator
- `examples/` — quickstart, monte_carlo_risk, csv_valuation, server, custom_workflow, api-clients
- `scripts/` — benchmark harnesses
- `docs/ARCHITECTURE.md` — package DAG, design rules, pre-1.0 API policy

## Conventions

- Calculation packages stay free of file/network I/O and HTTP concerns; data
  access lives in `reader` and `writer`, HTTP in optional `server`.
- Accept small interfaces where useful, return concrete types. Optional config
  uses functional options. Long-running APIs take a context.
- Wrap errors with `fmt.Errorf("%w")` and export sentinels callers can test.
- No global mutable state or init side effects. Document formulas in comments.
- Table-driven tests, reference values or algebraic identities (`1e-9` where
  exact), fuzzed CSV parsing, allocator metrics on hot paths.
- Keep `go.mod` free of `require` unless a dependency is justified in writing.

## Docs

`README.md` is the user-facing source of truth. `docs/ARCHITECTURE.md`
records design rules; `.github/CONTRIBUTING.md` covers contributions;
`SECURITY.md` covers vulnerability reports. There is no graphify step and no
generated knowledge graph in this repository.
