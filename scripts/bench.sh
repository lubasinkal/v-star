#!/usr/bin/env bash
# Reproducible v-star benchmark run. -count=N interleaves N independent
# measurements of every selected benchmark; benchstat reports median/spread.
set -euo pipefail

reps="${REPS:-5}"
out="${VSTAR_BENCH_OUT:-/tmp/opencode/vstar-bench}"
mkdir -p "$out"

{
  go version
  uname -a
  printf 'GOMAXPROCS=%s\n' "${GOMAXPROCS:-$(go env GOMAXPROCS)}"
} > "$out/env.txt"

bench='Benchmark(StreamCensus$|StreamCensusNoStore$|StreamCSV$|StreamCSVRaw$|ParseCensusFastBytes$|PresentValue$|PresentValueStar$|WholeLifeImmediate$|WholeLifeNSP$|ComputeReport$|GeneratePaths100k$|GeneratePathsParallel100k$|PresentValueBatch$|PresentValueWorkerPool$)'

go test -run '^$' -bench "$bench" -benchmem -count="$reps" ./pkg/... > "$out/results.txt" 2>&1
echo "raw results: $out/results.txt"

if command -v benchstat >/dev/null 2>&1; then
  benchstat "$out/results.txt"
else
  echo "benchstat not found; install with: go install golang.org/x/perf/cmd/benchstat@latest"
fi
