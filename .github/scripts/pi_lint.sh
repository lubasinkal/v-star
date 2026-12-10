#!/usr/bin/env bash
# Run the deterministic checks and write "== name: PASS|FAIL ==" sections to $RUNNER_TEMP/lint.txt.
# Runs PR code (go test), so this step must never see secrets.
set -uo pipefail
out="${RUNNER_TEMP:?}/lint.txt"; : > "$out"
section() { # name, command...
  local name=$1; shift
  local res; res=$("$@" 2>&1); local rc=$?
  { printf '== %s: %s ==\n' "$name" "$([ $rc -eq 0 ] && echo PASS || echo FAIL)"; printf '%s\n' "$res" | tail -n 40; } >> "$out"
}
gofmt_check() { local f; f=$(gofmt -l .); [ -z "$f" ] || { echo "unformatted files:"; echo "$f"; return 1; }; }
section gofmt gofmt_check
section "go vet" go vet ./...
section "go test" timeout 300 go test -count=1 ./...
cat "$out"
