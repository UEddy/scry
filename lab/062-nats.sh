# timeout: 50m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
for SF in "" "sync_interval: always"; do echo "--- nats 2.12.1 store-flags=[$SF]"; timeout 22m out/scry run --target nats --store-version v2.12.1 --store-flags "$SF" --faults none,blackout --every 20s --for 3s --duration 60s --settle 0 --sweep 8 --replay 0 --blame 0 --out out/n 2>&1 | grep -E "^sweep copy|Cleanup|scry:"; done
