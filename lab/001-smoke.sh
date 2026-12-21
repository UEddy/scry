# timeout: 25m
# Smoke test: names on a network, pause/capture/resume of two machines,
# forking both onto a second network by name, and what virtax refuses.
set -x
mkdir -p out
vx --version; vx node list
t() { local s=$(date +%s%N); "$@"; local c=$?; echo "TIME $(( ($(date +%s%N)-s)/1000000 ))ms: $*" >&2; return $c; }

A=$(vx network create --name smoke-a --json | jq -r .id)
vx network get "$A" --json | tee out/net-a.json
BOOT=$(vx disk from-image docker.io/library/busybox:1.37 --name smoke-bb --json | jq -r .id)
t vx disk wait "$BOOT"

mk() { # name network
  local d; d=$(vx disk copy "$BOOT" --name "$1-boot" --json | jq -r .id); vx disk wait "$d" >/dev/null
  vx machine create "$d" --name "$1" --cpus 1 --memory 256M --net "eth0=$2" --known-as "eth0=$1" --wait --json -- sleep 86400 | jq -r .id
}
N1=$(t mk n1 "$A"); N2=$(t mk n2 "$A")
vx machine get "$N1" --json | tee out/n1.json
for m in "$N1"; do
  vx machine exec "$m" -- cat /etc/resolv.conf /etc/hosts
  vx machine exec "$m" -- ip -4 addr
  vx machine exec "$m" -- nslookup n2
  vx machine exec "$m" -- ping -c 2 -W 2 n2
done

# Pause both together, capture both, resume.
t bash -c "vx machine pause $N1 --wait & vx machine pause $N2 --wait & wait"
vx machine get "$N1" --json | jq -r .phase
P1=$(t vx machine capture "$N1" --name smoke-p1 --json | jq -r .id)
P2=$(t vx machine capture "$N2" --name smoke-p2 --json | jq -r .id)
t vx point wait "$P1"; t vx point wait "$P2"
t bash -c "vx machine resume $N1 --wait & vx machine resume $N2 --wait & wait"
vx point get "$P1" --json | tee out/p1.json

# Fork both onto network B, same names.
B=$(vx network create --name smoke-b --json | jq -r .id)
fork() { # point name network [address]
  local d net="eth0=$3"
  [ -n "${4:-}" ] && net="eth0=$3:$4"
  d=$(vx disk copy "$(vx point get "$1" --json | jq -r '.disks[] | select(.name=="boot") | .disk')" --name "$2-copy-boot" --json | jq -r .id)
  vx disk wait "$d" >/dev/null
  vx machine create "$d" --point "$1" --name "$2" --net "$net" --known-as "eth0=${2%%-*}" --wait --json | jq -r .id
}
C1=$(t fork "$P1" n1-b "$B"); C2=$(t fork "$P2" n2-b "$B")
for m in "$C1"; do
  vx machine exec "$m" -- ip -4 addr
  vx machine exec "$m" -- ip neigh
  vx machine exec "$m" -- cat /etc/resolv.conf
  vx machine exec "$m" -- nslookup n2
  vx machine exec "$m" -- ping -c 2 -W 2 n2
  vx machine exec "$m" -- sh -c 'date; cat /proc/uptime'
done
date

# What virtax refuses: a copy keeping the original's address; overlapping ranges.
ADDR=$(vx machine get "$N2" --json | jq -r '.. | objects | .address? // empty' | head -1)
echo "original n2 address: $ADDR"
fork "$P2" n2-c "$B" "$ADDR" || echo "REFUSED same address, as expected"
vx network create --name r1 --range 10.70.4.0/24 --json
vx network create --name r2 --range 10.70.4.0/24 --json || echo "REFUSED overlapping range, as expected"

# Hibernate, wake, resize timings.
t vx machine hibernate "$C1" --wait
t vx machine wake "$C1" --wait
vx machine exec "$C1" -- ping -c 1 -W 2 n2
t vx machine resize "$C1" --memory 192M || true
vx machine get "$C1" --json | jq '{phase, shape}' || true

vx machine list --json > out/machines.json
free -m
