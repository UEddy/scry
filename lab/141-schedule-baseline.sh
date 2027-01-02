# timeout: 35m
# Stage 1a (re-run; relay now begins the timeline at a copy's address-change
# release, and the compare uses the first copy as reference). Do copies of one
# moment share an inter-machine frame timeline, without pacing? Four no-fault
# control copies of one cut, run ONE AT A TIME (sweep-parallel 1) under low
# load; each relay records, per link, the times of the frames it carries after
# the cut releases (SCRY_SCHEDULE_RECORD). We compare every other copy to the
# first: for each link, the first frame whose time is off by more than a cap is
# where that copy left the first's schedule. If copies leave almost at once,
# pacing cannot help and the lever stops here.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
echo "nproc=$(nproc)"; plat version 2>&1 | head -1
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1

echo "=== 4 no-fault copies of one cut, one at a time (low load) ==="
SCRY_SCHEDULE_RECORD=1 out/scry run --faults none --sweep 4 --sweep-parallel 1 \
  --settle 0 --blame 0 --replay 0 --out out/sb 2>&1 | tee out/sb.log | grep -E "sweep copy|cut |held|moment|error" || true
echo "load avg: $(cut -d' ' -f1-3 /proc/loadavg)"
echo "--- schedule files collected ---"
for c in out/sb/copy*; do echo "$c:"; for f in "$c"/*.schedule.jsonl; do [ -e "$f" ] && echo "  $(basename "$f") $(wc -c <"$f")B"; done; done
echo "--- compare ---"
python3 - <<'PY'
import glob, json, os
copies = sorted(glob.glob("out/sb/copy*"))
load = {}
for cdir in copies:
    c = os.path.basename(cdir)
    load[c] = {}
    for f in glob.glob(os.path.join(cdir, "*.schedule.jsonl")):
        member = os.path.basename(f).split(".")[0]
        try:
            load[c][member] = json.load(open(f)).get("times", {})
        except Exception as e:
            print("bad", f, e); load[c][member] = {}
names = sorted(load)
print("copies:", names)
if not names:
    print("NO copies; abort"); raise SystemExit
refname = names[0]
ref = load[refname]
others = names[1:]
refkeys = {(m, k) for m, t in ref.items() for k in t}
reffrm = sum(len(v) for t in ref.values() for v in t.values())
print(f"reference {refname}: {reffrm} frames across {len(refkeys)} links")
if reffrm == 0:
    print("reference recorded ZERO frames -- recording still not firing; abort"); raise SystemExit
for c in others:
    ck = {(m, k) for m, t in load[c].items() for k in t}
    fr = sum(len(v) for t in load[c].values() for v in t.values())
    print(f"{c}: {fr} frames; links shared with {refname} {len(refkeys & ck)}/{len(refkeys)}")

def stayed(a, b, cap):
    n = min(len(a), len(b))
    for i in range(n):
        if abs(a[i] - b[i]) > cap:
            return i
    return n

for cap in (50, 100, 200, 500):
    print(f"\ncap={cap}ms  copy: in-step-fraction  median-frames-in-step  min  max  (ref links' frame counts)")
    for c in others:
        kept = tot = 0; per = []
        for (m, k) in refkeys:
            a = ref[m][k]; b = load[c].get(m, {}).get(k, [])
            s = stayed(a, b, cap) if b else 0
            per.append(s); kept += s; tot += len(a)
        per.sort()
        med = per[len(per)//2] if per else 0
        print(f"  {c}: {kept/tot if tot else 0:.2f}  med {med}  min {min(per) if per else 0}  max {max(per) if per else 0}")

busy = max(refkeys, key=lambda mk: len(ref[mk[0]][mk[1]]))
m, k = busy
print(f"\nbusiest link {m} {k} ({refname} has {len(ref[m][k])} frames) first 14 frame-times (ms):")
for c in names:
    v = load[c].get(m, {}).get(k, [])
    print(f"  {c}: {v[:14]}")
PY
echo "--- done"
