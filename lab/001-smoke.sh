# timeout: 25m
# Smoke test: names on a network, pause/capture/resume of two machines,
# copying both onto a second network by name, and what the platform refuses.
set -x
mkdir -p out
plat --version; plat node list
t() { local s=$(date +%s%N); "$@"; local c=$?; echo "TIME $(( ($(date +%s%N)-s)/1000000 ))ms: $*" >&2; return $c; }

A=$(plat network create --name smoke-a --json | jq -r .id)
plat network get "$A" --json | tee out/net-a.json
BOOT=$(plat disk from-image docker.io/library/busybox:1.37 --name smoke-bb --json | jq -r .id)
t plat disk wait "$BOOT"

mk() { # name network
  local d; d=$(plat disk copy "$BOOT" --name "$1-boot" --json | jq -r .id); plat disk wait "$d" >/dev/null
  plat machine create "$d" --name "$1" --cpus 1 --memory 256M --net "eth0=$2" --known-as "eth0=$1" --wait --json -- sleep 86400 | jq -r .id
}
N1=$(t mk n1 "$A"); N2=$(t mk n2 "$A")
plat machine get "$N1" --json | tee out/n1.json
for m in "$N1"; do
  plat machine exec "$m" -- cat /etc/resolv.conf /etc/hosts
  plat machine exec "$m" -- ip -4 addr
  plat machine exec "$m" -- nslookup n2
  plat machine exec "$m" -- ping -c 2 -W 2 n2
done

# Pause both together, capture both, resume.
t bash -c "plat machine pause $N1 --wait & plat machine pause $N2 --wait & wait"
plat machine get "$N1" --json | jq -r .phase
P1=$(t plat machine capture "$N1" --name smoke-p1 --json | jq -r .id)
P2=$(t plat machine capture "$N2" --name smoke-p2 --json | jq -r .id)
t plat point wait "$P1"; t plat point wait "$P2"
t bash -c "plat machine resume $N1 --wait & plat machine resume $N2 --wait & wait"
plat point get "$P1" --json | tee out/p1.json

# Copy both onto network B, same names.
B=$(plat network create --name smoke-b --json | jq -r .id)
copyto() { # point name network [address]
  local d net="eth0=$3"
  [ -n "${4:-}" ] && net="eth0=$3:$4"
  d=$(plat disk copy "$(plat point get "$1" --json | jq -r '.disks[] | select(.name=="boot") | .disk')" --name "$2-copy-boot" --json | jq -r .id)
  plat disk wait "$d" >/dev/null
  plat machine create "$d" --point "$1" --name "$2" --net "$net" --known-as "eth0=${2%%-*}" --wait --json | jq -r .id
}
C1=$(t copyto "$P1" n1-b "$B"); C2=$(t copyto "$P2" n2-b "$B")
for m in "$C1"; do
  plat machine exec "$m" -- ip -4 addr
  plat machine exec "$m" -- ip neigh
  plat machine exec "$m" -- cat /etc/resolv.conf
  plat machine exec "$m" -- nslookup n2
  plat machine exec "$m" -- ping -c 2 -W 2 n2
  plat machine exec "$m" -- sh -c 'date; cat /proc/uptime'
done
date

# What the platform refuses: a copy keeping the original's address; overlapping ranges.
ADDR=$(plat machine get "$N2" --json | jq -r '.. | objects | .address? // empty' | head -1)
echo "original n2 address: $ADDR"
copyto "$P2" n2-c "$B" "$ADDR" || echo "REFUSED same address, as expected"
plat network create --name r1 --range 10.70.4.0/24 --json
plat network create --name r2 --range 10.70.4.0/24 --json || echo "REFUSED overlapping range, as expected"

# Hibernate, wake, resize timings.
t plat machine hibernate "$C1" --wait
t plat machine wake "$C1" --wait
plat machine exec "$C1" -- ping -c 1 -W 2 n2
t plat machine resize "$C1" --memory 192M || true
plat machine get "$C1" --json | jq '{phase, shape}' || true

plat machine list --json > out/machines.json
free -m
