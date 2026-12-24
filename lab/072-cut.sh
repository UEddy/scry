# timeout: 60m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
for mode in "" "--early-release" "--pause-cut"; do echo "--- checked cut $mode"; timeout 18m out/scry run $mode --bulk 2 --settle 20 --settle-parallel 4 --sweep 0 --blame 0 --out out/c 2>&1 | grep -E "^cut|^settle:|^carry|Cleanup|scry:"; done
echo "--- light load"; timeout 15m out/scry run --settle 8 --settle-parallel 2 --sweep 0 --blame 0 --out out/l 2>&1 | grep -E "^cut|^settle|identical|^carry|scry:"; grep -i "identical" out/l/report.md
