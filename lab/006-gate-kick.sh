# timeout: 25m
# Gate with and without resetting stale connections in each copy; then 20 copies.
set -u
mkdir -p out
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
V=v3.5.17; T=$(mktemp -d)
curl -fsSL -o $T/s.tgz https://github.com/etcd-io/etcd/releases/download/$V/etcd-$V-linux-amd64.tar.gz
tar -xzf $T/s.tgz -C $T --strip-components=1
echo "=== 3 copies, no kick"
timeout 8m out/scry gate --store $T/etcd --self out/scry --copies 3 --parallel 3 --kick=false --out out/gate-nokick.json 2>&1 | grep -v '"level"'
echo "=== 3 copies, kick"
timeout 8m out/scry gate --store $T/etcd --self out/scry --copies 3 --parallel 3 --out out/gate-kick3.json 2>&1 | grep -v '"level"'
echo "=== 20 copies, kick"
timeout 12m out/scry gate --store $T/etcd --self out/scry --copies 20 --parallel 4 --memory 256M --out out/gate-20.json 2>&1 | grep -v '"level"'
free -m
