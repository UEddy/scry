# timeout: 120m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "--- platform"; plat version 2>&1 | head -3
echo "--- full run on the newest platform release: 20 copies settle, cut check, 8 fault copies, replays, blame of one"
timeout 110m out/scry run --settle 20 --settle-parallel 4 --sweep 8 --sweep-parallel 4 --replay 2 --blame 1 --blame-runs 6 --out out/r105 2>&1 | grep --line-buffered -v -i stale | tee /tmp/run.log | tail -c 200000
echo "--- report"; sed -n 1,200p out/r105/report.md 2>/dev/null
