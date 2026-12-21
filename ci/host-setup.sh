#!/usr/bin/env bash
# Prepare this Linux host and install the VM platform on it as a one-host
# cluster. Used by CI on a GitHub Actions runner; also works on any
# Debian-based host with /dev/kvm, kernel 6.17+, passwordless sudo and ssh to
# itself.
#
# Env: PLATFORM (the platform's release name), PLATFORM_VERSION,
#      POOL_SIZE (default 10GiB), SCRY_HOME (default ~/.scry),
#      OVERCOMMIT (default 6.0).
# Installs the platform's command line as `plat` and writes $SCRY_HOME/env.
set -euo pipefail

P="${PLATFORM:-$(base64 -d <<<dmlydGF4)}"
PU="$(tr a-z A-Z <<<"$P")"
VERSION="${PLATFORM_VERSION:-0.1.16}"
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
  || { echo "::error::host address $HOST_IP is inside the platform's machine block 10.64.0.0/10"; exit 1; }
ssh-keyscan -H "$HOST_IP" >> ~/.ssh/known_hosts 2>/dev/null
ssh -o BatchMode=yes -o ConnectTimeout=10 "$USER@$HOST_IP" 'sudo -n true' 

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
cat > cluster.toml <<TOML
[release]
url = "$RELEASES"
version = "$VERSION"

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
file = "/var/lib/$P/pool.img"
size = "$POOL_SIZE"

[[ingress]]
name = "ingress-0"
addresses = ["$HOST_IP"]
TOML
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
export ${PU}_API="$HOST_IP"
export ${PU}_API_KEY="\$(cat $SCRY_HOME/.$P-state/api-key)"
export PATH="$SCRY_HOME/bin:\$PATH"
ENV
. "$SCRY_HOME/env"
[ -n "${GITHUB_ACTIONS:-}" ] && echo "::add-mask::$(cat "$SCRY_HOME/.$P-state/api-key")"
plat node list
