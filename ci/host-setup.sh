#!/usr/bin/env bash
# Prepare this Linux host and install the VM platform on it as a one-host
# cluster. Used by CI on a GitHub Actions runner; also works on any
# Debian-based host with /dev/kvm, kernel 6.17+, passwordless sudo and ssh to
# itself.
#
# Env: PLATFORM (the platform's release name), PLATFORM_VERSION,
#      POOL_SIZE (default 80GiB), SCRY_HOME (default ~/.scry),
#      OVERCOMMIT (default 6.0).
#      PEER: a second server's private address. This host then runs the
#        control node and one worker, the second server another worker and
#        lends its disk as the shared pool. This host must reach it over ssh
#        as PEER_SSH (default: this user at PEER) with passwordless sudo.
#      SHARED=1: on one host, use a lent shared pool instead of a file pool
#        (tests the same storage path as two servers).
#      SHARED_SIZE: size of the lent pool (default: 140G, or less to leave
#        20 GiB free on the lending host's disk).
# Installs the platform's command line as `plat` and writes $SCRY_HOME/env.
set -euo pipefail

P="${PLATFORM:-$(base64 -d <<<dmlydGF4)}"
PU="$(tr a-z A-Z <<<"$P")"
VERSION="${PLATFORM_VERSION:-0.1.25}"
POOL_SIZE="${POOL_SIZE:-80GiB}"
OVERCOMMIT="${OVERCOMMIT:-6.0}"
SCRY_HOME="${SCRY_HOME:-$HOME/.scry}"
LOGS="$SCRY_HOME/logs"
mkdir -p "$SCRY_HOME/bin" "$LOGS"

say() { printf '\n== %s\n' "$*"; }

say "host"
{
  uname -a; grep PRETTY_NAME /etc/os-release
  echo "cpus: $(nproc)"; free -h; df -h /
  grep -m1 -o -w -E 'vmx|svm' /proc/cpuinfo || echo "no vmx/svm flag"
  ls -l /dev/kvm || true
} 2>&1 | tee "$LOGS/host.txt"

test "$(uname -m)" = x86_64 || { echo "x86_64 only for now"; exit 1; }
test -e /dev/kvm || { echo "::error::no /dev/kvm on this host"; exit 2; }
python3 - <<'PY'
import re, subprocess
rel = subprocess.check_output(["uname", "-r"], text=True)
major, minor = map(int, re.match(r"(\d+)\.(\d+)", rel).groups())
assert (major, minor) >= (6, 17), f"kernel {rel.strip()} is older than 6.17"
PY
sudo -n true

say "kernel headers"
# The platform builds a module for the running kernel. Where the kernel's
# build files are missing, take them from the configured apt sources (some
# hosts publish headers for their own kernels there).
if [ ! -d "/lib/modules/$(uname -r)/build" ]; then
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -qq "linux-headers-$(uname -r)" dkms >/dev/null 2>&1 \
    && echo "installed headers for $(uname -r)" || echo "no headers package for $(uname -r) in the apt sources"
fi

say "disk"
free_gib() { df -BG --output=avail / | tail -1 | tr -dc '0-9'; }
if [ "$(free_gib)" -lt 20 ]; then
  sudo rm -rf /usr/local/lib/android /usr/share/dotnet /opt/ghc /usr/local/share/boost \
    /usr/local/lib/heroku /opt/hostedtoolcache/CodeQL /usr/local/.ghcup 2>/dev/null || true
fi
echo "free: $(free_gib) GiB"

say "ssh to self"
if [ ! -x /usr/sbin/sshd ]; then
  sudo apt-get update -qq && sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -qq openssh-server
fi
mkdir -p ~/.ssh && chmod 700 ~/.ssh
[ -f ~/.ssh/id_ed25519 ] || ssh-keygen -q -t ed25519 -N '' -f ~/.ssh/id_ed25519
grep -qF "$(cat ~/.ssh/id_ed25519.pub)" ~/.ssh/authorized_keys 2>/dev/null || cat ~/.ssh/id_ed25519.pub >> ~/.ssh/authorized_keys
chmod 600 ~/.ssh/authorized_keys
sudo ssh-keygen -A >/dev/null
sudo systemctl enable --now ssh >/dev/null 2>&1 || sudo service ssh start >/dev/null 2>&1 || true
# Some hosts report the service started but leave it down: then start the
# server by hand.
if ! timeout 3 bash -c '</dev/tcp/127.0.0.1/22' 2>/dev/null; then
  sudo mkdir -p /run/sshd && sudo /usr/sbin/sshd
  sleep 1
fi
ROUTE=$(ip route get 1.1.1.1)
DEV=$(sed -n 's/.* dev \([^ ]*\).*/\1/p' <<<"$ROUTE")
HOST_IP=$(sed -n 's/.* src \([^ ]*\).*/\1/p' <<<"$ROUTE")
python3 -c "import ipaddress,sys; sys.exit(ipaddress.ip_address('$HOST_IP') in ipaddress.ip_network('10.64.0.0/10'))" \
  || { echo "::error::host address $HOST_IP is inside the platform's machine block 10.64.0.0/10"; exit 1; }
ssh-keyscan -H "$HOST_IP" >> ~/.ssh/known_hosts 2>/dev/null
ssh -o BatchMode=yes -o ConnectTimeout=10 "$USER@$HOST_IP" 'sudo -n true'

PEER="${PEER:-}"
SHARED="${SHARED:-}"
SHARED_SIZE="${SHARED_SIZE:-}"
PUB_IP="$HOST_IP"
if [ -n "$PEER" ]; then
  say "second server $PEER"
  PEER_SSH="${PEER_SSH:-$USER@$PEER}"
  OWN_IP=$(ip route get "$PEER" | sed -n 's/.* src \([^ ]*\).*/\1/p')
  ssh-keyscan -H "$PEER" "$OWN_IP" >> ~/.ssh/known_hosts 2>/dev/null
  ssh -o BatchMode=yes -o ConnectTimeout=10 "$PEER_SSH" 'sudo -n true' || {
    echo "::error::cannot reach $PEER_SSH over ssh with passwordless sudo; add this host's key there:"
    echo "  echo '$(cat ~/.ssh/id_ed25519.pub)' >> ~/.ssh/authorized_keys"
    exit 1
  }
  ssh -o BatchMode=yes -o ConnectTimeout=10 "$USER@$OWN_IP" 'sudo -n true'
  PEER_DEV=$(ssh "$PEER_SSH" "ip route get 1.1.1.1" | sed -n 's/.* dev \([^ ]*\).*/\1/p')
  ssh "$PEER_SSH" 'test -e /dev/kvm && uname -r && nproc && free -h | head -2'
  SHARED=1
else
  OWN_IP="$HOST_IP"
fi
# Machines get addresses from 10.64.0.0/10, or from the first other block
# that touches no address or route on either host (a private network often
# sits inside 10.64.0.0/10).
nets() { ip -4 -o addr | awk '{print $4}'; ip -4 route | awk '$1!="default"{print $1}'; }
ALL_NETS="$(nets; if [ -n "$PEER" ]; then ssh "$PEER_SSH" "$(declare -f nets); nets"; fi)"
MACHINES=$(python3 - "$ALL_NETS" <<'PY'
import ipaddress, sys
nets = [ipaddress.ip_network(n, strict=False) for n in sys.argv[1].split() if n]
for c in ["10.64.0.0/10", "172.24.0.0/13", "192.168.128.0/17"]:
    if not any(n.overlaps(ipaddress.ip_network(c)) for n in nets):
        print("" if c == "10.64.0.0/10" else c)
        break
else:
    sys.exit("no free block for machine addresses")
PY
)
if [ -n "$SHARED" ]; then
  say "shared pool"
  LENDER_SSH="$USER@$OWN_IP"; LEND_AT="$OWN_IP"
  [ -n "$PEER" ] && { LENDER_SSH="$PEER_SSH"; LEND_AT="$PEER"; }
  SUBSYS="nqn.2026-12.scry:pool"
  [ -f "$SCRY_HOME/pool-nguid" ] || python3 -c "import uuid; print(uuid.uuid4())" > "$SCRY_HOME/pool-nguid"
  NGUID=$(cat "$SCRY_HOME/pool-nguid")
  HOSTS="nqn.2026-12.scry:worker-0"; [ -n "$PEER" ] && HOSTS="$HOSTS nqn.2026-12.scry:worker-1"
  if [ -z "$SHARED_SIZE" ]; then
    lender_free=$(ssh "$LENDER_SSH" "df -BG --output=avail / | tail -1 | tr -dc 0-9")
    SHARED_SIZE="$(( lender_free - 20 < 140 ? lender_free - 20 : 140 ))G"
    echo "lending $SHARED_SIZE ($lender_free GiB free there)"
  fi
  scp -q "$(dirname "$0")/lend-disk.sh" "$LENDER_SSH:/tmp/lend-disk.sh"
  ssh "$LENDER_SSH" "sudo bash /tmp/lend-disk.sh $LEND_AT $SHARED_SIZE $NGUID $SUBSYS $HOSTS"
  for h in "$USER@$OWN_IP" ${PEER:+$PEER_SSH}; do
    ssh "$h" 'sudo sysctl -qw net.ipv4.conf.all.rp_filter=2'
  done
fi

say "download $VERSION"
cd "$SCRY_HOME"
RELEASES="https://storage.googleapis.com/$P-releases"
BASE="$RELEASES/releases/$VERSION"
INSTALLER="$P-install-linux-x86_64"
CLI_TGZ="$(curl -fsSL "$BASE/SHA256SUMS" | awk '{print $2}' | grep -E '^[a-z]+-linux-x86_64\.tar\.gz$' | grep -v "^$P" | head -1)"
curl -fsSLO "$BASE/$INSTALLER"
curl -fsSLO "$BASE/$CLI_TGZ"
curl -fsSLO "$BASE/SHA256SUMS"
grep -E " ($INSTALLER|$CLI_TGZ)\$" SHA256SUMS | sha256sum -c
install -m 755 "$INSTALLER" bin/plat-install
mkdir -p cli && tar -xzf "$CLI_TGZ" -C cli
install -m 755 "cli/${CLI_TGZ%%-*}" bin/plat
rm -rf cli "$INSTALLER" "$CLI_TGZ"

say "cluster.toml"
hid() { python3 -c "import uuid; print(uuid.uuid5(uuid.NAMESPACE_DNS, '$1.scry'))"; }
{
cat <<TOML
[release]
url = "$RELEASES"
version = "$VERSION"

[cluster]
name_servers = ["1.1.1.1", "8.8.8.8"]
TOML
[ -n "$MACHINES" ] && echo "addresses = \"$MACHINES\""
[ -z "$PEER" ] && printf 'ssh = "%s"\nat = "%s"\n' "$USER@$HOST_IP" "$HOST_IP"
cat <<TOML

[[cluster.ranges]]
name = "ports"
use = "ports"
blocks = ["$PUB_IP/32"]
only = [{ from = 30000, to = 32767 }]

[[cluster.ranges]]
name = "hosts"
use = "hosts"
blocks = ["$PUB_IP/32"]

[cluster.worker]
outside = "$DEV"
overcommit = $OVERCOMMIT
TOML
if [ -n "$SHARED" ]; then cat <<TOML

[cluster.worker.storage]
local = "/var/lib/$P/storage"

[cluster.worker.storage.target]
paths = ["$LEND_AT:4420"]
subsystem = "$SUBSYS"

[cluster.worker.storage.pools.shared]
nguid = "$NGUID"
TOML
fi
echo
echo '[[control]]'
echo 'name = "ctl-0"'
[ -n "$PEER" ] && printf 'ssh = "%s"\nat = "%s"\n' "$USER@$PUB_IP" "$PUB_IP"
echo
echo '[[worker]]'
echo 'name = "worker-0"'
[ -n "$PEER" ] && printf 'ssh = "%s"\nat = "%s"\n' "$USER@$OWN_IP" "$OWN_IP"
if [ -n "$SHARED" ]; then
  printf '[worker.storage.target]\nhost_nqn = "nqn.2026-12.scry:worker-0"\nhost_id = "%s"\n' "$(hid worker-0)"
else
  printf '[worker.storage.pools.local]\nfile = "/var/lib/%s/pool.img"\nsize = "%s"\n' "$P" "$POOL_SIZE"
fi
if [ -n "$PEER" ]; then
  printf '\n[[worker]]\nname = "worker-1"\nssh = "%s"\nat = "%s"\noutside = "%s"\n' "$PEER_SSH" "$PEER" "$PEER_DEV"
  printf '[worker.storage.target]\nhost_nqn = "nqn.2026-12.scry:worker-1"\nhost_id = "%s"\n' "$(hid worker-1)"
fi
cat <<TOML

[[ingress]]
name = "ingress-0"
TOML
[ -n "$PEER" ] && printf 'ssh = "%s"\nat = "%s"\n' "$USER@$PUB_IP" "$PUB_IP"
echo "addresses = [\"$PUB_IP\"]"
} > cluster.toml
cat cluster.toml | grep -v nguid
bin/plat-install up cluster.toml --dry-run > "$LOGS/dry-run.txt" 2>&1 || { cat "$LOGS/dry-run.txt"; exit 1; }

say "install"
start=$(date +%s)
if ! timeout 25m bin/plat-install up cluster.toml > "$LOGS/install.txt" 2>&1; then
  tail -80 "$LOGS/install.txt"
  sudo journalctl -u "$P-*" -n 200 --no-pager > "$LOGS/journal.txt" 2>&1 || true
  exit 1
fi
echo "installed in $(( $(date +%s) - start ))s"

cat > "$SCRY_HOME/env" <<ENV
export ${PU}_API="$PUB_IP"
export ${PU}_API_KEY="\$(cat $SCRY_HOME/.$P-state/api-key)"
export PATH="$SCRY_HOME/bin:\$PATH"
ENV
. "$SCRY_HOME/env"
# Mask the key in a workflow step's own log. Inside a lab script the output
# goes to a file that is pushed as it is, so the key is not printed there.
[ -n "${GITHUB_ACTIONS:-}" ] && [ -z "${SCRY_LAB:-}" ] && echo "::add-mask::$(cat "$SCRY_HOME/.$P-state/api-key")"
plat node list
