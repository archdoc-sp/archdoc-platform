"""Phase 0c: archdoc's interpretation, asked of a model and checked against the facts.

  run.py --dry-run                     what would be sent, and what it should cost; sends nothing
  run.py --subject immich --model haiku --mode facts --runs 2 --cap 3

Modes: facts — the digest only (what archdoc sends today: structure and summaries); code — the
digest, plus two read-only tools over the repository, with a limit on how many times they are used.
"""
import argparse
import fnmatch
import json
import os
import re
import sys
import time

from checks import check, problems

HERE = os.path.dirname(os.path.abspath(__file__))
SUBJECTS = "/Users/cruz/Documents/University/SP2/subjects"
# The two cheaper tiers, side by side: which is enough is what phase 0c measures. $/M; cache writes at the
# 1h rate (twice the input price), cache reads at a tenth of it.
MODELS = {
    "sonnet": {"id": "claude-sonnet-5-5", "effort": "medium", "fallbacks": True,
               "price": {"in": 2.00, "out": 10.00, "cache_write": 4.00, "cache_read": 0.20}},
    "haiku": {"id": "claude-haiku-5-5", "effort": "medium", "fallbacks": False,  # no server-side fallback for Haiku
              "price": {"in": 0.10, "out": 0.50, "cache_write": 0.20, "cache_read": 0.01}},
}
TOOL_LIMIT = {"immich": 40, "spring-petclinic-microservices": 20, "small-script": 4}
# what an answer should cost to write, guessed for the estimate: thinking at high effort plus the JSON
OUT_GUESS = {"immich": 25000, "spring-petclinic-microservices": 10000, "small-script": 4000}

INSTRUCTIONS = """You are writing the architecture explanation of a software repository for a developer who uses AI to \
write code and can no longer keep up with what it built. They have some technical skill; what they lack is time. \
Explain the system the way a software architect would explain it to a colleague: its shape, the systems it is made \
of by purpose, its concepts, how it behaves, and what deserves attention.

You are given archdoc's facts about the repository below. Each fact has an id in square brackets. archdoc extracted \
them from the code and configuration; every one is proven at a line. Your answer is interpretation over those facts, \
and it is checked mechanically against them, so:

- Cite facts by their exact id (for example "route:immich-server POST /api/assets" or "table:asset").
- systems: the parts of the program that exist for one purpose, each with the entry points (exact entry ids) that \
serve it. Systems may overlap. Aim to put every entry point in at least one system.
- concepts: group every table into named concepts. Each table goes in exactly one concept; use exact table names.
- areas: choose the container with the most components and group all of its components (exact component ids) into \
6 to 12 named areas, each component in exactly one area.
- scenarios: choose up to 3 key scenarios from the flows whose steps are listed in full. Tell each in 4 to 8 steps \
in plain words. Each step covers a range of the flow's step numbers; the ranges run in order, without gaps or overlap, \
from step 1 to the last step.
- review: 3 to 8 points an architect would raise. Mark a point "proven" when the facts establish it and "question" \
when the facts cannot settle it. Cite what each point rests on.
- thesis: two to four sentences on what the system is, citing the facts that show it.

Write plainly. Leave out what the facts do not support rather than guessing."""

CODE_NOTE = """

You can also read the repository's code with two tools, read_file and search, up to {limit} times in total. Use them \
where the facts leave the purpose or behaviour of something unclear. Besides fact ids, you may cite code as \
"path:line" or "path:start-end", with the path relative to the repository root; those citations are checked too."""

STR = {"type": "string"}
ARR = {"type": "array", "items": STR}
SCHEMA = {
    "type": "object", "additionalProperties": False,
    "required": ["thesis", "systems", "concepts", "areas", "scenarios", "review"],
    "properties": {
        "thesis": {"type": "object", "additionalProperties": False, "required": ["text", "cites"],
                   "properties": {"text": STR, "cites": ARR}},
        "systems": {"type": "array", "items": {"type": "object", "additionalProperties": False,
                    "required": ["name", "purpose", "entry_points"],
                    "properties": {"name": STR, "purpose": STR, "entry_points": ARR}}},
        "concepts": {"type": "array", "items": {"type": "object", "additionalProperties": False,
                     "required": ["name", "tables"], "properties": {"name": STR, "tables": ARR}}},
        "areas": {"type": "object", "additionalProperties": False, "required": ["container", "groups"],
                  "properties": {"container": STR, "groups": {"type": "array", "items": {
                      "type": "object", "additionalProperties": False, "required": ["name", "components"],
                      "properties": {"name": STR, "components": ARR}}}}},
        "scenarios": {"type": "array", "items": {"type": "object", "additionalProperties": False,
                      "required": ["title", "flow", "steps"],
                      "properties": {"title": STR, "flow": STR, "steps": {"type": "array", "items": {
                          "type": "object", "additionalProperties": False, "required": ["text", "from", "to"],
                          "properties": {"text": STR, "from": {"type": "integer"}, "to": {"type": "integer"}}}}}}},
        "review": {"type": "array", "items": {"type": "object", "additionalProperties": False,
                   "required": ["text", "kind", "cites"],
                   "properties": {"text": STR, "kind": {"type": "string", "enum": ["proven", "question"]}, "cites": ARR}}},
    },
}

TOOLS = [
    {"name": "read_file", "strict": True,
     "description": "Read lines of a file in the repository. At most 200 lines per call.",
     "input_schema": {"type": "object", "additionalProperties": False, "required": ["path", "start", "end"],
                      "properties": {"path": {"type": "string", "description": "relative to the repository root"},
                                     "start": {"type": "integer"}, "end": {"type": "integer"}}}},
    {"name": "search", "strict": True,
     "description": "Search the repository's files for a regular expression. Returns up to 30 matches as path:line: text.",
     "input_schema": {"type": "object", "additionalProperties": False, "required": ["pattern", "glob"],
                      "properties": {"pattern": {"type": "string"},
                                     "glob": {"type": "string", "description": "file name pattern, such as *.ts; * for all"}}}},
]
SKIP = {".git", "node_modules", ".archdoc", "docs", "dist", "build", ".dart_tool", "target"}


def tool(repo, name, args):
    root = os.path.realpath(repo)
    if name == "read_file":
        p = os.path.realpath(os.path.join(root, args["path"]))
        if not p.startswith(root + os.sep) or not os.path.isfile(p):
            return f"no such file: {args['path']}"
        with open(p, errors="replace") as fh:
            lines = fh.readlines()
        start = max(1, args["start"]); end = min(len(lines), args["end"], start + 199)
        return "".join(f"{i}: {lines[i - 1]}" for i in range(start, end + 1)) or "(no lines in that range)"
    rx, hits = re.compile(args["pattern"]), []
    for dirpath, dirs, files in os.walk(root):
        dirs[:] = sorted(d for d in dirs if d not in SKIP)
        for f in sorted(files):
            if not fnmatch.fnmatch(f, args["glob"] or "*"):
                continue
            path = os.path.join(dirpath, f)
            try:
                with open(path, errors="replace") as fh:
                    for i, line in enumerate(fh, 1):
                        if rx.search(line):
                            hits.append(f"{os.path.relpath(path, root)}:{i}: {line.strip()[:160]}")
                            if len(hits) == 30:
                                return "\n".join(hits)
            except OSError:
                continue
    return "\n".join(hits) or "no matches"


def cost(u, price):
    return (u["input_tokens"] * price["in"] + u["output_tokens"] * price["out"] +
            u["cache_creation_input_tokens"] * price["cache_write"] + u["cache_read_input_tokens"] * price["cache_read"]) / 1e6


def ask(subject, mode, n, spent, cap, which):
    M = MODELS[which]
    import anthropic
    client = anthropic.Anthropic()
    digest = open(os.path.join(HERE, f"digest-{subject}.txt")).read()
    ids = json.load(open(os.path.join(HERE, f"ids-{subject}.json")))
    repo = os.path.join(SUBJECTS, subject)
    system = [{"type": "text", "text": INSTRUCTIONS + (CODE_NOTE.format(limit=TOOL_LIMIT[subject]) if mode == "code" else "")},
              {"type": "text", "text": digest, "cache_control": {"type": "ephemeral", "ttl": "1h"}}]
    messages = [{"role": "user", "content": "Write the explanation."}]
    usage = {"input_tokens": 0, "output_tokens": 0, "cache_creation_input_tokens": 0, "cache_read_input_tokens": 0}
    log, calls, repaired, served, answer, result = [], 0, None, set(), None, None

    def call():
        args = dict(model=M["id"], max_tokens=64000, system=system, messages=messages,
                    output_config={"effort": M["effort"], "format": {"type": "json_schema", "schema": SCHEMA}})
        if mode == "code":
            args["tools"] = TOOLS
        if M["fallbacks"]:  # a refusal is re-served by the model the API picks, and recorded in served_by
            stream = client.beta.messages.stream(**args, betas=["server-side-fallback-2026-07-01"], fallbacks="default")
        else:
            stream = client.messages.stream(**args)
        with stream as st:
            msg = st.get_final_message()
        for k in usage:
            usage[k] += getattr(msg.usage, k, 0) or 0
        served.add(msg.model)
        return msg

    while True:
        if spent + cost(usage, M["price"]) > cap:
            raise SystemExit(f"stopped: the cap of ${cap:.2f} would be passed")
        msg = call()
        messages.append({"role": "assistant", "content": msg.content})
        if msg.stop_reason == "refusal":
            log.append({"refusal": str(msg.stop_details)})
            break
        if msg.stop_reason == "tool_use":
            results = []
            for b in msg.content:
                if b.type == "tool_use":
                    calls += 1
                    out = tool(repo, b.name, b.input) if calls <= TOOL_LIMIT[subject] else \
                        "The limit on reading is reached. Write the explanation now from what you have."
                    log.append({"tool": b.name, "input": b.input, "chars": len(out)})
                    results.append({"type": "tool_result", "tool_use_id": b.id, "content": out})
            messages.append({"role": "user", "content": results})
            continue
        text = next((b.text for b in msg.content if b.type == "text"), "")
        try:
            answer = json.loads(text)
        except json.JSONDecodeError as e:
            log.append({"invalid_json": str(e), "stop_reason": msg.stop_reason})
            break
        result = check(answer, ids, repo if mode == "code" else None)
        if result["all_ok"] or repaired is not None:
            if repaired is not None:
                repaired = result["all_ok"]
            break
        repaired = False  # one repair round: the failures, as the checker found them
        log.append({"first_check": result, "problems": problems(result)})
        messages.append({"role": "user", "content": "archdoc's checks found these problems. Correct them and give the "
                         "whole explanation again:\n- " + "\n- ".join(problems(result))})
    return {"subject": subject, "mode": mode, "run": n, "model": M["id"], "effort": M["effort"], "served_by": sorted(served),
            "usage": usage, "cost": round(cost(usage, M["price"]), 4), "tool_calls": calls, "repaired": repaired,
            "answer": answer, "checks": result, "log": log}


def dry_run(runs=2, subjects=("immich", "spring-petclinic-microservices")):
    total = 0.0
    for which, M in MODELS.items():
        p = M["price"]
        for s in subjects:
            d = open(os.path.join(HERE, f"digest-{s}.txt")).read()
            tin = int((len(d) + len(INSTRUCTIONS)) / 3.6)
            out = OUT_GUESS[s] * 0.6  # medium effort thinks less than the guess, made for high
            c = (tin * p["cache_write"] + (runs - 1) * tin * p["cache_read"] + runs * out * p["out"]) / 1e6
            total += c
            print(f"{M['id']:18} {s:32} digest ~{tin:>6} tokens, facts x{runs}: ~${c:.3f}")
    print(f"\nestimated total ~${total:.2f}; a failed check adds one repair round to that run")


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--subject")
    ap.add_argument("--mode", choices=["facts", "code"], default="facts")
    ap.add_argument("--runs", type=int, default=1)
    ap.add_argument("--first", type=int, default=1, help="the number of the first run, to add runs to earlier ones")
    ap.add_argument("--model", choices=list(MODELS), default="haiku")
    ap.add_argument("--cap", type=float, default=3.0, help="stop before total spending passes this, in dollars")
    a = ap.parse_args()
    if a.dry_run:
        dry_run()
        sys.exit()
    os.makedirs(os.path.join(HERE, "results"), exist_ok=True)
    ledger = os.path.join(HERE, "results", "spent.json")
    spent = json.load(open(ledger))["spent"] if os.path.exists(ledger) else 0.0
    for n in range(a.first, a.first + a.runs):
        t = time.time()
        r = ask(a.subject, a.mode, n, spent, a.cap, a.model)
        r["seconds"] = round(time.time() - t)
        spent += r["cost"]
        json.dump({"spent": spent}, open(ledger, "w"))
        json.dump(r, open(os.path.join(HERE, "results", f"{a.subject}-{a.model}-{a.mode}-{n}.json"), "w"), indent=1, default=str)
        print(f"{a.subject} {a.model} {a.mode} run {n}: ${r['cost']:.3f}, {r['seconds']}s, checks "
              f"{'pass' if r['checks'] and r['checks']['all_ok'] else 'FAIL'}, repaired {r['repaired']}, "
              f"served by {r['served_by']}; total so far ${spent:.2f}")
