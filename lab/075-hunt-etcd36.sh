# timeout: 70m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
for seed in 1 2; do echo "--- etcd 3.6.18, seed $seed"; timeout 30m out/scry run --store-version v3.6.18 --faults none,pause,crash,hibernate,shrink,isolate,deafen,slow,clock,diskfull,kill,blackout --seed $seed --settle 0 --sweep 12 --sweep-parallel 6 --replay 0 --blame 0 --out out/e$seed 2>&1 | grep -E '^sweep copy|Cleanup|scry:'; done
