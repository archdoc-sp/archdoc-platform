"""Builds the target pictures for the small script and petclinic: their sequences and data diagram."""
import math, sys
from html import escape

src = open(sys.argv[1]).read()  # build.py: the sequence generator is shared
ns = {"escape": escape, "math": math}
exec(src[src.index("def seq("):src.index("SEQ_UPLOAD = seq(")], ns)
seq = ns["seq"]
head = open(sys.argv[2]).read()
which = sys.argv[3]
template, out = sys.argv[4], sys.argv[5]
parts = {}

if which == "script":
    parts["<!--SEQ_RUN-->"] = seq(
        "A run of the script: it reads every row of the file, fetches the rates once, then prints each row converted.",
        [("you", "You", "a terminal"), ("script", "report.py", "Python"), ("file", "amounts.csv", "the file you name"),
         ("api", "Exchange-rate API", "api.exchangerate.host")],
        [("you", "script", "python report.py amounts.csv", "sync"),
         ("script", "file", "read every row: name, amount, currency", "sync"),
         ("file", "script", "the rows", "return"),
         ("script", "api", "GET /latest (no key, no base currency)", "sync"),
         ("api", "script", "rates, by currency", "return"),
         ("script", "you", "print the name and amount × rate", "return")],
        width=900,
        fragments=[("loop", 6, 6, "[each row]", [])])

if which == "petclinic":
    parts["<!--SEQ_OWNER-->"] = seq(
        "Opening an owner's page: the gateway asks customers-service for the owner and pets, then visits-service for their visits, and puts them together; if visits fails, the owner comes back without visits.",
        [("ui", "Web app", "OwnerDetailsPage"), ("gw", "api-gateway", "ApiGatewayController"),
         ("cust", "customers-service", "owners and pets"), ("visits", "visits-service", "visits")],
        [("ui", "gw", "GET /api/gateway/owners/7", "sync"),
         ("gw", "cust", "GET /owners/7, found through discovery", "sync"),
         ("cust", "gw", "the owner, with pets", "return"),
         ("gw", "visits", "GET /pets/visits?petId=7,8", "sync"),
         ("visits", "gw", "visits for those pets", "return"),
         ("gw", "gw", "file each visit under its pet", "self"),
         ("gw", "gw", "circuit open: no visits", "self"),
         ("gw", "ui", "the owner, pets and visits", "return")],
        width=900,
        fragments=[("alt", 4, 7, "[visits-service answers]", [(7, "[it fails or is slow]")])])
    parts["<!--SEQ_CHAT-->"] = seq(
        "Asking the assistant to add a pet: the chat goes through the gateway to genai-service, which sends it to the model with its tools; the model asks for addPetToOwner, genai-service calls customers-service, and the model writes the answer.",
        [("ui", "Chat box", "web app"), ("gw", "api-gateway", "route"), ("ai", "genai-service", "Spring AI"),
         ("llm", "OpenAI", "gpt-4o-mini"), ("cust", "customers-service", "owners and pets")],
        [("ui", "gw", "POST /api/genai/chatclient: “add a cat called Leo for owner 7”", "sync"),
         ("gw", "ai", "POST /chatclient", "sync"),
         ("ai", "llm", "the message, the last messages, the system prompt, four tools", "sync"),
         ("llm", "ai", "call addPetToOwner(7, Leo, cat)", "return"),
         ("ai", "cust", "POST /owners/7/pets", "sync"),
         ("cust", "ai", "the new pet", "return"),
         ("ai", "llm", "the tool's result", "sync"),
         ("llm", "ai", "the answer, in words", "return"),
         ("ai", "ui", "“Leo the cat is now registered to owner 7.”", "return")],
        width=1000)

    # three databases, each in its own service; the only link across them is an id with no constraint
    B = {"customers-service": (20, 40, 400, 330), "visits-service": (480, 40, 220, 200), "vets-service": (740, 40, 240, 330)}
    E = {"Owner": (110, 140), "Pet": (310, 140), "Pet type": (310, 300),
         "Visit": (590, 140), "Vet": (860, 140), "Specialty": (860, 300)}
    W, H = 140, 60
    SUB = {"Owner": "owners", "Pet": "pets", "Pet type": "types", "Visit": "visits", "Vet": "vets", "Specialty": "specialties"}

    def mark(px, py, ux, uy, kind):
        vx, vy = -uy, ux
        o = []
        def at(d): return px + ux * d, py + uy * d
        def bar(d):
            cx, cy = at(d)
            o.append(f'<line x1="{cx + vx * 7:.1f}" y1="{cy + vy * 7:.1f}" x2="{cx - vx * 7:.1f}" y2="{cy - vy * 7:.1f}" class="cf"/>')
        def circ(d):
            cx, cy = at(d)
            o.append(f'<circle cx="{cx:.1f}" cy="{cy:.1f}" r="4.5" class="cf-o"/>')
        def crow():
            cx, cy = at(12)
            for s in (-1, 0, 1):
                o.append(f'<line x1="{cx:.1f}" y1="{cy:.1f}" x2="{px + vx * 7 * s:.1f}" y2="{py + vy * 7 * s:.1f}" class="cf"/>')
        {"one": lambda: (bar(6), bar(11)), "zmany": lambda: (crow(), circ(19))}[kind]()
        return "".join(o)

    def rel(a, b, ka, kb, label, dy=-6):
        (ax, ay), (bx, by) = E[a], E[b]
        if ay == by:
            x1, y1, x2, y2 = ax + W / 2, ay, bx - W / 2, by
        else:
            x1, y1, x2, y2 = ax, ay + H / 2, bx, by - H / 2
        L = math.hypot(x2 - x1, y2 - y1); ux, uy = (x2 - x1) / L, (y2 - y1) / L
        return (f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" class="rel"/>' + mark(x1, y1, ux, uy, ka) + mark(x2, y2, -ux, -uy, kb)
                + f'<text x="{(x1 + x2) / 2 + (8 if ay != by else 0):.0f}" y="{(y1 + y2) / 2 + dy:.0f}" class="rel-t" '
                + ('text-anchor="start"' if ay != by else '') + f'>{escape(label)}</text>')

    d = ['<svg viewBox="0 0 1000 420" class="diagram erd" role="img" aria-label="Three databases: customers-service holds owners, pets and pet types; '
         'visits-service holds visits, each naming a pet by id with no constraint; vets-service holds vets and their specialties.">']
    for name, (x, y, w, h) in B.items():
        d.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="10" class="c4-boundary"/>')
        d.append(f'<text x="{x + 14}" y="{y + 22}" class="c4-bl" text-anchor="start">{escape(name)}</text>')
        d.append(f'<text x="{x + 14}" y="{y + 38}" class="c4-bk" text-anchor="start">its own database</text>')
    d.append(rel("Owner", "Pet", "one", "zmany", "owns"))
    d.append(rel("Pet", "Pet type", "zmany", "one", "is a"))
    d.append(rel("Vet", "Specialty", "zmany", "zmany", "has"))
    # the id that crosses databases: drawn dashed, with no notation, because nothing enforces it
    d.append('<line x1="520" y1="140" x2="380" y2="140" class="rel cross"/>')
    d.append('<text x="450" y="128" class="rel-t">pet_id</text>')
    d.append('<text x="590" y="200" class="rel-t warn">pet_id is an id only:</text><text x="590" y="214" class="rel-t warn">no key across databases</text>')
    for name, (cx, cy) in E.items():
        d.append(f'<rect x="{cx - W / 2}" y="{cy - H / 2}" width="{W}" height="{H}" rx="4" class="ent"/>')
        d.append(f'<line x1="{cx - W / 2}" y1="{cy - H / 2 + 24}" x2="{cx + W / 2}" y2="{cy - H / 2 + 24}" class="ent-rule"/>')
        d.append(f'<text x="{cx}" y="{cy - H / 2 + 17}" class="t">{escape(name)}</text>')
        d.append(f'<text x="{cx}" y="{cy - H / 2 + 44}" class="s">{SUB[name]}</text>')
    d.append('</svg>')
    parts["<!--ERD-->"] = "".join(d)

html = open(template).read().replace("<!--HEAD-->", head)
for k, v in parts.items():
    assert k in html, k
    html = html.replace(k, v)
open(out, "w").write(html)
print("ok", which, len(html))
