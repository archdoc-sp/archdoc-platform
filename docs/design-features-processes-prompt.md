# Design round: Features as processes — the brief

> The user's brief for the Claude Design round of 25 Nov 2026, as given in the session. The source is
> `local-version.md` §16.4 and §16.11. Drawn in `../design/Features as processes.dc.html`; what it decided,
> guessed and left open is in `../design/App Findings.md`, "Features as processes (25 Nov)".

**Round: Features as processes**

archdoc is changing what a feature is. Today a feature is a group of routes by their address, so the lists
read like services ("Background processing", "Health check"). From now on:

- A feature is one process, followed end to end: what starts it (a person, CI, a schedule), its steps across
  the parts, the data it writes and reads (tables, files), what it sets off in the background, what comes
  out, and how it fails. The list is exact and complete.
- A scenario is an example of a feature: one walk through it, with a person and a moment. A few, chosen,
  never all. Each names its feature.
- Supporting: entry points that aren't a process of the system's users (health checks, dev tools, seeding)
  are listed apart, not as features.
- One level only: small actions on the same thing are one feature ("Albums: create, share, add people,
  delete").

Please design, in Nav F, for the local app, the platform and the phone:

1. The Features list: processes, each with what starts it and what it ends in. The supporting entry points go
   apart, at the foot or in Reference (your call).
2. A feature's page:
   - what starts it;
   - its steps across the parts, with branches and failure paths;
   - the data in and out, and what it sets off in the background;
   - its parts on the map, and its example scenarios;
   - a "partial" state when the process starts somewhere archdoc didn't read, such as a CI workflow;
   - the ◇ marks and citations on what AI wrote.
3. Not the same story twice: a feature shows the whole process, every branch, standing still. A scenario plays
   one path through it. Make the difference obvious, and link them both ways.
4. The Scenarios list, framed as examples of the features, each naming its feature.

Replace the sample features with processes. For Immich, for example, "Uploading and processing a photo":

- it starts from the phone, the web or the command line;
- the file and its records are saved;
- in the background: metadata extraction, then thumbnails, then faces, video encoding, OCR and smart search;
- it ends with the photo in the timeline, searchable, its faces grouped;
- it fails on a duplicate.

The scenario "Uploading a photo" becomes one example of it.
