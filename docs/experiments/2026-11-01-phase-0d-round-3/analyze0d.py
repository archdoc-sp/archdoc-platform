"""Phase 0d round 3's measures, beside round 2's: the seeds alone (no model), stability between three stage-1
runs, agreement with the hand-made answers (phase 0b, Immich), the systems flagged as drawn by container or kind,
and areas two ways: the model's, merged from the area seeds, and areas projected from the model's systems."""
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

ROUND2 = {"stable": "systems 0.54–0.73, concepts 0.62–0.81, areas 0.33–0.43",
          "hand": "systems 0.55–0.57, concepts 0.52–0.72, areas 0.29–0.41",
          "flags": "two of three runs drew the server's commands as one system"}
MAJORITY = 2 / 3  # areas are projected from systems where this share of the parts with entry points has a majority system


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


def round2_seeds(m):
    spec = importlib.util.spec_from_file_location("seeds2", os.path.join(S, "p0d2", "seeds.py"))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod.build(m)


def project(fixed, m, sd):
    """Areas from systems, no model: the plumbing seed is plumbing; a part with entry points goes to the system
    that holds most of them; a part with none goes where most of its users went. Also the share of parts with
    entry points whose system holds more than half of them: low means a layered container, where it does not apply."""
    system_of = {}
    for g in fixed["systems"]:
        for x in run0d.expand(g, "systems", sd):
            system_of.setdefault(x, Counter())[g["name"]] += 1
    comps = sorted(c for a in sd["areas"].values() for c in a["members"])
    users = {c: set() for c in comps}
    for e in m["edges"]:
        if e.get("label") == "uses" and e["from"] in users and e["to"] in users and e["from"] != e["to"]:
            users[e["to"]].add(e["from"])
    area = {c: "Plumbing" for c in sd["areas"].get("plumbing", {}).get("members", [])}
    clear = with_entries = 0
    for c in comps:
        votes = Counter()
        for e in m["entries"]:
            if e.get("component") == c:
                votes.update(system_of.get(e["id"], {}))
        if votes and c not in area:
            top, n = votes.most_common(1)[0]
            area[c] = top
            with_entries += 1
            clear += 2 * n > sum(votes.values())
    for _ in range(4):
        for c in comps:
            if c not in area:
                v = Counter(area[u] for u in users[c] if u in area)
                if v:
                    area[c] = v.most_common(1)[0][0]
    return {c: area.get(c, "Plumbing") for c in comps}, (clear / with_entries if with_entries else 0)


runs = {r: json.load(open(os.path.join(HERE, "results", f"immich-stage1-{r}.json"))) for r in "ABC"
        if os.path.exists(os.path.join(HERE, "results", f"immich-stage1-{r}.json"))}
m, sd, _ = run0d.load("immich")
hand = hand_immich()
sd2 = round2_seeds(m)

print("The seeds alone, no model: count, purity against the hand-made systems, and the seeds as systems against them")
for name, s in (("round 2", sd2), ("round 3", sd)):
    joined = sum(1 for e in s["entries"].values() if e.get("joined"))
    print(f"  {name}: {len(s['entries'])} entry seeds ({joined} joined across kinds or segments), purity {purity(s, hand)}, "
          f"as systems {systems_agree(hand['systems'], [e['members'] for e in s['entries'].values()])}")

print("\nEach stage-1 call")
for r, x in runs.items():
    u = x["usage"]
    print(f"  run {r}: ${x['cost']:.4f}  in {u['input_tokens']} out {u['output_tokens']}  {len(x['fixed']['systems'])} systems  "
          f"fixes {x['fixes'] or 'none'}  flagged {x['drawn_by'] or 'none'}")
print(f"  round 2: {ROUND2['flags']}")

print(f"\nStage 1, the same model run three times (round 2: {ROUND2['stable']})")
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
print(f"  round 2: {ROUND2['hand']}")

hand_areas = hand["areas"]
proj, clear = {}, {}
for r, x in runs.items():
    proj[r], clear[r] = project(x["fixed"], m, sd)
seeded = {r: {c: g["name"] for g in x["fixed"]["areas"] for s_ in g["seeds"] for c in sd["areas"][s_]["members"]} for r, x in runs.items()}
plumb = sd["areas"].get("plumbing", {}).get("members", [])
print(f"\nAreas: {len(sd['areas'])} seeds from 75 components; the plumbing seed holds {len(plumb)}, "
      f"{sum(hand_areas.get(c) == 'Plumbing' for c in plumb)} of them plumbing in the hand-made answer")
for r in sorted(runs):
    print(f"  run {r}: the model's, from seeds: {agree(hand_areas, seeded[r])[0]} against the hand-made ({len(set(seeded[r].values()))} areas); "
          f"projected from systems: {agree(hand_areas, proj[r])[0]} ({len(set(proj[r].values()))} areas; "
          f"{clear[r]:.0%} of parts with entry points have a majority system)")
for a_, b_ in itertools.combinations(sorted(runs), 2):
    print(f"  {a_} and {b_}: the model's {agree(seeded[a_], seeded[b_])[0]}, projected {agree(proj[a_], proj[b_])[0]}")

print("\nSpent in round 3: $" + f"{json.load(open(os.path.join(HERE, 'results', 'spent.json')))['spent']:.3f}")
