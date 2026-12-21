# timeout: 18m
. lab/lib/prep.sh
echo "=== 20 copies, 2 at a time"
timeout 8m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 20 --parallel 2 --memory 256M --out out/gate20-p2.json 2>&1 | G
uptime
echo "=== 10 copies, 5 at a time"
timeout 8m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 10 --parallel 5 --memory 256M --out out/gate10-p5.json 2>&1 | G
uptime; plat machine list
