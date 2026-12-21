# timeout: 15m
. lab/lib/prep.sh
timeout 13m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 20 --parallel 5 --memory 256M --out out/gate20.json 2>&1 | G
plat machine list; free -m; uptime
