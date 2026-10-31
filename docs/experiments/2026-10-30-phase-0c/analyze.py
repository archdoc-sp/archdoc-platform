"""Phase 0c's measures: checks and repairs, cost, stability between runs, agreement with the hand-made answers."""
import glob
import itertools
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
S = os.path.dirname(HERE)


def norm(t):
    return t[len("table:"):] if t.startswith("table:") else t


def partition(groups, key):
    return {norm(x): g["name"] for g in groups for x in g[key]}


def together(p, common):
    items = sorted(common)
    return {(a, b) for a, b in itertools.combinations(items, 2) if p[a] == p[b]}


def agree(p, q):
    """Pairs grouped together in both, over pairs grouped together in either: 1 is the same grouping."""
    common = set(p) & set(q)
    a, b = together(p, common), together(q, common)
    return round(len(a & b) / len(a | b), 2) if a | b else 1.0, len(common)


def systems_agree(x, y):
    """Each system's best match in the other answer, by shared entry points; averaged both ways."""
    def best(src, dst):
        out = []
        for s in src:
            e = set(s["entry_points"])
            out.append(max((len(e & set(d["entry_points"])) / len(e | set(d["entry_points"])) for d in dst if e | set(d["entry_points"])), default=0))
        return sum(out) / len(out) if out else 0
    return round((best(x, y) + best(y, x)) / 2, 2)


def hand_immich():
    """The phase 0b answers, as the same shapes."""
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
    systems = [{"name": n, "entry_points": [e["id"] for e in m["entries"]
                if any(re.search(rx, key(e)) for rx in sel.get(e["kind"], []))]} for n, sel in ns["SYSTEMS"].items()]
    b = open(os.path.join(S, "systems.py")).read()
    con = re.search(r"for g, ts in \{(.*?)\}\.items\(\)", b, re.S).group(1)
    concepts = [{"name": k, "tables": v.split()} for k, v in re.findall(r'"([^"]+)": "([^"]+)"', con)]
    areas = json.load(open(os.path.join(S, "areas.json")))["areas"]
    groups = [{"name": a, "components": ["cmp:immich-server/" + c for c in cs]} for a, cs in areas.items()]
    return {"systems": systems, "concepts": concepts, "areas": {"container": "svc:immich-server", "groups": groups}}


rows = []
runs = {}
for f in sorted(glob.glob(os.path.join(HERE, "results", "*-facts-*.json"))):
    r = json.load(open(f))
    key = (r["subject"], r["model"])
    runs.setdefault(key, []).append(r)
    c, a = r["checks"], r["answer"]
    rows.append(f"{r['subject'][:9]:9} {r['model']:18} run {r['run']}  ${r['cost']:.3f}  in {r['usage']['input_tokens'] + r['usage']['cache_creation_input_tokens'] + r['usage']['cache_read_input_tokens']:>6} out {r['usage']['output_tokens']:>6}  "
                f"first try {'pass' if r['repaired'] is None else 'fail'}, after repair {'pass' if c and c['all_ok'] else 'FAIL'}  "
                f"systems {len(a['systems'])} ({c['systems']['coverage']} entry points)  concepts {len(a['concepts'])}  areas {len(a['areas']['groups'])} in {a['areas']['container']}")
print("\n".join(rows))

print("\nStability: the same model, run twice")
for (subj, model), rs in sorted(runs.items()):
    if len(rs) < 2:
        continue
    x, y = rs[0]["answer"], rs[1]["answer"]
    ca, n = agree(partition(x["concepts"], "tables"), partition(y["concepts"], "tables"))
    if x["areas"]["container"] == y["areas"]["container"]:
        aa, m_ = agree(partition(x["areas"]["groups"], "components"), partition(y["areas"]["groups"], "components"))
        areas = f"areas {aa} over {m_} components"
    else:
        areas = f"areas: different containers ({x['areas']['container']}, {y['areas']['container']})"
    print(f"{subj[:9]:9} {model:18} systems {systems_agree(x['systems'], y['systems'])}  concepts {ca} over {n} tables  {areas}")

print("\nAgreement with the hand-made answers (phase 0b, Immich)")
hand = hand_immich()
for (subj, model), rs in sorted(runs.items()):
    if subj != "immich":
        continue
    for r in rs:
        x = r["answer"]
        ca, n = agree(partition(hand["concepts"], "tables"), partition(x["concepts"], "tables"))
        line = f"{model:18} run {r['run']}: systems {systems_agree(hand['systems'], x['systems'])}  concepts {ca} over {n} tables"
        if x["areas"]["container"] == "svc:immich-server":
            aa, m_ = agree(partition(hand["areas"]["groups"], "components"), partition(x["areas"]["groups"], "components"))
            line += f"  areas {aa} over {m_} components"
        print(line)
