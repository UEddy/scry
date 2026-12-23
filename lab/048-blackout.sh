# timeout: 90m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
G() { grep --line-buffered -E "^cut|^sweep copy|^replay|^blame of copy|Cleanup|scry:"; }
for f in "" "sync_interval: always"; do
  echo "=== nats v2.12.1, whole-cluster power cuts, store flags [$f]"
  timeout 20m out/scry run --target nats --store-version v2.12.1 --store-flags "$f" --settle 0 --faults none,blackout,blackout,blackout --sweep 8 --every 20s --for 3s --replay 0 --blame 0 --duration 60s --out "out/b212-${#f}" 2>&1 | G
done
for v in v2.10.22 v2.10.23; do
  echo "=== nats $v, whole-cluster power cuts"
  timeout 20m out/scry run --target nats --store-version $v --settle 0 --faults none,blackout,blackout,blackout --sweep 8 --every 20s --for 3s --replay 0 --blame 0 --duration 60s --out out/b$v 2>&1 | G
done
echo "=== etcd 3.4.3 lock bug: blame with 4 runs a try"
timeout 50m out/scry run --settle 0 --faults none,pause,hibernate,crash --sweep 4 --replay 0 --blame 1 --blame-runs 4 --out out/eb 2>&1 | G
sed -n '/## Which fault/,$p' out/eb/report.md
