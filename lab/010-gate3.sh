# timeout: 12m
. lab/lib/prep.sh
timeout 10m out/scry gate --store $T/v3.5.17/etcd --self out/scry --copies 3 --parallel 3 --out out/gate3.json 2>&1 | G
plat machine list; free -m
