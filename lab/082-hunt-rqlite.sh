# timeout: 100m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
for seed in 1 2; do echo "--- rqlite 10.10.2, linearizable reads, seed $seed"; timeout 45m out/scry run --target rqlite --faults none,pause,crash,hibernate,shrink,isolate,deafen,slow,clock,diskfull,kill --seed $seed --settle 0 --sweep 11 --sweep-parallel 6 --replay 0 --blame 0 --out out/r$seed 2>&1 | grep -E '^sweep copy|^Origin|healthy|Cleanup|scry:'; done
for d in out/r1 out/r2; do for c in $d/copy*; do [ -f $c/kv.jsonl ] && echo "$c $(wc -l < $c/kv.jsonl) ops; $(grep -c '"o":"ok"' $c/kv.jsonl) ok"; done; done
cat out/r1/copy01/../*.md 2>/dev/null | head -60
