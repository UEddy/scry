# timeout: 25m
. lab/lib/prep.sh
run() { # label, then gate flags
  local label=$1; shift
  echo "=== $label"
  vmstat 5 > out/vm-$label.txt & local V=$!
  timeout 7m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 20 --parallel 4 --memory 256M --window 12s --out out/g-$label.json "$@" 2>&1 | G | grep -E "cut:|GATE"
  kill $V; awk 'NR>2 {u+=$13; s+=$14; g+=$17; n++} END {printf "avg cpu: user %d sys %d guest %d (%d samples)\n", u/n, s/n, g/n, n}' out/vm-$label.txt
  jq -r '[.results[] | .settled_ms] | @csv' out/g-$label.json
}
run base
run light-load --load-think 2s
run slow-beat --load-think 2s --store-flags "--heartbeat-interval=300 --election-timeout=3000"
