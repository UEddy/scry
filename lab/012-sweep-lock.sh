# timeout: 20m
. lab/lib/prep.sh
timeout 18m out/scry sweep --store $T/v3.4.3/etcd --self out/scry --copies 8 --faults none,pause,crash,hibernate --duration 60s --out out/sweep 2>&1 | G
plat machine list; free -m; uptime
