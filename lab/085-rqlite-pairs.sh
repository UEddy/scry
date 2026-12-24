# timeout: 110m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "--- rqlite 10.10.2, linearizable reads, pairs of faults"
timeout 50m out/scry run --target rqlite --faults none,deafen+slow,isolate+slow,pause+deafen,hibernate+deafen,shrink+slow,kill+deafen,crash+isolate,diskfull+deafen,hibernate+kill,pause+slow,clock+deafen --seed 3 --settle 0 --sweep 12 --sweep-parallel 6 --replay 0 --blame 0 --out out/p 2>&1 | grep -E '^sweep copy|^cut|Cleanup|scry:'
echo "--- rqlite 10.10.2, weak reads (documented as possibly stale), to see that the check sees it"
timeout 40m out/scry run --target rqlite --read-level weak --faults none,deafen,isolate,pause,deafen+slow,isolate+slow --seed 4 --settle 0 --sweep 12 --sweep-parallel 6 --replay 0 --blame 0 --out out/w 2>&1 | grep -E '^sweep copy|Cleanup|scry:'
