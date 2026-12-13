"""Phase 0d round 2's measures, beside round 1's: the seeds alone (no model), stability between three stage-1
runs, agreement with the hand-made answers (phase 0b, Immich), the systems flagged as drawn by container or kind,
and the cost of a first read."""
import importlib.util
import itertools
import json
import os
import re
import sys
from collections import Counter

HERE = os.path.dirname(os.path.abspath(__file__))
S = os.path.dirname(HERE)
sys.path.insert(0, HERE)
import run0d  # noqa: E402

ROUND1 = {"stable": "systems 0.43, concepts 0.63, areas 0.45 (runs A and B)",
          "hand": {"A": "systems 0.48, concepts 0.71, areas 0.31", "B": "systems 0.22, concepts 0.57, areas 0.41"},
          "systems": "15 and 7; run B drew 'Web app' and 'Photo API server', both runs one 'Background processing'"}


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


def purity(sd, hand):
    """Of the entry points in a seed, the share in the seed's most common hand-made system: a join the model
    cannot undo should rarely put together what the hand-made answer keeps apart."""
    of = {}
    for i, sy in enumerate(hand["systems"]):
        for x in sy:
            of.setdefault(x, set()).add(i)
    tot = hit = 0
    for v in sd["entries"].values():
        ms = [x for x in v["members"] if x in of]
        if ms:
            tot += len(ms)
            hit += Counter(s for x in ms for s in of[x]).most_common(1)[0][1]
    return round(hit / tot, 3)


def round1_seeds(m):
    spec = importlib.util.spec_from_file_location("seeds1", os.path.join(S, "p0d", "seeds.py"))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod.build(m)


runs = {r: json.load(open(os.path.join(HERE, "results", f"immich-stage1-{r}.json"))) for r in "ABC"
        if os.path.exists(os.path.join(HERE, "results", f"immich-stage1-{r}.json"))}
m, sd, _ = run0d.load("immich")
hand = hand_immich()
sd1 = round1_seeds(m)

print("The seeds alone, no model: count, purity against the hand-made systems, and the seeds as systems against them")
for name, s in (("round 1", sd1), ("round 2", sd)):
    joined = sum(1 for e in s["entries"].values() if e.get("joined"))
    print(f"  {name}: {len(s['entries'])} entry seeds ({joined} joined across kinds or segments), purity {purity(s, hand)}, "
          f"as systems {systems_agree(hand['systems'], [e['members'] for e in s['entries'].values()])}")

print("\nEach stage-1 call")
for r, x in runs.items():
    u = x["usage"]
    print(f"  run {r}: ${x['cost']:.4f}  in {u['input_tokens']} out {u['output_tokens']}  {len(x['fixed']['systems'])} systems  "
          f"fixes {x['fixes'] or 'none'}  flagged {x['drawn_by'] or 'none'}"
          + (f"  (the first check also flagged {x['drawn_by_first_check']})" if x.get("drawn_by_first_check") != x["drawn_by"] else ""))
print(f"  round 1: {ROUND1['systems']}")

print(f"\nStage 1, the same model run three times (round 1: {ROUND1['stable']})")
ex = {r: expanded(x, sd) for r, x in runs.items()}
for a, b in itertools.combinations(sorted(ex), 2):
    c, n = agree(ex[a]["concepts"], ex[b]["concepts"])
    ar, k = agree(ex[a]["areas"], ex[b]["areas"])
    print(f"  {a} and {b}: systems {systems_agree(ex[a]['systems'], ex[b]['systems'])}  concepts {c} over {n} tables  "
          f"areas {ar} over {k} components")

print("\nStage 1 against the hand-made answers")
for r in sorted(ex):
    c, n = agree(hand["concepts"], ex[r]["concepts"])
    ar, k = agree(hand["areas"], ex[r]["areas"])
    print(f"  run {r}: systems {systems_agree(hand['systems'], ex[r]['systems'])}  concepts {c}  areas {ar}")
for r, v in ROUND1["hand"].items():
    print(f"  round 1, run {r}: {v}")

s2 = os.path.join(HERE, "results", "immich-stage2-A-facts.json")
if os.path.exists(s2):
    x = json.load(open(s2))
    print(f"\nA first read from facts (stage 1 run A plus stage 2): ${runs['A']['cost'] + x['cost']:.3f}; stage 2 usable "
          f"{x['usable']}, fixes {x['fixes'] or 'none'} (round 1: $0.046–$0.053)")

print("\nSpent in round 2: $" + f"{json.load(open(os.path.join(HERE, 'results', 'spent.json')))['spent']:.3f}")
