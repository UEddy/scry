# timeout: 45m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out
CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
df -h / | tail -1
timeout 42m out/scry run --out out/run 2>&1 | grep --line-buffered -v '"level"'
rm -rf out/run/store
df -h / | tail -1; plat machine list | head; uptime
