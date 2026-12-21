# timeout: 10m
. lab/lib/prep.sh
timeout 8m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 10 --parallel 5 --memory 256M --window 12s --out out/gate10.json 2>&1 | G
jq -r '.cut.Old' out/gate10.json
jq -r '.results[] | select(.pass|not) | .logs[]?' out/gate10.json | grep -v '"level"' | head -120
echo "=== 20 copies, 5 at a time"
timeout 8m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 20 --parallel 5 --memory 256M --window 12s --out out/gate20.json 2>&1 | G
