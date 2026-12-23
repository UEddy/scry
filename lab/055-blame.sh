# timeout: 70m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
timeout 65m out/scry run --faults pause --settle 0 --sweep 8 --sweep-parallel 8 --replay 0 --blame 1 --blame-runs 4 --out out/b 2>&1 | grep -E "^sweep|^blame|broken|Cleanup|scry:" | tail -40
echo; sed -n '/## Blame/,$p' out/b/report.md | head -40
