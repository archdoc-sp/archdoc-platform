"""Phase 0d's rules: the first grouping, made without a model, that the model then names and merges.

A seed is the smallest group the model may move. Three kinds, each a rule archdoc can apply on any repository:

- tables: a table with its audit table (`x` and `x_audit`);
- components: each component of the container with the most, when it has enough to need areas;
- entry points: routes by their first path segment (after `api`; `admin` keeps the next one), pages likewise,
  jobs by the class that handles them, commands by the file that declares them; always within one container.

It also derives, from the flows, what each entry point reaches (tables, jobs) and which jobs queue which:
facts archdoc already has, put where a reader of the summary can see them.
"""
import re
from collections import defaultdict

AREAS_FROM = 20  # a container with fewer components is drawn as it is, without areas
ROLE = {"admin"}  # a role prefix, not a resource: the segment after it names the resource


def short(cid):
    return cid.split(":", 1)[-1]


def segments(path):
    segs = [s for s in path.split("/") if s and not s.startswith(("{", "[", "(", "*"))]
    if segs and segs[0] == "api":
        segs = segs[1:]
    if not segs:
        return "/"
    return "/".join(segs[:2]) if segs[0] in ROLE and len(segs) > 1 else segs[0]


def entry_key(e):
    c = short(e.get("container") or "")
    if e["kind"] in ("http", "page"):
        return f"{c} {e['kind']} {segments(e.get('path', ''))}"
    if e["kind"] == "job":
        return f"{c} job {(e.get('handler') or e['id']).split('.')[0]}"
    if e["kind"] == "command":
        return f"{c} command {(e.get('provenance') or {}).get('file', e['id']).rsplit('/', 1)[-1]}"
    return f"{c} {e['kind']} {e['id']}"


def build(m):
    nodes = {n["id"]: n for n in m["nodes"]}
    flows = {f["entry"]: f for f in m.get("flows", [])}

    # tables: x with x_audit
    by_base = defaultdict(list)
    for n in m["nodes"]:
        if n["kind"] == "table":
            by_base[re.sub(r"_audit$", "", n["name"])].append(n["name"])
    names = {n["name"] for n in m["nodes"] if n["kind"] == "table"}
    tables = {}
    for base in sorted(by_base):
        members = sorted(by_base[base])
        if base not in names:  # an audit table whose table archdoc did not see: a seed of its own
            base = members[0]
        tables[base] = {"key": base, "members": members}

    # components: the container with the most
    comps = defaultdict(list)
    for n in m["nodes"]:
        if n["kind"] == "component":
            comps[n.get("parent", "")].append(n)
    main = max(comps, key=lambda p: (len(comps[p]), p)) if comps else None
    areas = {}
    if main and len(comps[main]) >= AREAS_FROM:
        for n in sorted(comps[main], key=lambda n: n["id"]):
            areas[short(n["id"]).split("/", 1)[1]] = {"key": n["id"], "members": [n["id"]]}

    # entry points
    by_key = defaultdict(list)
    for e in m.get("entries", []):
        by_key[entry_key(e)].append(e["id"])
    entries = {f"e{i}": {"key": k, "members": sorted(by_key[k])} for i, k in enumerate(sorted(by_key), 1)}

    # what each entry point reaches
    reach = {}
    for eid, f in flows.items():
        parts = {p["id"]: p for p in f["participants"]}
        r = {"tables": defaultdict(set), "jobs": set(), "components": set(), "unresolved": set()}
        for p in f["participants"]:
            if p.get("component"):
                r["components"].add(p["component"])
        for s in f["steps"]:
            p = parts.get(s["to"], {})
            if p.get("kind") == "table":
                r["tables"][p["name"]].add(s["call"])
            elif p.get("kind") == "job":
                r["jobs"].add(p["name"])
            elif p.get("kind") == "unresolved":
                r["unresolved"].add(p["name"])
        reach[eid] = r

    # which jobs queue which, from the job entry points' own flows
    jobs = {e["path"]: e["id"] for e in m.get("entries", []) if e["kind"] == "job"}
    chain = {j: sorted(reach[eid]["jobs"] - {j}) for j, eid in jobs.items() if eid in reach and reach[eid]["jobs"] - {j}}
    return {"tables": tables, "areas": areas, "area_container": main if areas else None, "entries": entries,
            "reach": reach, "chain": chain, "nodes": nodes}


if __name__ == "__main__":
    import json
    import sys
    s = build(json.load(open(sys.argv[1])))
    print(f"{len(s['tables'])} table seeds, {len(s['areas'])} component seeds in {s['area_container']}, "
          f"{len(s['entries'])} entry seeds, {len(s['chain'])} jobs that queue others")
    for k, v in list(s["entries"].items()):
        print(k, v["key"], len(v["members"]))
