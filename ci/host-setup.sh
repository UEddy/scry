#!/usr/bin/env bash
# Prepare this Linux host and install virtax on it as a one-host cluster.
# Used by CI on a GitHub Actions runner; also works on any Debian-based host
# with /dev/kvm, kernel 6.17+, passwordless sudo and ssh to itself.
#
# Env: VIRTAX_VERSION (default 0.1.16), POOL_SIZE (default 10GiB),
#      SCRY_HOME (default ~/.scry), OVERCOMMIT (default 6.0).
# Writes $SCRY_HOME/env with VIRTAX_API, VIRTAX_API_KEY and PATH for vx.
set -euo pipefail

VIRTAX_VERSION="${VIRTAX_VERSION:-0.1.16}"
POOL_SIZE="${POOL_SIZE:-10GiB}"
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
sudo systemctl enable --now ssh >/dev/null 2>&1 || sudo service ssh start || sudo /usr/sbin/sshd
ROUTE=$(ip route get 1.1.1.1)
DEV=$(sed -n 's/.* dev \([^ ]*\).*/\1/p' <<<"$ROUTE")
HOST_IP=$(sed -n 's/.* src \([^ ]*\).*/\1/p' <<<"$ROUTE")
python3 -c "import ipaddress,sys; sys.exit(ipaddress.ip_address('$HOST_IP') in ipaddress.ip_network('10.64.0.0/10'))" \
  || { echo "::error::host address $HOST_IP is inside virtax's machine block 10.64.0.0/10"; exit 1; }
ssh-keyscan -H "$HOST_IP" >> ~/.ssh/known_hosts 2>/dev/null
ssh -o BatchMode=yes -o ConnectTimeout=10 "$USER@$HOST_IP" 'sudo -n true' 

say "download virtax $VIRTAX_VERSION"
cd "$SCRY_HOME"
BASE="https://storage.googleapis.com/virtax-releases/releases/$VIRTAX_VERSION"
curl -fsSLO "$BASE/virtax-install-linux-x86_64"
curl -fsSLO "$BASE/vx-linux-x86_64.tar.gz"
curl -fsSLO "$BASE/SHA256SUMS"
grep -E ' (virtax-install-linux-x86_64|vx-linux-x86_64\.tar\.gz)$' SHA256SUMS | sha256sum -c
install -m 755 virtax-install-linux-x86_64 bin/virtax-install
tar -xzf vx-linux-x86_64.tar.gz -C bin
rm -f virtax-install-linux-x86_64 vx-linux-x86_64.tar.gz

say "cluster.toml"
cat > cluster.toml <<TOML
[release]
url = "https://storage.googleapis.com/virtax-releases"
version = "$VIRTAX_VERSION"

[cluster]
ssh = "$USER@$HOST_IP"
at = "$HOST_IP"
name_servers = ["1.1.1.1", "8.8.8.8"]

[[cluster.ranges]]
name = "ports"
use = "ports"
blocks = ["$HOST_IP/32"]
only = [{ from = 30000, to = 32767 }]

[[cluster.ranges]]
name = "hosts"
use = "hosts"
blocks = ["$HOST_IP/32"]

[cluster.worker]
outside = "$DEV"
overcommit = $OVERCOMMIT

[[control]]
name = "ctl-0"

[[worker]]
name = "worker-0"

[worker.storage.pools.local]
file = "/var/lib/virtax/pool.img"
size = "$POOL_SIZE"

[[ingress]]
name = "ingress-0"
addresses = ["$HOST_IP"]
TOML
bin/virtax-install up cluster.toml --dry-run > "$LOGS/dry-run.txt" 2>&1 || { cat "$LOGS/dry-run.txt"; exit 1; }

say "install"
start=$(date +%s)
if ! timeout 25m bin/virtax-install up cluster.toml > "$LOGS/install.txt" 2>&1; then
  tail -80 "$LOGS/install.txt"
  sudo journalctl -u 'virtax-*' -n 200 --no-pager > "$LOGS/journal.txt" 2>&1 || true
  exit 1
fi
echo "installed in $(( $(date +%s) - start ))s"

cat > "$SCRY_HOME/env" <<ENV
export VIRTAX_API="$HOST_IP"
export VIRTAX_API_KEY="\$(cat $SCRY_HOME/.virtax-state/api-key)"
export PATH="$SCRY_HOME/bin:\$PATH"
ENV
. "$SCRY_HOME/env"
[ -n "${GITHUB_ACTIONS:-}" ] && echo "::add-mask::$VIRTAX_API_KEY"
vx node list
