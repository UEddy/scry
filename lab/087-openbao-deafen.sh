# timeout: 80m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "--- openbao 2.7.4, one-way partitions, seed 1 (the seed whose copy 7 fit no order)"
timeout 70m out/scry run --target openbao --memory 512M --faults none,deafen,deafen,deafen,isolate,kill --seed 1 --settle 0 --sweep 12 --sweep-parallel 4 --replay 0 --blame 0 --out out/d 2>&1 | grep -E '^sweep copy|^cut|Cleanup|scry:'
for c in out/d/copy*; do cp $c/../report.json out/d/ 2>/dev/null; done
