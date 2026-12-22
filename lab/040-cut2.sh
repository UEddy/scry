# timeout: 80m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
G() { grep --line-buffered -E "^cut|^settle:|^cut check|^sweep copy|^replay|Cleanup|ERROR|scry:"; }
echo "=== checked cut, light load"
timeout 12m out/scry run --sweep 0 --replay 0 --out out/c1 2>&1 | G
echo "=== checked cut, bulk writes through the cut"
timeout 12m out/scry run --sweep 0 --replay 0 --bulk 4 --out out/c2 2>&1 | G
echo "=== every fault kind, one copy each"
timeout 30m out/scry run --settle 0 --faults all --sweep 10 --replay 0 --duration 60s --out out/f 2>&1 | G
jq -c '.copies[]|{c:.copy,k:.plan.kind,ev:[.events[]?|.error//"ok"]|unique}' out/f/report.json 2>/dev/null
rm -rf out/*/store
