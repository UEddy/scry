# timeout: 30m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
timeout 25m out/scry run --warm-mb 100 --memory 512M --settle 8 --settle-parallel 2 --sweep 0 --replay 0 --blame 0 --out out/w 2>&1 | grep -E "^settle:|^cut check|Fork or boot|Cleanup|scry:"
