# timeout: 50m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "--- 20 copies settle, kept; then every machine's phase, and why any stopped"
date -u +%T
timeout 30m out/scry run --settle 20 --settle-parallel 4 --sweep 0 --replay 0 --blame 0 --keep --out out/r110 2>&1 | grep --line-buffered -E "^settle:|^cut check|identical|Cleanup"
date -u +%T
python3 -c "import json; r=json.load(open('out/r110/report.json')); print(json.dumps(r['settle']['identical'])[:2500])"
echo "--- phases"; plat machine list 2>&1 | awk 'NR>1{print $4}' | sort | uniq -c
plat machine list 2>&1 | grep -v running | head -30
echo "--- host memory and kernel"; free -m; sudo dmesg 2>/dev/null | grep -i -E "oom|killed process|out of memory" | tail -20
echo "--- worker journal"; sudo journalctl --since "-40 min" --no-pager 2>/dev/null | grep -i -E "ended itself|goes off|power.?off|the command ended|oom|killed|panic" | grep -v -i "debug" | tail -40
out/scry clean >/dev/null 2>&1; echo cleaned
