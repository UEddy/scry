# timeout: 45m
# Drift, two signals on the same copies of one moment, load recorded (an
# oversubscribed host adds drift of its own, so we watch the load):
#  1. Clock: DRIFT_CLOCK prints each copy's four members' wall clocks just after
#     the copy is up. Within a copy, the skew between members can bend Raft
#     timing; between copies, a constant offset should not (Raft uses relative
#     timeouts). Both are computed from these lines.
#  2. Outcome: a blame on one moment gives the no-fault control break-rate (pure
#     drift breaking a copy with no fault) and a single fault's break-rate (the
#     variance that makes Scry run many copies). That variance IS the drift cost.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
echo "nproc=$(nproc)"; plat version 2>&1 | head -1
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1

run() { # label sweep sweepparallel blameruns
  lbl=$1; sw=$2; sp=$3; br=$4
  d=out/$lbl
  SCRY_DRIFT_TRACE=1 out/scry run --settle 4 --sweep "$sw" --sweep-parallel "$sp" --faults pause \
    --blame 1 --blame-runs "$br" --replay 0 --duration 60s --out "$d" > "$d.log" 2>&1 || true
  echo "=== $lbl  (load avg: $(cut -d' ' -f1-3 /proc/loadavg)) ==="
  echo "-- DRIFT_CLOCK (per copy: four members' clocks) --"
  grep "^DRIFT_CLOCK" "$d.log"
  echo "-- blame break-rates (no-fault control + fault sets: broken of runs) --"
  grep -E "blame of copy [0-9]+: [0-9]+ of [0-9]+ broken" "$d.log"
  echo "-- sweep outcome --"
  grep -E "sweep:|of the sweep|broke|consistent" "$d.log" | head -4
  ( cd "$d" && rm -rf store ) 2>/dev/null || true
}

# Low concurrency first (fewest copies at once = least added load on this 4-CPU host).
run drift-low 4 1 12
echo "--- done"
