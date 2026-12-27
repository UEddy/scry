# timeout: 50m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "--- 20 copies settle, kept; then how each stopped machine ended, and its last log lines"
timeout 30m out/scry run --settle 20 --settle-parallel 4 --sweep 0 --replay 0 --blame 0 --keep --out out/r111 2>&1 | grep --line-buffered -E "^settle:|^cut check|Cleanup"
plat machine list 2>&1 | awk 'NR>1{print $4}' | sort | uniq -c
for id in $(plat machine list 2>&1 | awk 'NR>1 && $4!="running"{print $1}' | head -6); do
  echo "=== $id"; plat machine get "$id" 2>&1 | head -30
  echo "--- its log, last lines"; timeout 60 plat machine logs "$id" --tail 60 2>&1 | tail -60
done
echo "--- host kernel"; sudo dmesg 2>/dev/null | grep -i -E "out of memory|oom-kill|killed process" | tail -10
echo "--- worker journal on ended machines"; sudo journalctl --since "-40 min" --no-pager 2>/dev/null | grep -E "ended|the command|goes off|power" | grep -v "took long" | tail -40
out/scry clean >/dev/null 2>&1; echo cleaned
