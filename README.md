# archdoc-platform

The hosted side of [archdoc](https://github.com/cruzambrociogl/archdoc): the API, the worker that
generates documentation for a repository, and the development environment for all three archdoc
repositories. Private and closed.

It is also **the source for the three**: the product's direction, the plan, cross-repository
decisions and everything confidential. Start with `WORKSPACE.md`.

**Status:** nothing built yet — `PROGRESS.md`.

## Setup

The three repositories live side by side in one folder. Clone this one, then:

```
scripts/workspace.sh        clones the engine and the website beside it
```

Work happens on `develop`; `main` advances only by pull request.
