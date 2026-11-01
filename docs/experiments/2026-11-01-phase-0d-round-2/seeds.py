"""Phase 0d's rules: the first grouping, made without a model, that the model then names and merges.

A seed is the smallest group the model may move. Three kinds, each a rule archdoc can apply on any repository:

- tables: a table with its audit table (`x` and `x_audit`);
- components: each component of the container with the most, when it has enough to need areas;
- entry points: routes by their first path segment (after `api`; `admin` keeps the next one), pages likewise,
  jobs by the class that handles them, commands by the file that declares them; always within one container.
  Then joined across kinds, so a system cannot be drawn by container or by kind: routes and jobs handled by
  the same component (proven: the component holds their handlers), unless the component is a layer; and
  pages with the routes that name the same resource, when the pages' container is proven to call the
  routes' container's API (derived: by name). A role keeps its routes apart (`admin/users` from `users`).
  Commands stay by file: their folder says little of their purpose, and the model cannot split a seed.

It also derives, from the flows, what each entry point reaches (tables, jobs) and which jobs queue which:
facts archdoc already has, put where a reader of the summary can see them.
"""
import re
from collections import Counter, defaultdict

AREAS_FROM = 20  # a container with fewer components is drawn as it is, without areas
ROLE = {"admin"}  # a role prefix, not a resource: the segment after it names the resource
LAYER_FROM = 4  # a component holding this many seeds of one kind is a layer (controllers, jobs), not a purpose
CALLS_API = "calls the API of"  # the proven edge between two containers that lets pages join routes by name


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


def resource(key):
    """The resource a page or route seed names: its last path segment, singular."""
    seg = key.split(" ", 2)[-1].rsplit("/", 1)[-1].lower()
    if seg.endswith("ies"):
        return seg[:-3] + "y"
    return seg[:-1] if seg.endswith("s") and not seg.endswith("ss") else seg


def role(key):
    """The role a page or route seed is for (`admin/users` is for admins), or None."""
    seg = key.split(" ", 2)[-1].split("/", 1)[0]
    return seg if seg in ROLE else None


def joined(m, by_key):
    """The seeds joined across kinds: {key: (the keys it joins, why)}."""
    ents = {e["id"]: e for e in m.get("entries", [])}
    first = {k: ents[ids[0]] for k, ids in by_key.items()}
    parent = {k: k for k in by_key}
    why = defaultdict(set)

    def find(k):
        while parent[k] != k:
            parent[k] = parent[parent[k]]
            k = parent[k]
        return k

    def join(a, b, reason):
        ra, rb = find(a), find(b)
        if ra != rb:
            parent[rb] = ra
            why[ra] |= why.pop(rb, set())
        why[ra].add(reason)

    # routes and jobs handled by the same component, within a container. A role names an audience, so routes
    # join only routes of the same role; jobs, which have none, join the routes without a role, or a role's
    # when the component has no others
    by_comp = defaultdict(lambda: {"jobs": [], "routes": defaultdict(list)})
    for k, ids in by_key.items():
        if first[k]["kind"] in ("http", "job"):
            comp = Counter(ents[x].get("component") for x in ids).most_common(1)[0][0]
            if comp and first[k]["kind"] == "job":
                by_comp[comp]["jobs"].append(k)
            elif comp:
                by_comp[comp]["routes"][role(k) or ""].append(k)
    for comp, c in by_comp.items():
        if max([len(ks) for ks in c["routes"].values()] + [len(c["jobs"])]) >= LAYER_FROM:
            continue  # nothing joins through a layer
        reason = "same component " + short(comp)
        for ks in c["routes"].values():
            for k in ks[1:]:
                join(ks[0], k, reason)
        to = next((c["routes"][r][0] for r in sorted(c["routes"])), None) or c["jobs"][0]
        for k in c["jobs"]:
            if k != to:
                join(to, k, reason)

    # pages with the routes that name the same resource, across a proven API call; routes of the page's own
    # role when there are any
    api = {(e["from"], e["to"]) for e in m["edges"] if e.get("label") == CALLS_API}
    routes = [k for k in by_key if first[k]["kind"] == "http" and resource(k)]
    for p in (k for k in by_key if first[k]["kind"] == "page" and resource(k)):
        same = [r for r in routes if resource(r) == resource(p) and (first[p].get("container"), first[r].get("container")) in api]
        for r in [r for r in same if role(r) == role(p)] or same:
            join(p, r, "by name: " + resource(p))

    groups = defaultdict(list)
    for k in by_key:
        groups[find(k)].append(k)
    return {root: (sorted(ks), sorted(why.get(root, ()))) for root, ks in groups.items()}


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
    seeds = sorted((" + ".join(ks), [x for k in ks for x in by_key[k]], why) for ks, why in joined(m, by_key).values())
    entries = {f"e{i}": {"key": key, "members": sorted(ms), "joined": why} for i, (key, ms, why) in enumerate(seeds, 1)}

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
        print(k, v["key"], len(v["members"]), "; ".join(v["joined"]))
