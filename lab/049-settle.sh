# timeout: 40m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
G() { grep --line-buffered -E "^cut|^settle:|^cut check|Cleanup|scry:"; }
echo "=== checked cut, 20 copies"; timeout 12m out/scry run --sweep 0 --replay 0 --blame 0 --out out/s1 2>&1 | G
echo "=== plain cut, 20 copies"; timeout 12m out/scry run --sweep 0 --replay 0 --blame 0 --unsafe-cut --out out/s2 2>&1 | G
echo "=== checked cut, 8 copies 2 at once"; timeout 12m out/scry run --settle 8 --settle-parallel 2 --sweep 0 --replay 0 --blame 0 --out out/s3 2>&1 | G
for d in s1 s2 s3; do echo "$d: $(jq -c '[.settle.results[]|.settled_ms]' out/$d/report.json)"; done
