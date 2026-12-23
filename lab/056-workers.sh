# timeout: 15m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
plat node list --json | head -c 1500; echo
echo "--- move fault on one worker (expect a clear refusal)"
timeout 5m out/scry run --faults move --settle 0 --sweep 1 --blame 0 --out out/m 2>&1 | grep -E "workers|scry:|Error" | head
echo "--- all faults on one worker (move left out)"
timeout 8m out/scry run --faults all --settle 2 --settle-parallel 2 --sweep 0 --blame 0 --out out/a 2>&1 | grep -E "^workers|^settle:|scry:|Cleanup" | head
