# timeout: 80m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "--- openbao 2.7.4, twelve one-way partition copies; copy 7 has the schedule of the copy that fit no order"
timeout 70m out/scry run --target openbao --memory 512M --faults deafen --seed 1 --settle 0 --sweep 12 --sweep-parallel 4 --replay 0 --blame 0 --out out/d 2>&1 | grep -E '^sweep copy|^cut|Cleanup|scry:'
echo "--- the same, one-way partitions held 20 s instead of 8"
timeout 70m out/scry run --target openbao --memory 512M --faults deafen --for 20s --seed 1 --settle 0 --sweep 8 --sweep-parallel 4 --replay 0 --blame 0 --out out/l 2>&1 | grep -E '^sweep copy|Cleanup|scry:'
rm -rf out/*/store
