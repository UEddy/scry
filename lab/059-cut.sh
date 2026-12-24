# timeout: 40m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
timeout 35m out/scry run --bulk 2 --settle 20 --settle-parallel 4 --sweep 0 --blame 0 --out out/c 2>&1 | grep -E "^cut|^settle:|identical|Cleanup|scry:"
echo "--- plain cut, 3 tries"
for i in 1 2 3; do timeout 10m out/scry run --unsafe-cut --bulk 2 --settle 20 --settle-parallel 4 --sweep 0 --blame 0 --out out/u$i 2>&1 | grep -E "^cut check|scry:"; done
