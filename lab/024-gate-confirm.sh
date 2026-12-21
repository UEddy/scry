# timeout: 20m
. lab/lib/prep.sh
for n in 1 2; do
  echo "=== run $n"
  timeout 7m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 20 --parallel 4 --memory 256M --window 12s --load-think 2s --store-flags "--heartbeat-interval=300 --election-timeout=3000" --out out/g$n.json 2>&1 | G | grep -E "cut:|GATE"
  jq -r '[.results[] | select(.same_term)] | length | "kept leader: \(.) of 20"' out/g$n.json
done
