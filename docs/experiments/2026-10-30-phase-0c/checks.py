"""The checks of diagrams-proposal §3.2, applied to a model's answer. Mechanical: no model is asked.

Each claim is checked against the facts it was given (ids-*.json) and, when the model could read
code, against the repository: a citation "path:line" must name a file that exists, at a line it has.
"""
import json
import os
import re

CITE_FILE = re.compile(r"^(?P<path>[^:\s]+\.[A-Za-z0-9]+):(?P<line>\d+)(?:-(?P<end>\d+))?$")


def check(answer, ids, repo=None):
    facts = set(ids["fact"]) | set(ids["entry"]) | {f"table:{t}" for t in ids["table"]} | set(ids["component"])
    entries, tables, comps = set(ids["entry"]), set(ids["table"]), ids["component"]
    out = {}

    def cites_ok(cites):
        bad = []
        for c in cites:
            c = c.strip().strip("[]")
            if c in facts:
                continue
            m = CITE_FILE.match(c)
            if m and repo:
                p = os.path.join(repo, m["path"])
                if os.path.isfile(p):
                    with open(p, errors="replace") as fh:
                        n = sum(1 for _ in fh)
                    if 1 <= int(m["line"]) <= n and (not m["end"] or int(m["end"]) <= n):
                        continue
            bad.append(c)
        return bad

    # thesis: every citation resolves, and there is at least one
    bad = cites_ok(answer["thesis"]["cites"])
    out["thesis"] = {"ok": not bad and bool(answer["thesis"]["cites"]), "unresolved": bad}

    # systems: entry points resolve; coverage; no system without an entry point
    unknown, covered, empty = [], set(), []
    for s in answer["systems"]:
        known = [e for e in s["entry_points"] if e in entries]
        unknown += [e for e in s["entry_points"] if e not in entries]
        covered |= set(known)
        if not known:
            empty.append(s["name"])
    out["systems"] = {"ok": not unknown and not empty, "count": len(answer["systems"]), "unknown": unknown,
                      "empty": empty, "coverage": f"{len(covered)}/{len(entries)}",
                      "uncovered": sorted(entries - covered)}

    # concepts: a partition of the tables — each exactly once, none invented
    seen = {}
    for c in answer["concepts"]:
        for t in c["tables"]:
            t = t[len("table:"):] if t.startswith("table:") else t  # a table's fact id names it as well as its name
            seen.setdefault(t, []).append(c["name"])
    out["concepts"] = {"ok": set(seen) == tables and all(len(v) == 1 for v in seen.values()),
                       "count": len(answer["concepts"]), "invented": sorted(set(seen) - tables),
                       "missing": sorted(tables - set(seen)),
                       "twice": sorted(t for t, v in seen.items() if len(v) > 1)}

    # areas: a partition of the chosen container's components
    a = answer["areas"]
    own = {c for c, p in comps.items() if p == a["container"]}
    seen = {}
    for g in a["groups"]:
        for c in g["components"]:
            seen.setdefault(c, []).append(g["name"])
    out["areas"] = {"ok": bool(own) and set(seen) == own and all(len(v) == 1 for v in seen.values()),
                    "container": a["container"], "count": len(a["groups"]), "invented": sorted(set(seen) - own),
                    "missing": sorted(own - set(seen)), "twice": sorted(c for c, v in seen.items() if len(v) > 1)}

    # scenarios: a flow whose steps were given; ranges in order, contiguous, covering 1..n
    res = []
    for s in answer["scenarios"]:
        n = ids["flow_steps"].get(s["flow"])
        problems = []
        if n is None:
            problems.append("no steps were given for this flow")
        else:
            expect = 1
            for st in s["steps"]:
                if st["from"] != expect:
                    problems.append(f"'{st['text'][:40]}' starts at {st['from']}, expected {expect}")
                if st["to"] < st["from"] or st["to"] > n:
                    problems.append(f"'{st['text'][:40]}' ends at {st['to']} (flow has {n})")
                expect = st["to"] + 1
            if expect != n + 1:
                problems.append(f"covers to {expect - 1} of {n}")
        res.append({"flow": s["flow"], "steps": len(s["steps"]), "of": n, "problems": problems})
    out["scenarios"] = {"ok": all(not r["problems"] for r in res), "each": res}

    # review: every point cites something that resolves
    rv = [{"text": r["text"][:70], "kind": r["kind"], "unresolved": cites_ok(r["cites"]), "uncited": not r["cites"]}
          for r in answer["review"]]
    out["review"] = {"ok": all(not r["unresolved"] and not r["uncited"] for r in rv), "count": len(rv),
                     "questions": sum(r["kind"] == "question" for r in rv), "each": rv}
    out["all_ok"] = all(v["ok"] for v in out.values() if isinstance(v, dict))
    return out


def problems(result):
    """The failures, as sentences a repair request can carry back to the model."""
    p = []
    if not result["thesis"]["ok"]:
        p.append(f"thesis: unresolved citations {result['thesis']['unresolved']}, or none at all")
    s = result["systems"]
    if s["unknown"]:
        p.append(f"systems: entry points that do not exist: {s['unknown'][:20]}")
    if s["empty"]:
        p.append(f"systems without a valid entry point: {s['empty']}")
    for k in ("concepts", "areas"):
        r = result[k]
        if r["invented"]:
            p.append(f"{k}: not in the facts: {r['invented'][:20]}")
        if r["missing"]:
            p.append(f"{k}: left out: {r['missing'][:40]}")
        if r["twice"]:
            p.append(f"{k}: placed more than once: {r['twice'][:20]}")
    for r in result["scenarios"]["each"]:
        if r["problems"]:
            p.append(f"scenario {r['flow']}: " + "; ".join(r["problems"][:5]))
    for r in result["review"]["each"]:
        if r["unresolved"] or r["uncited"]:
            p.append(f"review point '{r['text']}': unresolved citations {r['unresolved']}" if r["unresolved"] else
                     f"review point '{r['text']}': cites nothing")
    return p


if __name__ == "__main__":
    import sys
    r = check(json.load(open(sys.argv[1])), json.load(open(sys.argv[2])), sys.argv[3] if len(sys.argv) > 3 else None)
    print(json.dumps({k: (v if k != "systems" else {**v, "uncovered": len(v["uncovered"])}) for k, v in r.items()}, indent=1))
