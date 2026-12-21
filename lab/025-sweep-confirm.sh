# timeout: 25m
. lab/lib/prep.sh
for V in v3.4.3 v3.5.17; do
  echo "=== sweep on $V"
  timeout 10m out/scry sweep --store $T/$V/etcd --self out/scry --copies 8 --faults none,pause,crash,hibernate --duration 80s --ttl 5 --every 10s --for 8s --timeout 15s --out out/sweep-$V 2>&1 | G | sed -n '/^$/,$p'
done
