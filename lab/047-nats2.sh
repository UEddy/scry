# timeout: 90m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
G() { grep --line-buffered -E "^cut|^sweep copy|^replay|^blame of copy [0-9]+: guilty|Cleanup|scry:"; }
for v in v2.10.22 v2.10.23; do
  echo "=== nats $v: kills and power cuts"
  timeout 20m out/scry run --target nats --store-version $v --settle 0 --faults none,kill,crash,kill --sweep 8 --replay 0 --blame 0 --duration 60s --out out/n$v 2>&1 | G
done
for f in "" "sync_interval: always"; do
  echo "=== nats v2.12.1 power cuts, store flags [$f]"
  timeout 20m out/scry run --target nats --store-version v2.12.1 --store-flags "$f" --settle 0 --faults none,crash,crash,crash --sweep 8 --replay 0 --blame 0 --duration 60s --out "out/n212-${#f}" 2>&1 | G
done
