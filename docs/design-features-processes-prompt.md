# Features as processes — the prompt

Written 2026-11-25 for the user to send in the Claude Design canvas that holds `Nav F - Sections`
(`design/README.md`). It draws `docs/local-version.md` §16.11: the redefinition of §16.4 — a feature is
one process end to end, a scenario an example of one — on the Features list, a feature's page and
Scenarios.

**Sent and drawn 25 Nov** — `design/Features as processes.dc.html`, `design/process-data.js`; what it
settled is in §16.11.

---

**Round: Features as processes**

archdoc is changing what a feature is. Today a feature is a group of routes by their address, so the
lists read like services ("Background processing", "Health check"). From now on:

- **A feature is one process, followed end to end**: what starts it (a person, CI, a schedule), its
  steps across the parts, the data it writes and reads (tables, files), what it sets off in the
  background, what comes out, and how it fails. The list is exact and complete.
- **A scenario is an example of a feature**: one walk through it, with a person and a moment. A few,
  chosen, never all. Each names its feature.
- **Supporting**: entry points that aren't a process of the system's users (health checks, dev tools,
  seeding) are listed apart, not as features.
- One level only: small actions on the same thing are one feature ("Albums: create, share, add people,
  delete").

Please design, in Nav F, in the local app and the platform, and on the phone:

1. **The Features list**: processes, each with what starts it and what it ends in; the supporting entry
   points apart (at its foot, or in Reference — your call).
2. **A feature's page**: what starts it; its steps across the parts with branches and failure paths; the
   data in and out; what it sets off in the background; its parts on the map; its example scenarios; a
   "partial" state when the process starts somewhere archdoc didn't read (for example a CI workflow); the
   ◇ marks and citations on what AI wrote.
3. **Not the same story twice**: a feature shows the whole process, every branch, still; a scenario plays
   one path through it. Make the difference obvious, and link them both ways.
4. **The Scenarios list** framed as examples of the features, each naming its feature.

Replace the sample features with processes. For Immich, for example, "Uploading and processing a
photo": starts from the phone, web or command line; the file and its records are saved; metadata
extraction, then thumbnails, then faces, video encoding, OCR and smart search run in the background; it
ends with the photo in the timeline, searchable, its faces grouped; it fails on a duplicate. The scenario
"Uploading a photo" becomes one example of it.
