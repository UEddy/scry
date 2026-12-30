# timeout: 150m
# How long the cut holds inter-machine traffic still, under two load levels,
# 20 cuts each, on today's code. Reports still-time median and longest and how
# many cuts came back consistent. Fields read straight from each report.json:
# .cut.StillMS (traffic held still), .cut.HoldMS, .cut.PauseMS, .cut.CaptureMS,
# .cut.Origin.ok (the forked instant is consistent).
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
plat version 2>&1 | head -1
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1

bench() { # label think
  label=$1; think=$2; n=20; stills=""; ok=0
  for i in $(seq 1 $n); do
    d=out/${label}$i
    out/scry run --load-think "$think" --settle 8 --sweep 1 --faults none --sweep-parallel 1 --replay 0 --blame 0 --out "$d" > "$d.log" 2>&1 || true
    s=$(jq -r '.cut.StillMS // empty' "$d/report.json" 2>/dev/null)
    h=$(jq -r '.cut.HoldMS // empty' "$d/report.json" 2>/dev/null)
    p=$(jq -r '.cut.PauseMS // empty' "$d/report.json" 2>/dev/null)
    o=$(jq -r '.cut.Origin.ok // false' "$d/report.json" 2>/dev/null)
    sig=$(jq -r '.cut.Signal // false' "$d/report.json" 2>/dev/null)
    echo "$label cut $i: still ${s}ms hold ${h}ms pause ${p}ms signal=$sig ok=$o"
    [ -n "$s" ] && stills="$stills $s"
    [ "$o" = "true" ] && ok=$((ok+1))
    ( cd "$d" && rm -rf store ) 2>/dev/null || true
  done
  sorted=$(printf '%s\n' $stills | grep . | sort -n)
  cnt=$(printf '%s\n' "$sorted" | grep -c .)
  med=$(printf '%s\n' "$sorted" | awk 'NF{a[NR]=$1} END{if(NR==0)exit; if(NR%2)print a[(NR+1)/2]; else print int((a[NR/2]+a[NR/2+1])/2)}')
  max=$(printf '%s\n' "$sorted" | tail -1)
  min=$(printf '%s\n' "$sorted" | head -1)
  echo "=== $label summary: n=$cnt, still min ${min}ms median ${med}ms longest ${max}ms, consistent ${ok}/$n"
}

echo "--- heavy streaming load (no pause between operations)"
bench heavy 0
echo "--- light load (50ms between operations)"
bench light 50ms
echo "--- done"
