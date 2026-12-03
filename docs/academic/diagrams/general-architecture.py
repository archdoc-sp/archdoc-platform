"""Draws archdoc's general architecture (engine + platform) as one SVG, zone layout, by hand.

usage: python3 -I gen.py <icons dir> <fonts dir> <out dir>

Every fact was checked against the code: compose.yaml, .devcontainer/, deploy/proxy/allowed,
cmd/api, cmd/worker, internal/accounts, internal/publish, ci/publish.sh, internal/semantic.
"""
import base64
import html
import os
import re
import sys

ICONS, FONTS, OUT = sys.argv[1], sys.argv[2], sys.argv[3]
W, H = 1600, 790

# The app's tokens (design/, web/app/src/ui/kinds.ts): kind is hue — fill tint, stroke, a 3px cap.
INK, MU, FA, LN, LN2 = "#15201E", "#46514F", "#7E8886", "#C8CFCD", "#E3E6E5"
STYLE = {
    "container": ("#EDF2F6", "#3F5B72", "#2C4658"),
    "store": ("#D7ECE8", "#1E6B66", "#0E4643"),
    "external": ("#EFEEF7", "#5D5580", "#4A4468"),
    "person": ("#F1F4EE", "#4A6B3F", "#33502A"),
}
LINE = "#6B7775"

BRAND = {  # Simple Icons' own colours
    "go": "#00ADD8", "react": "#58C4DC", "postgresql": "#4169E1", "github": "#181717",
    "gitlab": "#FC6D26", "bitbucket": "#0052CC", "githubactions": "#2088FF", "docker": "#2496ED",
    "claude": "#D97757", "ollama": "#000000", "vite": "#646CFF", "sqlite": "#003B57",
    "openai": "#412991", "googlegemini": "#8E75B2",
}

# The app's own kind icons (16-unit grid, 1.4 stroke), and three more in the same hand.
GLYPH = {
    "person": "M8 7a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5z M3 14c0-3 2.2-5 5-5s5 2 5 5",
    "container": "M2 3h12v10H2z M2 6h12",
    "proxy": "M2 3h12v10H2z M2 6h12 M5 9.5h6 M9 8l2 1.5-2 1.5",
    "datastore": "M3 4c0-1.1 2.2-2 5-2s5 .9 5 2v8c0 1.1-2.2 2-5 2s-5-.9-5-2z M3 4c0 1.1 2.2 2 5 2s5-.9 5-2",
    "external": "M8 2a6 6 0 1 0 0 12A6 6 0 0 0 8 2z M2 8h12 M8 2c2 2 2 10 0 12 M8 2c-2 2-2 10 0 12",
    "mail": "M2 4h12v8H2z M2 4.5l6 4.5 6-4.5",
    "laptop": "M3 3.5h10v7H3z M1.5 12.5h13",
    "lock": "M4 7.5h8v6H4z M5.5 7.5V5.5a2.5 2.5 0 0 1 5 0v2",
    "binary": "M2 3h12v10H2z M5 7l2 1.5L5 10 M8.5 10.5h3",
}


def logo_path(slug):
    with open(os.path.join(ICONS, slug + ".svg"), encoding="utf-8") as f:
        m = re.search(r'<path d="([^"]+)"', f.read())
    return m.group(1)


def font(name, family, weight, style="normal"):
    with open(os.path.join(FONTS, name), "rb") as f:
        data = base64.b64encode(f.read()).decode()
    return (f"@font-face{{font-family:'{family}';font-weight:{weight};font-style:{style};"
            f"src:url(data:font/woff2;base64,{data}) format('woff2');}}")


e = html.escape
out = []


def text(x, y, s, size=12, weight=400, fill=INK, fam="Public Sans", anchor="start", extra=""):
    out.append(f'<text x="{x}" y="{y}" font-family="{fam}" font-size="{size}" font-weight="{weight}" '
               f'fill="{fill}" text-anchor="{anchor}"{extra}>{e(s)}</text>')


def glyph(name, x, y, size=16, color=MU):
    k = size / 16
    out.append(f'<path d="{GLYPH[name]}" transform="translate({x} {y}) scale({k})" fill="none" '
               f'stroke="{color}" stroke-width="{1.4 / k:.2f}" stroke-linecap="round" stroke-linejoin="round"/>')


def logo(slug, x, y, size=18):
    k = size / 24
    out.append(f'<path d="{logo_path(slug)}" transform="translate({x} {y}) scale({k})" fill="{BRAND[slug]}"/>')


def zone(x, y, w, h, label, icon=None, logos=(), note=None, fill="#F7F9F8", stroke="#B9C2BF", dash="6 4"):
    out.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="8" fill="{fill}" stroke="{stroke}" '
               f'stroke-width="1.2" stroke-dasharray="{dash}"/>')
    cx = x + 14
    if icon:
        glyph(icon, cx, y + 11, 16, MU)
        cx += 22
    for s in logos:
        logo(s, cx, y + 9, 19)
        cx += 25
    text(cx, y + 24, label, 13, 600, MU)
    if note:
        text(x + w - 14, y + 24, note, 11, 400, FA, "JetBrains Mono", "end")


def box(x, y, name, tech, host, style="container", logos=(), icon=None, w=232, h=76, tag=None, dashed=False):
    fill, stroke, ink = STYLE[style]
    d = ' stroke-dasharray="5 3"' if (dashed or style == "external") else ""
    out.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="4" fill="{fill}" stroke="{stroke}" '
               f'stroke-width="1.2"{d}/>')
    out.append(f'<rect x="{x}" y="{y}" width="{w}" height="3" fill="{stroke}"/>')
    cx = x + 14
    if icon:
        glyph(icon, cx, y + 13, 17, stroke)
        cx += 24
    for s in logos:
        logo(s, cx, y + 12, 19)
        cx += 25
    text(cx + 1, y + 28, name, 15, 600, ink)
    if tag:
        tw = len(tag) * 6.4 + 14
        out.append(f'<rect x="{x + w - tw - 10}" y="{y + 13}" width="{tw}" height="18" rx="9" fill="#FFFFFF" '
                   f'stroke="{stroke}" stroke-width="1"/>')
        text(x + w - tw / 2 - 10, y + 26, tag, 10.5, 500, ink, "Public Sans", "middle")
    text(x + 14, y + 49, tech, 12.5, 400, MU)
    if host:
        text(x + 14, y + 66, host, 11, 400, "#5A6664", "JetBrains Mono")
    return (x, y, w, h)


def person(x, y, name, note, w=210, h=56):
    fill, stroke, ink = STYLE["person"]
    out.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="28" fill="{fill}" stroke="{stroke}" stroke-width="1.2"/>')
    glyph("person", x + 18, y + 12, 18, stroke)
    text(x + 46, y + 25, name, 15, 600, ink)
    text(x + 46, y + 42, note, 12, 400, MU)


def arrow(points, dashed=False):
    d = "M" + " L".join(f"{px},{py}" for px, py in points)
    s = ' stroke-dasharray="6 4"' if dashed else ""
    out.append(f'<path d="{d}" fill="none" stroke="{LINE}" stroke-width="1.4" stroke-linejoin="round"{s} marker-end="url(#a)"/>')


def chip(cx, cy, s, strong=False):
    w = len(s) * 6.7 + 16
    out.append(f'<rect x="{cx - w / 2:.1f}" y="{cy - 10}" width="{w:.1f}" height="20" rx="10" fill="#FFFFFF" '
               f'stroke="{LN}" stroke-width="1"/>')
    text(cx, cy + 4, s, 11, 500 if strong else 400, INK, "JetBrains Mono", "middle")


# ── Zones ────────────────────────────────────────────────────────────────────────────────────────
zone(24, 116, 330, 464, "En tu máquina", icon="laptop")
zone(44, 150, 290, 250, "archdoc · un solo binario", icon="binary", fill="#FFFFFF", stroke="#C8CFCD", dash="3 3")
zone(430, 116, 680, 510, "Plataforma · Docker", logos=("docker",), note="compose.yaml · Dev Container")
zone(444, 296, 636, 262, "Sin salida a internet", icon="lock", fill="#EEF2F1", stroke="#9AA6A3")
text(626, 320, "red services · internal: true", 11, 400, FA, "JetBrains Mono")

# ── People ───────────────────────────────────────────────────────────────────────────────────────
person(84, 24, "Desarrollador", "terminal y navegador")
person(467, 24, "Usuario", "navegador")

# ── Your machine ─────────────────────────────────────────────────────────────────────────────────
box(61, 182, "archdoc serve", "app web local · Go + React", "127.0.0.1:7474", logos=("go", "react"), w=256)
box(61, 302, "archdoc (CLI)", "el motor · tree-sitter · Graphviz · SQLite", "docs/architecture · .archdoc/", logos=("go",), w=256)
box(61, 486, "Modelo local", "Ollama · LM Studio · vLLM", "localhost:11434/v1", style="external", logos=("ollama",), w=256,
    tag="opcional")

# ── The platform ─────────────────────────────────────────────────────────────────────────────────
box(456, 186, "platform-web", "React + TanStack · Vite", "127.0.0.1:5173", logos=("react", "vite"))
box(800, 186, "api", "cuentas · ejecuciones · publish", "workspace:8080", logos=("go",))
box(456, 336, "worker", "Go · River · el motor archdoc", "sin puertos · sale por el proxy", logos=("go",))
box(800, 336, "postgres", "PostgreSQL 18 · datos y cola River", "postgres:5432", style="store", logos=("postgresql",))
box(800, 452, "seaweedfs", "SeaweedFS · S3 · sitios generados", "seaweedfs:8333 · /sites", style="store",
    icon="datastore")
# On both networks: drawn across the closed one's border.
box(456, 520, "proxy", "tinyproxy · la única salida", "proxy:8888", icon="proxy")

# ── Outside ──────────────────────────────────────────────────────────────────────────────────────
box(1290, 186, "CI del cliente", "el motor archdoc · generate", "POST /api/publish · record", style="external",
    logos=("githubactions", "gitlab", "bitbucket"), w=286)
box(1290, 296, "Correo", "hoy Mailpit, en Compose", "mailpit:1025 · web :8025", style="external", icon="mail",
    tag="temporal", w=286)
# Public repositories from all three hosts, sign-in with each, and their CI's OIDC keys.
box(1290, 500, "Git", "repos públicos · OAuth · llaves OIDC", "github.com · gitlab.com · bitbucket.org",
    style="external", logos=("github", "gitlab", "bitbucket"), w=286)
# Any provider, with the key of whoever uses it. DeepSeek and xAI have no Simple Icons mark: by name.
box(456, 666, "IA en la nube", "Claude · OpenAI · Gemini · DeepSeek · xAI", "api.anthropic.com · api.openai.com · …",
    style="external", logos=("claude", "openai", "googlegemini"), tag="opcional", w=300)

# ── Arrows: drawn first would sit under the boxes; drawn here, chips sit on top of them ─────────
arrow([(189, 80), (189, 150)])
chip(189, 98, "terminal · :7474")
arrow([(640, 80), (640, 186)])
chip(640, 98, "HTTP :5173")

arrow([(688, 224), (800, 224)])
chip(744, 224, "HTTP :8080", True)

# The api: its database, its files, its mail, the outside.
arrow([(916, 262), (916, 336)])
chip(916, 279, "TCP :5432")
arrow([(1032, 250), (1056, 250), (1056, 490), (1032, 490)])
chip(1056, 432, "S3 :8333")
arrow([(1032, 226), (1170, 226), (1170, 334), (1290, 334)])
chip(1230, 334, "SMTP :1025")
arrow([(1170, 334), (1170, 518), (1290, 518)])
chip(1230, 518, "HTTPS :443")
arrow([(1290, 204), (1032, 204)])
chip(1182, 204, "HTTPS + token OIDC", True)

# The worker: the queue and its data, its files, its one way out.
arrow([(688, 368), (800, 368)])
chip(744, 368, "TCP :5432")
arrow([(688, 396), (744, 396), (744, 490), (800, 490)])
chip(744, 448, "S3 :8333")
arrow([(572, 412), (572, 520)])
chip(572, 466, "CONNECT :8888", True)
arrow([(688, 560), (1290, 560)])
chip(1196, 560, "HTTPS :443")
arrow([(572, 596), (572, 666)])
chip(572, 631, "HTTPS :443")

# The CLI, asking a model when someone chooses to.
arrow([(189, 378), (189, 486)], dashed=True)
chip(189, 440, "HTTP :11434")
arrow([(317, 340), (380, 340), (380, 704), (456, 704)], dashed=True)
chip(380, 600, "HTTPS :443")

# ── Key ──────────────────────────────────────────────────────────────────────────────────────────
kx, ky = 24, 626
text(kx, ky, "archdoc · arquitectura general · entorno de desarrollo", 12, 600, MU)
items = [("container", "app o servicio"), ("store", "datos"), ("external", "fuera de archdoc")]
x = kx
for st, label in items:
    fill, stroke, _ = STYLE[st]
    d = ' stroke-dasharray="3 2"' if st == "external" else ""
    out.append(f'<rect x="{x}" y="{ky + 14}" width="20" height="13" rx="2" fill="{fill}" stroke="{stroke}"{d}/>')
    text(x + 26, ky + 25, label, 11.5, 400, MU)
    x += 26 + len(label) * 6.2 + 18
y2 = ky + 50
out.append(f'<path d="M{kx},{y2} h26" stroke="{LINE}" stroke-width="1.4" marker-end="url(#a)"/>')
text(kx + 34, y2 + 4, "llama o usa", 11.5, 400, MU)
out.append(f'<path d="M{kx + 120},{y2} h26" stroke="{LINE}" stroke-width="1.4" stroke-dasharray="6 4" marker-end="url(#a)"/>')
text(kx + 154, y2 + 4, "opcional", 11.5, 400, MU)
chip(kx + 262, y2, "TCP :5432")
text(kx, y2 + 30, "protocolo y puerto en cada flecha; host:puerto en cada caja", 11, 400, FA)

fonts = "".join([
    font("PublicSans-400.woff2", "Public Sans", 400), font("PublicSans-500.woff2", "Public Sans", 500),
    font("PublicSans-600.woff2", "Public Sans", 600), font("JetBrainsMono-400.woff2", "JetBrains Mono", 400),
    font("JetBrainsMono-500.woff2", "JetBrains Mono", 500),
])
svg = (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" width="{W}" height="{H}">\n'
       f'<style>{fonts}</style>\n'
       f'<defs><marker id="a" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" '
       f'orient="auto-start-reverse"><path d="M0,1 L9,5 L0,9 z" fill="{LINE}"/></marker></defs>\n'
       f'<rect width="{W}" height="{H}" fill="#FFFFFF"/>\n' + "\n".join(out) + "\n</svg>\n")

with open(os.path.join(OUT, "general-architecture.svg"), "w", encoding="utf-8") as f:
    f.write(svg)
with open(os.path.join(OUT, "general-architecture.html"), "w", encoding="utf-8") as f:
    f.write("<!doctype html><meta charset=utf-8><title>Arquitectura general</title>"
            f"<style>@page{{size:{W}px {H}px;margin:0}}html,body{{margin:0;background:#fff}}svg{{display:block}}</style>"
            + svg)
print("ok")
