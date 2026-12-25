#!/usr/bin/env bash
# Serve a file on this host's disk as one NVMe namespace over TCP, for the
# platform's shared storage pool when no shared storage device exists.
#
#   sudo ci/lend-disk.sh ADDRESS SIZE NGUID SUBSYSTEM HOST_NQN...
#
# Only the host NQNs named may connect. Nothing is encrypted, so ADDRESS should
# be on a private network. Run it again after a reboot, before the platform starts.
set -euo pipefail
addr=$1 size=$2 nguid=$3 subsys=$4; shift 4
img=/var/lib/scry-lent.img
cfg=/sys/kernel/config/nvmet
# Built into some kernels, loadable in others.
builtin() { [ -d "/sys/module/$1" ] || grep -qE "/$1\.ko" "/lib/modules/$(uname -r)/modules.builtin" 2>/dev/null; }
for m in nvmet nvmet_tcp nvme_tcp loop; do
  builtin "$m" && continue
  modprobe "$m" 2>/dev/null || {
    apt-get install -y -qq "linux-modules-extra-$(uname -r)" >/dev/null 2>&1 || true
    modprobe "$m" || { echo "this kernel has no $m: the shared pool cannot be lent from here"; exit 1; }
  }
done
mountpoint -q /sys/kernel/config || mount -t configfs none /sys/kernel/config
[ -e "$img" ] || truncate -s "$size" "$img"
# Through a loop device with direct I/O: reads served from the page cache of a
# plain file can come back short under load.
dev=$(losetup -j "$img" | cut -d: -f1 | head -1)
[ -n "$dev" ] || dev=$(losetup --find --show --direct-io=on --sector-size 4096 "$img")
s=$cfg/subsystems/$subsys
mkdir -p "$s"
echo 0 > "$s/attr_allow_any_host"
mkdir -p "$s/namespaces/1"
if [ "$(cat "$s/namespaces/1/enable")" = 0 ]; then
  echo -n "$dev" > "$s/namespaces/1/device_path"
  echo "$nguid" > "$s/namespaces/1/device_nguid"
  echo 1 > "$s/namespaces/1/enable"
fi
for h in "$@"; do
  mkdir -p "$cfg/hosts/$h"
  [ -e "$s/allowed_hosts/$h" ] || ln -s "$cfg/hosts/$h" "$s/allowed_hosts/$h"
done
p=$cfg/ports/1
mkdir -p "$p"
if [ ! -e "$p/subsystems/$subsys" ]; then
  echo tcp > "$p/addr_trtype"
  echo ipv4 > "$p/addr_adrfam"
  echo "$addr" > "$p/addr_traddr"
  echo 4420 > "$p/addr_trsvcid"
  ln -s "$s" "$p/subsystems/$subsys"
fi
echo "lent $(du -h --apparent-size "$img" | cut -f1) from $img as $dev at $addr:4420 ($subsys)"
