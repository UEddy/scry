# timeout: 290m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
echo "--- pauses: name the guilty faults of the first copy that breaks, then which messages its failure takes (16 copies a try, links held 250 ms either side of the fault, and a second look at any link that stands out)"
timeout 280m out/scry run --faults pause --settle 0 --sweep 8 --sweep-parallel 6 --replay 0 --blame 1 --blame-runs 16 --why --why-window 250ms --out out/w 2>&1 | grep -E "^sweep copy|^blame|^why|Cleanup|scry:"
