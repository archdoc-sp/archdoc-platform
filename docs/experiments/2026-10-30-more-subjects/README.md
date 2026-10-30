# The target picture on two more subjects — 30 Oct 2026

Phase 0, "more testing", of `../../diagrams-proposal.md` (§4.14): the target picture made by hand for
two subjects unlike Immich, to test the goal's two ends: a program of 21 lines, and a system of eleven
containers that call each other.

| File | What it is |
|---|---|
| `small-script.html` | *small-script, explained*, as published — https://claude.ai/artifact/VcavvuEhjE5EkXevpN97oz |
| `petclinic.html` | *Petclinic Microservices, explained*, as published — https://claude.ai/artifact/GqeUAfZ9m2RB46BzXzCNU4 |
| `small-script-template.html`, `petclinic-template.html` | The pages with their generated parts as placeholders; everything else was written and drawn by hand |
| `shared-head.html` | The styles both pages share with the Immich page |
| `build_more.py` | Draws the sequences (with the Immich page's generator) and petclinic's data diagram, and fills the templates |

To draw the pages again, from this folder, with `../2026-10-30-immich-target/build.py` beside it:

```
python3 -I build_more.py ../2026-10-30-immich-target/build.py shared-head.html script small-script-template.html small-script.html
python3 -I build_more.py ../2026-10-30-immich-target/build.py shared-head.html petclinic petclinic-template.html petclinic.html
```

Subjects at the survey's revisions: `small-script` (the fixture of 9 Oct), spring-petclinic-microservices at `1d76b00`.
