"""Phase 0d's measures, beside phase 0c's: cost per subject against §9's targets, stability between two stage-1
runs, agreement with the hand-made answers (phase 0b, Immich), and what the fixes did."""
import glob
import itertools
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
S = os.path.dirname(HERE)
sys.path.insert(0, HERE)
import run0d  # noqa: E402

TARGET = {"immich": 0.15, "spring-petclinic-microservices": 0.02, "small-script": 0.01}  # a first read, §9
OC = {"immich": {"haiku": "$0.008–$0.034", "sonnet": "$0.20–$0.58"},
      "spring-petclinic-microservices": {"haiku": "$0.006", "sonnet": "$0.02–$0.05"}}


def together(p, common):
    return {(a, b) for a, b in itertools.combinations(sorted(common), 2) if p[a] == p[b]}


def agree(p, q):
    """Pairs grouped together in both, over pairs grouped together in either: 1 is the same grouping."""
    common = set(p) & set(q)
    a, b = together(p, common), together(q, common)
    return (round(len(a & b) / len(a | b), 2) if a | b else 1.0), len(common)


def systems_agree(x, y):
    """Each system's best match in the other answer, by shared entry points; averaged both ways."""
    def best(src, dst):
        out = [max((len(set(s) & set(d)) / len(set(s) | set(d)) for d in dst if set(s) | set(d)), default=0) for s in src]
        return sum(out) / len(out) if out else 0
    return round((best(x, y) + best(y, x)) / 2, 2)


def expanded(r, sd):
    f = r["fixed"]
    part = lambda kind: {x: g["name"] for g in f[kind] for x in run0d.expand(g, kind, sd)}  # noqa: E731
    return {"concepts": part("concepts"), "areas": part("areas"),
            "systems": [run0d.expand(g, "systems", sd) for g in f["systems"]]}


def hand_immich():
    src = open(os.path.join(S, "systems.py")).read()
    ns = {}
    exec(src[src.index("SYSTEMS = {"):src.index("flows = {")], {"re": re}, ns)
    m = json.load(open(os.path.join(S, "model-immich.json")))

    def key(e):
        if e["kind"] == "http":
            return e.get("method", "") + " " + e.get("path", "")
        if e["kind"] == "job":
            return e["id"].split(" ", 1)[1]
        return e.get("path") or e["id"]
    systems = [[e["id"] for e in m["entries"] if any(re.search(rx, key(e)) for rx in sel.get(e["kind"], []))]
               for sel in ns["SYSTEMS"].values()]
    con = re.search(r"for g, ts in \{(.*?)\}\.items\(\)", src, re.S).group(1)
    concepts = {t: k for k, v in re.findall(r'"([^"]+)": "([^"]+)"', con) for t in v.split()}
    areas = {"cmp:immich-server/" + c: a for a, cs in json.load(open(os.path.join(S, "areas.json")))["areas"].items() for c in cs}
    return {"concepts": concepts, "areas": areas, "systems": systems}


runs = {}
for f in sorted(glob.glob(os.path.join(HERE, "results", "*-stage*.json"))):
    r = json.load(open(f))
    runs[os.path.basename(f)[:-5]] = r

print("Each call")
for name, r in runs.items():
    u = r["usage"]
    print(f"  {name:52} ${r['cost']:.4f}  in {u['input_tokens']:>6} out {u['output_tokens']:>6}  fixes {r['fixes'] or 'none'}")

print("\nA first read: stage 1 plus stage 2, against §9's target (phase 0c, one call doing both, beside it)")
for subj in TARGET:
    s1 = [r for r in runs.values() if r["subject"] == subj and r["stage"] == 1]
    for mode in ("facts", "code"):
        s2 = [r for r in runs.values() if r["subject"] == subj and r["stage"] == 2 and r["mode"] == mode]
        if not s2:
            continue
        totals = [next(x for x in s1 if x["run"] == r["run"])["cost"] + r["cost"] for r in s2]
        lo, hi = min(totals), max(totals)
        span = f"${lo:.3f}" if lo == hi else f"${lo:.3f}–${hi:.3f}"
        oc = OC.get(subj)
        print(f"  {subj:32} {mode:5} {span:16} target under ${TARGET[subj]:.2f}: {'met' if hi <= TARGET[subj] else 'MISSED'}"
              + (f"   0c: Haiku {oc['haiku']}, Sonnet {oc['sonnet']}" if oc and mode == "facts" else ""))

print("\nStage 1, the same model run twice (0c on Immich, systems / concepts / areas: Haiku 0.41 / 0.27 / 0.26,"
      " Sonnet 0.46 / 0.65 / n.a.)")
for subj in ("immich", "spring-petclinic-microservices"):
    a, b = runs.get(f"{subj}-stage1-A"), runs.get(f"{subj}-stage1-B")
    if not (a and b):
        continue
    _, sd, _ = run0d.load(subj)
    x, y = expanded(a, sd), expanded(b, sd)
    c, n = agree(x["concepts"], y["concepts"])
    line = f"  {subj:32} systems {systems_agree(x['systems'], y['systems'])}  concepts {c} over {n} tables"
    if x["areas"]:
        ar, k = agree(x["areas"], y["areas"])
        line += f"  areas {ar} over {k} components"
    print(line + f"  ({len(a['fixed']['systems'])} and {len(b['fixed']['systems'])} systems)")

print("\nStage 1 against the hand-made answers, Immich (0c: systems 0.15–0.19; concepts Haiku 0.66 and 0.41, Sonnet 0.79"
      " and 0.62; areas 0.23–0.29)")
hand = hand_immich()
_, sd, _ = run0d.load("immich")
for run in ("A", "B"):
    r = runs.get(f"immich-stage1-{run}")
    if not r:
        continue
    x = expanded(r, sd)
    c, n = agree(hand["concepts"], x["concepts"])
    ar, k = agree(hand["areas"], x["areas"])
    print(f"  run {run}: systems {systems_agree(hand['systems'], x['systems'])}  concepts {c} over {n} tables  areas {ar} over {k} components")

print("\nSpent in phase 0d: $" + f"{json.load(open(os.path.join(HERE, 'results', 'spent.json')))['spent']:.3f}")
