# timeout: 12m
. lab/lib/prep.sh
timeout 9m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 20 --parallel 4 --memory 256M --window 12s --load-think 2s --store-flags "--heartbeat-interval=300 --election-timeout=3000" --out out/g.json 2>&1 | G | grep -E "cut:|GATE|identical"
jq '.identical' out/g.json
