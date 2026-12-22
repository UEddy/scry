# timeout: 55m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
G() { grep --line-buffered -E "^cut|^settle:|^cut check|Cleanup|ERROR|scry:"; }
echo "=== checked cut, light load"
timeout 12m out/scry run --sweep 0 --replay 0 --out out/c1 2>&1 | G
echo "=== checked cut, bulk writes through the cut"
timeout 12m out/scry run --sweep 0 --replay 0 --bulk 4 --out out/c2 2>&1 | G
echo "=== plain cut, bulk writes (the check should catch something)"
for i in 1 2 3; do timeout 12m out/scry run --sweep 0 --replay 0 --bulk 4 --unsafe-cut --out out/u$i 2>&1 | G; done
jq -c '.settle.results[]|select(.cut_check.ok==false)|.cut_check.violations' out/u*/report.json 2>/dev/null | head
rm -rf out/*/store
