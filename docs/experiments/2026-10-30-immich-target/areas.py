"""Areas over the server's components (hand-grouped, standing in for the model); arrows derived from 'uses' edges."""
import json, sys, collections
m = json.load(open(sys.argv[1]))
AREAS = {
 "Library and media": "asset media metadata storage move stack trash timeline view download map transcoding hls video-stream duplicate",
 "People and faces": "person face cluster-group",
 "Search": "search smart-info ocr",
 "Albums and sharing": "album shared-link partner activity",
 "Tags and memories": "tag memory",
 "Accounts and access": "auth user session api-key oauth access",
 "Mobile sync": "sync",
 "External libraries": "library",
 "Workflows and plugins": "workflow plugin",
 "Notifications": "notification email emails",
 "Administration and upkeep": "server system-config system-metadata queue maintenance integrity version license cli commands",
 "Plumbing": "job event websocket crypto database logging config cron process app machine-learning telemetry middleware cores utils schema repositories services controllers dtos base bin workers api src",
}
of = {}
for a, cs in AREAS.items():
    for c in cs.split(): of["cmp:immich-server/" + c] = a
of["cmp:immich-server/src (top level)"] = "Plumbing"
comps = [n for n in m["nodes"] if n["kind"] == "component" and n.get("parent") == "svc:immich-server"]
missing = [n["id"] for n in comps if n["id"] not in of]
print("components", len(comps), "unplaced", missing)
size = collections.Counter(of[n["id"]] for n in comps if n["id"] in of)
uses = collections.Counter(); inside = 0; plumb = collections.Counter()
for e in m["edges"]:
    if e.get("label") != "uses": continue
    a, b = of.get(e["from"]), of.get(e["to"])
    if not a or not b: continue
    if a == b: inside += 1
    elif b == "Plumbing": plumb[a] += 1
    else: uses[(a, b)] += 1
print("sizes", dict(size))
print("inside", inside, "to plumbing", sum(plumb.values()), "between", sum(uses.values()), "arrows", len(uses))
for (a, b), n in uses.most_common(): print(f"  {a} -> {b}: {n}")
# tables per area, from the access facts
acc = collections.defaultdict(set)
for x in m.get("access", []):
    a = of.get(x["component"])
    if a: acc[a].add(x["table"])
print({a: len(t) for a, t in acc.items()})
json.dump({"areas": {a: cs.split() for a, cs in AREAS.items()}, "size": size, "uses": [[a, b, n] for (a, b), n in uses.most_common()], "plumb": plumb, "tables": {a: sorted(t) for a, t in acc.items()}}, open(sys.argv[2], "w"), indent=1)
