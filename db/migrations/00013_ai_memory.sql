-- The platform writes all three (docs/local-version.md §15.4): descriptions and what each part does,
-- besides the whole system. What its AI answered for a repository is remembered between versions, so a
-- later one asks only about what changed — the engine's Memory, kept here instead of in .archdoc/.

-- +goose Up

-- One per repository. A public repository's memory is plain; a private project's is sealed with its
-- organisation's key, like everything of a private project — it is written about the private code.
-- Bytes, not jsonb: the engine's memory is opaque here, and its keys hold characters jsonb refuses.
CREATE TABLE ai_memory (
    repository_id bigint PRIMARY KEY REFERENCES repositories (id) ON DELETE CASCADE,
    memory        bytea,
    sealed_memory bytea,
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CHECK ((memory IS NULL) <> (sealed_memory IS NULL))
);

-- +goose Down
DROP TABLE ai_memory;
