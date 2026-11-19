-- Accounts (platform-plan §8.3–§8.4, §8.7): people and their ways in, sessions, email links;
-- organisations, their people and roles, projects and their Guests, invites, the audit log; the
-- token ids a publish has spent; and a private repository's versions, which are its project's.
--
-- Every token archdoc hands out — a session, an email link, an invite — is kept as its SHA-256 only,
-- so a leaked table signs no one in.

-- +goose Up

-- A person. Their name, email and picture come from the first way in; nothing here is a password,
-- and no provider's token is kept.
CREATE TABLE users (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text NOT NULL,
    email      text NOT NULL,
    avatar_url text,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- A way in. One person, one account: a provider's account is the same identity whatever its login
-- or email becomes, because it is keyed on the provider's own numeric id (an email link's, on the
-- address itself, lower-cased).
CREATE TYPE way_in AS ENUM ('github', 'gitlab', 'bitbucket', 'email');

CREATE TABLE identities (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id        bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider       way_in NOT NULL,
    subject        text NOT NULL,
    login          text NOT NULL DEFAULT '',
    email          text NOT NULL DEFAULT '',
    email_verified boolean NOT NULL DEFAULT false,
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider, subject)
);

CREATE INDEX identities_user ON identities (user_id);
-- An address an account already has, for an email link and for "an account with this email exists".
CREATE INDEX identities_email ON identities (lower(email)) WHERE email_verified;

-- A session says who someone is, never what they may do: roles are read on every request.
-- 14 days without a request, or 30 in all, and it is over.
CREATE TABLE sessions (
    token_hash   bytea PRIMARY KEY CHECK (length(token_hash) = 32),
    user_id      bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL
);

CREATE INDEX sessions_user ON sessions (user_id);

-- A sign-in link: fifteen minutes, once.
CREATE TABLE email_links (
    token_hash bytea PRIMARY KEY CHECK (length(token_hash) = 32),
    email      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    used_at    timestamptz
);

CREATE INDEX email_links_address ON email_links (lower(email), created_at DESC);

-- Organisations hold projects. Signing up makes a personal one — "your personal space". data_key is
-- the organisation's key for its private models and sites, sealed by the master key; made with its
-- first private version, and gone with the organisation.
CREATE TABLE organisations (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text NOT NULL CHECK (name <> ''),
    slug       text NOT NULL,
    personal   boolean NOT NULL DEFAULT false,
    data_key   bytea,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Every address an organisation has had: a rename keeps the old one working, and no other
-- organisation can take it.
CREATE TABLE organisation_addresses (
    slug            text PRIMARY KEY CHECK (slug = lower(slug) AND slug <> ''),
    organisation_id bigint NOT NULL REFERENCES organisations (id) ON DELETE CASCADE
);

CREATE INDEX organisation_addresses_org ON organisation_addresses (organisation_id);

CREATE TYPE org_role AS ENUM ('owner', 'admin', 'member');

CREATE TABLE memberships (
    organisation_id bigint NOT NULL REFERENCES organisations (id) ON DELETE CASCADE,
    user_id         bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role            org_role NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (organisation_id, user_id)
);

CREATE INDEX memberships_user ON memberships (user_id);

-- A project documents one private repository, published from its own CI. It names the repository
-- (owner/name; Bitbucket's workspace/repository), and its first publish binds it to the repository's
-- id at the provider — numeric, or Bitbucket's UUID — which alone counts from then on. public_id is
-- what the workflow names: an address, not a secret.
CREATE TYPE repo_provider AS ENUM ('github', 'gitlab', 'bitbucket');

CREATE TABLE projects (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id       text NOT NULL UNIQUE,
    organisation_id bigint NOT NULL REFERENCES organisations (id) ON DELETE CASCADE,
    name            text NOT NULL CHECK (name <> ''),
    slug            text NOT NULL CHECK (slug = lower(slug) AND slug <> ''),
    provider        repo_provider NOT NULL,
    repo_owner      text NOT NULL,
    repo_name       text NOT NULL,
    repo_id         text,
    bound_at        timestamptz,
    created_by      bigint REFERENCES users (id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    -- Deleted: read-only for 30 days (§8.7), then gone with every version.
    deleted_at      timestamptz,
    deleted_by      bigint REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT projects_bound CHECK ((repo_id IS NULL) = (bound_at IS NULL))
);

CREATE UNIQUE INDEX projects_address ON projects (organisation_id, slug);
-- One repository is bound to one project at a time.
CREATE UNIQUE INDEX projects_repository ON projects (provider, repo_id) WHERE repo_id IS NOT NULL AND deleted_at IS NULL;

-- A Guest reads one project of an organisation, and nothing else of it.
CREATE TABLE guests (
    project_id bigint NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id    bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    invited_as text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, user_id)
);

CREATE INDEX guests_user ON guests (user_id);

-- An invite by email, from an Admin or an Owner: single-use, seven days, revocable. Its role is
-- never Owner; a Guest's names its project. The account that accepts may have another email.
CREATE TYPE invite_role AS ENUM ('admin', 'member', 'guest');

CREATE TABLE invites (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    organisation_id bigint NOT NULL REFERENCES organisations (id) ON DELETE CASCADE,
    email           text NOT NULL,
    role            invite_role NOT NULL,
    project_id      bigint REFERENCES projects (id) ON DELETE CASCADE,
    token_hash      bytea NOT NULL UNIQUE CHECK (length(token_hash) = 32),
    invited_by      bigint REFERENCES users (id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    sent_at         timestamptz NOT NULL DEFAULT now(),
    expires_at      timestamptz NOT NULL,
    accepted_by     bigint REFERENCES users (id) ON DELETE SET NULL,
    accepted_at     timestamptz,
    revoked_at      timestamptz,
    CONSTRAINT invites_guest CHECK ((role = 'guest') = (project_id IS NOT NULL))
);

CREATE INDEX invites_organisation ON invites (organisation_id, created_at DESC);

-- Who invited, removed, changed a role, bound a repository, published, deleted — and when. The
-- actor's name is kept as it was, so the log still reads after they leave. Kept 12 months (§8.7).
CREATE TABLE audit (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    organisation_id bigint NOT NULL REFERENCES organisations (id) ON DELETE CASCADE,
    actor_id        bigint REFERENCES users (id) ON DELETE SET NULL,
    actor_name      text NOT NULL,
    kind            text NOT NULL CHECK (kind IN ('people', 'projects', 'versions', 'organisation')),
    action          text NOT NULL,
    detail          text NOT NULL DEFAULT '',
    at              timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX audit_organisation ON audit (organisation_id, id DESC);

-- The ids of the OIDC tokens a publish has spent, each until its token would have expired: a token
-- is taken once (§8.5).
CREATE TABLE seen_tokens (
    issuer     text NOT NULL,
    token_id   text NOT NULL,
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (issuer, token_id)
);

-- A private repository's versions are its project's: the repository row of a private project, and
-- its runs. A public repository belongs to no one.
ALTER TABLE repositories ADD COLUMN project_id bigint UNIQUE REFERENCES projects (id) ON DELETE CASCADE;
ALTER TABLE repositories ADD CONSTRAINT repositories_owned CHECK ((visibility = 'private') = (project_id IS NOT NULL));

-- +goose Down
ALTER TABLE repositories DROP CONSTRAINT repositories_owned;
ALTER TABLE repositories DROP COLUMN project_id;
DROP TABLE seen_tokens;
DROP TABLE audit;
DROP TABLE invites;
DROP TYPE invite_role;
DROP TABLE guests;
DROP TABLE projects;
DROP TYPE repo_provider;
DROP TABLE memberships;
DROP TYPE org_role;
DROP TABLE organisation_addresses;
DROP TABLE organisations;
DROP TABLE email_links;
DROP TABLE sessions;
DROP TABLE identities;
DROP TYPE way_in;
DROP TABLE users;
