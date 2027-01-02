# timeout: 35m
# Stage 1a: do copies of one moment produce the SAME inter-machine frame
# timeline, without any pacing? Four no-fault control copies of one cut, run
# ONE AT A TIME (sweep-parallel 1) so each runs under low load. Each copy's
# relays record, per link, the times of the frames they carry after the cut
# releases (SCRY_SCHEDULE_RECORD). Offline we compare every other copy's
# timeline to copy 0's: for each link, the first frame whose time is off by
# more than a cap is where that copy "left" copy 0's schedule. If copies leave
# almost at once, pacing cannot help and the lever stops here.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
echo "nproc=$(nproc)"; plat version 2>&1 | head -1
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1

echo "=== 4 no-fault copies of one cut, one at a time (low load) ==="
SCRY_SCHEDULE_RECORD=1 out/scry run --faults none --sweep 4 --sweep-parallel 1 \
  --settle 0 --blame 0 --replay 0 --out out/sb 2>&1 | tee out/sb.log | grep -E "sweep copy|cut |held|moment|error" || true
echo "load avg: $(cut -d' ' -f1-3 /proc/loadavg)"
echo "--- schedule files collected ---"
ls -1 out/sb/copy*/ 2>/dev/null | grep schedule | sort | uniq -c
echo "--- compare ---"
python3 - <<'PY'
import glob, json, os, collections
copies = sorted(glob.glob("out/sb/copy*"))
# load[copy][member][linkid] = [ms,...]
load = {}
for cdir in copies:
    c = os.path.basename(cdir)
    load[c] = {}
    for f in glob.glob(os.path.join(cdir, "*.schedule.jsonl")):
        member = os.path.basename(f).split(".")[0]
        try:
            t = json.load(open(f)).get("times", {})
        except Exception as e:
            print("bad", f, e); t = {}
        load[c][member] = t
print("copies:", list(load))
if "copy00" not in load:
    print("NO copy00 reference; abort"); raise SystemExit
ref = load["copy00"]
# key stability: do the same member/linkids appear across copies?
refkeys = {(m, k) for m, t in ref.items() for k in t}
for c in list(load)[1:]:
    ck = {(m, k) for m, t in load[c].items() for k in t}
    miss = len(refkeys - ck); extra = len(ck - refkeys)
    print(f"{c}: links shared with copy00 {len(refkeys & ck)}/{len(refkeys)} (missing {miss}, extra {extra})")
reffrm = sum(len(v) for t in ref.values() for v in t.values())
print(f"copy00 total recorded frames: {reffrm} across {len(refkeys)} links")

def stayed(a, b, cap):
    # first index where b diverges from a by >cap ms, or a length mismatch
    n = min(len(a), len(b))
    for i in range(n):
        if abs(a[i] - b[i]) > cap:
            return i
    return n  # matched for the whole shorter sequence

for cap in (100, 200, 500):
    rows = []
    for c in list(load)[1:]:
        kept = tot = 0
        perlink = []
        for (m, k) in refkeys:
            a = ref[m][k]
            b = load[c].get(m, {}).get(k, [])
            s = stayed(a, b, cap) if b else 0
            perlink.append(s)
            kept += s; tot += len(a)
        frac = kept / tot if tot else 0
        perlink.sort()
        med = perlink[len(perlink)//2] if perlink else 0
        rows.append((c, frac, med, min(perlink) if perlink else 0, max(perlink) if perlink else 0))
    print(f"\ncap={cap}ms  copy: in-step-fraction  median-frames-in-step  min  max")
    for c, frac, med, mn, mx in rows:
        print(f"  {c}: {frac:.2f}  med {med}  min {mn}  max {mx}")

# show one busy link's first frames across copies, to eyeball divergence
busy = max(refkeys, key=lambda mk: len(ref[mk[0]][mk[1]]))
m, k = busy
print(f"\nbusiest link {m} {k} (copy00 has {len(ref[m][k])} frames) first 12 frame-times (ms):")
for c in load:
    v = load[c].get(m, {}).get(k, [])
    print(f"  {c}: {v[:12]}")
PY
echo "--- done"
