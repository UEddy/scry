#!/usr/bin/env python3 -I
# Stage 1 of "name the cause from fewer copies": measure, from recorded blame
# reports, how many copies a sequential (adaptive-stopping) blame would need to
# reach the SAME guilty verdict, against the fixed runs-per-candidate Scry uses
# today. It uses only the recorded outcomes (b broken of r runs per candidate),
# shuffling the run order many times, so it is an estimate from real data, not
# a fresh run. The real adaptive blame is a change to the blame loop, validated
# on a runner; this only sizes the opportunity and whether it is worth building.
#
#   python3 -I lab/adaptive-blame.py
import json, glob, random, math
random.seed(1)

# Model a candidate as guilty when its breaks-rate is at or above THRESH. Stop
# as soon as a 90% normal interval around the running rate sits wholly on one
# side of THRESH (at least 3 runs, never more than were recorded).
THRESH = 0.3

def adaptive_copies(b, r, trials=3000):
    outcomes = [1]*b + [0]*(r-b)
    tot = 0
    for _ in range(trials):
        random.shuffle(outcomes)
        stop, br = r, 0
        for i, o in enumerate(outcomes, 1):
            br += o
            if i < 3:
                continue
            p = br/i
            se = math.sqrt(max(p*(1-p), 0.01)/i) * 1.645
            if (p-se) > THRESH or (p+se) < THRESH:
                stop = i
                break
        tot += stop
    return tot/trials

for f in sorted(glob.glob("results/*/report.json")):
    try:
        d = json.load(open(f))
    except Exception:
        continue
    for b in (d.get("blames") or []):
        tests = b.get("tests") or []
        if not tests:
            continue
        fixed = sum(t.get("runs", 0) for t in tests)
        adapt = sum(adaptive_copies(t.get("broken", 0), t.get("runs", 0))
                    for t in tests if t.get("runs", 0) > 0)
        name = f.split("/")[-2]
        rates = ", ".join(f"{t.get('broken')}/{t.get('runs')}" for t in tests)
        print(f"{name}: fixed={fixed} copies -> adaptive~{adapt:.0f} copies, "
              f"same {len(b.get('guilty') or [])} guilty | per-candidate broken/runs: {rates}")
