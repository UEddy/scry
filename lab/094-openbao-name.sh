# timeout: 290m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "--- openbao 2.7.4, pauses held 25 s, 9 register clients, then naming the cause of the first copy that breaks (10 copies a try)"
timeout 280m out/scry run --target openbao --memory 512M --register-processes 9 --faults pause --for 25s --every 8s --seed 41 --settle 0 --sweep 12 --sweep-parallel 4 --replay 0 --blame 1 --blame-runs 10 --out out/n 2>&1 | grep -E '^sweep copy|^blame|Cleanup|scry:'
rm -rf out/*/store
