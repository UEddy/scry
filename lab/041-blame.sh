# timeout: 90m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
timeout 85m out/scry run --settle 0 --faults none,kill,pause,isolate,deafen,slow,hibernate,crash --sweep 8 --replay 2 --blame 1 --blame-runs 2 --out out/b 2>&1 | grep --line-buffered -E "^cut|^sweep copy|^replay|^blame|Cleanup|ERROR|scry:"
sed -n '/## Which fault/,$p' out/b/report.md
rm -rf out/*/store
