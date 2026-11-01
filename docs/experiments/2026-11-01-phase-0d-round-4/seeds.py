"""Phase 0d's rules: the first grouping, made without a model, that the model then names and merges.

A seed is the smallest group the model may move. Three kinds, each a rule archdoc can apply on any repository:

- tables: a table with its audit table (`x` and `x_audit`);
- components, of the container with the most when it has enough to need areas: each a seed, except
  - the plumbing, one seed: the parts that handle no entry point and that a quarter of the others use, or
    that use a quarter of the others (the engine's shared and wiring parts), or that nothing uses (where a
    process starts);
  - parts whose entry points sit mostly in the same entry-point seed, which join;
  - a part with no entry point whose users are all in one seed, which joins it;
- entry points: routes by their first path segment (after `api`; `admin` keeps the next one), pages likewise,
  jobs by the class that handles them, commands by the file that declares them; always within one container.
  Then joined across kinds, so a system cannot be drawn by container or by kind:
  - routes and jobs handled by the same component (proven: the component holds their handlers), unless the
    component is a layer. A role keeps its routes apart (`admin/users` from `users`); jobs join the routes
    without one;
  - a command, with the one component that handles routes or jobs among its own and those its flow
    reaches, when there is exactly one (proven, by its flow). An operator runs it, so it joins the administrators' routes where there are;
  - pages with the routes that name the same resource, across a proven "calls the API of" edge (derived: by
    name; confirmed where the pages' flows call those routes). A page with no such name joins the routes its
    flows call, when all of at least two calls go to one seed (proven).

It also derives, from the flows, what each entry point reaches (tables, jobs, the routes a page calls) and
which jobs queue which: facts archdoc already has, put where a reader of the summary can see them.
"""
import re
from collections import Counter, defaultdict

AREAS_FROM = 20  # a container with fewer components is drawn as it is, without areas
ROLE = {"admin"}  # a role prefix, not a resource: the segment after it names the resource
LAYER_FROM = 4  # a component holding this many seeds of one kind is a layer (controllers, jobs), not a purpose
CALLS_API = "calls the API of"  # the proven edge between two containers that lets pages join routes by name
SHARED = 4  # the engine's sharedMin: a part used by, or using, a quarter of the others and at least this many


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


def reaches(m):
    """What each entry point's flow reaches: tables, jobs, components, the routes a page calls."""
    reach = {}
    for f in m.get("flows", []):
        parts = {p["id"]: p for p in f["participants"]}
        r = {"tables": defaultdict(set), "jobs": set(), "components": [], "unresolved": set(), "routes": set()}
        for p in f["participants"]:
            if p.get("component") and p["component"] not in r["components"]:
                r["components"].append(p["component"])  # in the order the flow meets them
        for s in f["steps"]:
            p = parts.get(s["to"], {})
            if p.get("kind") == "table":
                r["tables"][p["name"]].add(s["call"])
            elif p.get("kind") == "job":
                r["jobs"].add(p["name"])
            elif p.get("kind") == "unresolved":
                r["unresolved"].add(p["name"])
            elif p.get("kind") == "route":
                r["routes"].add(p["element"])
        reach[f["entry"]] = r
    return reach


def joined(m, by_key, reach):
    """The seeds joined across kinds: {root key: (the keys it joins, why)}."""
    ents = {e["id"]: e for e in m.get("entries", [])}
    first = {k: ents[ids[0]] for k, ids in by_key.items()}
    key_of = {x: k for k, ids in by_key.items() for x in ids}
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
    layers = {comp for comp, c in by_comp.items()
              if max([len(ks) for ks in c["routes"].values()] + [len(c["jobs"])]) >= LAYER_FROM}
    for comp, c in by_comp.items():
        if comp in layers:
            continue  # nothing joins through a layer
        reason = "same component " + short(comp)
        for ks in c["routes"].values():
            for k in ks[1:]:
                join(ks[0], k, reason)
        to = next((c["routes"][r][0] for r in sorted(c["routes"])), None) or c["jobs"][0]
        for k in c["jobs"]:
            if k != to:
                join(to, k, reason)

    # a command, with the one component its flow reaches that handles routes or jobs
    for k, ids in by_key.items():
        if first[k]["kind"] != "command":
            continue
        reached = {c for x in ids for c in [ents[x].get("component")] + reach.get(x, {}).get("components", [])
                   if c in by_comp and c not in layers}
        if len(reached) == 1:
            comp = reached.pop()
            c = by_comp[comp]
            to = next((c["routes"][r][0] for r in sorted(c["routes"]) if r), None) or \
                (c["routes"].get("") or c["jobs"])[0]
            join(to, k, "its flow reaches " + short(comp))

    # pages with the routes that name the same resource, across a proven API call; routes of the page's own
    # role when there are any. A page with none joins the routes its flows call, all of two or more in one seed
    api = {(e["from"], e["to"]) for e in m["edges"] if e.get("label") == CALLS_API}
    routes = [k for k in by_key if first[k]["kind"] == "http" and resource(k)]
    for p in (k for k in by_key if first[k]["kind"] == "page"):
        calls = Counter(key_of[r] for x in by_key[p] for r in reach.get(x, {}).get("routes", ()) if r in key_of)
        same = [r for r in routes if resource(p) and resource(r) == resource(p) and
                (first[p].get("container"), first[r].get("container")) in api]
        named = [r for r in same if role(r) == role(p)] or same
        for r in named:
            join(p, r, "by name: " + resource(p) + (", confirmed by its calls" if calls[r] else ""))
        if not named and sum(calls.values()) >= 2 and len(calls) == 1:
            join(p, next(iter(calls)), "by its calls")

    groups = defaultdict(list)
    for k in by_key:
        groups[find(k)].append(k)
    return {root: (sorted(ks), sorted(why.get(root, ()))) for root, ks in groups.items()}


def area_seeds(m, main, entry_seed_of):
    """The component seeds of the main container: {id: {"key", "members", "why"}}."""
    comps = sorted(n["id"] for n in m["nodes"] if n["kind"] == "component" and n.get("parent") == main)
    users, uses = defaultdict(set), defaultdict(set)
    for e in m["edges"]:
        if e.get("label") == "uses" and e["from"] in comps and e["to"] in comps and e["from"] != e["to"]:
            users[e["to"]].add(e["from"])
            uses[e["from"]].add(e["to"])
    handles = defaultdict(Counter)  # component → entry-point seed → how many of its entry points
    for e in m.get("entries", []):
        if e.get("component") in users or e.get("component") in comps:
            handles[e["component"]][entry_seed_of[e["id"]]] += 1
    need = max(SHARED, (len(comps) - 1 + 3) // 4)
    parent = {c: c for c in comps}
    why = defaultdict(set)

    def find(c):
        while parent[c] != c:
            parent[c] = parent[parent[c]]
            c = parent[c]
        return c

    def join(a, b, reason):
        ra, rb = find(a), find(b)
        if ra != rb:
            parent[rb] = ra
            why[ra] |= why.pop(rb, set())
        why[ra].add(reason)

    plumbing = [c for c in comps if not handles[c] and (len(users[c]) >= need or len(uses[c]) >= need or not users[c])]
    for c in plumbing[1:]:
        join(plumbing[0], c, "plumbing: shared or wiring, or where a process starts, and handles no entry point")
    by_seed = defaultdict(list)
    for c in comps:
        if handles[c]:
            by_seed[handles[c].most_common(1)[0][0]].append(c)
    for cs in by_seed.values():
        for c in cs[1:]:
            join(cs[0], c, "their entry points are in one seed")
    for _ in range(3):  # a part only one seed uses belongs to it; three passes let a chain settle
        for c in comps:
            if not handles[c] and users[c] and c not in plumbing:
                roots = {find(u) for u in users[c]}
                if len(roots) == 1 and find(c) not in roots:
                    join(roots.pop(), c, "only that seed uses " + short(c).split("/", 1)[1])
    groups = defaultdict(list)
    for c in comps:
        groups[find(c)].append(c)
    out = {}
    for root, cs in sorted(groups.items()):
        sid = "plumbing" if plumbing and root == find(plumbing[0]) else short(root).split("/", 1)[1]
        out[sid] = {"key": root, "members": cs, "why": sorted(why.get(root, ()))}
    return out


def build(m):
    nodes = {n["id"]: n for n in m["nodes"]}
    reach = reaches(m)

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

    # entry points
    by_key = defaultdict(list)
    for e in m.get("entries", []):
        by_key[entry_key(e)].append(e["id"])
    seeds = sorted((" + ".join(ks), [x for k in ks for x in by_key[k]], why) for ks, why in joined(m, by_key, reach).values())
    entries = {f"e{i}": {"key": key, "members": sorted(ms), "joined": why} for i, (key, ms, why) in enumerate(seeds, 1)}
    entry_seed_of = {x: sid for sid, e in entries.items() for x in e["members"]}

    # components: the container with the most
    comps = Counter(n.get("parent", "") for n in m["nodes"] if n["kind"] == "component")
    main = max(comps, key=lambda p: (comps[p], p)) if comps else None
    areas = area_seeds(m, main, entry_seed_of) if main and comps[main] >= AREAS_FROM else {}

    # which jobs queue which, from the job entry points' own flows
    jobs = {e["path"]: e["id"] for e in m.get("entries", []) if e["kind"] == "job"}
    chain = {j: sorted(reach[eid]["jobs"] - {j}) for j, eid in jobs.items() if eid in reach and reach[eid]["jobs"] - {j}}
    return {"tables": tables, "areas": areas, "area_container": main if areas else None, "entries": entries,
            "reach": reach, "chain": chain, "nodes": nodes, "entry_seed_of": entry_seed_of}


if __name__ == "__main__":
    import json
    import sys
    s = build(json.load(open(sys.argv[1])))
    print(f"{len(s['tables'])} table seeds, {len(s['areas'])} component seeds in {s['area_container']}, "
          f"{len(s['entries'])} entry seeds, {len(s['chain'])} jobs that queue others")
    for k, v in list(s["entries"].items()):
        print(k, v["key"], len(v["members"]), "; ".join(v["joined"]))
    for k, v in s["areas"].items():
        if len(v["members"]) > 1:
            print(k, len(v["members"]), [short(c).split("/", 1)[1] for c in v["members"]], "; ".join(v["why"]))
