# The Seanime web UI served by Caddy, for deployments where the Go server runs
# API-only (server.Dockerfile --build-arg EMBED_WEB=false). Caddy terminates TLS,
# serves the bundle and proxies the API on the same origin; see
# Caddyfile.decoupled and compose.decoupled.yml next to this file.
#
#   podman build --format docker -t seanime-web:local -f deploy/docker/web.Dockerfile .
#   docker build -t seanime-web:local -f deploy/docker/web.Dockerfile .
#
# Run either from the repository root. Podman's default OCI image format drops the
# HEALTHCHECK; --format docker keeps it.
#
# Base images are fully qualified so Podman needs no short-name search registry.

# ---- Stage 1: build the web bundle ----------------------------------------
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

# ---- Stage 2: Caddy with the bundle ---------------------------------------
FROM docker.io/library/caddy:2-alpine

# Non-root runtime user, the same uid as the Seanime image. The caddy binary
# carries cap_net_bind_service, so it still binds :80 and :443. Its only
# writable state is /data (certificates) and /config (autosaved config); owning
# them here means a fresh named volume mounted there inherits the ownership.
RUN addgroup -S -g 10001 caddy \
    && adduser -S -D -H -u 10001 -G caddy -s /sbin/nologin caddy \
    && chown -R caddy:caddy /data /config

COPY --from=web /src/seanime-web/out /srv
COPY deploy/docker/Caddyfile.decoupled /etc/caddy/Caddyfile

USER caddy

# Any HTTP answer on :80 means Caddy loaded its config and is serving. The probe
# deliberately ignores the status (no -f): in the default Caddyfile :80 only
# redirects to HTTPS, and an error from the Seanime server behind it is not a fault
# of this container. Probing :443 would need the site's domain and certificate.
# Override it if your Caddyfile does not listen on :80.
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -sS -o /dev/null http://127.0.0.1:80/ || exit 1
