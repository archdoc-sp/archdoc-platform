"""Draws the domain diagram: twelve concepts, arrows derived from Immich's foreign keys."""
import json, math, sys, collections

model, template, out = sys.argv[1], sys.argv[2], sys.argv[3]
m = json.load(open(model))

G = {
    "Assets": "asset asset_file asset_exif asset_metadata asset_audio asset_video asset_keyframe asset_edit asset_job_status stack move_history",
    "Albums": "album album_asset album_user",
    "People and faces": "person person_group asset_face face_search cluster_group cluster_group_request",
    "Search": "smart_search ocr_search asset_ocr geodata_places naturalearth_countries",
    "Sharing": "shared_link shared_link_asset partner activity",
    "Memories": "memory memory_asset",
    "Tags": "tag tag_asset tag_closure",
    "Users and sessions": "user user_metadata session session_sync_checkpoint api_key notification",
    "Libraries": "library",
    "Workflows and plugins": "workflow workflow_step workflow_log plugin plugin_method",
    "Video streaming": "video_stream_session video_stream_segment video_stream_variant",
    "System": "system_metadata version_history integrity_report",
}
of = {t: g for g, ts in G.items() for t in ts.split()}
tables = {n["id"]: n for n in m["nodes"] if n["kind"] == "table"}
arrows = collections.defaultdict(list)
for t in tables.values():
    for c in t.get("columns", []):
        r = c.get("references")
        if not r or r not in tables:
            continue
        a, b = t["name"], tables[r]["name"]
        if a.endswith("_audit") or b.endswith("_audit"):
            continue
        if of[a] != of[b]:
            arrows[(of[a], of[b])].append(f"{a}.{c['name']} → {b}")

# Positions: two hubs, the concepts that reach both in the middle column.
HUB = {"Users and sessions": (270, 230, 64), "Assets": (690, 230, 70)}
POS = {
    "Albums": (480, 45), "Sharing": (480, 130), "Memories": (480, 365), "Tags": (480, 470),
    "People and faces": (160, 100), "Workflows and plugins": (95, 230), "Libraries": (130, 420),
    "Search": (870, 130), "System": (900, 250), "Video streaming": (860, 370),
}
MIDDLE = {"Albums", "Sharing", "Memories", "Tags"}
H = 40  # concept box height; width by column


def width(name):
    return 130 if name in MIDDLE else 160


def size(name):
    return len(G[name].split())


def edge_point(name, tx, ty):
    """Where a line from this node's centre towards (tx, ty) leaves its shape."""
    if name in HUB:
        x, y, r = HUB[name]
        d = math.hypot(tx - x, ty - y)
        return x + (tx - x) * r / d, y + (ty - y) * r / d
    x, y = POS[name]
    W = width(name)
    dx, dy = tx - x, ty - y
    s = min((W / 2) / abs(dx) if dx else 1e9, (H / 2) / abs(dy) if dy else 1e9)
    return x + dx * s, y + dy * s


def centre(name):
    return HUB[name][:2] if name in HUB else POS[name]


parts = []
for (a, b), fks in sorted(arrows.items()):
    (ax, ay), (bx, by) = centre(a), centre(b)
    x1, y1 = edge_point(a, bx, by)
    x2, y2 = edge_point(b, ax, ay)
    if (b, a) in arrows:  # two-way: draw the pair side by side
        L = math.hypot(x2 - x1, y2 - y1)
        ox, oy = -(y2 - y1) / L * 7, (x2 - x1) / L * 7
        x1, y1, x2, y2 = x1 + ox, y1 + oy, x2 + ox, y2 + oy
    # stop short of the target so the arrowhead sits on its edge
    d = math.hypot(x2 - x1, y2 - y1)
    x2, y2 = x2 - (x2 - x1) * 4 / d, y2 - (y2 - y1) * 4 / d
    n = len(fks)
    title = f"{a} → {b}: {n} foreign key{'s' if n > 1 else ''} — " + "; ".join(fks)
    parts.append(
        f'<g class="fk"><title>{title}</title>'
        f'<line x1="{x1:.0f}" y1="{y1:.0f}" x2="{x2:.0f}" y2="{y2:.0f}" '
        f'stroke-width="{0.8 + n * 0.7:.1f}" marker-end="url(#d3arrow)"/>'
        f'<circle cx="{(x1 + x2) / 2:.0f}" cy="{(y1 + y2) / 2:.0f}" r="8"/>'
        f'<text x="{(x1 + x2) / 2:.0f}" y="{(y1 + y2) / 2 + 3.5:.0f}">{n}</text></g>'
    )

for name, (x, y, r) in HUB.items():
    parts.append(
        f'<g class="hub"><circle cx="{x}" cy="{y}" r="{r}"/>'
        f'<text x="{x}" y="{y - 2}" class="hub-name">{name.split(" and ")[0]}</text>'
        f'<text x="{x}" y="{y + 15}" class="hub-sub">{size(name)} tables</text></g>'
    )
for name, (x, y) in POS.items():
    parts.append(
        f'<g class="concept"><rect x="{x - width(name) / 2:.0f}" y="{y - H / 2:.0f}" width="{width(name)}" height="{H}" rx="6"/>'
        f'<text x="{x}" y="{y - 1}" class="c-name">{name}</text>'
        f'<text x="{x}" y="{y + 13}" class="c-sub">{size(name)} table{"s" if size(name) > 1 else ""}</text></g>'
    )

svg = (
    '<svg viewBox="0 0 980 505" role="img" class="diagram" aria-label="Twelve concepts of Immich\'s data. '
    'Assets and Users are the two hubs; nineteen arrows, each counted from the foreign keys between the concepts.">'
    '<defs><marker id="d3arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" '
    'orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" class="arrowhead"/></marker></defs>'
    + "".join(parts)
    + "</svg>"
)
total = sum(len(v) for v in arrows.values())
html = open(template).read().replace("<!--D3-->", svg).replace("{{D3_ARROWS}}", str(len(arrows))).replace("{{D3_FKS}}", str(total))
open(out, "w").write(html)
print(len(arrows), "arrows from", total, "foreign keys")
