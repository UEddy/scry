# timeout: 100m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "--- openbao 2.7.4, hibernation held 25 s, 12 copies"
timeout 45m out/scry run --target openbao --memory 512M --faults hibernate --for 25s --every 8s --seed 21 --settle 0 --sweep 12 --sweep-parallel 4 --replay 0 --blame 0 --out out/h 2>&1 | grep -E '^sweep copy|Cleanup|scry:'
echo "--- openbao 2.7.4, pauses held 25 s, 12 copies"
timeout 45m out/scry run --target openbao --memory 512M --faults pause --for 25s --every 8s --seed 22 --settle 0 --sweep 12 --sweep-parallel 4 --replay 0 --blame 0 --out out/p 2>&1 | grep -E '^sweep copy|Cleanup|scry:'
rm -rf out/*/store
