# archdoc-platform

The hosted side of [archdoc](https://github.com/cruzambrociogl/archdoc): the API, the worker that
generates documentation for a repository, the hosted app, and the development environment for all
three archdoc repositories.

**Status:** nothing built yet. The plan is `docs/platform-plan.md` in the engine repository — the
stack (§1), the repositories (§2), and this repository's layout and development environment (step 4).

## Repositories

Cloned as siblings in one folder that holds nothing else:

```
archdoc-workspace/
  archdoc/            the engine — CLI, public library API, the shared app
  archdoc-platform/   this repository
  archdoc-website/    the static site at the root domain
```

Work happens on `develop`; `main` advances only by pull request.
