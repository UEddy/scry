# timeout: 25m
. lab/lib/prep.sh
for spec in "3 3" "10 5" "20 5"; do
  set -- $spec
  echo "=== $1 copies, $2 at a time"
  timeout 7m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies $1 --parallel $2 --memory 256M --window 12s --out out/gate$1.json 2>&1 | G
  jq -r '[.results[] | select(.pass|not) | .logs[]?] | .[0:8][]' out/gate$1.json 2>/dev/null | grep -v '"level"' | head -40
  uptime
done
