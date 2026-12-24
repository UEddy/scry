# timeout: 60m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
for MB in 200 400; do echo "--- $MB MiB, one copy at a time"; timeout 28m out/scry run --warm-mb $MB --memory 1G --settle 3 --settle-parallel 1 --sweep 0 --replay 0 --blame 0 --out out/w$MB 2>&1 | grep -E "^warm|^settle|^carry|Cleanup|scry:"; grep "Fork or boot" out/w$MB/report.md; done
