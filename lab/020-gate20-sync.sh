# timeout: 22m
. lab/lib/prep.sh
for spec in "3 3" "20 4"; do
  set -- $spec
  echo "=== $1 copies, $2 at a time"
  timeout 8m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies $1 --parallel $2 --memory 256M --window 12s --out out/gate$1-$2.json 2>&1 | G
  uptime
done
