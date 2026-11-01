"""Phase 0d, round 4: stage 2 from facts with the job chain in them (engine b1ecca4). diagrams-proposal §4.19.

Round 2's harness, on models from the engine at b47360b (in this folder): commands have flows, and pages have
flows to the routes they call through a generated client. Commands and pages join seeds by those flows, each
seed says what its pages call, and areas are seeded too: the plumbing as one seed (seeds.py).

  run0d.py --dry-run                               what would be sent and what it should cost; sends nothing
  run0d.py stage1 --subject immich --run A         Haiku names and merges the rule's seeds
  run0d.py stage2 --subject immich --run A --mode facts|code
                                                   Sonnet writes the thesis, scenarios and review from a summary

Stage 1 reads every seed, with what each reaches; stage 2 reads a summary built from stage 1's groups, and in
code mode the code archdoc picks by rule. Nothing is cached (each call is sent once), mechanical mistakes are
fixed in code and recorded instead of sent back for repair, and a cap stops the run before spending passes it.
"""
import argparse
import json
import os
import re
import sys
from collections import Counter, defaultdict

HERE = os.path.dirname(os.path.abspath(__file__))
S = os.path.dirname(HERE)
sys.path.insert(0, os.path.join(S, "p0c"))
sys.path.insert(0, HERE)
from digest import digest  # noqa: E402  (phase 0c's: the fact ids an answer may cite)
import seeds  # noqa: E402

SUBJECTS = "/Users/cruz/Documents/University/SP2/subjects"
RESULTS = os.path.join(HERE, "results")
MODELS = {
    "sonnet": {"id": "claude-sonnet-5-5", "effort": "medium", "fallbacks": True,
               "price": {"in": 2.00, "out": 10.00}},
    "haiku": {"id": "claude-haiku-5-5", "effort": "medium", "fallbacks": False,
              "price": {"in": 0.10, "out": 0.50}},
}
STAGE_MODEL = {"stage1": "haiku", "stage2": "sonnet"}
CHARS_PER_TOKEN = 2.4  # measured in phase 0c: ids and paths tokenise densely (234,600 characters, 97,858 tokens)
OUT_GUESS = {"stage1": {"immich": 10000, "spring-petclinic-microservices": 2000, "small-script": 600},
             "stage2": {"immich": 3000, "spring-petclinic-microservices": 3000, "small-script": 2000}}
CODE_BUDGET = {"immich": 40000, "spring-petclinic-microservices": 16000, "small-script": 16000}  # characters
DRAWN_FROM = 8  # a container, or a kind within one, with this many entry seeds is too large to be one purpose
STEPPED = 4  # flows given step by step to stage 2: the widest of the largest systems
MAX_STEPS = 60

AUDIENCE = ("an architecture explanation of a software repository, for a developer who uses AI to write code "
            "and can no longer keep up with what it built. They have some technical skill; what they lack is time.")

STAGE1 = f"""You are grouping the parts of a software repository for {AUDIENCE}

archdoc has already made a first grouping by rule. Each seed below has an id. Name and merge seeds; never split \
one, and use the ids exactly as written.

- concepts: merge the table seeds into the domain's concepts, each a thing the system's users would recognise. \
Every table seed goes in exactly one concept. If there are no table seeds, give none.
- areas: merge the component seeds into 6 to 12 areas by responsibility. One seed already holds the shared \
plumbing and some join parts, by rule; the seed says why. Every component seed goes in exactly one area. If there \
are no component seeds, give none.
- systems: merge the entry-point seeds into the systems of the program. A system is a part that exists for one \
purpose, as its users would name it, served by routes, pages, jobs and commands together. Some seeds already join \
routes, jobs and pages, by rule; the seed says why. Name a system for what it is for, never for where it runs or \
how it starts: not "web app", "API server" or "background jobs". A seed may serve more than one system; every \
seed serves at least one.

Give each group a short name and one plain sentence."""

STAGE2 = f"""You are writing {AUDIENCE} Explain it the way a software architect would explain it to a colleague.

Below are archdoc's facts about the repository, each with an id in square brackets and proven at a line, and \
archdoc's grouping of them into concepts, areas and systems. Write:

- thesis: two to four sentences: what the system is and how it is organised: its shape, its main path, what \
sets it apart. The point of view an architect opens with, not an inventory. Cite the facts that show it.
- scenarios: up to 3 key scenarios, from the flows given step by step. Tell each in 3 to 8 steps in plain \
words, through what happens later in the background where the flow sets that off. Each step names the flow step \
number it starts at: the first starts at 1, each later one after the one before.
- review: 3 to 8 points an architect would raise about the code: risks, couplings, inconsistencies, decisions \
worth knowing. Kind "observation" when the facts show it, "question" when they cannot settle it. Cite what each \
rests on. The concepts, areas and systems are archdoc's grouping, not the code's: use them to explain, never \
review them.

Cite facts by their exact id, without the brackets. Write plainly. Leave out what the facts do not support."""

CODE_NOTE = """

The summary ends with code archdoc chose by rule: where work is handed on, and the handlers of the busiest \
entry points. Besides fact ids, you may cite that code as "path:line" or "path:start-end"."""

STR = {"type": "string"}
ARR = {"type": "array", "items": STR}


def groups(field):
    return {"type": "array", "items": {"type": "object", "additionalProperties": False,
            "required": ["name", field, "seeds"], "properties": {"name": STR, field: STR, "seeds": ARR}}}


SCHEMA1 = {"type": "object", "additionalProperties": False, "required": ["concepts", "areas", "systems"],
           "properties": {"concepts": groups("meaning"), "areas": groups("responsibility"), "systems": groups("purpose")}}
SCHEMA2 = {
    "type": "object", "additionalProperties": False, "required": ["thesis", "scenarios", "review"],
    "properties": {
        "thesis": {"type": "object", "additionalProperties": False, "required": ["text", "cites"],
                   "properties": {"text": STR, "cites": ARR}},
        "scenarios": {"type": "array", "items": {"type": "object", "additionalProperties": False,
                      "required": ["title", "flow", "steps"],
                      "properties": {"title": STR, "flow": STR, "steps": {"type": "array", "items": {
                          "type": "object", "additionalProperties": False, "required": ["text", "from"],
                          "properties": {"text": STR, "from": {"type": "integer"}}}}}}},
        "review": {"type": "array", "items": {"type": "object", "additionalProperties": False,
                   "required": ["text", "kind", "cites"],
                   "properties": {"text": STR, "kind": {"type": "string", "enum": ["observation", "question"]},
                                  "cites": ARR}}},
    },
}


def short(cid):
    return cid.split(":", 1)[-1]


def load(subject):
    m = json.load(open(os.path.join(HERE, f"model-{subject}.json")))
    _, ids = digest(m)
    return m, seeds.build(m), ids


def clip(text, n=70):
    return text if len(text) <= n else text[:n - 1] + "…"


# --- stage 1 -------------------------------------------------------------------------------------------------

def entry_label(e):
    what = f"{e.get('method', '')} {e.get('path', '')}".strip() if e["kind"] == "http" else e.get("path") or e["id"]
    return what + (f" — {clip(e['summary'], 60)}" if e.get("summary") else "")


def reach_line(sd, members):
    tables, jobs, comps, called = defaultdict(set), set(), Counter(), Counter()
    own = {sd["entry_seed_of"].get(x) for x in members}
    for eid in members:
        r = sd["reach"].get(eid)
        if not r:
            continue
        for t, calls in r["tables"].items():
            tables[t] |= calls
        jobs |= r["jobs"]
        comps.update(short(c) for c in r["components"])
        called.update(sd["entry_seed_of"][x] for x in r["routes"] if sd["entry_seed_of"].get(x) not in own)
    out = []
    if tables:
        out.append("tables " + ", ".join(f"{t}({''.join(sorted(c[0] for c in calls))})" for t, calls in sorted(tables.items())[:14]))
    if jobs:
        out.append("queues " + ", ".join(sorted(jobs)[:10]))
    if comps:
        out.append("through " + ", ".join(c for c, _ in comps.most_common(6)))
    if called:
        out.append("its pages also call routes of " + ", ".join(f"{k} x{n}" for k, n in called.most_common(6)))
    return "; ".join(out)


def stage1_input(m, sd):
    entries = {e["id"]: e for e in m.get("entries", [])}
    out = [f"# {m.get('name', '')}", "", "## Containers"]
    for n in m["nodes"]:
        if n["kind"] in ("application", "datastore", "external", "actor"):
            out.append(f"- {n['name']} ({n['kind']}{', ' + n['technology'] if n.get('technology') else ''})")
    out.append("\n## Table seeds (columns; * a key; -> a reference)")
    tnodes = {n["name"]: n for n in m["nodes"] if n["kind"] == "table"}
    for sid, t in sd["tables"].items():
        n = tnodes[t["key"]]
        cols = [c["name"] + ("*" if c.get("primary") else "") +
                (f"->{sd['nodes'][c['references']]['name']}" if c.get("references") in sd["nodes"] else "")
                for c in n.get("columns", [])]
        extra = [x for x in t["members"] if x != t["key"]]
        out.append(f"{sid}{' (with ' + ', '.join(extra) + ')' if extra else ''}: {', '.join(cols[:16])}")
    if sd["areas"]:
        out.append(f"\n## Component seeds of {short(sd['area_container'])} (files; what each uses most)")
        uses = defaultdict(Counter)
        for e in m["edges"]:
            if e.get("label") == "uses" and e["from"].startswith("cmp:") and e["to"].startswith("cmp:"):
                uses[e["from"]][short(e["to"]).split("/", 1)[-1]] += e.get("weight", 1)
        for sid, a in sd["areas"].items():
            files = [f for c in a["members"] for f in sd["nodes"][c].get("files") or []]
            names = ", ".join(f.rsplit("/", 1)[-1] for f in files[:3]) + (f", +{len(files) - 3}" if len(files) > 3 else "")
            inner = {short(c).split("/", 1)[-1] for c in a["members"]}
            used = Counter()
            for c in a["members"]:
                used.update({k: v for k, v in uses[c].items() if k not in inner})
            u = ", ".join(c for c, _ in used.most_common(5))
            parts = f" [{len(a['members'])} parts: {', '.join(sorted(inner))}; joined: {', '.join(a['why'])}]" if len(a["members"]) > 1 else ""
            out.append(f"{sid}{parts}: {len(files)} files ({names}){'; uses ' + u if u else ''}")
    out.append("\n## Entry-point seeds (members, with the summary the code states; what their flows reach)")
    for sid, e in sd["entries"].items():
        ms = e["members"]
        parts = defaultdict(list)
        for x in ms:
            parts[seeds.entry_key(entries[x])].append(x)
        picked = [x for row in zip(*[v + [None] * (8 - len(v)) for v in parts.values()]) for x in row if x][:8]
        shown = "; ".join(entry_label(entries[x]) for x in picked) + (f"; +{len(ms) - 8} more" if len(ms) > 8 else "")
        why = f"; joined: {', '.join(e['joined'])}" if e.get("joined") else ""
        r = reach_line(sd, ms)
        out.append(f"{sid} [{e['key']}, {len(ms)}{why}]: {shown}" + (f" || {r}" if r else ""))
    if sd["chain"]:
        out.append("\n## Background work: what each job queues next")
        out += [f"{j} -> {', '.join(v)}" for j, v in sorted(sd["chain"].items())]
    return "\n".join(out)


def fix1(answer, sd):
    """Mechanical fixes, recorded: ids normalised, unknown ids dropped, the first placement kept, a seed left out
    placed by the rule (a concept or system of its own, an area named Other)."""
    fixes = Counter()
    tname = {x: sid for sid, t in sd["tables"].items() for x in t["members"]}

    def norm(kind, x):
        x = x.strip().strip("[]")
        if kind == "concepts":
            x = x[len("table:"):] if x.startswith("table:") else x
            return x if x in sd["tables"] else tname.get(x)
        if kind == "areas":
            x = x.rsplit("/", 1)[-1] if x.startswith("cmp:") else x
            return x if x in sd["areas"] else None
        return x if x in sd["entries"] else None

    out = {}
    for kind, pool, exclusive in (("concepts", sd["tables"], True), ("areas", sd["areas"], True), ("systems", sd["entries"], False)):
        placed, gs = set(), []
        for g in answer.get(kind, []):
            keep = []
            for x in g["seeds"]:
                y = norm(kind, x)
                if y is None:
                    fixes[f"{kind}: unknown id dropped"] += 1
                    continue
                if y != x:
                    fixes[f"{kind}: id normalised"] += 1
                if y in keep or (exclusive and y in placed):
                    fixes[f"{kind}: placed twice, first kept"] += 1
                    continue
                keep.append(y)
                placed.add(y)
            if keep:
                gs.append({**g, "seeds": keep})
        missing = [x for x in pool if x not in placed]
        if missing:
            fixes[f"{kind}: left out, placed by the rule"] += len(missing)
            if kind == "areas":
                gs.append({"name": "Other", "responsibility": "Left out by the model; placed by the rule.", "seeds": missing, "by_rule": True})
            else:
                field = "meaning" if kind == "concepts" else "purpose"
                gs += [{"name": pool[x]["key"], field: "Left out by the model; a group of its own by the rule.", "seeds": [x], "by_rule": True} for x in missing]
        out[kind] = gs
    return out, dict(fixes)


def drawn_by(fixed, m, sd):
    """Systems drawn by container or by kind instead of purpose: one holding half or more of a container's
    entry seeds, or one made of a single kind holding half or more of that kind's seeds in a container with
    other kinds, when that is DRAWN_FROM seeds or more. Flagged, not changed."""
    ents = {e["id"]: e for e in m.get("entries", [])}
    by_c, by_ck = defaultdict(set), defaultdict(set)
    for sid, e in sd["entries"].items():
        for x in e["members"]:
            by_c[ents[x]["container"]].add(sid)
            by_ck[(ents[x]["container"], ents[x]["kind"])].add(sid)
    kinds = Counter(c for c, _ in by_ck)
    flags = []
    for g in fixed["systems"]:
        mine = set(g["seeds"])
        only = {ents[x]["kind"] for sid in mine for x in sd["entries"][sid]["members"]}
        pools = [(f"entry seeds of {short(c)}", v) for c, v in by_c.items()] + \
                [(f"{k} seeds of {short(c)}", v) for (c, k), v in by_ck.items() if kinds[c] > 1 and only == {k}]
        flags += [f"{g['name']}: {len(mine & v)} of {len(v)} {what}" for what, v in pools
                  if len(v) >= DRAWN_FROM and 2 * len(mine & v) >= len(v)]
    return flags


# --- stage 2 -------------------------------------------------------------------------------------------------

def expand(g, kind, sd):
    pool = {"concepts": sd["tables"], "areas": sd["areas"], "systems": sd["entries"]}[kind]
    return [x for s in g["seeds"] for x in pool[s]["members"]]


def width(f):
    k = Counter(p["kind"] for p in f["participants"])
    return (k["table"] + k["job"] + k["unresolved"], len(f["steps"]))


def summary(m, sd, s1):
    nodes, entries = sd["nodes"], {e["id"]: e for e in m.get("entries", [])}
    flows = {f["entry"]: f for f in m.get("flows", [])}
    out = [f"# {m.get('name', '')}", "", "## Containers and outside systems"]
    for n in m["nodes"]:
        if n["kind"] in ("application", "datastore", "external", "actor"):
            out.append(f"[{n['id']}] {n['kind']}: {n['name']}" + (f" ({n['technology']})" if n.get("technology") else ""))
    out.append("\n## How containers connect")
    for e in m["edges"]:
        if e.get("label") not in ("uses", "references", "relates to"):
            out.append(f"[{e['from']}>{e['to']}] {short(e['from'])} {e['label']} {short(e['to'])}")
    by_c = defaultdict(list)
    for p in m.get("dependencies") or []:
        if p.get("imports"):
            by_c[p["container"]].append(p)
    if by_c:
        out.append("\n## Packages each container imports most")
        for c in sorted(by_c):
            out.append(f"{short(c)}: " + ", ".join(f"{p['name']} x{p['imports']}" for p in sorted(by_c[c], key=lambda p: -p["imports"])[:8]))

    if s1["concepts"]:
        out.append("\n## Concepts (archdoc's grouping of the tables, named by a model)")
        concept_of = {}
        for g in s1["concepts"]:
            for t in expand(g, "concepts", sd):
                concept_of[t] = g["name"]
        links = Counter()
        for n in m["nodes"]:
            if n["kind"] == "table":
                for c in n.get("columns", []):
                    ref = nodes.get(c.get("references") or "")
                    if ref and concept_of.get(ref["name"]) and concept_of[ref["name"]] != concept_of.get(n["name"]):
                        links[(concept_of[n["name"]], concept_of[ref["name"]])] += 1
        for g in s1["concepts"]:
            ts = expand(g, "concepts", sd)
            to = sorted({b for (a, b) in links if a == g["name"]})
            out.append(f"- {g['name']}: {g['meaning']} Tables: " + ", ".join(f"[table:{t}]" for t in ts) +
                       (f". References {', '.join(to)}." if to else ""))

    if s1["areas"]:
        c = short(sd["area_container"])
        out.append(f"\n## Areas of {c} (archdoc's grouping of its components, named by a model)")
        area_of = {}
        for g in s1["areas"]:
            cs = expand(g, "areas", sd)
            for x in cs:
                area_of[x] = g["name"]
            out.append(f"- {g['name']}: {g['responsibility']} Components: " + ", ".join(f"[{x}]" for x in cs))
        between, fan_in = Counter(), defaultdict(set)
        for e in m["edges"]:
            if e.get("label") == "uses" and e["from"] in area_of and e["to"] in area_of:
                fan_in[e["to"]].add(e["from"])
                if area_of[e["from"]] != area_of[e["to"]]:
                    between[(area_of[e["from"]], area_of[e["to"]])] += e.get("weight", 1)
        out.append("\nUses between areas (imports): " + "; ".join(f"{a} -> {b} x{w}" for (a, b), w in between.most_common(15)))
        out.append("Most used components (by how many components use them): " +
                   ", ".join(f"[{x}] {len(v)}" for x, v in sorted(fan_in.items(), key=lambda kv: -len(kv[1]))[:8]))

    out.append("\n## Systems (archdoc's grouping of the entry points, named by a model; what their flows reach)")
    order = sorted(s1["systems"], key=lambda g: -len(expand(g, "systems", sd)))
    for g in order:
        es = expand(g, "systems", sd)
        kinds = Counter(entries[x]["kind"] for x in es)
        ex = sorted(es, key=lambda x: width(flows[x]) if x in flows else (0, 0), reverse=True)[:4]
        out.append(f"- {g['name']}: {g['purpose']} {len(es)} entry points (" +
                   ", ".join(f"{n} {k}" for k, n in kinds.most_common()) + "). For example: " +
                   "; ".join(f"[{x}]" + (f" {clip(entries[x]['summary'], 50)}" if entries[x].get("summary") else "") for x in ex) +
                   ". " + (reach_line(sd, es) or "Flows reach no tables or jobs."))
    if sd["chain"]:
        out.append("\n## Background work: what each job queues next (from the jobs' own flows)")
        out += [f"{j} -> {', '.join(v)}" for j, v in sorted(sd["chain"].items())]
        out += chains(m, sd)

    # the flows given step by step: the widest flow of each of the largest systems
    stepped, steps_of = [], {}
    for g in order:
        cands = sorted((x for x in expand(g, "systems", sd) if x in flows and x not in stepped), key=lambda x: width(flows[x]), reverse=True)
        if cands and len(flows[cands[0]]["steps"]) >= 3:
            stepped.append(cands[0])
        if len(stepped) == STEPPED:
            break
    if stepped:
        out.append("\n## Flows given step by step (step numbers are what a scenario's steps start at)")
    for eid in stepped:
        f = flows[eid]
        names = {p["id"]: p["name"] for p in f["participants"]}
        steps = f["steps"][:MAX_STEPS]
        steps_of[eid] = len(steps)
        out.append(f"### steps of {eid}" + (f" (first {MAX_STEPS} of {len(f['steps'])})" if len(f["steps"]) > MAX_STEPS else ""))
        for i, s in enumerate(steps, 1):
            out.append(f"{i}. {'  ' * s.get('depth', 0)}{names.get(s['from'], s['from'])} -> {names.get(s['to'], s['to'])}: {s['call']}")
        later = background(m, sd, eid)
        if later:
            out.append("then later, in the background (what its queued jobs queue, from their own flows):")
            out += [f"{len(steps) + i}. {line}" for i, line in enumerate(later, 1)]
            steps_of[eid] += len(later)
    return "\n".join(out), steps_of


LATER = 20  # background steps a stepped flow is given at most


def background(m, sd, eid):
    """What a flow sets off later: each job it queues, then what that job queues, from the jobs' own flows,
    in the order a reader would follow them; sweeps left out, each job once."""
    jid = {e["path"]: e["id"] for e in m.get("entries", []) if e["kind"] == "job"}
    out, seen = [], set()

    def walk(j, depth):
        for k in sd["chain"].get(j, []):
            if k in seen or k.endswith(SWEEP) or len(out) == LATER:
                continue
            seen.add(k)
            out.append(f"{'  ' * depth}[{jid.get(j, j)}] -> [{jid.get(k, k)}]: queues")
            walk(k, depth + 1)

    for j in sorted(sd["reach"].get(eid, {}).get("jobs", ())):
        seen.add(j)
    for j in sorted(sd["reach"].get(eid, {}).get("jobs", ())):
        walk(j, 0)
    return out


PATHS = 3  # job trees drawn whole: the deepest
SWEEP = "QueueAll"  # a job that queues every item for another is a sweep an operator starts, not a stage


def chains(m, sd):
    """The deepest chains of jobs, each drawn once as a tree with ids, each job with the entry points that set it
    off: what a reader would otherwise assemble from the list of what each job queues. Chosen by depth alone, a
    rule; sweeps left out, and a job already drawn inside a deeper tree not drawn again."""
    jid = {e["path"]: e["id"] for e in m.get("entries", []) if e["kind"] == "job"}
    started = defaultdict(list)  # job → the entry points whose flows queue it
    for e in m.get("entries", []):
        if e["kind"] in ("http", "command", "page") and e["id"] in sd["reach"]:
            for j in sd["reach"][e["id"]]["jobs"]:
                started[j].append(e["id"])

    def nxt(j, seen):
        return [k for k in sd["chain"].get(j, []) if k not in seen and not k.endswith(SWEEP)]

    def depth(j, seen):
        return 1 + max((depth(k, seen | {k}) for k in nxt(j, seen)), default=0)

    drawn, out = set(), []

    def tree(j, seen, indent):
        if j in drawn and nxt(j, seen):
            return [f"{'  ' * indent}-> [{jid.get(j, j)}]  (what it queues is drawn above)"]
        drawn.add(j)
        es = sorted(started.get(j, []))
        by = f"  (set off by {', '.join(f'[{x}]' for x in es[:2])}{f' and {len(es) - 2} more' if len(es) > 2 else ''})" if es else ""
        lines = [f"{'  ' * indent}-> [{jid.get(j, j)}]{by}"]
        for k in nxt(j, seen):
            lines += tree(k, seen | {k}, indent + 1)
        return lines

    roots = sorted((j for j in sd["chain"] if not j.endswith(SWEEP)), key=lambda j: (-depth(j, {j}), j))
    for j in roots:
        if len(out) == PATHS or depth(j, {j}) < 3:
            break
        if j not in drawn:
            out.append(tree(j, {j}, 0))
    if not out:
        return []
    return ["\n## The deepest chains of jobs (by depth; each job queues the ones under it)"] + [line for t in out for line in t]


CALL = re.compile(r"([A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)+)\s*\(")


def spans_of(lines, before=8, after=3):
    spans = []
    for line in sorted(lines):
        a, b = max(1, line - before), line + after
        if spans and a <= spans[-1][1] + 3:
            spans[-1][1] = max(spans[-1][1], b)
        else:
            spans.append([a, b])
    return spans


def pick_code(m, sd, s1, subject):
    """Code chosen by rule, under a budget: the whole repository when it fits. Otherwise, first where archdoc's
    facts stop: the call that hands work on at the sites archdoc followed (a job queued, a call to another
    service), found again where archdoc could not follow it; then the sites it followed, ranked by how many
    hand-offs a file holds; then the handler of each large system's widest flow."""
    repo = os.path.join(SUBJECTS, subject)
    budget = CODE_BUDGET[subject]
    files = sorted({f for n in m["nodes"] if n["kind"] == "component" for f in n.get("files") or []})

    def lines_of(p):
        try:
            with open(os.path.join(repo, p), errors="replace") as fh:
                return fh.read().splitlines()
        except OSError:
            return []

    whole = {p: lines_of(p) for p in files}
    if sum(len(l) + 8 for ls in whole.values() for l in ls) <= budget:
        return [(p, 1, len(ls), ls) for p, ls in whole.items() if ls], "the whole repository"

    sites = defaultdict(set)
    for f in m.get("flows", []):
        parts = {p["id"]: p for p in f["participants"]}
        for s in f["steps"]:
            if parts.get(s["to"], {}).get("kind") in ("job", "unresolved") and s.get("provenance"):
                sites[s["provenance"]["file"]].add(s["provenance"]["line"])
    for e in m["edges"]:
        if e.get("label") not in ("uses", "references", "relates to", "depends on", "reaches", "runs") and e["from"].startswith("svc:"):
            prov = e.get("provenance") or []
            for p in prov if isinstance(prov, list) else [prov]:
                if p.get("file") and p.get("line") and not p["file"].endswith((".yml", ".yaml", ".json", ".xml", ".properties")):
                    sites[p["file"]].add(p["line"])
    # the hand-off call: a call on a collaborator the class holds (this.x.y, self.x.y), written at three or more
    # followed sites in two or more files; a method of a local value (assets.map) is not one
    idiom, where = Counter(), defaultdict(set)
    for p, ls in sites.items():
        src = lines_of(p)
        for line in ls:
            for c in set(CALL.findall(src[line - 1] if 0 < line <= len(src) else "")):
                idiom[c] += 1
                where[c].add(p)
    calls = {c for c, n in idiom.items() if n >= 3 and len(where[c]) >= 2 and c.startswith(("this.", "self.")) and c.count(".") >= 2}
    unfollowed = defaultdict(set)
    if calls:
        rx = re.compile("|".join(re.escape(c) + r"\s*\(" for c in sorted(calls)))
        for p, ls in whole.items():
            for i, l in enumerate(ls, 1):
                if rx.search(l) and i not in sites.get(p, ()):
                    unfollowed[p].add(i)
    windows = []
    for p in sorted(unfollowed, key=lambda p: (-len(unfollowed[p]), p)):
        windows += [(p, a, b) for a, b in spans_of(unfollowed[p])]
    for p in sorted(sites, key=lambda p: (-len(sites[p]), p)):
        windows += [(p, a, b) for a, b in spans_of(sites[p])]
    flows = {f["entry"]: f for f in m.get("flows", [])}
    entries = {e["id"]: e for e in m.get("entries", [])}
    for g in sorted(s1["systems"], key=lambda g: -len(expand(g, "systems", sd))):
        cands = sorted((x for x in expand(g, "systems", sd) if x in flows), key=lambda x: width(flows[x]), reverse=True)
        if cands and entries[cands[0]].get("provenance"):
            pv = entries[cands[0]]["provenance"]
            windows.append((pv["file"], pv["line"], pv["line"] + 24))
    out, used, seen = [], 0, set()
    for p, a, b in windows:
        ls = lines_of(p)
        b = min(b, len(ls))
        key = (p, a)
        if not ls or key in seen or a > b:
            continue
        cost = sum(len(l) + 8 for l in ls[a - 1:b]) + len(p) + 20
        if used + cost > budget:
            continue
        seen.add(key)
        used += cost
        out.append((p, a, b, ls[a - 1:b]))
    return out, ("hand-offs archdoc did not follow (" + ", ".join(sorted(calls)) + "), " if calls else "") + \
        "hand-offs it followed, then the busiest handlers"


def code_section(snips, how):
    out = [f"\n## Code archdoc chose ({how})"]
    for p, a, b, ls in snips:
        out.append(f"### {p}:{a}-{b}")
        out += [f"{a + i}: {l}" for i, l in enumerate(ls)]
    return "\n".join(out)


def fix2(answer, ids, steps_of, code):
    """Citations that do not resolve are dropped, and a review point left with none is dropped: nothing is shown
    unchecked. A scenario's starts must rise from 1 within its flow; one that cannot be read so is dropped."""
    facts = set(ids["fact"]) | set(ids["entry"]) | {f"table:{t}" for t in ids["table"]} | set(ids["component"])
    spans = defaultdict(list)
    for p, a, b, _ in code:
        spans[p].append((a, b))
    fixes = Counter()

    def ok(c):
        if c in facts:
            return True
        path, _, rng = c.rpartition(":")
        if path in spans and rng:
            try:
                lo, hi = (int(x) for x in (rng.split("-") + [rng.split("-")[0]])[:2])
            except ValueError:
                return False
            return any(a <= lo <= hi <= b for a, b in spans[path])
        return False

    job_id = {x.split(" ", 1)[1]: x for x in ids["entry"] if x.startswith("job:")}  # a job by its bare name

    def keep(cites, where):
        good = []
        for c in cites:
            c = c.strip().strip("[]")
            if not ok(c) and c in job_id:
                c = job_id[c]
                fixes[f"{where}: a job's bare name made its id"] += 1
            if ok(c):
                good.append(c)
            else:
                fixes[f"{where}: unresolved citation dropped"] += 1
        return good

    th = {**answer["thesis"], "cites": keep(answer["thesis"]["cites"], "thesis")}
    review = []
    for r in answer["review"]:
        cs = keep(r["cites"], "review")
        if cs:
            review.append({**r, "cites": cs})
        else:
            fixes["review: point dropped, nothing it cites resolves"] += 1
    scen = []
    for s in answer["scenarios"]:
        n = steps_of.get(s["flow"])
        starts = [st["from"] for st in s["steps"]]
        if n is None:
            fixes["scenarios: dropped, its flow was not given"] += 1
            continue
        if not starts or starts[0] != 1 or any(b <= a for a, b in zip(starts, starts[1:])) or starts[-1] > n:
            fixes["scenarios: dropped, its step numbers do not rise from 1 within the flow"] += 1
            continue
        scen.append(s)
    ok_all = bool(th["cites"]) and bool(review)
    return {"thesis": th, "scenarios": scen, "review": review}, dict(fixes), ok_all


# --- calls ---------------------------------------------------------------------------------------------------

def cost(u, price):
    return (u["input_tokens"] * price["in"] + u["output_tokens"] * price["out"]) / 1e6


def send(which, system, text, schema):
    import anthropic
    M = MODELS[which]
    client = anthropic.Anthropic()
    args = dict(model=M["id"], max_tokens=16000, system=system, messages=[{"role": "user", "content": text}],
                output_config={"effort": M["effort"], "format": {"type": "json_schema", "schema": schema}})
    stream = (client.beta.messages.stream(**args, betas=["server-side-fallback-2026-07-01"], fallbacks="default")
              if M["fallbacks"] else client.messages.stream(**args))
    with stream as st:
        msg = st.get_final_message()
    u = {k: getattr(msg.usage, k, 0) or 0 for k in ("input_tokens", "output_tokens", "cache_creation_input_tokens", "cache_read_input_tokens")}
    body = next((b.text for b in msg.content if b.type == "text"), "")
    return msg, u, body


def spent():
    p = os.path.join(RESULTS, "spent.json")
    return json.load(open(p))["spent"] if os.path.exists(p) else 0.0


def record(name, r):
    os.makedirs(RESULTS, exist_ok=True)
    total = spent() + r["cost"]
    json.dump({"spent": round(total, 4)}, open(os.path.join(RESULTS, "spent.json"), "w"))
    json.dump(r, open(os.path.join(RESULTS, name), "w"), indent=1, default=str)
    return total


def estimate(stage, subject, chars):
    p = MODELS[STAGE_MODEL[stage]]["price"]
    tin = int(chars / CHARS_PER_TOKEN)
    return tin, (tin * p["in"] + OUT_GUESS[stage][subject] * p["out"]) / 1e6


def run_stage1(subject, run, cap):
    m, sd, ids = load(subject)
    text = stage1_input(m, sd)
    _, est = estimate("stage1", subject, len(STAGE1) + len(text))
    if spent() + est > cap:
        raise SystemExit(f"stopped: the cap of ${cap:.2f} would be passed (spent ${spent():.3f}, this ~${est:.3f})")
    msg, u, body = send("haiku", STAGE1, text, SCHEMA1)
    answer = json.loads(body)
    fixed, fixes = fix1(answer, sd)
    flags = drawn_by(fixed, m, sd)
    covered = {x for g in answer["systems"] for x in g["seeds"] if x in sd["entries"]}
    r = {"stage": 1, "subject": subject, "run": run, "model": MODELS["haiku"]["id"], "served_by": msg.model,
         "stop_reason": msg.stop_reason, "usage": u, "cost": round(cost(u, MODELS["haiku"]["price"]), 5),
         "input_chars": len(STAGE1) + len(text), "answer": answer, "fixed": fixed, "fixes": fixes,
         "entry_seed_coverage": f"{len(covered)}/{len(sd['entries'])}", "drawn_by": flags}
    total = record(f"{subject}-stage1-{run}.json", r)
    print(f"{subject} stage 1 run {run}: ${r['cost']:.4f} ({u['input_tokens']} in, {u['output_tokens']} out); "
          f"{len(fixed['concepts'])} concepts, {len(fixed['areas'])} areas, {len(fixed['systems'])} systems; "
          f"entry seeds placed by the model {r['entry_seed_coverage']}; fixes {fixes or 'none'}; "
          f"drawn by container or kind: {flags or 'none'}; total ${total:.3f}")


def stage2_input(subject, run, mode):
    m, sd, ids = load(subject)
    s1 = json.load(open(os.path.join(RESULTS, f"{subject}-stage1-{run}.json")))["fixed"]
    text, steps_of = summary(m, sd, s1)
    code, how = ([], None)
    if mode == "code":
        code, how = pick_code(m, sd, s1, subject)
        text += "\n" + code_section(code, how)
    return text, steps_of, code, ids, how


def run_stage2(subject, run, mode, cap):
    text, steps_of, code, ids, how = stage2_input(subject, run, mode)
    system = STAGE2 + (CODE_NOTE if mode == "code" else "")
    _, est = estimate("stage2", subject, len(system) + len(text))
    if spent() + est > cap:
        raise SystemExit(f"stopped: the cap of ${cap:.2f} would be passed (spent ${spent():.3f}, this ~${est:.3f})")
    msg, u, body = send("sonnet", system, text, SCHEMA2)
    answer = json.loads(body)
    fixed, fixes, ok = fix2(answer, ids, steps_of, code)
    r = {"stage": 2, "subject": subject, "run": run, "mode": mode, "model": MODELS["sonnet"]["id"], "served_by": msg.model,
         "stop_reason": msg.stop_reason, "usage": u, "cost": round(cost(u, MODELS["sonnet"]["price"]), 5),
         "input_chars": len(system) + len(text), "code": [(p, a, b) for p, a, b, _ in code], "code_rule": how,
         "answer": answer, "fixed": fixed, "fixes": fixes, "usable": ok}
    total = record(f"{subject}-stage2-{run}-{mode}.json", r)
    print(f"{subject} stage 2 run {run} {mode}: ${r['cost']:.4f} ({u['input_tokens']} in, {u['output_tokens']} out); "
          f"usable {ok}; {len(fixed['scenarios'])} scenarios, {len(fixed['review'])} review points; fixes {fixes or 'none'}; total ${total:.3f}")


PLAN = [("stage1", "immich", "A", None), ("stage1", "immich", "B", None), ("stage1", "immich", "C", None)]


def dry_run():
    total = 0.0
    for stage, subject, run, mode in PLAN:
        m, sd, _ = load(subject)
        if stage == "stage1":
            chars = len(STAGE1) + len(stage1_input(m, sd))
        else:
            # stage 2 depends on stage 1's groups: sized with every seed a group of its own, an upper bound
            fake = {"concepts": [{"name": t["key"], "meaning": "", "seeds": [k]} for k, t in sd["tables"].items()],
                    "areas": [{"name": a, "responsibility": "", "seeds": [a]} for a in sd["areas"]],
                    "systems": [{"name": e["key"], "purpose": "", "seeds": [k]} for k, e in sd["entries"].items()]}
            text, _ = summary(m, sd, fake)
            if mode == "code":
                code, how = pick_code(m, sd, fake, subject)
                text += "\n" + code_section(code, how)
            chars = len(STAGE2) + len(text)
        tin, c = estimate(stage, subject, chars)
        total += c
        print(f"{stage} {subject:32} run {run} {mode or '':5} ~{tin:>6} tokens in, ~{OUT_GUESS[stage][subject]:>5} out: ~${c:.4f}")
    print(f"\nestimated total ~${total:.3f}; spent so far in this round ${spent():.3f}")


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("stage", nargs="?", choices=["stage1", "stage2"])
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--subject")
    ap.add_argument("--run", default="A")
    ap.add_argument("--mode", choices=["facts", "code"], default="facts")
    ap.add_argument("--cap", type=float, default=0.05, help="stop before this round's spending passes this, in dollars")
    a = ap.parse_args()
    if a.dry_run:
        dry_run()
    elif a.stage == "stage1":
        run_stage1(a.subject, a.run, a.cap)
    elif a.stage == "stage2":
        run_stage2(a.subject, a.run, a.mode, a.cap)
