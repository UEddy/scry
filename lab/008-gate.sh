# timeout: 25m
# Gate: cut resumes before points are written; 3 then 20 copies with reset.
set -u
echo "=== leftovers"
for m in $(plat machine list --json | jq -r '.machines[].id'); do timeout 30 plat machine stop $m --force --wait >/dev/null 2>&1; timeout 30 plat machine remove $m >/dev/null 2>&1 || echo "could not remove $m"; done
for p in $(plat point list --json | jq -r '.points[].id'); do timeout 30 plat point remove $p >/dev/null 2>&1; done
for d in $(plat disk list --json | jq -r '.disks[].id' | tac); do timeout 30 plat disk remove $d >/dev/null 2>&1 || echo "could not remove disk $d"; done
for n in $(plat network list --json | jq -r '.networks[].id'); do timeout 30 plat network remove $n >/dev/null 2>&1; done
plat machine list
mkdir -p out
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
V=v3.5.17; T=$(mktemp -d)
curl -fsSL -o $T/s.tgz https://github.com/etcd-io/etcd/releases/download/$V/etcd-$V-linux-amd64.tar.gz
tar -xzf $T/s.tgz -C $T --strip-components=1
echo "=== 3 copies, kick, then plat state"
timeout 8m out/scry gate --store $T/etcd --self out/scry --copies 3 --parallel 3 --out out/gate-kick3.json 2>&1 | grep --line-buffered -v '"level"'
echo "=== 20 copies, kick"
timeout 12m out/scry gate --store $T/etcd --self out/scry --copies 20 --parallel 4 --memory 256M --out out/gate-20.json 2>&1 | grep --line-buffered -v '"level"'
free -m
plat machine list
plat disk list | head -20
plat point list | head
plat network list
