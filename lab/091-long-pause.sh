# timeout: 100m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "--- openbao 2.7.4, pauses and hibernation held 25 s"
timeout 45m out/scry run --target openbao --memory 512M --faults pause,pause,hibernate --for 25s --every 8s --seed 11 --settle 0 --sweep 12 --sweep-parallel 4 --replay 0 --blame 0 --out out/b 2>&1 | grep -E '^sweep copy|Cleanup|scry:'
echo "--- rqlite 10.10.2, weak reads (documented as possibly stale), pauses held 25 s"
timeout 30m out/scry run --target rqlite --read-level weak --faults pause --for 25s --every 8s --seed 12 --settle 0 --sweep 6 --sweep-parallel 6 --replay 0 --blame 0 --out out/w 2>&1 | grep -E '^sweep copy|Cleanup|scry:'
echo "--- rqlite 10.10.2, linearizable reads, pauses held 25 s"
timeout 30m out/scry run --target rqlite --faults pause,hibernate --for 25s --every 8s --seed 13 --settle 0 --sweep 6 --sweep-parallel 6 --replay 0 --blame 0 --out out/r 2>&1 | grep -E '^sweep copy|Cleanup|scry:'
rm -rf out/*/store
