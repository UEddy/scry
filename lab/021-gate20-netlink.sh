# timeout: 15m
. lab/lib/prep.sh
vmstat 5 > out/vmstat.txt &
V=$!
echo "=== 20 copies, 4 at a time"
timeout 10m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 20 --parallel 4 --memory 256M --window 12s --out out/gate20.json 2>&1 | G
kill $V; uptime
cat out/vmstat.txt | awk 'NR<=2 || NR%3==0'
