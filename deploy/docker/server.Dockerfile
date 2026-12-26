# Self-contained, production-oriented image for a server-side Seanime deployment.
# Builds the web bundle and the Go binary from source, then ships a slim,
# non-root runtime. Intended to run behind a TLS-terminating reverse proxy.
#
#   podman build --format docker -t seanime:local -f deploy/docker/server.Dockerfile .
#   docker build -t seanime:local -f deploy/docker/server.Dockerfile .
#
# Run either from the repository root. Podman's default OCI image format has no
# HEALTHCHECK field and drops it with a warning; --format docker keeps it. The
# Compose files declare the same healthcheck, so they do not depend on it.
#
# Base images are fully qualified (docker.io/library/...) so Podman resolves them
# without a short-name search registry or an interactive prompt.
#
# Pass --build-arg EMBED_WEB=false for an API-only binary (noembedweb build tag)
# when the web UI is served separately; see web.Dockerfile and deploy/README.md.
#
# See compose.yml (next to this file) for the recommended reverse-proxy topology.

# "true" embeds the web bundle; "false" skips the Node build entirely.
ARG EMBED_WEB=true

# ---- Stage 1: build the web bundle (embedded into the Go binary) ----------
# The bundle is the same for every architecture, so it is built on the builder's own.
FROM --platform=$BUILDPLATFORM docker.io/library/node:24-slim AS web
WORKDIR /src

# Install workspace dependencies first for better layer caching. patches/ is
# required because pnpm-workspace.yaml patches dependencies on install. pnpm
# itself is installed at the version package.json pins in packageManager.
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY patches ./patches
COPY seanime-web/package.json ./seanime-web/
RUN npm install -g "$(node -p 'require("./package.json").packageManager')" \
    && pnpm install --frozen-lockfile

# Build the static web output (rsbuild -> seanime-web/out).
COPY seanime-web ./seanime-web
RUN pnpm run build:web

# Only the stage named by EMBED_WEB is built, so an API-only image never runs pnpm.
FROM scratch AS webout-true
COPY --from=web /src/seanime-web/out /web

FROM scratch AS webout-false

FROM webout-${EMBED_WEB} AS webout

# ---- Stage 2: build the static Go server ----------------------------------
# Cross-compiled: also runs on the builder's own architecture.
FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27 AS build
ARG EMBED_WEB
ARG TARGETOS
ARG TARGETARCH
# Empty keeps the values in internal/constants/constants.go. Release images pass the tag and
# the commit time.
ARG VERSION=
ARG BUILD_TIME=
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
COPY internal ./internal
COPY codegen ./codegen
COPY test ./test
COPY docs ./docs

# The web bundle is embedded via //go:embed all:web in webfs_embed.go. The
# webout stage is empty when EMBED_WEB=false.
COPY --from=webout / ./

# Matches the CI server build: fully static (pure-Go sqlite + D-Bus), no CGO,
# systray compiled out for a headless server.
RUN tags=nosystray; \
    if [ "$EMBED_WEB" != "true" ]; then tags="$tags,noembedweb"; fi; \
    ldflags="-s -w"; \
    if [ -n "$VERSION" ]; then ldflags="$ldflags -X seanime/internal/constants.Version=$VERSION"; fi; \
    if [ -n "$BUILD_TIME" ]; then ldflags="$ldflags -X seanime/internal/constants.BuildTime=$BUILD_TIME"; fi; \
    CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" \
        go build -tags="$tags" -trimpath -ldflags="$ldflags" -o /out/seanime .

# ---- Stage 3: runtime -----------------------------------------------------
FROM docker.io/library/alpine:3.25 AS runtime

LABEL org.opencontainers.image.title="Seanime" \
      org.opencontainers.image.description="Seanime media server (fork)" \
      org.opencontainers.image.source="https://github.com/carneirofc/seanime" \
      org.opencontainers.image.documentation="https://github.com/carneirofc/seanime/blob/main/deploy/README.md" \
      org.opencontainers.image.licenses="GPL-3.0-only"

# ffmpeg/ffprobe are required for on-the-fly transcoding; curl is used only by
# the container healthcheck; ca-certificates for outbound TLS (OIDC discovery,
# metadata providers).
RUN apk upgrade --no-cache \
    && apk add --no-cache ffmpeg ca-certificates curl tzdata

# Non-root runtime user (best practice; container never runs as root).
RUN addgroup -g 10001 appuser \
    && adduser -D -u 10001 -G appuser appuser \
    && mkdir -p /data \
    && chown -R appuser:appuser /data

COPY --from=build /out/seanime /usr/local/bin/seanime

USER appuser

# All mutable state (db, logs, cache, extensions, assets) lives under the data
# dir. Bind or volume-mount this in production.
ENV SEANIME_DATA_DIR=/data
# Bind inside the container only. Do NOT publish this port to the host; let the
# reverse proxy reach it over an internal Docker network.
ENV SEANIME_SERVER_HOST=0.0.0.0
ENV SEANIME_SERVER_PORT=43211

VOLUME ["/data"]
EXPOSE 43211

# /api/v1/status is a public endpoint (no session required), so it is a safe
# liveness probe. It follows SEANIME_SERVER_PORT when a deployment changes it.
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD curl -fsS "http://127.0.0.1:${SEANIME_SERVER_PORT:-43211}/api/v1/status" || exit 1

ENTRYPOINT ["/usr/local/bin/seanime"]
