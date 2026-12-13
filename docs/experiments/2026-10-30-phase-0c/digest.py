"""The facts a model is given in phase 0c: archdoc's model of a repository, as text with an id per fact.

What leaves the machine is what `explain` already sends (structure and summaries): names, paths,
technologies, routes with the summaries the code states, tables with their columns, and what each
flow reaches. Never a line of code.
"""
import json
import sys
from collections import defaultdict

STEPPED = 12  # flows sent with every step: the widest, by tables touched, jobs queued and calls out


def short(cid):
    return cid.split(":", 1)[-1]


def digest(m):
    nodes = {n["id"]: n for n in m["nodes"]}
    out, ids = [], {"entry": set(), "table": set(), "component": {}, "flow_steps": {}, "fact": set()}

    def fact(fid, text):
        ids["fact"].add(fid)
        out.append(f"[{fid}] {text}")

    out.append(f"# {m.get('name', '')}")
    if m.get("description"):
        fact("S", f"system: {m['description']}")

    out.append("\n## Containers and outside systems")
    for n in m["nodes"]:
        if n["kind"] in ("application", "datastore", "external", "actor"):
            tech = n.get("technology") or ""
            fact(n["id"], f"{n['kind']}: {n['name']}" + (f" ({tech})" if tech else ""))
    out.append("\n## How containers connect")
    for e in m["edges"]:
        if e.get("label") not in ("uses", "references", "relates to"):
            fact(f"{e['from']}>{e['to']}", f"{short(e['from'])} {e.get('label')} {short(e['to'])}")

    out.append("\n## Components (groups of files, by name or folder), per container")
    by_parent = defaultdict(list)
    for n in m["nodes"]:
        if n["kind"] == "component":
            by_parent[n.get("parent", "")].append(n)
    for parent in sorted(by_parent):
        comps = sorted(by_parent[parent], key=lambda n: n["id"])
        out.append(f"### {short(parent)}: {len(comps)} components")
        for n in comps:
            ids["component"][n["id"]] = parent
            files = n.get("files") or []
            names = ", ".join(f.rsplit("/", 1)[-1] for f in files[:4]) + (f", +{len(files) - 4}" if len(files) > 4 else "")
            fact(n["id"], f"{n['name']}: {len(files)} files ({names})")
    out.append("\n## Uses between components (imports; weight = number of imports)")
    for e in m["edges"]:
        if e.get("label") == "uses" and e["from"] in ids["component"]:
            out.append(f"{short(e['from'])} -> {short(e['to'])} x{e.get('weight', 1)}")

    out.append("\n## Tables")
    for n in m["nodes"]:
        if n["kind"] == "table":
            ids["table"].add(n["name"])
            cols = []
            for c in n.get("columns", []):
                ref = f"->{nodes[c['references']]['name']}" if c.get("references") in nodes else ""
                cols.append(f"{c['name']}{'*' if c.get('primary') else ''}{ref}")
            fact(f"table:{n['name']}", f"{n['name']} in {short(n.get('parent', ''))}: {', '.join(cols)}")

    out.append("\n## Entry points (routes, pages, jobs, commands), with the summary the code states")
    for e in m.get("entries", []):
        ids["entry"].add(e["id"])
        what = f"{e.get('method', '')} {e.get('path', '')}".strip() if e["kind"] == "http" else (e.get("path") or e["id"])
        summ = f" — {e['summary']}" if e.get("summary") else ""
        fact(e["id"], f"{e['kind']} {what} (in {short(e.get('component') or e.get('container') or '')}){summ}")

    flows = m.get("flows", [])

    def width(f):
        kinds = defaultdict(int)
        for p in f["participants"]:
            kinds[p["kind"]] += 1
        return (kinds["table"] + kinds["job"] + kinds["unresolved"], len(f["steps"]))

    stepped = {f["entry"] for f in sorted(flows, key=width, reverse=True)[:STEPPED]}
    out.append("\n## What each entry point sets off (flows, followed through the code)")
    for f in flows:
        names = {p["id"]: p for p in f["participants"]}
        comps = sorted({short(p["component"]) for p in f["participants"] if p.get("component")})
        tables = sorted({f"{s['call']} {names[s['to']]['name']}" for s in f["steps"] if names.get(s["to"], {}).get("kind") == "table"})
        jobs = sorted({names[s["to"]]["name"] for s in f["steps"] if names.get(s["to"], {}).get("kind") == "job"})
        line = f"flow {f['entry']}: {len(f['steps'])} steps{' (cut)' if f.get('cut') else ''}; components {', '.join(comps)}"
        if tables:
            line += f"; tables {', '.join(tables)}"
        if jobs:
            line += f"; queues {', '.join(jobs)}"
        out.append(line)
    out.append(f"\n## Every step of the {len(stepped)} widest flows (step numbers are what a scenario's ranges refer to)")
    for f in flows:
        if f["entry"] not in stepped:
            continue
        names = {p["id"]: p["name"] for p in f["participants"]}
        ids["flow_steps"][f["entry"]] = len(f["steps"])
        out.append(f"### steps of {f['entry']}")
        for i, s in enumerate(f["steps"], 1):
            out.append(f"{i}. {'  ' * s.get('depth', 0)}{names.get(s['from'], s['from'])} -> {names.get(s['to'], s['to'])}: {s['call']}")

    if m.get("dependencies"):
        out.append("\n## Packages each container imports most")
        by_c = defaultdict(list)
        for p in m["dependencies"]:
            if p.get("imports"):
                by_c[p["container"]].append(p)
        for c in sorted(by_c):
            top = sorted(by_c[c], key=lambda p: -p["imports"])[:15]
            out.append(f"{short(c)}: " + ", ".join(f"{p['name']} x{p['imports']}" for p in top))
    return "\n".join(out), ids


if __name__ == "__main__":
    text, ids = digest(json.load(open(sys.argv[1])))
    open(sys.argv[2], "w").write(text)
    json.dump({k: (sorted(v) if isinstance(v, set) else v) for k, v in ids.items()}, open(sys.argv[3], "w"), indent=1)
    print(f"{len(text)} chars, about {len(text) // 4} tokens; {len(ids['entry'])} entries, {len(ids['table'])} tables, "
          f"{len(ids['component'])} components, {len(ids['flow_steps'])} flows with steps")
