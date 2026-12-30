# timeout: 90m
# How long Scry's cut disrupts the cluster, and how far it stays consistent:
# the per-machine snapshot pause, the traffic hold, under steady write load.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
plat version 2>&1 | head -1
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
row() { # label outdir
  jq -r --arg l "$1" '.cut as $c | "\($l): hold \($c.hold_ms)ms, traffic still \($c.still_ms)ms, snapshot all \($c.capture_ms)ms (per machine ~\($c.capture_ms/4|floor)ms), signal=\($c.signal); cut check \(.cut_ok)/\(.cut_checked) copies consistent, \(.cut_pairs) pairs, \(.cut_bytes) bytes, \(.cut_in_flight_bytes) in flight; connections at cut \(.carry_at_cut) kept \(.carry_kept) ended \(.carry_ended)"' "$2/report.json" 2>/dev/null || echo "$1: no report"
}
echo "--- default cut (no machine pause; relays hold traffic), steady writers, 3 runs"
for i in 1 2 3; do
  out/scry run --load-think 50ms --settle 8 --sweep 4 --faults pause --sweep-parallel 4 --replay 0 --blame 0 --out out/d$i > out/d$i.log 2>&1 || true
  row "run $i" out/d$i
done
echo "--- early-release (let traffic go before points are fixed): the check should catch it"
out/scry run --load-think 50ms --settle 0 --sweep 6 --faults none --sweep-parallel 6 --replay 0 --blame 0 --early-release --out out/er > out/er.log 2>&1 || true
row "early-release" out/er
echo "--- unsafe (pause/capture/resume at once): the check should catch it"
out/scry run --load-think 50ms --settle 0 --sweep 6 --faults none --sweep-parallel 6 --replay 0 --blame 0 --unsafe-cut --out out/us > out/us.log 2>&1 || true
row "unsafe" out/us
echo "--- done"
