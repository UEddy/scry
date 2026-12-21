# timeout: 30m
. lab/lib/prep.sh
timeout 27m out/scry sweep --store $T/v3.4.3/etcd --self out/scry --copies 8 --parallel 8 --replay 4 --faults none,pause,crash,hibernate --duration 80s --ttl 5 --every 10s --for 8s --timeout 15s --out out/sweep 2>&1 | G | grep -vE "^copy .* (none|pause|crash|hibernate) .*;" ; grep -h "" /dev/null
jq -r '.copies[] | "copy \(.copy) \(.plan.kind) broken=\(.broken)"' out/sweep/report.json
jq -r '.replays[]? | "replay of \(.of) (\(.plan.kind)): \(.failed_again)/\(.runs)"' out/sweep/report.json
