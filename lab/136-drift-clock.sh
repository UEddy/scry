# timeout: 30m
# Drift, clock source only (fast): make several copies of one moment and read
# each copy's four members' wall clocks just after it is up (DRIFT_CLOCK).
#  - within a copy: skew between n1/n2/n3/c can bend Raft timing (relevant)
#  - between copies: a constant offset should not (Raft uses relative timeouts)
# settle-only, no sweep or blame, so it finishes fast and the output is tee'd
# live. Load recorded. The outcome-variance (break-rate) drift and message
# timing need a low-load host, which this 4-CPU runner can't give, so those go
# on the wide-lake list rather than here.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
echo "nproc=$(nproc)"; plat version 2>&1 | head -1
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1

echo "=== clock read on 12 copies of one moment (settle-only) ==="
SCRY_DRIFT_TRACE=1 out/scry run --settle 12 --settle-parallel 4 --sweep 0 --blame 0 --replay 0 --out out/clk 2>&1 | tee out/clk.log | grep -E "^DRIFT_CLOCK|settle"
echo "load avg: $(cut -d' ' -f1-3 /proc/loadavg)"
echo "--- DRIFT_CLOCK lines ---"
grep -E "^DRIFT_CLOCK" out/clk.log
echo "--- done"
