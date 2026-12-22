# timeout: 55m
# Probes of the platform's points (not part of scry): a chain of forks with
# memory checksums, siblings from one point, hibernate between generations,
# removing the parent while the child runs; and the capture-then-resume race.
set -u
P=plat; IMG=docker.io/library/busybox:1.37; T=$(date +%s)
j() { $P "$@" --json; }
mk() { # name disk [point]
  local a=(machine create "$2" --name "$1" --wait --net "eth0=$NET")
  [ -n "${3:-}" ] && a+=(--point "$3")
  j "${a[@]}" -- sh -c 'while :; do sleep 3600; done' | jq -r .id; }
ex() { $P machine exec "$1" -- sh -c "$2"; }
cap() { local p; p=$(j machine capture "$1" --name "$2" | jq -r .id); $P point wait "$p" >/dev/null; echo "$p"; }
bootof() { j point get "$1" | jq -r '.disks[]|select(.name=="boot")|.disk'; }
dcopy() { local d; d=$(j disk copy "$1" --name "$2" | jq -r .id); $P disk wait "$d" >/dev/null; echo "$d"; }
NET=$(j network create --name lp-net | jq -r .id)
BASE=$(j disk from-image $IMG --name lp-base | jq -r .id); $P disk wait $BASE >/dev/null
D0=$(dcopy $BASE lp-d0); M=$(mk lp-g0 $D0)
ex $M 'head -c 33554432 /dev/urandom > /dev/shm/c0; md5sum /dev/shm/c0 > /dev/shm/s0' ; echo "g0 $M up"
bad=0
for g in $(seq 1 12); do
  t0=$(date +%s%N)
  PT=$(cap $M lp-p$g); t1=$(date +%s%N)
  D=$(dcopy $(bootof $PT) lp-d$g)
  N=$(mk lp-g$g $D $PT); t2=$(date +%s%N)
  # the parent goes away while the child runs
  $P machine stop $M --force --wait >/dev/null; $P machine remove $M >/dev/null
  M=$N
  if [ $((g % 3)) = 0 ]; then $P machine hibernate $M --wait >/dev/null; $P machine wake $M --wait >/dev/null; h=hib; else h=-; fi
  out=$(ex $M "for f in /dev/shm/s*; do md5sum -c \$f >/dev/null 2>&1 || echo BAD \$f; done; head -c 8388608 /dev/urandom > /dev/shm/c$g; md5sum /dev/shm/c$g > /dev/shm/s$g; ls /dev/shm/s* | wc -l")
  echo "gen $g capture $(( (t1-t0)/1000000 ))ms fork $(( (t2-t1)/1000000 ))ms $h -> $out" | tr '\n' ' '; echo
  echo "$out" | grep -q BAD && bad=$((bad+1))
done
echo "chain: generations with a bad checksum: $bad"
# Siblings: six forks of one point at once, each checks every checksum.
PT=$(cap $M lp-ps)
for s in 1 2 3 4 5 6; do (D=$(dcopy $(bootof $PT) lp-sd$s); S=$(mk lp-s$s $D $PT); r=$(ex $S 'for f in /dev/shm/s*; do md5sum -c $f >/dev/null 2>&1 || echo BAD $f; done; echo ok'); echo "sibling $s: $(echo $r | tr '\n' ' ')") & done; wait
# Race: pause, capture without waiting, resume at once, then write a marker
# to the disk. A point that holds the marker was taken after the resume.
R=$(mk lp-race $(dcopy $BASE lp-dr))
late=0; tries=40
for i in $(seq 1 $tries); do
  ex $R "rm -f /after"
  $P machine pause $R --wait >/dev/null
  p=$(j machine capture $R --name lp-r$i | jq -r .id)
  $P machine resume $R --wait >/dev/null
  ex $R "echo $i > /after; sync"
  $P point wait $p >/dev/null
  d=$(dcopy $(bootof $p) lp-rd$i); f=$(mk lp-rf$i $d $p)
  if ex $f "test -e /after" 2>/dev/null; then late=$((late+1)); echo "race $i: point holds the later write"; fi
  $P machine stop $f --force --wait >/dev/null; $P machine remove $f >/dev/null; $P point remove $p >/dev/null 2>&1; $P disk remove $d >/dev/null 2>&1
done
echo "race: $late of $tries points were taken after the resume"
$P machine list | head -30
echo "elapsed $(( $(date +%s)-T ))s"
