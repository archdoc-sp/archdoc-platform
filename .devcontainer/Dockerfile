# The workspace: where you work — the editor's server, the tools, the terminal. Every tool pinned,
# so every machine has the same (platform-plan step 4). Docker and an editor are all anyone installs.
FROM node:24-bookworm-slim AS node

FROM golang:1.27-bookworm
# Node, for the engine's app and the website.
COPY --from=node /usr/local/ /usr/local/

RUN apt-get update && apt-get install -y --no-install-recommends \
      git openssh-client postgresql-client curl ca-certificates jq less sudo \
 && rm -rf /var/lib/apt/lists/*

# The GitHub CLI, from GitHub's own package repository.
RUN curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg -o /usr/share/keyrings/githubcli.gpg \
 && echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli.gpg] https://cli.github.com/packages stable main" \
      > /etc/apt/sources.list.d/github-cli.list \
 && apt-get update && apt-get install -y --no-install-recommends gh && rm -rf /var/lib/apt/lists/*

# The platform's tools.
RUN GOBIN=/usr/local/bin go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 \
 && GOBIN=/usr/local/bin go install github.com/pressly/goose/v3/cmd/goose@v3.29.0 \
 && GOBIN=/usr/local/bin go install github.com/go-task/task/v3/cmd/task@v3.54.0 \
 && rm -rf /root/go /root/.cache

# A user, not root; uid 1000 shares the module cache with the worker.
RUN useradd --uid 1000 --create-home --shell /bin/bash dev \
 && echo "dev ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/dev \
 && mkdir -p /go/pkg/mod /home/dev/.cache /home/dev/.ssh /cache \
      /workspaces/archdoc/web/node_modules /workspaces/archdoc/web/host/node_modules \
      /workspaces/archdoc-platform/web/node_modules \
 && chown -R dev:dev /go /home/dev /cache /workspaces
ENV GOCACHE=/cache/go-build
# A login shell — which VS Code's terminal is — rebuilds PATH from /etc/profile and would drop Go's.
RUN echo 'export PATH=/usr/local/go/bin:/go/bin:$PATH GOCACHE=/cache/go-build' > /etc/profile.d/go.sh
USER dev
