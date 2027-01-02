# timeout: 150m
# The streaming watch control path against the old per-call poll, same binary,
# same runner, interleaved so noise hits both equally. 20 cuts each of
# {new,old} x {heavy,light}.
#   new = default: one long-lived `relayctl watch` per machine.
#   old = SCRY_NO_WATCH=1: a fresh `machine exec ... relayctl count` every 10ms.
# Fields straight from each report.json:
#   .cut.StillMS  inter-machine traffic held (the number the change lowers)
#   .cut.HeldMS   machines paused by Scry (0 on this path)
#   .cut.CaptureMS / .cut.Signal (released on resume, not early)
#   .cut.Origin.ok + top-level .cut_ok/.cut_checked  (the cut is consistent)
#   .identical    (the copies are identical), .cut_in_flight_bytes (held bytes)
# Then a must-fail control (--unsafe-cut) and a fall-back check
# (SCRY_WATCH_DROP=1 abandons the watch mid-cut so the poll must finish it,
# still consistent and still waiting for the resume signal).
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
nproc; plat version 2>&1 | head -1
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1

declare -A STILL OKN SIGN CNT

one() { # mode load extra dropenv
  mode=$1; load=$2; extra=$3; drop=${4:-}
  think=0; [ "$load" = light ] && think=50ms
  pre=""; [ "$mode" = old ] && pre="SCRY_NO_WATCH=1"; [ -n "$drop" ] && pre="$pre $drop"
  d=out/$mode-$load-$i
  env $pre out/scry run --load-think "$think" --settle 8 --sweep 1 --faults none --sweep-parallel 1 --replay 0 --blame 0 $extra --out "$d" > "$d.log" 2>&1 || true
  r="$d/report.json"
  s=$(jq -r '.cut.StillMS // empty' "$r" 2>/dev/null)
  held=$(jq -r '.cut.HeldMS // empty' "$r" 2>/dev/null)
  cap=$(jq -r '.cut.CaptureMS // empty' "$r" 2>/dev/null)
  sig=$(jq -r '.cut.Signal // false' "$r" 2>/dev/null)
  ok=$(jq -r '.cut.Origin.ok // false' "$r" 2>/dev/null)
  cok=$(jq -r '.cut_ok // 0' "$r" 2>/dev/null)
  cchk=$(jq -r '.cut_checked // 0' "$r" 2>/dev/null)
  ident=$(jq -r 'if .identical==null then "na" else (.identical.ok // .identical) end' "$r" 2>/dev/null)
  infl=$(jq -r '.cut_in_flight_bytes // 0' "$r" 2>/dev/null)
  key="$mode $load"
  if [ -n "$s" ]; then STILL[$key]="${STILL[$key]} $s"; CNT[$key]=$(( ${CNT[$key]:-0} + 1 )); fi
  if [ "$ok" = "true" ] && [ "$cok" = "$cchk" ] && [ "$cchk" != "0" ]; then OKN[$key]=$(( ${OKN[$key]:-0} + 1 )); fi
  [ "$sig" = "true" ] && SIGN[$key]=$(( ${SIGN[$key]:-0} + 1 ))
  echo "$mode $load cut $i: still=${s}ms held=${held}ms cap=${cap}ms signal=$sig origin_ok=$ok cut_ok=$cok/$cchk identical=$ident inflight=${infl}B"
  ( cd "$d" && rm -rf store ) 2>/dev/null || true
}

N=20
for i in $(seq 1 $N); do
  one new heavy ""
  one old heavy ""
  one new light ""
  one old light ""
done

summ() {
  key="$1"; sorted=$(printf '%s\n' ${STILL[$key]} | grep . | sort -n)
  cnt=$(printf '%s\n' "$sorted" | grep -c .)
  med=$(printf '%s\n' "$sorted" | awk 'NF{a[NR]=$1} END{if(NR==0)exit; if(NR%2)print a[(NR+1)/2]; else print int((a[NR/2]+a[NR/2+1])/2)}')
  max=$(printf '%s\n' "$sorted" | tail -1); min=$(printf '%s\n' "$sorted" | head -1)
  echo "=== [$key] n=$cnt  still min=${min} median=${med} longest=${max} ms  | consistent=${OKN[$key]:-0}/$cnt  signal=${SIGN[$key]:-0}/$cnt"
}
echo "=== SUMMARY (still = inter-machine traffic held, lower is better) ==="
summ "new heavy"; summ "old heavy"; summ "new light"; summ "old light"

echo "--- control: --unsafe-cut must come back inconsistent ---"
for i in u1 u2 u3; do one new heavy "--unsafe-cut"; done

echo "--- fall-back: SCRY_WATCH_DROP=1 abandons the watch mid-cut; the poll must finish it, still consistent, signal still true ---"
for i in d1 d2 d3; do one new heavy "" "SCRY_WATCH_DROP=1"; done
echo "--- done"
