# timeout: 70m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
for seed in 1 2; do echo "--- nats 2.12.15 sync always, seed $seed"; timeout 30m out/scry run --target nats --store-version v2.12.15 --store-flags 'sync_interval: always' --faults none,pause,crash,hibernate,shrink,isolate,deafen,slow,clock,diskfull,kill --seed $seed --settle 0 --sweep 11 --sweep-parallel 6 --replay 0 --blame 0 --out out/n$seed 2>&1 | grep -E '^sweep copy|Cleanup|scry:'; done
