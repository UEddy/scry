# timeout: 25m
. lab/lib/prep.sh
run() {
  local label=$1; shift
  echo "=== $label"
  timeout 7m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 20 --parallel 4 --memory 256M --window 12s --out out/g-$label.json "$@" 2>&1 | G | grep -E "cut:|GATE"
  jq -r '[.results[] | .settled_ms] | @csv' out/g-$label.json
  jq -r '[.results[] | select(.same_term)] | length | "kept leader: \(.)"' out/g-$label.json
}
run slow-beat-light --load-think 2s --store-flags "--heartbeat-interval=300 --election-timeout=3000"
run slow-beat-load --store-flags "--heartbeat-interval=300 --election-timeout=3000"
run light-again --load-think 2s
