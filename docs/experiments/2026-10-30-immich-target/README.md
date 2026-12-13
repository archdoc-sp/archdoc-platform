# Immich, explained — the target picture, 30 Oct 2026

Phase 0b of `../../diagrams-proposal.md` (§4.10, §4.12): the documentation archdoc should generate for
Immich, made by hand by Claude from Immich's code at the survey's pinned commit `cbf5d83` and archdoc's
`.archdoc/model.json` of 9 Oct. It is what the product is built towards, and the answer key for phase
0c. Two rounds, the same day: the first applied the user's feedback on phase 0a; the second, the user's
questions on the first (§4.11).

| File | What it is |
|---|---|
| `page.html` | Round two, as published — https://claude.ai/artifact/Xs1dQGRhe7qxkpe3KgTsdj (version 2) |
| `page-round1.html` | Round one, as published (version 1 of the same link) |
| `template.html` | Round two with its generated parts left as placeholders; the context, containers, dynamic and deployment diagrams, the lifecycle and the system in depth are drawn in it by hand |
| `systems.py` | Traces each system from the entry points chosen for it (§3.6 of the proposal), measures coverage, and writes `systems.json` |
| `areas.py` | Groups the server's 75 components into areas and counts the uses between them; writes `areas.json` |
| `build.py` | Draws the sequences, the component diagram, the entity diagram, the systems map and its coverage, and the API's groups, and fills the template |

To draw the page again, from this folder:

```
python3 -I systems.py <immich>/.archdoc/model.json systems.json
python3 -I areas.py <immich>/.archdoc/model.json areas.json
python3 -I build.py template.html systems.json page.html areas.json <immich>/open-api/immich-openapi-specs.json
```
