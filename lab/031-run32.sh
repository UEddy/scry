# timeout: 30m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out
CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "=== 32 copies, settle only"
timeout 12m out/scry run --settle 32 --settle-parallel 4 --sweep 0 --replay 0 --out out/r32 2>&1 | grep --line-buffered -E "cut:|^settle:|^- |Cleanup"
echo "=== 20 copies, store defaults, settle only"
timeout 12m out/scry run --settle 20 --store-flags "" --load-think 200ms --sweep 0 --replay 0 --out out/rdef 2>&1 | grep --line-buffered -E "cut:|^settle:|^- |Cleanup"
rm -rf out/*/store
