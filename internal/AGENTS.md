# Seanime Backend Agents

Go backend powering the Seanime API and serving the embedded web UI. Covers runtime slices,
entrypoints, and how backend changes flow to the frontend.

## At-a-glance

| Agent | Scope | Key Paths | Runtime | Typical Commands |
| --- | --- | --- | --- | --- |
| Core Server | Boot, flags, config, logging, updater | `main.go`, `internal/server/`, `internal/core/` | Go 1.27 | `go run .`, `go build -o seanime` |
| HTTP API + Events | REST endpoints and websocket events | `internal/handlers/`, `internal/core/echo.go` | Echo v4 | `go test ./internal/...` |
| Embedded Web UI | Serve the built web UI | `web/`, `internal/core/echo.go` | Go embed FS | `pnpm run build` at repo root |
| Background Jobs | Recurring sync/update loops | `internal/cron/` | Go | Runs with server startup |
| Codegen | Emit frontend types from Go | `codegen/` | Go | `go generate ./codegen` |

## Core Server

- `main.go` embeds `internal/icon/logo.png` and calls `internal/server.StartServer`; `WebFS`
  comes from `webfs_embed.go` (`//go:embed all:web`) or, with the `noembedweb` tag,
  `webfs_noembed.go` (empty, API-only).
- OS-specific server entrypoints in `internal/server/server_{linux,windows,darwin}.go`; the
  `nosystray` variants have no tray.
- The tray (`server_systray.go`) is shared by Linux and Windows. Its title is the
  StatusNotifierItem `Id` under which Plasma stores the icon's visibility, so it carries no
  version. `server_linux_test.go` tests it on a private bus and needs `dbus-daemon` and `dbus-send`.
- Flags parsed in `internal/core/app.go`; config and logging in `internal/core/config.go` and `internal/util/`.

### Updater source

- `internal/updater` checks `api.github.com/repos/carneirofc/seanime/releases/latest` only; the
  upstream `seanime.app` channels are not used, and a stored `updateChannel` is ignored.
- `util.ValidateReleaseUrl` accepts only `carneirofc` GitHub release assets.
- `managed.go` decides whether the executable may be replaced. Installs owned by something else
  (package directories, AppImage, container, unwritable directory) get `ErrSelfUpdateUnsupported`
  before anything is changed. A new packaging format that updates itself needs a case there, and
  a row in `docs/DISTRIBUTION.md`.
- Archive names come from `GetReleaseName` and must match `packaging/release/build.sh`; the
  download is checked against the SHA-256 `digest` GitHub publishes for the asset.
- `constants.Version` and `BuildTime` are `var`s because release builds set them with
  `-ldflags -X`. Do not turn them back into constants: `-X` then does nothing, silently.
- `constants.UpstreamVersion` is what extension constraints, `$app.getVersion` and Nakama compare.
  Migrations and tours in `internal/core/migrations.go` compare the fork's own versions, so one
  picked from upstream is keyed on the fork version that ships it.
- `constants.AnnouncementURL` is empty (no fork feed yet), which disables announcements.

## Extensions

- Runtime health: every Goja provider call goes through `gojaProviderBase.callClassMethod`,
  which records its outcome in `extension_repo.HealthTracker`. After `failingThreshold`
  consecutive failures an extension is failing: it is reported in `AllExtensions.health`,
  an `extension-failing` event is sent, and it is disabled if
  `StoredExtensionSettingsData.AutoDisableFailing` is on. Health is in memory and resets on reload.
- Plugins are not covered: they have no single call path.
- `Extension.Payload` keeps its `{{placeholder}}`s; it is compared with the source and sent to
  clients. Only the code that compiles it calls `payloadWithUserConfig`, whose result can hold
  passwords.
- Provider methods must return the error from `callClassMethod`; discarding it makes a failing
  source look like one that returned no results.

## Security helpers

Permissions are capabilities (`requireCapability`, `internal/security`). Use these helpers for
untrusted input instead of writing the check again:

- **A path from a request, archive or upstream name:** `util.ResolvePathWithin(root, rel)`; it
  also resolves symlinks when the target exists. A handler that takes an absolute path calls
  `guardStrictFilesystemPath`, which allows the configured library and download roots without
  the `filesystem` capability.
- **An archive:** `util.NewServerUnpackBudget(destination)`. Call `AddEntry` for every entry, write
  each entry through its own `CopyAndClose` (or read it through its own `Reader`), and remove what
  was written when either fails. All refusals match `util.ErrUnpackRefused`; do not retry them. The
  operator sets the limits with `server.maxUnpackedGiB`, `maxUnpackedEntryGiB` and `minFreeDiskGiB`.
  Content that goes to memory uses `util.NewUnpackBudget` with lower limits of its own.
- **Other large writes to a library volume:** `util.NewServerDiskReserve(destination).Writer(file)`
  keeps the same free space. Share one reserve between the writes of one operation.
- **A URL from a user, extension or source:** `security.HardenedClient` (or
  `ValidateOutboundUrl` plus `HardenedDialContext`). It blocks private addresses in hardened
  and strict mode only.
- **A proxied request:** `security.CopyForwardableRequestHeaders` and
  `CopyUpstreamResponseHeaders`. Never copy the client's headers as a whole: they hold the
  session cookie and the server and Nakama passwords.
- **A command argument that is a path or URL:** `security.PositionalArg`, so that a leading
  `-` is not read as an option.
- **A password check:** `passwordGuesses.verify`, which locks out a client that guesses. It
  uses the client IP, so it depends on `server.trustedProxies` naming every proxy in the chain.
- **A settings field sent with a stored credential:** add its host to
  `models.RedirectsStoredSecret`. Clients see a placeholder for the credential and must not be
  able to send the real value to another host.
- `untrustedContentPolicyMiddleware` (`internal/core/echo.go`) sets a no-script CSP on `/api/`
  and the static content mounts. A new mount that serves downloaded files belongs in its list.
- Plugins: files and commands go through `AppContextImpl` and the `Cmd` wrapper, never a raw
  `*exec.Cmd`. HTML, attributes and icons that reach the page go through
  `internal/plugin/ui/dom_utils.go` and `svg_icon.go`. The scripted browser is limited by
  `goja_bindings/chromedp_policy.go`.

## Stealth gateway

- `internal/stealth` replays outbound requests through the cloak-backend gateway
  (`seanime-extensions/cloak-backend`, `POST /proxy`): curl_cffi impersonating Firefox, with
  Camoufox solving anti-bot challenges. The wire contract is `proxyRequest`/`proxyResponse` in
  `transport.go`; change it together with the gateway's `models.py`.
- Configured by `[stealth]` in `config.toml` (`enabled`, `url`, `token`, `extensionMode`,
  `officialAPIs`; env `SEANIME_STEALTH_URL`, `SEANIME_STEALTH_TOKEN`), applied in `core.NewApp`
  through `stealth.Configure`. The config is process-wide and read per request.
- Categories:
  - `CategoryExtension`: goja `fetch` (`goja_bindings/fetch.go`). `extensionMode` is `off`,
    `fallback` (direct first, one gateway retry when `stealth.IsChallenge` matches and the
    body can be resent) or `always`. A per-call `fetch(url, {stealth})` overrides it.
  - `CategoryOfficialAPI` (opt-in `officialAPIs`): AniList (`officialHTTPClient` in
    `api/anilist/request_provider.go`), MAL, animap, Tenrai (`characterClient` in
    `mediacore`/`mpvcore`/`videocore` insight), filler, and the image proxy.
- Wire a new first-party client with `stealth.Client(base, cat)` (net/http) or
  `stealth.WrapReq(c, cat)` (req). Debrid, torrent clients, media players, the updater,
  translators and video streams stay direct on purpose: they carry credentials or bulk
  streams, or talk to local services.
- `stealth.Do` never follows redirects, so the caller's client applies its redirect policy
  and every hop goes through the gateway; the gateway runs its own SSRF guard, which is why
  its connection does not use `security.HardenedTransport` (it usually sits on loopback).

## AniList entry privacy

- Adult media first added to the list defaults to `private` + `hiddenFromStatusLists`
  (setting on by default). It is applied server-side on the add path
  (`HandleEditAnilistListEntry`, `AddMediaToCollection`) and keyed on nil-vs-explicit flag
  pointers, so an explicit user choice always wins. Later saves never re-force the flags.
- Instead of enforcing, the UI alerts when an adult entry is public. Exposure is keyed on
  `private` only, and the alert fires regardless of the setting.
- `Platform.UpdateEntry` takes an `UpdateEntryParams` struct; its narrow siblings
  `UpdateEntryProgress` / `UpdateEntryRepeat` keep positional arguments on purpose.

## Manga downloads

- Downloaded chapters are CBZ archives with a `ComicInfo.xml`
  (`internal/manga/downloader/`); the struct's field order is the ComicInfo XSD sequence, so
  new fields must be inserted in schema order.
- ComicInfo metadata is resolved once per download batch by
  `manga.ResolveDownloadSeriesMetadata` and persisted as JSON in the queue item's `metadata`
  column. Every lookup is best-effort and must never fail a download.
- Staff (authors/artists) use a custom AniList query in `internal/manga/download_metadata.go`
  instead of the generated client, to avoid regenerating it; it is skipped for custom-source ids.

## HTTP API + Events

- Echo instantiated in `internal/core/echo.go` with JSON serialization overrides.
- `CustomJSONSerializer` (`echo_json.go`) gzips JSON responses for non-loopback clients. There is no
  global compression middleware on purpose: it would wrap media streams, proxies and SSE.
- Routes registered in `internal/handlers`, mounted under `/api`.
- Event streams served under `/events` (websocket/SSE handlers in `internal/handlers`).

## Embedded Web UI

- Static web UI embedded via `//go:embed all:web` in `webfs_embed.go`.
- `internal/core/echo.go` mounts the embedded `web/` filesystem with HTML5 fallback routing.
  `embeddedWebDist` decides whether there is a UI by probing for `web/index.html`, since
  `fs.Sub` never fails on missing content.
- `echo_bundle.go` sets the bundle's cache headers and compresses it. Same policy as
  `deploy/docker/Caddyfile.decoupled`: `/static/` file names are content-hashed and cached for good,
  everything else is revalidated (by ETag here). Keep the two in sync.
- `content_policy.go` holds the Content-Security-Policy of the app, the login page and the plugin
  webview frame. `Caddyfile.decoupled` repeats them, and a test compares the two. No inline
  `<script>` and no `eval` in the bundle: the policy blocks both.
- API-only (`-tags=noembedweb`): no static UI and no COOP/COEP headers; a separate web
  server serves the bundle on the same origin (`../deploy/README.md`, "Serving the UI
  separately"). In OIDC mode it gates the bundle through `GET /api/v1/auth/session-check`
  (`App.WebSessionGate` in `echo_gate.go`, the same decision as `webBundleGateMiddleware`).
  That route is registered outside the `/api/v1` auth middleware, which would answer with a
  401 instead of the login redirect. Keep the two gates in sync.
- Static mounts from config: `/assets` → `app.Config.Web.AssetDir`,
  `/manga-downloads` → `app.Config.Manga.DownloadDir`, `/offline-assets` → `app.Config.Offline.AssetDir`.
- Don't edit `web/` by hand; it is a build artifact from `seanime-web/`, written by `pnpm run build` (or `build:embed`) at the repo root.

## Database

- SQLite through `glebarez/sqlite`. Connection settings must be written as
  `_pragma=name(value)`; the driver ignores the `_name=value` form of `mattn/go-sqlite3` without
  an error. Check a new setting with `PRAGMA name` in a test.
- The journal mode is SQLite's default, so every write is an fsync and blocks readers while it
  commits. Avoid writes in loops and on request paths that only read.
- What `db` and `db_bridge` return from memory (local files, media fillers) is shared and
  read-only. Change it through `MutateLocalFiles` or `SaveMediaFillerItems`, with copies.

## Backend → Frontend Codegen

Generated frontend files come from this Go backend. Regenerate after any backend contract change.

1. Update Go handlers, response structs, or plugin event definitions.
2. From the **repository root**:
   ```bash
   go generate ./codegen
   ```
3. Commit the regenerated output in `seanime-web/src/api/generated/` and
   `seanime-web/src/app/(main)/_features/plugin/generated/`.

Never `go run ./codegen` — see [`../codegen/README.md`](../codegen/README.md) for why, and for
the full list of what the generator writes.

CI fails when the regenerated output differs from what is committed (`.github/workflows/test.yml`).

### Known codegen constraints

These are load-bearing quirks, not bugs to fix casually — they shape what the generated
types can express.

- **Hand-maintained struct allowlist.** `codegen/internal/generate_types.go` carries
  `additionalStructNames`, ~30 structs that no route handler references directly. A struct
  reachable only through a websocket event or a plugin payload **will be silently missing**
  from `types.ts` until it is added to that list. Nothing warns you; the type simply is not
  emitted.
- **`json.RawMessage` becomes `Record<string, any>`**
  (`codegen/internal/generate_structs.go`). That is one of the few `any` sources in
  otherwise-typed generated output. Go types the mapper does not recognise become `unknown`,
  which is the safe fallback.
- **Emitted optionality is loose.** 917 of 1058 generated fields are optional (`?:`),
  because the generator marks every pointer and `omitempty` field optional. This is why
  frontend consumers reach for `?.` and `!` so often, and why runtime-validating these types
  would buy weaker guarantees than it appears.
- The generated types are a **compile-time contract only**. The frontend does not validate
  API responses at runtime; `seanime-web/src/api/client/requests.ts` casts the response.

## Testing

`go test ./...` does **not** pass on a clean checkout, and that is expected rather than a
regression. CI (`.github/workflows/test.yml`) runs an explicit subset for this reason.

Three separate causes:

- **Missing AniList fixtures.** `test/testdata/**/*.json` is gitignored, so the recorded
  AniList responses are never committed. Affected packages fail with
  `missing AniList fixture for …`. Record them locally with an authenticated client:
  `SEANIME_TEST_RECORD_ANILIST_FIXTURES=true go test ./internal/api/anilist/...`
  Affects: `api/anilist`, `library/anime`, `library/autodownloader`, `library/scanner`, `local`.
- **Missing local config.** `testutil` needs `test/config.toml`, which is gitignored; copy
  `test/config.example.toml` to create it.
- **Failing for their own reasons**, not environmental: `notifier` and
  `platforms/simulated_platform` (its refresh tests expect paused and planned entries to be
  refreshed, which `shouldRefreshSimulatedMedia` skips on purpose).

`goja/goja_bindings`, `handlers` and `platforms/shared_platform` pass, but are still in the CI
exclusion list. Run them locally when you touch them.

Note that `playlist` passes in isolation but fails in a full `./...` run — the excluded
packages above pollute shared state. Fixing any of these should come with removing it from
the exclusion list in `.github/workflows/test.yml`.

`internal/e2e` (build tag `e2e`, `pnpm run test:e2e`) signs in to the built server through a real
Keycloak: refused accounts, tampered and replayed callbacks, session end, the login rate limit,
and the web app under its Content-Security-Policy in Chromium. It needs Podman and a built `web/`
and generates its accounts and secrets. CI does not run it, so run it after a change to the login,
the sessions, the security headers or the web bundle's scripts.

See `../CONTRIBUTING.md` for test-helper conventions (`internal/testmocks/…`).

## Code Quality

- `go vet ./...` and `golangci-lint` (config `../.golangci.yml`); CI scope is described in the
  root `AGENTS.md`.

## Maintaining this file

- Update when backend responsibilities shift or entrypoints change.
- Keep the codegen instructions aligned with `codegen/` and `../seanime-web/AGENTS.md`.
