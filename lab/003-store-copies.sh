# timeout: 30m
# First copies of a 3-node store cluster found by name, with a client machine.
set -u
mkdir -p out
V=v3.5.17
T=$(mktemp -d)
curl -fsSL -o $T/e.tgz https://github.com/etcd-io/etcd/releases/download/$V/etcd-$V-linux-amd64.tar.gz
tar -xzf $T/e.tgz -C $T --strip-components=1
ls -la $T
t() { local s=$(date +%s%N); "$@"; local c=$?; echo "TIME $(( ($(date +%s%N)-s)/1000000 ))ms: $1 $2 $3" >&2; return $c; }
J() { jq -r "$@"; }

NET=$(plat network create --name s-origin --json | J .id)
BOOT=$(plat disk from-image docker.io/library/busybox:1.37 --name s-bb --json | J .id); plat disk wait "$BOOT" >/dev/null
WAIT='while [ ! -x /start ]; do sleep 0.1; done; exec /start'
CLUSTER="n1=http://n1:2380,n2=http://n2:2380,n3=http://n3:2380"
declare -A M
for n in n1 n2 n3 c; do
  d=$(plat disk copy "$BOOT" --name "s-$n-boot" --json | J .id); plat disk wait "$d" >/dev/null
  M[$n]=$(plat machine create "$d" --name "s-$n" --cpus 1 --memory 512M --net "eth0=$NET" --known-as "eth0=$n" --wait --json -- sh -c "$WAIT" | J .id)
done
for n in n1 n2 n3; do
  t plat machine fs write "${M[$n]}" /etcd --input $T/etcd --mode 755
  printf '#!/bin/sh\nexec /etcd --name %s --data-dir /data --listen-client-urls http://0.0.0.0:2379 --advertise-client-urls http://%s:2379 --listen-peer-urls http://0.0.0.0:2380 --initial-advertise-peer-urls http://%s:2380 --initial-cluster %s --initial-cluster-state new --initial-cluster-token scry > /etcd.log 2>&1\n' $n $n $n "$CLUSTER" > $T/start-$n
  plat machine fs write "${M[$n]}" /start --input $T/start-$n --mode 755
done
plat machine fs write "${M[c]}" /etcdctl --input $T/etcdctl --mode 755
printf '#!/bin/sh\nexec sleep 86400\n' > $T/start-c; plat machine fs write "${M[c]}" /start --input $T/start-c --mode 755
EP="http://n1:2379,http://n2:2379,http://n3:2379"
for i in $(seq 1 30); do
  plat machine exec "${M[c]}" -- /etcdctl --endpoints $EP endpoint health && break; sleep 1
done
plat machine exec "${M[c]}" -- /etcdctl --endpoints $EP endpoint status -w table
plat machine exec "${M[n1]}" -- tail -5 /etcd.log
# Some data and a background load inside the client.
plat machine exec "${M[c]}" -- sh -c 'for i in $(seq 1 200); do /etcdctl --endpoints '$EP' put k$((i%20)) v$i >/dev/null; done; echo loaded'
plat machine exec "${M[c]}" -- sh -c 'nohup sh -c "i=0; while :; do i=\$((i+1)); /etcdctl --endpoints '$EP' put load \$i >/dev/null 2>&1; done" >/dev/null 2>&1 &'
sleep 2
plat machine exec "${M[c]}" -- /etcdctl --endpoints $EP get load

# Cut: pause all four, capture all four, resume.
s=$(date +%s%N)
for n in n1 n2 n3 c; do plat machine pause "${M[$n]}" --wait >/dev/null & done; wait
p=$(date +%s%N)
declare -A P
for n in n1 n2 n3 c; do plat machine capture "${M[$n]}" --name "s-$n-cut" --json | J .id > $T/pt-$n & done; wait; for n in n1 n2 n3 c; do P[$n]=$(cat $T/pt-$n); done
for n in n1 n2 n3 c; do plat point wait "${P[$n]}" >/dev/null; done
k=$(date +%s%N)
for n in n1 n2 n3 c; do plat machine resume "${M[$n]}" --wait >/dev/null & done; wait
e=$(date +%s%N)
echo "CUT pause=$(( (p-s)/1000000 ))ms capture=$(( (k-p)/1000000 ))ms resume=$(( (e-k)/1000000 ))ms held=$(( (e-s)/1000000 ))ms"

copy() { # k
  local net; net=$(plat network create --name "s-copy-$1" --json | J .id)
  for n in n1 n2 n3 c; do
    (d=$(plat disk copy "$(plat point get "${P[$n]}" --json | J '.disks[]|select(.name=="boot")|.disk')" --name "s-$n-copy$1" --json | J .id)
     plat disk wait "$d" >/dev/null
     plat machine create "$d" --point "${P[$n]}" --name "s-$n-copy$1" --net "eth0=$net" --known-as "eth0=$n" --wait --json | J .id > $T/copy-$1-$n) &
  done
  wait
}
for k in 1 2 3; do
  s=$(date +%s%N); copy $k; e=$(date +%s%N)
  C=$(cat $T/copy-$k-c)
  echo "COPY $k started in $(( (e-s)/1000000 ))ms"
  for i in $(seq 1 40); do
    if plat machine exec "$C" -- /etcdctl --endpoints $EP --command-timeout=1s endpoint status -w json > $T/st 2>/dev/null; then
      leaders=$(jq -r '[.[].Status.leader]|unique|length' $T/st); l=$(jq -r '.[0].Status.leader' $T/st)
      if [ "$leaders" = 1 ] && [ "$l" != 0 ]; then
        h=$(plat machine exec "$C" -- /etcdctl --endpoints $EP --command-timeout=1s endpoint hashkv -w json | jq -r '[.[].HashKV.hash]|unique|length')
        echo "COPY $k healthy $(( ($(date +%s%N)-e)/1000000 ))ms after start, leader $l, distinct hashes $h"; break
      fi
    fi
    sleep 0.25
  done
  plat machine exec "$C" -- /etcdctl --endpoints $EP endpoint status -w table
  plat machine exec "$C" -- /etcdctl --endpoints $EP get load
  plat machine exec "$(cat $T/copy-$k-n1)" -- tail -20 /etcd.log | cut -c1-300
done
plat machine exec "${M[c]}" -- /etcdctl --endpoints $EP get load
free -m
