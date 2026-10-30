# Immich, read like an architect — 29 Oct 2026

Phase 0a of `../../diagrams-proposal.md` (§4.6): Immich explained the way an architect would, written
by Claude in a Claude Code session from Immich's code at the survey's pinned commit `cbf5d83`, every
claim marked by how far archdoc could check it. No model was called through archdoc. The user's
reaction is §4.7 of the proposal.

| File | What it is |
|---|---|
| `page.html` | The page as published — https://claude.ai/artifact/9ivYMcDjkrb7SD245AVKDD |
| `template.html` | The page before the concepts diagram is drawn into it |
| `concepts.py` | Draws the concepts diagram: the hand-made grouping, arrows counted from the foreign keys in Immich's `.archdoc/model.json` |

To draw the page again: `python3 -I concepts.py <immich>/.archdoc/model.json template.html page.html`.
