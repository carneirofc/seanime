# Seanime Development and Build Guide

Stack: Go (Echo, GORM/SQLite, Goja plugins) and a React + Rsbuild + TanStack Router web UI.
`hls.js` is pinned to an exact version. Before you change it, play a transcoded video in Chromium,
seek in it and change the quality.

## Quick start

Needs Go 1.27+ (CI uses the newest 1.27 patch release) and Node.js 24 (`.node-version`) with
pnpm 12 (`packageManager` in `package.json` pins the exact version).
Everything runs from the repository root; **`pnpm run` is the interface** on every OS.

```bash
pnpm install      # once, and again whenever pnpm-lock.yaml changes
pnpm run dev      # develop: Go server :43000 + web UI :43210, both reloading
pnpm run build    # release build: dist/seanime, web UI embedded
```

Open <http://127.0.0.1:43210> while `pnpm run dev` runs. `pnpm run` with no arguments lists
every script.

## Where things are

| Path | What |
| --- | --- |
| `main.go`, `internal/` | The Go server ([`internal/AGENTS.md`](internal/AGENTS.md)) |
| `seanime-web/` | The web UI ([`seanime-web/AGENTS.md`](seanime-web/AGENTS.md)) |
| `codegen/` | Go → TypeScript contract generator ([`codegen/README.md`](codegen/README.md)) |
| `web/` | Build output: the UI copied here to be embedded in the binary. Do not edit |
| `dist/` | Build output: binaries and installers |
| `dev-datadir/` | Data directory of the dev server (gitignored) |
| `scripts/` | Arch Linux automation wrappers around the pnpm scripts ([Arch Linux](#arch-linux)) |
| `deploy/` | Running it as a server: config example, Docker/Podman, Compose, Caddy ([`deploy/README.md`](deploy/README.md)) |
| `packaging/` | Installing it on a machine: Linux and Windows installers, Arch packages, AppImage, release builds ([`packaging/README.md`](packaging/README.md)) |
| `docs/` | [Installing](docs/INSTALL.md), [distribution](docs/DISTRIBUTION.md), [releasing](docs/RELEASING.md) |
| `test/` | Test config template and AniList fixtures ([Testing](#testing)) |
| `patches/` | Dependency patches that `pnpm install` applies, listed in `pnpm-workspace.yaml` |

## Commands

All from the repository root.

| Goal | Command | Result |
| --- | --- | --- |
| Install dependencies | `pnpm install` | pnpm workspace (root + `seanime-web`), patches applied |
| Develop everything | `pnpm run dev` | codegen watcher, Go server `:43000`, web UI `:43210` |
| Develop one part | `pnpm run dev:go` · `dev:web` · `dev:codegen` | that process alone |
| Regenerate the API contract | `pnpm run codegen` | same as `go generate ./codegen` |
| Build the release binary | `pnpm run build` | `dist/seanime` (`dist\seanime-windows-amd64.exe`) |
| Build the web UI only | `pnpm run build:web` | `seanime-web/out/` |
| Install on this machine | `pnpm run build:install` | Linux: XDG entry + icons; Windows: shortcuts |
| Windows `setup.exe` | `pnpm run build:all` | `dist\seanime-setup-<version>.exe` (needs Inno Setup) |
| Container image | `podman build --format docker -f deploy/docker/server.Dockerfile .` (or `docker build`) | see [`deploy/README.md`](deploy/README.md#docker-and-podman) |
| Web checks | `pnpm run typecheck` · `test:web` · `lint:web` | tsgo, Vitest, Biome on `seanime-web` |
| Go tests | `go test ./internal/<pkg>/...` | `pnpm run test:go` runs everything, including packages that need local fixtures; see [Testing](#testing) |
| Login tests | `pnpm run test:e2e` | The built server against a real Keycloak in Podman; run `pnpm run build:web && pnpm run build:embed` first |

Ports: the dev server listens on `43000` because the dev web client sends its localhost API
calls there (`seanime-web/src/lib/server/config.ts`). A built binary defaults to `43211`.

## Build

`pnpm run build` runs these steps in order, each also available on its own:

| Step | Script | What it does |
| --- | --- | --- |
| 1 | `pnpm run clean` | Empties `web/` (keeping the tracked `web/.gitkeep`), removes `dist/` and `seanime-web/out`. |
| 2 | `pnpm run codegen` | Regenerates the Go → TypeScript contract (`go generate ./codegen`). |
| 3 | `pnpm run build:web` | Typechecks and builds the web interface into `seanime-web/out`. |
| 4 | `pnpm run build:embed` | Copies that output into the root `web/` directory. |
| 5 | `pnpm run build:api` | Builds the server binary into `dist/`. |

The order matters: `webfs_embed.go` embeds the web interface with `//go:embed all:web`, so
step 5 fails with `pattern all:web: no matching files found` if `web/` is missing or empty.
`web/.gitkeep` is tracked so a clean checkout always compiles.

Step 5 is a fully static build. On Linux it includes the system tray, which needs no CGO; without
a desktop session the server logs one line and runs without it. On Windows and macOS the tray is
left out. The container image and the e2e tests use the headless build:

```bash
CGO_ENABLED=0 go build -tags=nosystray -trimpath -ldflags="-s -w" -o dist/seanime .
```

Add the `noembedweb` tag for an API-only binary that carries no web UI and needs no `web/`
directory. It is for deployments where a separate web server serves the bundle on the same
origin (see [`deploy/README.md`](deploy/README.md), "Serving the UI separately"):

```bash
CGO_ENABLED=0 go build -tags=nosystray,noembedweb -trimpath -ldflags="-s -w" -o dist/seanime .
```

### Release builds

The binaries attached to a release come from `packaging/release/build.sh`, which cross-compiles
them on Linux with the system tray included. It takes the platforms to build, and the Windows
one needs CGO and mingw-w64 (`g++-mingw-w64-x86-64` on Debian and Ubuntu, `mingw-w64-gcc` on
Arch):

```bash
pnpm run build:web && pnpm run build:embed
packaging/release/build.sh linux-amd64 windows-amd64   # into dist/release/
```

The version is the one in `internal/constants/constants.go`, changed with
`packaging/release/version.sh`. `--version` links another one into a test build
(`-ldflags "-X seanime/internal/constants.Version=..."`). `seanime -h` prints it in its header. See
[`docs/RELEASING.md`](docs/RELEASING.md) for the whole procedure.

## Development

### The whole stack, one terminal

`pnpm run dev` starts three processes:

- a codegen watcher that reruns `go generate ./codegen` when Go/codegen sources change
  (it ignores generated output, so it does not loop),
- the Go server from the repository root on `127.0.0.1:43000`, using the gitignored
  `dev-datadir/` as its data directory, reloading when Go sources change,
- the `seanime-web` dev server on `127.0.0.1:43210`.

`pnpm run dev:codegen`, `dev:go` and `dev:web` run each process alone.

### Server only

```bash
go run . --datadir=path/to/datadir
```

The data directory is created and populated on first run. The path may be relative; it is
resolved against the directory you run the command from. Omit `--datadir` and the OS config
directory is used. `SEANIME_DATA_DIR` does the same job as the flag.

`//go:embed all:web` is satisfied by the tracked `web/.gitkeep`, so the server always
compiles; it serves a real UI only after `pnpm run build:web && pnpm run build:embed`. Or skip
the UI with `go run -tags=noembedweb .` and use the web dev server.

To reach the server from other devices on a private network, set `host = "0.0.0.0"` and
`trustednetwork = true` under `[server]` in the `config.toml` inside the data directory, and
set a server password. For anything reachable from the internet, see
[`deploy/README.md`](deploy/README.md).

### Web only

```bash
pnpm run dev:web
```

Serves on `127.0.0.1:43210` and expects a Go server on `43000`.
`pnpm --filter seanime-web run dev:mobile` builds against `.env.mobile` instead of `.env.web`.

## Install and package

Build and install in one step, or install an already-built binary:

```bash
pnpm run build:install     # build, then run the installer for this platform
pnpm run install:linux     # packaging/linux/install.sh: XDG entry, icons, optional systemd unit
pnpm run install:windows   # packaging/windows/install.ps1: shortcuts and a user PATH entry
```

Both run their installer with no options. Flags after the script name reach the Linux
installer (`pnpm run install:linux --help`); for the Windows one, call the script directly —
`powershell -File .\packaging\windows\install.ps1`.

Every installer and package format is listed in [`packaging/README.md`](packaging/README.md).
Running it as a server (Docker/Podman, reverse proxy, OIDC) is in
[`deploy/README.md`](deploy/README.md).

## Arch Linux

`scripts/` holds the same commands as the author's other Arch-packaged projects.
They wrap the pnpm scripts above, run from any directory, and suit automation such as
Ansible: they never prompt without a terminal, log on stderr and print only result paths
on stdout, and exit 3 when pacman packages are missing.

```bash
sudo pacman -S --needed $(scripts/setup.sh --deps)
scripts/setup.sh            # pnpm install and the Go modules
scripts/dev.sh              # pnpm run dev (scripts/dev.sh go|web|codegen for one part)
scripts/build.sh            # pnpm run build; prints dist/seanime
scripts/install.sh          # build, then packaging/linux/install.sh for this user (its flags pass through)
scripts/package.sh -si      # packaging/arch/PKGBUILD from the committed HEAD, installed
scripts/package-cloak-backend.sh -si   # the optional stealth gateway (private sources)
```

`scripts/package.sh` builds `seanime-git` in `~/.cache/arch-build/seanime`, leaving the
checkout clean: the server, launcher, desktop entry, icons and a systemd user unit
(`systemctl --user enable --now seanime`). The gateway is a package of its own; see
[`packaging/arch/AGENTS.md`](packaging/arch/AGENTS.md). `scripts/lib.sh` is shared
verbatim with those other repositories; `scripts/project.sh` holds what is seanime's.

## Codebase architecture

### Routes and handlers

- Routes are registered in `internal/handlers/routes.go`, each bound to a handler method.
- Handlers live in `internal/handlers/` and carry doc comments above the declaration
  (`@summary`, `@route`, `@param`, `@returns`) that double as the input to codegen.

### Codegen

The doc comments and exported structs generate the frontend's TypeScript contract. After
changing a handler, a returned struct, or a plugin event, regenerate from the repository root:

```bash
go generate ./codegen
```

Never `go run ./codegen`. CI fails if the committed output is stale. See
[`codegen/README.md`](codegen/README.md) for what the generator writes, the annotation grammar,
and its known constraints.

### AniList GraphQL

- Queries live in `internal/api/anilist/queries/*.graphql`; `gqlgenc` turns them into
  `internal/api/anilist/client_gen.go` and `models_gen.go`, configured by
  `internal/api/anilist/.gqlgenc.yml`.
- `internal/api/anilist/client.go` wraps the generated client with a cleaner interface;
  `client_mock.go` is the fixture-backed mock used by tests.

To regenerate after a schema or query change:

```bash
cd internal/api/anilist && go run github.com/gqlgo/gqlgenc && cd ../../.. && go mod tidy
```

## Testing

```bash
go test ./path/to/package/...
```

`go test ./...` does **not** pass on a clean checkout — some packages need gitignored fixtures
or a local config, and a few fail on `main` for their own reasons. CI runs an explicit subset.
See the Testing section of [`internal/AGENTS.md`](internal/AGENTS.md) for the three causes, the
excluded-package list, and how to run the excluded ones locally.

### Test configuration

Copy `test/config.example.toml` to `test/config.toml` and fill in what the tests you are
running need:

- An AniList access token for a throwaway account, for the AniList-backed packages.
- Connection details for Transmission/qBittorrent, for the torrent-client tests.
- `path.sampleVideoPath` (or `TEST_SAMPLE_VIDEO_PATH` in the environment) for media-player
  tests that open a file.

AniList fixtures under `test/testdata/` are read-only during normal runs; a missing one fails
the test rather than hitting the network. Set `SEANIME_TEST_RECORD_ANILIST_FIXTURES=true` to
record or refresh them against a live, authenticated client:

```bash
SEANIME_TEST_RECORD_ANILIST_FIXTURES=true go test ./internal/api/anilist/...
```

### Writing tests

Use the shared helpers in `internal/testutil` (`InitTestProvider`, `NewTestEnv`, fixture
helpers, `RequireSampleVideoPath`) and the mock builders in `internal/testmocks`; see
[`CONTRIBUTING.md`](CONTRIBUTING.md#testing).
