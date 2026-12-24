# timeout: 40m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
timeout 35m out/scry run --bulk 2 --settle 12 --settle-parallel 4 --sweep 0 --blame 0 --out out/c 2>&1 | grep -E "^cut|^settle|^carry|identical|Cleanup|scry:"
echo "--- under faults: copies keep their connections and still break as before"
timeout 25m out/scry run --faults none,pause,crash,kill,isolate --settle 4 --settle-parallel 4 --sweep 8 --replay 0 --blame 0 --out out/f 2>&1 | grep -E "^carry|^sweep copy|Cleanup|scry:"
