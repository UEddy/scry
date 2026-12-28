#!/usr/bin/env python3
"""Builds docs/runs.js, the recorded runs the page shows, from Scry's own
report.json files, and from the why-*.json files copied from a run's log.
Every number on the page comes from one of these files.

    python3 docs/build.py results/115-0.1.25/report.json [more report.json ...]
"""
import json, os, sys

def secs(ns):
    return round(ns / 1e9, 1)

def verdict(v):
    out = {}
    for x in v:
        if "lockset" in x:
            l = x["lockset"]
            out["lock"] = {"confirmed": l["confirmed"], "lost": l["lost"], "overlaps": l["overlaps"]}
        if "register" in x:
            g = x["register"]
            out["register"] = {"ops": g["ops"], "ordered": g["ordered"] == "yes"}
    return out

def run(path):
    r = json.load(open(path))
    o = r["options"]
    s = r.get("settle") or {}
    copies = []
    for c in r["sweep"]:
        copies.append({
            "copy": c["copy"], "kind": c["plan"]["kind"], "broken": bool(c.get("broken")),
            "events": [{"member": e["member"], "at": e["at_ms"], "for": e.get("for_ms", 0)} for e in (c.get("events") or [])],
            **verdict(c.get("verdicts") or []),
        })
    replays = {str(x["of"]): {"runs": x["runs"], "again": x["failed_again"]} for x in r.get("replays") or []}
    blames = []
    for b in r.get("blames") or []:
        blames.append({"of": b["of"], "guilty": [{"member": g["member"], "at": g["at_ms"], "for": g["for_ms"]} for g in b["guilty"]],
                       "tests": b["tests"] + ([b["confirm"]] if b.get("confirm") else [])})
    cut = r["cut"]
    return {
        "name": os.path.basename(os.path.dirname(path)),
        "started": r["started"],
        "store": os.path.basename(os.path.dirname(o["Store"])),
        "duration": o["Duration"] // 1_000_000,
        "cut": {"capture": cut.get("CaptureMS"), "held": cut.get("HoldMS"), "connections": (cut.get("Origin") or {}).get("pairs"),
                "bytes": (cut.get("Origin") or {}).get("bytes"), "ok": (cut.get("Origin") or {}).get("ok")},
        "settle": {"copies": s.get("copies"), "within": s.get("settled_within"), "within_ms": s.get("within_ms"),
                   "p50": s.get("settled_p50_ms"), "kept_leader": s.get("kept_leader")} if s else None,
        "boot_ms": r.get("boot_ms"),
        "copies": copies, "replays": replays, "blames": blames,
    }

runs = [run(p) for p in sys.argv[1:]]
with open(os.path.join(os.path.dirname(__file__), "runs.js"), "w") as f:
    f.write("// Written by docs/build.py from Scry's report.json files.\nconst RUNS = ")
    json.dump(runs, f, indent=1)
    f.write(";\n")
    import glob
    why = [json.load(open(w)) for w in sorted(glob.glob(os.path.join(os.path.dirname(__file__), "why-*.json")))]
    f.write("const WHY = ")
    json.dump(why, f, indent=1)
    f.write(";\n")
print(f"{len(runs)} runs")
