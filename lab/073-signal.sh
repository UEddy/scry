# timeout: 80m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
for i in 1 2 3; do echo "--- resume signal, run $i"; timeout 18m out/scry run --bulk 2 --settle 20 --settle-parallel 4 --sweep 0 --blame 0 --out out/c$i 2>&1 | grep -E "^cut|^settle:|^carry|Cleanup|scry:"; done
echo "--- control: early release"; timeout 18m out/scry run --early-release --bulk 2 --settle 20 --settle-parallel 4 --sweep 0 --blame 0 --out out/e 2>&1 | grep -E "^cut|^settle:|Cleanup|scry:"
