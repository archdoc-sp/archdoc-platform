"""Builds the generated parts of 'Immich, explained': sequences, the entity diagram, the systems map."""
import json, math, sys
from html import escape

template, systems_json, out = sys.argv[1], sys.argv[2], sys.argv[3]


# --- sequence diagrams -----------------------------------------------------------------------

def seq(label, lifelines, messages, width=980, fragments=()):
    """lifelines: [(key, name, sub)]; messages: [(from, to, text, kind)] with kind sync|async|return|self.
    fragments: [(kind, first, last, guard, [(else_at, guard), ...])] over 1-based message numbers."""
    n = len(lifelines)
    margin = 90
    xs = {k: margin + i * (width - 2 * margin) / (n - 1) for i, (k, _, _) in enumerate(lifelines)}
    step, top = 38, 104
    # extra room where a fragment starts or an else divides
    ys, y = [], top
    starts = {f[1] for f in fragments}
    elses = {e for f in fragments for e, _ in f[4]}
    for i, m in enumerate(messages, 1):
        if i in starts:
            y += 26
        if i in elses:
            y += 22
        ys.append(y)
        y += step + (10 if m[3] == "self" else 0)
    height = y + 20
    p = [f'<svg viewBox="0 0 {width} {height}" class="diagram seq" role="img" aria-label="{escape(label)}">',
         '<defs>'
         '<marker id="sq-f" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto"><path d="M0,0 L10,5 L0,10 z" class="arrowhead"/></marker>'
         '<marker id="sq-o" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto"><path d="M0,0 L10,5 L0,10" class="openhead"/></marker>'
         '</defs>']
    for kind, first, last, guard, els in fragments:
        involved = [xs[k] for m in messages[first - 1:last] for k in (m[0], m[1])]
        x1, x2 = min(involved) - 70, max(involved) + 70
        x1, x2 = max(x1, 8), min(x2, width - 8)
        y1, y2 = ys[first - 1] - 40, ys[last - 1] + 18
        p.append(f'<rect x="{x1:.0f}" y="{y1}" width="{x2 - x1:.0f}" height="{y2 - y1}" class="frag"/>')
        p.append(f'<path d="M{x1:.0f},{y1 + 18} h38 l8,-8 v-10" class="frag-tab"/>')
        p.append(f'<text x="{x1 + 6:.0f}" y="{y1 + 13}" class="frag-kind">{kind}</text>')
        p.append(f'<text x="{x1 + 56:.0f}" y="{y1 + 13}" class="guard">{escape(guard)}</text>')
        for at, g in els:
            yy = ys[at - 1] - 30
            p.append(f'<line x1="{x1:.0f}" y1="{yy}" x2="{x2:.0f}" y2="{yy}" class="frag-else"/>')
            p.append(f'<text x="{x1 + 8:.0f}" y="{yy + 14}" class="guard">{escape(g)}</text>')
    for k, name, sub in lifelines:
        x = xs[k]
        p.append(f'<line x1="{x:.0f}" y1="62" x2="{x:.0f}" y2="{height - 10}" class="lifeline"/>')
        p.append(f'<rect x="{x - 72:.0f}" y="18" width="144" height="44" rx="5" class="head"/>')
        p.append(f'<text x="{x:.0f}" y="37" class="t">{escape(name)}</text>')
        p.append(f'<text x="{x:.0f}" y="53" class="s">{escape(sub)}</text>')
    for i, (a, b, text, kind) in enumerate(messages, 1):
        y = ys[i - 1]
        label = f'{i}. {text}'
        if kind == "self":
            x = xs[a]
            p.append(f'<path d="M{x:.0f},{y - 8} h28 v16 h-26" class="msg" marker-end="url(#sq-f)"/>')
            p.append(f'<text x="{x + 36:.0f}" y="{y + 4}" class="msg-t" text-anchor="start">{escape(label)}</text>')
            continue
        x1, x2 = xs[a], xs[b]
        d = 1 if x2 > x1 else -1
        cls = {"sync": "msg", "async": "msg async", "return": "msg ret"}[kind]
        mk = "sq-f" if kind == "sync" else "sq-o"
        p.append(f'<line x1="{x1 + d * 3:.0f}" y1="{y}" x2="{x2 - d * 3:.0f}" y2="{y}" class="{cls}" marker-end="url(#{mk})"/>')
        mid = (x1 + x2) / 2
        # labels hug the arrow's start when it spans several lifelines, so they stay off the dashes
        if abs(x2 - x1) > (width - 2 * margin) / (n - 1) * 1.5:
            tx, anchor = (x1 + d * 12, "start" if d > 0 else "end")
        else:
            tx, anchor = (mid, "middle")
        p.append(f'<text x="{tx:.0f}" y="{y - 7}" class="msg-t" text-anchor="{anchor}">{escape(label)}</text>')
    p.append('</svg>')
    return "".join(p)


SEQ_UPLOAD = seq(
    "Uploading a photo: the app sends the file, the API stores it, records the asset, queues metadata extraction and answers created; a file that is already there is answered as a duplicate.",
    [("client", "Web or mobile app", "the uploader"), ("api", "API", "NestJS"), ("files", "File storage", "/data"),
     ("db", "Postgres", "the library"), ("queue", "Valkey", "job queues")],
    [("client", "api", "POST /api/assets: the file and its dates", "sync"),
     ("api", "files", "stream it to the upload folder, hashing it", "sync"),
     ("api", "api", "check access and storage quota", "self"),
     ("api", "db", "create the asset row", "sync"),
     ("api", "db", "write its metadata, file and EXIF rows", "sync"),
     ("api", "queue", "queue AssetExtractMetadata", "async"),
     ("api", "db", "add it to the album or shared link it came through", "sync"),
     ("api", "api", "emit AssetCreate: count storage, run workflows", "self"),
     ("api", "client", "201: created, with the new id", "return"),
     ("api", "queue", "queue FileDelete for the upload", "async"),
     ("api", "client", "200: duplicate, with the existing id", "return")],
    fragments=[("alt", 4, 11, "[the file is new]", [(10, "[the same file is already in this library]")])])

SEQ_PIPELINE = seq(
    "After an upload: metadata extraction, then an event queues the storage move, then onDone queues thumbnails, tells the apps the photo is ready, and fans out to smart search, faces and OCR, each through machine learning; smart search is followed by duplicate detection.",
    [("queue", "Valkey", "job queues"), ("worker", "Job worker", "NestJS"), ("ml", "Machine learning", "FastAPI"),
     ("db", "Postgres", "the library"), ("files", "File storage", "/data"), ("client", "Apps", "websocket")],
    [("queue", "worker", "AssetExtractMetadata", "async"),
     ("worker", "files", "read EXIF from the original (exiftool)", "sync"),
     ("worker", "db", "write date, place and camera", "sync"),
     ("worker", "worker", "event: AssetMetadataExtracted", "self"),
     ("worker", "queue", "listener queues StorageTemplateMigrationSingle", "async"),
     ("queue", "worker", "StorageTemplateMigrationSingle", "async"),
     ("worker", "files", "move the original to its template path", "sync"),
     ("worker", "queue", "onDone: queue AssetGenerateThumbnails", "async"),
     ("queue", "worker", "AssetGenerateThumbnails", "async"),
     ("worker", "files", "write the preview and thumbnail", "sync"),
     ("worker", "queue", "onDone: queue smart search, faces, OCR (and video)", "async"),
     ("worker", "client", "the photo is ready", "async"),
     ("worker", "ml", "encode the image (CLIP)", "sync"),
     ("worker", "db", "store its vector: smart_search", "sync"),
     ("worker", "ml", "detect faces", "sync"),
     ("worker", "db", "store faces and their vectors", "sync"),
     ("worker", "ml", "read the text in it (OCR)", "sync"),
     ("worker", "db", "store the text", "sync"),
     ("worker", "queue", "after smart search: queue duplicate detection", "async")],
    width=1000,
    fragments=[("par", 13, 18, "[each its own job, in its own queue]", [(15, ""), (17, "")])])

SEQ_SEARCH = seq(
    "A smart search: the API asks machine learning to encode the text, then asks Postgres for the nearest image vectors, and returns the results.",
    [("client", "Web or mobile app", "the searcher"), ("api", "API", "NestJS"), ("ml", "Machine learning", "FastAPI"),
     ("db", "Postgres", "VectorChord")],
    [("client", "api", "POST /api/search/smart: “dog on the beach”", "sync"),
     ("api", "ml", "encode the text (CLIP)", "sync"),
     ("ml", "api", "a vector", "return"),
     ("api", "db", "nearest image vectors", "sync"),
     ("db", "api", "matching assets", "return"),
     ("api", "client", "results, a page at a time", "return")])

SEQ_FACE = seq(
    "A face becomes a person: faces are detected in the preview and stored with their vectors; recognition looks for close faces, defers when there are too few, otherwise joins or creates a person group and this user's person.",
    [("queue", "Valkey", "job queues"), ("worker", "Job worker", "PersonService"), ("ml", "Machine learning", "faces model"),
     ("db", "Postgres", "faces and people")],
    [("queue", "worker", "AssetDetectFaces, after thumbnails", "async"),
     ("worker", "db", "find the asset's preview", "sync"),
     ("worker", "ml", "detect faces in the preview", "sync"),
     ("ml", "worker", "a box and a vector per face", "return"),
     ("worker", "db", "store new faces and vectors", "sync"),
     ("worker", "queue", "queue FacialRecognition for each new face", "async"),
     ("queue", "worker", "FacialRecognition", "async"),
     ("worker", "db", "nearest faces within the distance limit", "sync"),
     ("worker", "queue", "defer: try again after the others", "async"),
     ("worker", "db", "nearest face that already has a person", "sync"),
     ("worker", "db", "create a person group, if none matched", "sync"),
     ("worker", "db", "create this user's person, if new", "sync"),
     ("worker", "queue", "queue PersonGenerateThumbnail", "async"),
     ("worker", "db", "assign the face to the group", "sync")],
    fragments=[("alt", 9, 14, "[not enough similar faces yet]", [(10, "[enough: this face is a core face]")])])


# --- the entity diagram ----------------------------------------------------------------------

E = {  # name: (cx, cy, w, h, lines)
    "User": (110, 300, 150, 56, ["owns almost everything"]),
    "Asset": (470, 300, 200, 104, ["a photo or video", "status, visibility", "+ EXIF, files, a CLIP vector"]),
    "Album": (470, 80, 150, 50, []),
    "Shared link": (830, 80, 150, 50, []),
    "Tag": (840, 240, 140, 50, ["a tree"]),
    "Memory": (840, 380, 140, 50, []),
    "Library": (110, 500, 150, 56, ["an external folder"]),
    "Stack": (260, 640, 150, 56, ["versions of one shot"]),
    "Face": (470, 520, 150, 56, ["a box + a vector"]),
    "Person group": (470, 660, 160, 56, ["one person, recognised"]),
    "Person": (800, 660, 160, 56, ["what each user calls them"]),
}
OWNED = {"Album", "Shared link", "Tag", "Memory", "Library", "Stack", "Person"}
R = [  # a, b, end at a, end at b, label, citations
    ("User", "Asset", "one", "zmany", "owns", "asset.table.ts:68"),
    ("Album", "Asset", "zmany", "zmany", "contains", "album-asset.table.ts:24, 27"),
    ("Album", "User", "zmany", "zmany", "shared with, by role", "album-user.table.ts:43, 51"),
    ("Shared link", "Asset", "zmany", "zmany", "exposes", "shared-link-asset.table.ts:7, 10"),
    ("Shared link", "Album", "zmany", "zone", "or a whole album", "shared-link.table.ts:40"),
    ("Tag", "Asset", "zmany", "zmany", "labels", "tag-asset.table.ts:8, 11"),
    ("Memory", "Asset", "zmany", "zmany", "recalls", "memory-asset.table.ts:24, 27"),
    ("Library", "Asset", "zone", "zmany", "imported from", "asset.table.ts:113"),
    ("Stack", "Asset", "zone", "omany", "groups", "asset.table.ts:125"),
    ("Asset", "Face", "one", "zmany", "shows", "asset-face.table.ts:40"),
    ("Face", "Person group", "zmany", "zone", "belongs to", "asset-face.table.ts:48"),
    ("Person group", "Person", "one", "omany", "named by each user as", "person.table.ts:43"),
]


def edge_pt(name, tx, ty):
    x, y, w, h, lines = E[name]
    h = max(h, 32 + 15 * (len(lines) + (name in OWNED)))
    dx, dy = tx - x, ty - y
    s = min((w / 2) / abs(dx) if dx else 1e9, (h / 2) / abs(dy) if dy else 1e9)
    return x + dx * s, y + dy * s


def end_mark(px, py, ux, uy, kind):
    """Crow's-foot notation at an entity edge (px, py); (ux, uy) points along the line, away from it."""
    vx, vy = -uy, ux
    out = []
    def at(d):
        return px + ux * d, py + uy * d
    def bar(d):
        cx, cy = at(d)
        out.append(f'<line x1="{cx + vx * 7:.1f}" y1="{cy + vy * 7:.1f}" x2="{cx - vx * 7:.1f}" y2="{cy - vy * 7:.1f}" class="cf"/>')
    def circle(d):
        cx, cy = at(d)
        out.append(f'<circle cx="{cx:.1f}" cy="{cy:.1f}" r="4.5" class="cf-o"/>')
    def crow():
        cx, cy = at(12)
        for s in (-1, 0, 1):
            out.append(f'<line x1="{cx:.1f}" y1="{cy:.1f}" x2="{px + vx * 7 * s:.1f}" y2="{py + vy * 7 * s:.1f}" class="cf"/>')
    if kind == "one":
        bar(6); bar(11)
    elif kind == "zone":
        bar(7); circle(17)
    elif kind == "zmany":
        crow(); circle(19)
    elif kind == "omany":
        crow(); bar(16)
    return "".join(out)


erd = ['<svg viewBox="0 0 980 720" class="diagram erd" role="img" aria-label="What Immich holds: users own assets; '
       'albums, tags, memories and shared links each gather many assets; an asset shows faces, each face belongs to a person group, '
       'and each user names that group as their own person.">']
for a, b, ea, eb, label, _ in R:
    (ax, ay), (bx, by) = E[a][:2], E[b][:2]
    x1, y1 = edge_pt(a, bx, by)
    x2, y2 = edge_pt(b, ax, ay)
    L = math.hypot(x2 - x1, y2 - y1)
    ux, uy = (x2 - x1) / L, (y2 - y1) / L
    erd.append(f'<line x1="{x1:.1f}" y1="{y1:.1f}" x2="{x2:.1f}" y2="{y2:.1f}" class="rel"/>')
    erd.append(end_mark(x1, y1, ux, uy, ea))
    erd.append(end_mark(x2, y2, -ux, -uy, eb))
    mx, my = (x1 + x2) / 2, (y1 + y2) / 2
    erd.append(f'<text x="{mx:.0f}" y="{my - 6:.0f}" class="rel-t">{escape(label)}</text>')
# partners: a loop on User
x, y, w, h, _ = E["User"]
erd.append(f'<path d="M{x - 30},{y - h / 2} v-46 h60 v46" class="rel" fill="none"/>')
erd.append(end_mark(x - 30, y - h / 2, 0, -1, "zmany") + end_mark(x + 30, y - h / 2, 0, -1, "zmany"))
erd.append(f'<text x="{x}" y="{y - h / 2 - 54}" class="rel-t">partners: shares their library with</text>')
for name, (cx, cy, w, h, lines) in E.items():
    h = max(h, 32 + 15 * (len(lines) + (name in OWNED)))
    cls = "ent hub" if name in ("Asset", "User") else "ent"
    erd.append(f'<rect x="{cx - w / 2:.0f}" y="{cy - h / 2:.0f}" width="{w}" height="{h}" rx="4" class="{cls}"/>')
    erd.append(f'<line x1="{cx - w / 2:.0f}" y1="{cy - h / 2 + 24:.0f}" x2="{cx + w / 2:.0f}" y2="{cy - h / 2 + 24:.0f}" class="ent-rule"/>')
    erd.append(f'<text x="{cx}" y="{cy - h / 2 + 17:.0f}" class="t">{escape(name)}</text>')
    body = list(lines) + (["owned by a user"] if name in OWNED else [])
    for i, line in enumerate(body):
        erd.append(f'<text x="{cx}" y="{cy - h / 2 + 40 + i * 15:.0f}" class="s">{escape(line)}</text>')
erd.append('</svg>')
ERD = "".join(erd)
ERD_EVIDENCE = "".join(f"<li><b>{escape(a)} — {escape(b)}</b>, {escape(l)}: <span class=\"cite\">{escape(c)}</span></li>" for a, b, _, _, l, c in R)


# --- the systems map -------------------------------------------------------------------------

S = json.load(open(systems_json))
COV_RAW = S.pop("_coverage")
ORDER = ["Upload and processing", "Browsing and editing", "Search", "People and faces", "Albums and sharing",
         "Tags and memories", "Trash and deletion", "External libraries", "Workflows and plugins", "Sign-in and access",
         "Your account", "Notifications and email", "Administration", "Server upkeep", "Mobile sync"]
PURPOSE = {
    "Upload and processing": "Takes a file in and makes it useful: metadata, previews, vectors, faces, text.",
    "Browsing and editing": "The timeline, map, favourites, archive, folders and locked folder; viewing and editing one photo.",
    "Search": "Finds photos by what is in them, by text in them, or by place and date.",
    "People and faces": "Finds faces and groups them into the people you name.",
    "Albums and sharing": "Albums, shared links, partners, comments and likes.",
    "Tags and memories": "Your tags, and the memories Immich puts together each day.",
    "Trash and deletion": "Trash, restore, and the delayed removal of rows and files.",
    "External libraries": "Imports folders that already exist on disk and keeps them in step.",
    "Workflows and plugins": "Runs your automations, as plugins, when an asset is added or tagged.",
    "Sign-in and access": "Passwords, OAuth, API keys and sessions; which ways to sign in are on.",
    "Your account": "Your profile, preferences and storage use.",
    "Notifications and email": "In-app notifications, and the email that announces them.",
    "Administration": "Users, settings, queues and the server's own information, for admins.",
    "Server upkeep": "Integrity checks, backups, file migrations, maintenance mode, the version check.",
    "Mobile sync": "Streams changes to the phone's replica since its last checkpoint.",
}
HOME = {"Upload and processing": {"Assets"}, "Search": {"Search"}, "People and faces": {"People"},
        "Albums and sharing": {"Albums", "Sharing"}, "Tags and memories": {"Tags", "Memories"},
        "External libraries": {"Libraries"}, "Workflows and plugins": {"Workflows"}, "Sign-in and access": {"Users"},
        "Server upkeep": {"System"}}
COLS = ["Assets", "People", "Search", "Albums", "Sharing", "Tags", "Memories", "Users", "Libraries", "Workflows", "System"]
rows = []
for name in ORDER:
    s = S[name]
    e = s["entries"]
    uses = [("Web pages", e.get("page", 0) > 0), ("API", e.get("http", 0) > 0),
            ("Job worker", e.get("job", 0) > 0 or bool(s["queued"])), ("Machine learning", "machine-learning" in s["comps"]),
            ("Command line", e.get("command", 0) > 0)]
    cells = "".join(f'<td class="c">{"<span class=dot></span>" if on else ""}</td>' for _, on in uses)
    for c in COLS:
        if c in HOME.get(name, set()):
            cells += '<td class="c"><span class="dot own" title="its own"></span></td>'
        elif c in s["concepts"]:
            cells += '<td class="c"><span class="dot borrowed" title="borrowed"></span></td>'
        else:
            cells += '<td class="c"></td>'
    counts = " · ".join(f'{n} {w if n == 1 else w + "s"}' for n, w in ((e.get("http", 0), "route"), (e.get("page", 0), "page"), (e.get("job", 0), "job"), (e.get("command", 0), "command")) if n)
    rows.append(f'<tr><th scope="row"><div class="sn"><b>{escape(name)}</b><span>{escape(PURPOSE[name])}</span><small>{counts}</small></div></th>{cells}</tr>')
head = ('<thead><tr><th></th><th colspan="5" class="grp">Runs in</th><th colspan="11" class="grp">Data it touches</th></tr><tr><th></th>'
        + "".join(f'<th class="v"><span>{h}</span></th>' for h in ["Web pages", "API", "Job worker", "Machine learning", "Command line"] + COLS)
        + '</tr></thead>')
SYSMAP = f'<table class="sysmap">{head}<tbody>{"".join(rows)}</tbody></table>'

html = open(template).read()
for k, v in {"<!--SEQ_UPLOAD-->": SEQ_UPLOAD, "<!--SEQ_PIPELINE-->": SEQ_PIPELINE, "<!--SEQ_SEARCH-->": SEQ_SEARCH,
             "<!--SEQ_FACE-->": SEQ_FACE, "<!--ERD-->": ERD, "<!--ERD_EVIDENCE-->": ERD_EVIDENCE, "<!--SYSMAP-->": SYSMAP}.items():
    assert k in html, k
    html = html.replace(k, v)
open(out, "w").write(html)
print("ok", len(html))


# --- round 2: components, coverage, the CLI's sequence, the API's capabilities ---------------
# Run as: build.py template systems.json out areas.json openapi.json

areas = json.load(open(sys.argv[4]))
spec = json.load(open(sys.argv[5]))

A = {  # area: (x, y, w, h) inside the container boundary
    "People and faces": (40, 70, 190, 76), "Search": (270, 70, 190, 76),
    "Albums and sharing": (500, 70, 190, 76), "Notifications": (730, 70, 190, 76),
    "External libraries": (40, 200, 190, 84), "Library and media": (270, 200, 420, 84),
    "Administration and upkeep": (730, 200, 190, 84),
    "Tags and memories": (40, 340, 190, 76), "Workflows and plugins": (270, 340, 190, 76),
    "Mobile sync": (500, 340, 190, 76),
}
ACCESS, PLUMB = "Accounts and access", "Plumbing"
pairs = {}
for a, b, n in areas["uses"]:
    if a in A and b in A:
        k = tuple(sorted((a, b)))
        pairs.setdefault(k, {})[(a, b)] = n


def box_edge(name, tx, ty):
    x, y, w, h = A[name]
    cx, cy = x + w / 2, y + h / 2
    dx, dy = tx - cx, ty - cy
    s = min((w / 2) / abs(dx) if dx else 1e9, (h / 2) / abs(dy) if dy else 1e9)
    return cx + dx * s, cy + dy * s


cp = ['<svg viewBox="0 0 960 730" class="diagram" role="img" aria-label="C4 component diagram of the API and job worker: '
      'ten groups of components around Library and media, every group checked by Accounts and access, all of them on shared plumbing; '
      'the code reaches the database, the queue, file storage and machine learning below.">',
      '<defs><marker id="cpa" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">'
      '<path d="M0,0 L10,5 L0,10 z" class="arrowhead"/></marker></defs>',
      '<rect x="20" y="30" width="920" height="560" rx="10" class="c4-boundary"/>',
      '<text x="34" y="54" class="c4-bl">API and job worker</text><text x="170" y="54" class="c4-bk">[Container: NestJS, Node.js] · 75 components</text>']
for (a, b), d in sorted(pairs.items()):
    total = sum(d.values())
    if total < 2:
        continue
    (ax, ay, aw, ah), (bx, by, bw, bh) = A[a], A[b]
    x1, y1 = box_edge(a, bx + bw / 2, by + bh / 2)
    x2, y2 = box_edge(b, ax + aw / 2, ay + ah / 2)
    start = ' marker-start="url(#cpa)"' if (b, a) in d else ""
    end = ' marker-end="url(#cpa)"' if (a, b) in d else ""
    title = "; ".join(f"{p} uses {q}: {n}" for (p, q), n in d.items())
    cp.append(f'<g><title>{escape(title)}</title><line x1="{x1:.0f}" y1="{y1:.0f}" x2="{x2:.0f}" y2="{y2:.0f}" class="ar" '
              f'style="stroke-width:{1 + total * 0.35:.1f}"{start}{end}/></g>')
for name, (x, y, w, h) in A.items():
    comps = areas["areas"][name]
    cls = "c4cmp hub" if name == "Library and media" else "c4cmp"
    cp.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="6" class="{cls}"/>')
    cp.append(f'<text x="{x + w / 2:.0f}" y="{y + 24}" class="cmp-n">{escape(name)}</text>')
    cp.append(f'<text x="{x + w / 2:.0f}" y="{y + 40}" class="cmp-k">[Component group: {len(comps)}]</text>')
    k = 6 if w > 300 else 2
    shown = ", ".join(comps[:k]) + (", …" if len(comps) > k else "")
    cp.append(f'<text x="{x + w / 2:.0f}" y="{y + 60}" class="cmp-d">{escape(shown)}</text>')
acc = sorted(((n, a) for a, b, n in areas["uses"] if b == ACCESS and a != PLUMB), reverse=True)
acc_txt = " · ".join(f"{a.split(' and ')[0]} {n}" for n, a in acc[:5])
cp.append(f'<rect x="40" y="446" width="880" height="56" rx="6" class="c4cmp band"/>')
cp.append(f'<text x="56" y="469" class="cmp-n" text-anchor="start">{ACCESS} <tspan class="cmp-k">[Component group: {len(areas["areas"][ACCESS])}]</tspan></text>')
cp.append(f'<text x="56" y="489" class="cmp-d" text-anchor="start">Every group asks it who you are and what you may touch. Uses from: {escape(acc_txt)}, and the rest</text>')
cp.append(f'<rect x="40" y="514" width="880" height="56" rx="6" class="c4cmp band plumb"/>')
cp.append(f'<text x="56" y="537" class="cmp-n" text-anchor="start">Shared plumbing <tspan class="cmp-k">[Component group: {len(areas["areas"][PLUMB])}]</tspan></text>')
cp.append('<text x="56" y="557" class="cmp-d" text-anchor="start">The job queue and events, the websocket, crypto, database connections, config and logging, under every group</text>')
for x, name, tech, label in [(40, "Database", "PostgreSQL 14", "every group's repositories [SQL]"),
                             (270, "Queue", "Valkey 9", "jobs and events [BullMQ]"),
                             (500, "File storage", "volume at /data", "Library and media's storage"),
                             (730, "Machine learning", "FastAPI", "the ML client [HTTP]")]:
    cp.append(f'<line x1="{x + 95}" y1="590" x2="{x + 95}" y2="648" class="ar" marker-end="url(#cpa)"/>')
    cp.append(f'<text x="{x + 103}" y="622" class="lbl" text-anchor="start">{escape(label)}</text>')
    cp.append(f'<rect x="{x}" y="652" width="190" height="62" rx="6" class="c4c"/>')
    cp.append(f'<text x="{x + 95}" y="678" class="c4-n">{escape(name)}</text><text x="{x + 95}" y="696" class="c4-k">[Container: {escape(tech)}]</text>')
cp.append('</svg>')
COMPONENTS = "".join(cp)
COMP_EVIDENCE = "".join(f"<li>{escape(a)} → {escape(b)}: {n}</li>" for a, b, n in areas["uses"] if a in A and b in A and n >= 2)

cov = COV_RAW
kinds = [("http", "API routes"), ("page", "pages"), ("job", "jobs"), ("command", "commands")]
bars = "".join(
    f'<div class="cov"><span class="cov-n">{cov["covered"].get(k, 0)}<small> of {cov["total"].get(k, 0)}</small></span>'
    f'<span class="cov-bar"><i style="width:{100 * cov["covered"].get(k, 0) / max(cov["total"].get(k, 1), 1):.0f}%"></i></span>'
    f'<span class="cov-l">{label}</span></div>' for k, label in kinds)
left = cov["left"].get("http", [])
ml = [l for l in left if not l.split(" ", 1)[1].startswith("/api/")]
disc = [l for l in left if l not in ml]
COVERAGE = (f'<div class="covs">{bars}</div><p class="col cov-note">Not in any system: '
            f'<b>{len(ml)}</b> routes are the machine-learning service\'s own (<code>{"</code>, <code>".join(escape(x) for x in ml)}</code>), called by the systems above; '
            f'<b>{len(disc)}</b> let a client discover and theme the server (<code>{"</code>, <code>".join(escape(x) for x in disc)}</code>).</p>')

SEQ_CLI = seq(
    "The CLI uploads a folder: it checks its key may upload, hashes every file, asks the API which are new, uploads only those, and files them into an album if asked.",
    [("folder", "Your folder", "photos on disk"), ("cli", "immich CLI", "packages/cli"), ("api", "Immich API", "any server")],
    [("cli", "api", "GET /api/api-keys/me: may this key upload?", "sync"),
     ("api", "cli", "the key's permissions", "return"),
     ("cli", "folder", "walk the folder; hash each file (SHA-1)", "sync"),
     ("cli", "api", "POST /api/assets/bulk-upload-check: these hashes", "sync"),
     ("api", "cli", "which are new, which it already has", "return"),
     ("cli", "api", "POST /api/assets: the file", "sync"),
     ("api", "cli", "created", "return"),
     ("cli", "api", "POST /api/albums; PUT /api/albums/:id/assets", "sync")],
    width=880,
    fragments=[("loop", 6, 7, "[each new file, several at a time]", []), ("opt", 8, 8, "[--album]", [])])

TAGS = {}
for p, d in spec["paths"].items():
    for mth, o in d.items():
        if isinstance(o, dict) and "operationId" in o:
            for t in o.get("tags", []):
                TAGS[t] = TAGS.get(t, 0) + 1
GROUPS = [
    ("Your library", ["Assets", "Timeline", "Stacks", "Trash", "Asset files", "Download", "Map", "Views", "Duplicates"]),
    ("Finding", ["Search", "People", "Faces", "Cluster groups"]),
    ("Organising and sharing", ["Albums", "Tags", "Memories", "Shared links", "Partners", "Activities"]),
    ("Automation", ["Workflows", "Plugins", "Libraries"]),
    ("You and your sign-in", ["Authentication", "Users", "API keys", "Sessions", "Notifications", "Config (user)"]),
    ("Apps", ["Sync", "Config (public)", "Server"]),
    ("Running the server", ["Users (admin)", "Maintenance (admin)", "Database Backups (admin)", "Queues", "Jobs",
                            "System config", "System metadata", "Config (admin)", "Notifications (admin)", "Authentication (admin)"]),
]
placed = {t for _, ts in GROUPS for t in ts}
assert placed | {"Deprecated"} >= set(TAGS), set(TAGS) - placed
API_CAPS = "".join(
    f'<div class="capg"><h5>{escape(g)} <span>{sum(TAGS.get(t, 0) for t in ts)}</span></h5><p>'
    + " · ".join(f'{escape(t)} <span>{TAGS[t]}</span>' for t in ts if t in TAGS) + "</p></div>" for g, ts in GROUPS)
API_TOTAL = sum(TAGS.get(t, 0) for _, ts in GROUPS for t in ts)

html = open(out).read()
for k, v in {"<!--COMPONENTS-->": COMPONENTS, "<!--COMP_EVIDENCE-->": COMP_EVIDENCE, "<!--COVERAGE-->": COVERAGE,
             "<!--SEQ_CLI-->": SEQ_CLI, "<!--API_CAPS-->": API_CAPS, "{{API_TOTAL}}": str(API_TOTAL),
             "{{API_DEPRECATED}}": str(TAGS.get("Deprecated", 0))}.items():
    assert k in html, k
    html = html.replace(k, v)
open(out, "w").write(html)
print("round 2 ok", len(html))
