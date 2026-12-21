# timeout: 20m
# Build scry, then cut a loaded cluster and start 3 copies.
set -u
mkdir -p out
if ! command -v go >/dev/null; then
  ls /opt/hostedtoolcache/go 2>/dev/null
  GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1)
  [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
fi
go version || exit 1
CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
V=v3.5.17; T=$(mktemp -d)
curl -fsSL -o $T/s.tgz https://github.com/etcd-io/etcd/releases/download/$V/etcd-$V-linux-amd64.tar.gz
tar -xzf $T/s.tgz -C $T --strip-components=1
timeout 15m out/scry gate --store $T/etcd --self out/scry --copies 3 --parallel 3 --within 5s --out out/gate.json
echo "exit $?"
free -m
