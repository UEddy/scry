# timeout: 25m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
timeout 20m out/scry run --target nats --store-version v2.10.23 --settle 0 --faults none --sweep 2 --replay 0 --blame 0 --duration 30s --out out/nl 2>&1 | grep -E "^cut|^sweep|Cleanup|scry:"
for d in out/nl/copy*; do
  echo "== $d"
  jq -c '.verdicts[0]?' /dev/null 2>/dev/null
  jq -c 'select(.f=="add" and .o=="ok")|.v' $d/lockset.jsonl | sed 's/"//g' | sort > /tmp/conf
  jq -r 'select(.f=="read-set")|.r' $d/lockset.jsonl | tr , '\n' | sort > /tmp/read
  comm -23 /tmp/conf /tmp/read > /tmp/lost
  echo "confirmed $(wc -l </tmp/conf) read $(wc -l </tmp/read) lost $(wc -l </tmp/lost)"
  echo "lost by seed: $(cut -d- -f1 /tmp/lost | sort | uniq -c | tr '\n' ' ')"
  head -3 /tmp/lost
  for v in $(head -3 /tmp/lost); do grep "\"v\":\"$v\"" $d/lockset.jsonl; done
  echo "reg (origin publisher) ops: $(wc -l < $d/reg.jsonl); last before? first lines:"; head -2 $d/reg.jsonl
done
