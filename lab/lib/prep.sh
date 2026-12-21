# Shared by lab scripts: build scry and fetch store binaries into $T.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out
CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
T=$(mktemp -d)
for V in v3.5.17 v3.4.3; do
  mkdir -p $T/$V
  curl -fsSL -o $T/$V.tgz https://github.com/etcd-io/etcd/releases/download/$V/etcd-$V-linux-amd64.tar.gz
  tar -xzf $T/$V.tgz -C $T/$V --strip-components=1
done
G() { grep --line-buffered -v '"level"'; }
