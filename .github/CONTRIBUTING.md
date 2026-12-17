# Contributing to v-star

Thanks for helping improve v-star. This project is a pre-1.0 Go library:
small, explicit seams are preferred over frameworks or plugin registries.

## Development setup

Go 1.27+ is required (`go.mod` pins toolchain `go1.27.4`).

```sh
go build ./...
go test ./...
go test -race ./...
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@latest ./...
```

`scripts/bench.sh` runs the deterministic benchmark harness. Do not commit
generated CSV fixtures or benchmark output.

## Where things live

- `pkg/` — calculation packages plus `reader`, `writer`, `server`
- `internal/benchgen/` — deterministic benchmark fixture generator
- `cmd/generate/` — CLI wrapper around the fixture generator
- `examples/` — runnable examples, including `custom_workflow`
- `scripts/` — benchmark harnesses
- `docs/ARCHITECTURE.md` — dependency graph, rules and API policy

## Rules for changes

- Keep `go.mod` free of `require`; justify any dependency in writing first.
- Calculation packages must not do file/network I/O or import `server`.
- Accept small interfaces, return concrete types. Add options rather than
  breaking constructors. Use context for long-running work.
- Document formulas in comments and test them against references or algebraic
  identities.
- For a calculation bug, commit a failing regression test before the fix.
- There is no `CHANGELOG.md`; release tags and git history record changes.

## Pull requests

Open a PR against `main`. The CI workflow runs formatting, vet, staticcheck,
tests with race detection, fuzz smoke tests and cross-platform builds. Keep
PRs focused and explain any observable behaviour change in the description.
