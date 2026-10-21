# The platform's Go programs. One file, two uses (platform-plan step 4): the development worker the
# Dev Container runs — rebuilt on every change, locked down as in production — and the production
# images, built the same way from the same source.

ARG GO_IMAGE=golang:1.27-bookworm

# ——— development ———
# The worker during development: the source mounted read-only, rebuilt by air on change. It never
# downloads a module — GOPROXY=off; the workspace fills the shared module cache — because its only
# way out is GitHub.
FROM ${GO_IMAGE} AS worker-dev
RUN apt-get update && apt-get install -y --no-install-recommends git ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && GOBIN=/usr/local/bin go install github.com/air-verse/air@v1.67.4 \
 && useradd --uid 1000 --create-home worker \
 && mkdir -p /go/pkg/mod /cache && chown -R worker:worker /go/pkg/mod /cache
# GOWORK=off: the worker builds this module alone, as in production — never the go.work that
# `task setup` writes into the shared source to link the engine.
ENV GOPROXY=off GOFLAGS=-mod=mod GOWORK=off GOCACHE=/cache/go-build HOME=/tmp
USER worker
CMD ["air", "-c", ".air.worker.toml"]

# ——— production ———
FROM ${GO_IMAGE} AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -o /out/worker ./cmd/worker

FROM gcr.io/distroless/static-debian12:nonroot AS api
COPY --from=build /out/api /api
ENTRYPOINT ["/api"]

# The worker clones repositories, so it carries git; still no shell tools beyond it, and no root.
FROM debian:bookworm-slim AS worker
RUN apt-get update && apt-get install -y --no-install-recommends git ca-certificates \
 && rm -rf /var/lib/apt/lists/* && useradd --uid 1000 --no-create-home worker
COPY --from=build /out/worker /usr/local/bin/worker
USER worker
ENTRYPOINT ["/usr/local/bin/worker"]
