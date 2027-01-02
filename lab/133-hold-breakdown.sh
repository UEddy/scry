# timeout: 60m
# Where the hold actually goes. For each of several cuts, SCRY_HOLD_TRACE prints
# per machine, as ms after the hold was asked: capret (its capture call
# returned) and resumed_at (the relay's host-clock stamp of when the guest's
# resume-count first rose). That tells, directly:
#   - do the four snapshots queue? (resumed_at staggered across machines)
#   - or resume late together? (resumed_at clustered, well after capret)
#   - and do the parts add up to still (the whole hold)?
# vmstat runs alongside so we can see if the host CPU is pinned during the cut
# (which would point at the runner, not virtax).
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
echo "nproc=$(nproc)"; plat version 2>&1 | head -1
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1

( vmstat 1 2>/dev/null | sed -u 's/^/VMSTAT /' > out/vmstat.log ) &
vpid=$!

for i in $(seq 1 8); do
  d=out/b$i
  SCRY_HOLD_TRACE=1 out/scry run --load-think 0 --settle 8 --sweep 1 --faults none --sweep-parallel 1 --replay 0 --blame 0 --out "$d" > "$d.log" 2>&1 || true
  echo "=== cut $i ==="
  grep -E "^HOLD " "$d.log" || echo "(no HOLD lines — check $d.log)"
  ( cd "$d" && rm -rf store ) 2>/dev/null || true
done
kill $vpid 2>/dev/null

echo "=== CPU during the run (vmstat: r=runnable queue, us+sy=busy%, id=idle%) ==="
head -2 out/vmstat.log 2>/dev/null
tail -90 out/vmstat.log 2>/dev/null
echo "--- done"
