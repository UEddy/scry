# timeout: 90m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
G() { grep --line-buffered -E "^cut|^settle:|^cut check|^sweep copy|^replay|^blame of copy [0-9]+: guilty|Cleanup|ERROR|scry:"; }
for v in v2.10.22 v2.10.23; do
  echo "=== nats $v: crashes and kills"
  timeout 25m out/scry run --target nats --store-version $v --settle 4 --faults none,crash,kill,crash --sweep 8 --replay 0 --blame 0 --duration 60s --out out/n$v 2>&1 | G
done
echo "=== nats v2.12.1, default sync, power cuts"
timeout 25m out/scry run --target nats --store-version v2.12.1 --settle 0 --faults none,crash,crash,crash --sweep 8 --replay 2 --blame 1 --blame-runs 2 --duration 60s --out out/n212 2>&1 | G
echo "=== nats v2.12.1, sync_interval always, power cuts"
timeout 25m out/scry run --target nats --store-version v2.12.1 --store-flags "sync_interval: always" --settle 0 --faults none,crash,crash,crash --sweep 8 --replay 0 --blame 0 --duration 60s --out out/n212a 2>&1 | G
for d in out/n*; do echo "$d: $(grep -h 'nats-server\|Error\|panic' $d/*/lock.jsonl 2>/dev/null | head -2)"; done
rm -rf out/*/store
