#!/usr/bin/env bash
# Run the deterministic checks and write "== name: PASS|FAIL ==" sections to $RUNNER_TEMP/lint.txt.
# Needs BASE_REF and a checkout with full history. Runs PR code (go test), so this step must never see secrets.
set -uo pipefail
out="${RUNNER_TEMP:?}/lint.txt"; : > "$out"
section() { # name, command...
  local name=$1; shift
  local res; res=$("$@" 2>&1); local rc=$?
  { printf '== %s: %s ==\n' "$name" "$([ $rc -eq 0 ] && echo PASS || echo FAIL)"; printf '%s\n' "$res" | tail -n 40; } >> "$out"
}
gofmt_check() { local f; f=$(git ls-files -z '*.go' | xargs -0 -r gofmt -l); [ -z "$f" ] || { echo "unformatted files:"; echo "$f"; return 1; }; }
golangci_check() {
  command -v golangci-lint >/dev/null || { echo "golangci-lint is not installed"; return 1; }
  golangci-lint run --config "$(dirname "$0")/../golangci-review.yml" --path-mode=abs --new-from-merge-base="origin/${BASE_REF:?}" \
    --output.json.path="$RUNNER_TEMP/golangci.json" --output.text.path=/dev/null ./... >/dev/null 2>&1
  local rc=$?
  [ $rc -le 1 ] || { echo "golangci-lint failed to run (exit $rc)"; return $rc; }
  python3 - <<'PY'
import json, os
p = os.environ["RUNNER_TEMP"] + "/golangci.json"
d = json.load(open(p))
for i in d.get("Issues") or []:
    i["Pos"]["Filename"] = os.path.relpath(i["Pos"]["Filename"])
json.dump(d, open(p, "w"))
for i in d.get("Issues") or []:
    print(f"{i['Pos']['Filename']}:{i['Pos']['Line']}: {i['Text']} ({i['FromLinter']})")
PY
  return $rc
}
section gofmt gofmt_check
section "go vet" go vet ./...
section golangci-lint golangci_check
section "go test" timeout 300 go test -count=1 ./...
cat "$out"
