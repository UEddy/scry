# timeout: 25m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
grep -A3 "storage.target\|pools" ~/.scry/cluster.toml | grep -v nguid
sudo nvme list 2>/dev/null | head; plat node list | head
timeout 20m out/scry run --faults none,pause,crash,hibernate,blackout --settle 8 --settle-parallel 2 --sweep 8 --replay 0 --blame 0 --out out/s 2>&1 | grep -E "^workers|^cut|^settle|^sweep copy|Cleanup|scry:"
