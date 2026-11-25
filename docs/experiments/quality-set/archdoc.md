Draft — correct it, then change this line to "Checked".

# archdoc (the engine and the local app)

## Features

### Documenting a repository
- **Starts with**: a person running `archdoc .`, or adding a project in the app
- **Ends with**: the docs in `docs/architecture/` and `.archdoc/`; the app open on it
- **Fails when**: nothing archdoc can read is found

### Keeping up with the code
- **Starts with**: a new commit; the *behind* strip; a person clicking *Update*
- **Ends with**: a new version; Changes shows what moved

### Enhance with AI
- **Starts with**: a person clicking the button and confirming the cost — online with a key, or a local model
- **Ends with**: the AI's text marked ◇; the run in *What was sent to AI*
- **Fails when**: no key or no model; the model fails or is stopped

### Asking about the code
- **Starts with**: a person typing a question, and follow-ups
- **Ends with**: an answer that cites the code

### Correcting what archdoc got wrong
- **Starts with**: a person editing a name, a description or a grouping
- **Ends with**: the correction in `rules.yaml`, kept on every regeneration

### Checking the docs in CI
- **Starts with**: `archdoc status` in a pipeline
- **Ends with**: pass or fail — the docs match the code or not

### Comparing two commits
- **Starts with**: `archdoc diff`, or the Changes page
- **Ends with**: what changed in the architecture

### Sharing with the team
- **Starts with**: *Share with your team*
- **Ends with**: the project set up on the platform

### Several repositories as one system
- **Starts with**: opening a folder of repositories
- **Ends with**: the links between them, cited at both ends

### Downloading the PDF
- **Starts with**: Documentation › Download
- **Ends with**: the whole arc42 document, with the team's own chapters

### An AI agent asking archdoc
- **Starts with**: an agent through the MCP server, registered once
- **Ends with**: the facts it asked for

## Scenarios

1. **A new developer meets a repository** — Documenting a repository. She runs `archdoc .` on code she
   has never seen, reads Home, then opens a feature.
2. **A teammate's change lands** — Keeping up with the code. The app says it is behind; she clicks
   Update and sees the moved route in Changes.
3. **Enhancing without a key** — Enhance with AI. Someone with no API key picks gpt-oss on their own
   machine and gets the explanation, free.
4. **The docs fall behind in CI** — Checking the docs in CI. A pull request changes the architecture,
   the check fails, and says what to run.

## Not a feature

- `archdoc version`, `archdoc help`
