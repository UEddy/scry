#!/usr/bin/env bash
# Read-only look at a host before running scry on it: changes nothing,
# installs nothing, loads no module. Paste the whole output back.
#
#   bash host-check.sh [OTHER_HOST_ADDRESS]
#
# With the other server's address it also checks the two can reach each other.
OTHER="${1:-}"
say() { printf '\n== %s\n' "$*"; }
have() { command -v "$1" >/dev/null 2>&1; }

say "host"
uname -srm; grep -h PRETTY_NAME /etc/os-release 2>/dev/null
echo "user: $(id -un) groups: $(id -Gn)"
echo "cpus: $(nproc)  mem: $(free -g | awk '/Mem:/{print $2" GiB, "$7" free"}')  swap: $(free -g | awk '/Swap:/{print $2" GiB"}')"
df -h / | tail -1 | awk '{print "disk /: "$2" size, "$4" free"}'
lsblk -dno NAME,SIZE,TYPE 2>/dev/null | sed 's/^/block: /'
echo "uptime: $(uptime -p 2>/dev/null)"
echo "init: $(ps -p 1 -o comm= 2>/dev/null)"
[ -f /sys/fs/cgroup/cgroup.controllers ] && echo "cgroup v2: $(cat /sys/fs/cgroup/cgroup.controllers)"

say "kvm"
ls -l /dev/kvm 2>&1
[ -r /dev/kvm ] && [ -w /dev/kvm ] && echo "kvm: this user can open it" || echo "kvm: this user cannot open it directly (sudo or the kvm group needed)"
grep -m1 -o -w -E 'vmx|svm' /proc/cpuinfo || echo "no vmx/svm flag"
grep -m1 'model name' /proc/cpuinfo
for f in /sys/module/kvm_intel/parameters/nested /sys/module/kvm_amd/parameters/nested; do [ -r "$f" ] && echo "$f: $(cat "$f")"; done
systemd-detect-virt 2>/dev/null | sed 's/^/runs inside: /'
ls /dev/vhost-net /dev/net/tun 2>&1

say "sudo"
if sudo -n true 2>/dev/null; then echo "passwordless sudo: yes"; else echo "passwordless sudo: no"; fi

say "kernel modules (builtin, loadable, loaded or missing)"
mods="nvmet nvmet_tcp nvme_tcp nvme_fabrics loop tun bridge br_netfilter veth vxlan sch_netem sch_tbf ifb vhost_net kvm kvm_intel kvm_amd overlay nf_tables iptable_nat xt_MASQUERADE configfs"
bi="/lib/modules/$(uname -r)/modules.builtin"
for m in $mods; do
  s=missing
  if [ -d "/sys/module/$m" ]; then s=loaded
  elif [ -r "$bi" ] && grep -qE "/${m//_/[_-]}\.ko" "$bi"; then s=builtin
  elif have modinfo && modinfo "$m" >/dev/null 2>&1; then s=loadable
  fi
  printf '  %-14s %s\n' "$m" "$s"
done
[ -d "/lib/modules/$(uname -r)" ] || echo "  (no /lib/modules/$(uname -r): only built-in features exist)"
cfg=""
[ -r /proc/config.gz ] && cfg="zcat /proc/config.gz"
[ -r "/boot/config-$(uname -r)" ] && cfg="cat /boot/config-$(uname -r)"
if [ -n "$cfg" ]; then
  echo "  kernel config:"
  $cfg | grep -E '^CONFIG_(NVME_TARGET|NVME_TARGET_TCP|NVME_TCP|BLK_DEV_LOOP|TUN|BRIDGE|NET_SCH_NETEM|VETH|VXLAN|CONFIGFS_FS|VHOST_NET|KVM|KVM_INTEL|KVM_AMD)=' | sed 's/^/    /'
fi
mountpoint -q /sys/kernel/config && echo "  configfs mounted" || echo "  configfs not mounted"
grep -qw configfs /proc/filesystems && echo "  configfs: in the kernel" || echo "  configfs: not in the kernel"
[ -e /dev/nvme-fabrics ] && echo "  /dev/nvme-fabrics: present (NVMe over the network can connect)" || echo "  /dev/nvme-fabrics: absent"
ls -d /sys/module/nvme* /sys/module/nvmet* 2>/dev/null | sed 's/^/  /'
[ -d /sys/kernel/config/nvmet ] && echo "  nvmet target: present"
grep -E 'nvme|loop|tun|bridge|veth' /proc/devices /proc/misc 2>/dev/null | sed 's/^/  /' | head

say "network"
ip -4 -br addr 2>/dev/null
ip route 2>/dev/null | head -12
r=$(ip route get 1.1.1.1 2>/dev/null); echo "default way out: $r"
echo "nameservers: $(grep -h ^nameserver /etc/resolv.conf 2>/dev/null | awk '{print $2}' | xargs)"
have python3 && have ip && python3 - <<'PY'
import ipaddress, subprocess
nets = []
for line in subprocess.run(["ip", "-4", "route"], capture_output=True, text=True).stdout.splitlines():
    w = line.split()
    if w and w[0] != "default":
        try: nets.append(ipaddress.ip_network(w[0], strict=False))
        except ValueError: pass
for line in subprocess.run(["ip", "-4", "-o", "addr"], capture_output=True, text=True).stdout.splitlines():
    w = line.split()
    if len(w) > 3: nets.append(ipaddress.ip_interface(w[3]).network)
for c in ["10.64.0.0/10", "172.24.0.0/13", "192.168.128.0/17"]:
    b = ipaddress.ip_network(c)
    clash = [str(n) for n in nets if n.overlaps(b)]
    print(f"machine block {c}: " + ("clashes with " + ", ".join(clash) if clash else "free"))
PY
ss -ltn 2>/dev/null | awk 'NR>1{print $4}' | sort -u | xargs echo "listening:"
for u in https://storage.googleapis.com https://github.com https://proxy.golang.org; do
  printf '%s: ' "$u"; curl -s -o /dev/null -m 10 -w '%{http_code}\n' "$u" || echo unreachable
done
have apt-get && echo "apt-get: present" || echo "apt-get: absent"
have go && go version

if [ -n "$OTHER" ]; then
  say "the other server, $OTHER"
  echo "this side would use: $(ip route get "$OTHER" 2>/dev/null)"
  have ping && ping -c 3 -W 2 "$OTHER" 2>&1 | tail -2
  for p in 22 4420; do
    if timeout 5 bash -c "</dev/tcp/$OTHER/$p" 2>/dev/null; then echo "tcp $p: open"; else echo "tcp $p: closed or filtered"; fi
  done
fi
echo
echo "done (nothing was changed)"
