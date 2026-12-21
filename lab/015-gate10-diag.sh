# timeout: 10m
. lab/lib/prep.sh
timeout 8m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 10 --parallel 5 --memory 256M --window 15s --out out/gate10.json 2>&1 | G
jq -r '.results[] | select(.pass|not) | .logs[]?' out/gate10.json | grep -v '"level"' | head -80
