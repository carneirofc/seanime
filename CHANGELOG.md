# Changelog

All notable changes to this project will be documented in this file.

## Unreleased

- 🐛 player: Screenshots taken in the web player are saved to the screenshot folder again. Without a folder the player asks for one and then saves the picture, and when saving fails it says why and keeps the picture. Frames up to 4K fit, two quick screenshots are both kept, an existing file is never replaced, and saving the settings page no longer clears the folder.
- 🐛 search: The title and all filters are kept in the address, so they survive a reload and Back, and a link such as `/search?title=frieren` works.
- 🐛 settings: The open tab is kept in the address and survives a reload.
- 🐛 ui: A link to an anime or manga that does not exist or cannot be loaded says so, with Retry when loading failed, instead of showing a raw error or going to the home page. This includes `/medialinks` without an ID.
- 🐛 ui: A page that crashes shows a readable message and a way home, with the technical details collapsed. Invalid parameters in the address no longer crash a page.
- 🐛 offline: Reloading a page in offline mode stays on it.
- 🐛 ui: The "page not found" screen no longer says "Connecting..." forever.
- 🐛 docs: `/docs` is no longer blank on the first visit after the server starts. It shows when it is loading or failed, and lists only endpoints.
- ✨ web: Icon buttons, collapsed sidebar links, media cards, player controls and pagination have a name for screen readers, and icon buttons show it on hover.
- 🐛 web: Dropdowns are announced by their label instead of an internal field name or "Select", and form fields under a plain label have a name.
- 🐛 web: Keyboard focus is visible in the sidebar, menus, tabs, dropdowns, media cards and player controls, and tabs such as those on Discover can be reached with the keyboard.
- 💄 web: Tabs, dropdowns and accordions show the pointer cursor.
- 💄 web: On phones the settings tabs are one scrolling row, the Auto Downloader tabs fit on one row, the Custom sources and Torrent list headers no longer run off or squeeze, and help texts no longer break inside words.
- 🐛 extensions: An extension icon that fails to load is replaced by the first letter of its name, and by a neutral icon in the plugin tray.
- 🐛 plugins: The icon of a tray plugin is no longer recreated each time its tray updates, which also retried an icon that had failed to load.
- 🐛 settings: The Local Anime Library settings show the disk usage of the library folders again instead of an "Unknown error" popup. It needs the `filesystem` capability.
- 🐛 extensions: The settings say which default torrent, auto downloader or manga provider is missing, and whether it is uninstalled, disabled or broken, instead of showing an empty field. Torrent searches use the first main provider meanwhile, no longer a random one, and the log names both.
- 🐛 manga: Opening the library while an extension is disabled no longer replaces the saved source of its series. Online streaming keeps its chosen provider too.
- 🐛 players: With a data directory moved from Windows, mpv and VLC use the defaults of the system instead of `\\.\pipe\…` and `C:\…`.
- 🐛 web: An error without a message names the request and its status instead of "Unknown error".
- 🐛 extensions: An extension with settings is no longer reported as having an update when its code is the same as the source's. The check compared the code after the settings had been filled in.
- 🦺 security: The code of an extension, as shown in the code editor and returned by the API, no longer contains the values of its settings, which can be passwords. Saving in the editor wrote them into the extension's file. If you edited the code of an extension that has settings, reload it from its source to get the placeholders back.
- 👷 ci: The test that compares the route annotations with the registered routes no longer uses the deprecated `parser.ParseDir`.
- 👷 ci: The Biome errors in the web files changed since the last merge to `main` are fixed, or ignored on the line with the reason.
- 🐛 tray: Quitting from the tray menu writes the last lines to the log file. A server without a D-Bus session no longer crashes when it stops after a failed self-update.
- 🐛 tray: KDE Plasma remembers across updates whether the tray icon is shown or hidden. Its identifier contained the version. The choice has to be made once more after this update.
- ✨ tray: On Linux a left click on the tray icon opens the web interface, and a right click still opens the menu. The menu entry is called "Open Seanime" instead of showing the address.
- ✨ tray: Seanime built with `pnpm run build` on Linux has the system tray, like the release binaries. This includes `packaging/linux/install.sh` from a checkout and the Arch package `seanime-git`. The container image stays without it.
- 🐛 extensions: A regular expression in an extension or plugin that runs longer than 5 seconds is stopped with an error (`RangeError`) instead of hanging the extension.
- 🦺 deps: The Go modules and web packages are updated, except a few that are held back on purpose.
- 📦 arch: The stealth gateway package runs the Camoucat browser, the new name of Camoufox. The first start after this update downloads the new build, 1.3 GB, and Seanime waits for it when both are started together. To avoid the wait, run `/opt/seanime-cloak-backend/bin/python -m camoucat fetch` before you restart the services. The old browser stays in `~/.cache/camoufox`; `camoucat remove --select`, run the same way, deletes a single build.
- 📝 docs: The installation guide says from which release on each download exists, and how to install on Arch Linux before that (`seanime-git`).
- 📦 arch: `seanime-git` builds from public sources only. The stealth gateway, whose repository is private, has a recipe of its own in `packaging/arch/seanime-cloak-backend`, built with `scripts/package-cloak-backend.sh`. `scripts/package.sh` no longer builds it. Both packages keep their names.
- 🐛 installer: The Linux and Windows installers no longer pick up an old binary from the root of the checkout, and the Linux one stops when the build it finds has another version. `--binary` still takes any file.
- 🐛 installer: Updating without repeating `--datadir` keeps the data directory in use instead of pointing the service at the default one. `--system` keeps `ReadWritePaths=` lines added to the unit, in a drop-in, and a copy of the unit it replaces.
- 💥 version: This fork has its own version numbers, starting at 4.0.0, instead of `X.Y.Z-fork.N`. The upstream release it is based on is recorded separately. `docs/DISTRIBUTION.md` says when which number goes up. **3.9.1-fork.3 and older have to be updated by hand once**: their updater asks the upstream project.
- 👷 release: The version is defined in `constants.go` only. `packaging/release/version.sh` changes it together with the changelog, and CI fails when these and the tag disagree. Tags have to be on `main`, and release candidates (`v4.1.0-rc.1`) are possible.
- 🐛 extensions: An extension's `semverConstraint` is checked against the upstream release this fork is based on, and `$app.getVersion` returns that release to plugins, because extensions are written for upstream. The check never ran before, since it skipped versions with a `-fork.N` suffix, so an extension that asks for a newer upstream release than 3.10.5 is now listed as incompatible.
- 🐛 nakama: Hosts, peers and the rooms service compare the upstream base instead of the fork's version. Servers on the same base can watch together whichever release they run, upstream 3.10.5 included.
- 🐛 server: The tour of what is new appears after updating from a `-fork.N` version too.
- ✨ server: The start-up header names the upstream release this version is based on.
- 🐛 nakama: A peer that runs another version is told so. The host answered after it had accepted the connection, so the peer saw an open connection that never did anything.
- 🦺 security: **Breaking:** the server refuses to start when its configuration publishes it unsafely: an external URL or a non-loopback `host` without OIDC login, or OIDC login with a plaintext URL, no `allowedsubjects`, missing or far too wide `trustedproxies`, `securemode = "lax"` or `capabilities = ["all"]`. On a private network without OIDC, set `trustednetwork = true` under `[server]` to keep a non-loopback bind.
- 🦺 security: **Breaking:** only `allowedsubjects` admits accounts with OIDC login. `allowedusernames` is ignored with a warning, because usernames and email addresses can change hands at the identity provider. A refused login logs the `sub` to add. Everyone has to sign in again once after this update.
- 🦺 security: An OIDC session ends when its account leaves the allowlist, when the issuer changes and on a new sign-in in the same browser. Signing out also closes the session's event streams and continues to the identity provider's logout page. Sessions last 7 days, 30 at most (was 30 and 90). ID tokens issued to another client are refused, and login rate limits count a whole IPv6 /64 as one client.
- 🦺 security: Secrets passed as `SEANIME_OIDC_CLIENT_SECRET` or `SEANIME_STEALTH_TOKEN` are no longer written to `config.toml`, and an old copy of them there is cleared. The server also starts with a read-only `config.toml`.
- 🦺 security: Without a session, percent-encoded paths such as `/%61pi/../index.html` no longer serve the web app instead of the login page.
- 🦺 security: A signed-in session without the matching capability can no longer read arbitrary files through a playlist, change an extension's saved settings, or download the server log through an issue report. Playlists play only files that are in the library. Every API route is tested to answer nothing without a session.
- 🦺 security: In hardened and strict mode the built-in torrent client and torrent streaming no longer contact private, loopback or other special-purpose addresses, whether these come from a magnet link, a tracker, a web seed or a peer. A tracker or peer on your own network needs `secureMode = "lax"`.
- 🦺 security: In hardened and strict mode Nakama and remote streams no longer connect to private addresses, so a host on your own network needs `secureMode = "lax"`. A message from a Nakama host can no longer crash the server, and messages are limited to 8 MiB.
- 🦺 security: Changing the host or port of the torrent client or media player needs the `exec` capability, because the server connects there and a session could otherwise aim it at internal services.
- 🦺 security: Subtitles can no longer run script in the video player. An AniList sign-in link that was not started in the same browser asks before it replaces the account.
- 🦺 plugins: A plugin's `fetch` follows redirects only to the domains the plugin declares, script URLs are refused in element properties too, and in strict mode the scripted browser needs the `exec` capability.
- 🦺 security: Remote content is read up to a limit: proxied images, HLS playlists, subtitles, extension files and `fetch` responses can no longer exhaust memory, nor can compressed or oversized picture subtitles in a video. A client that stops reading events is disconnected after ten seconds instead of holding up all others.
- 🦺 security: Archives unpack up to a limit, so a small archive that expands enormously can no longer fill the disk. This covers debrid downloads, the plugins' `unzip` and `unrar`, and release updates. Unpacking stops before less than 2 GiB of the volume stay free, and one archive may unpack to 256 GiB, 128 GiB per file, and 200,000 files and folders. A refused archive leaves no files behind and is not downloaded again. Manga uploads and repacks keep the same free space, and a failed upload no longer leaves some of its chapters behind. Change the limits with `minfreediskgib`, `maxunpackedgib` and `maxunpackedentrygib` under `[server]`. A local manga chapter may unpack to 2 GiB, because it is read into memory.
- 🐛 manga: Repacking a local series writes the chapter's own name into its metadata. Chapters without a number got a title like `.upload_Prologue`, and files such as `003.zip` or `Volume 2.zip` also lost their chapter number. Repack a series again to correct chapters that already have the wrong metadata.
- 🐛 transcoding: Changing the video quality or audio track and coming back no longer stops the picture or restarts the video. The transcoder stops encoding what nobody watches, and afterwards served the segment it had been cut off in as if it were finished. Going back to an earlier episode encodes again instead of failing, a far seek no longer cancels its own first request, an ffmpeg that fails is reported at once instead of after 30 seconds, and a request for a segment past the end of the file no longer crashes the server.
- 🐛 updater: A release that could not be unpacked no longer leaves a partial folder that made the next attempt fail.
- 🦺 security: With OIDC login the web app and the login page send a Content-Security-Policy that blocks inline and foreign scripts, so injected markup cannot act as the signed-in user. Plugin webviews run in a sandboxed frame with a policy of its own.
- 🦺 security: With OIDC login every response is marked `private` for caches. Covers, offline assets and proxied media had no such mark, so a CDN that caches by file extension, as Cloudflare does, could serve them to anyone.
- 🦺 security: A published server no longer accepts cross-origin requests from pages on `localhost`, and the torrent client's "open folder" action no longer tells a session without the `exec` capability which paths exist.
- 🦺 docker: The server image is based on Alpine 3.25 instead of Debian 12. Debian's ffmpeg 5.1 and its libraries carried hundreds of high and critical advisories without a fix; the new image has ffmpeg 9.1.
- 🦺 plugins: The width of a plugin's tray icon can no longer run code in the web app: a `calc()` size was evaluated as JavaScript.
- 🐛 extensions: All JavaScript of an extension runs on one goroutine at a time. Responses to `fetch`, ChromeDP, store and storage watchers and async commands could run while the extension was still executing, which could crash it or corrupt results. `$await(ctx.fetch())` in a plugin's UI code no longer deadlocks, and `ctx.chromeDP` promises settle.
- 🐛 updater: A failed self-update puts the old version back, the web UI shows why an update was refused, and release downloads are no longer cut off after ten seconds.
- 🐛 downloads: Debrid, `.torrent` and release downloads give up when the server stops sending data, without limiting how long a large download takes. A full disk is reported as an error instead of leaving a truncated file that looks complete.
- 🐛 server: Torrent list and auto-downloader queue errors reach the web UI, failed background syncs are logged, and AniList custom query errors carry their HTTP status, so a bad request no longer counts as an outage. The log buffer is limited to 8 MiB and loses no lines while it is written out, and an issue report may decompress to at most 256 MiB.
- 🦺 deps: The production npm packages have no known advisories left, and the development ones only `elliptic` (low, build tool only), which has no fixed release. The Security workflow now also lists development advisories, without failing on them.
- 👷 docker: `web.Dockerfile` has a healthcheck. Podman keeps it only with `--format docker`.
- 🦺 security: Requests can no longer read, write or delete files outside the media, manga and download folders through subtitle, font, manga, torrent or debrid paths. Playback paths cannot act as mpv or IINA options. Proxied media requests no longer carry the session cookie or passwords to other hosts, and proxied or user-supplied content cannot run script on the app's origin. Torrent, subtitle, page image and extension URLs follow the egress policy, so hardened and strict mode refuse private addresses for them.
- 🦺 security: Ten different wrong passwords in five minutes lock that client out for the window (loopback is exempt), and the client IP is read from the trusted end of `X-Forwarded-For`. **Every reverse proxy in the chain must be listed in `trustedproxies`**: behind an unlisted one all clients count as the same client and can be locked out together.
- 🦺 security: Changing the host of a service with a stored password asks for the password again, unless the client has the `exec` capability. New config and database files are readable by their owner only; existing files keep their mode, so run `chmod 600` on them if other users share the machine.
- 🦺 plugins: Plugins are held to the files and commands they declare: `..` is refused, patterns with an unset variable are dropped, script in HTML, attributes and icons needs the script permission, and the scripted browser opens web pages only. Plugins that relied on these gaps will stop working.
- 🐛 anilist: Searches no longer fail with "no cached data available": unset filters are left out of the request instead of being sent as null, which AniList rejects. The error now names the upstream cause, and equal searches share a cache entry.
- ⚡️ performance: Library matching is about six times faster in the benchmark. The video player, the explorer and the setup wizard load on demand, which makes the first page load 22-27% smaller. API responses are compressed, the web UI is cached by the browser, and image proxying reuses connections.
- 🐛 server: One-shot requests have a timeout, an extension's `fetch` survives a response that panics, and data races in the torrent search and filler caches are fixed.
- ✨ updater: Self-update checks the download against GitHub's SHA-256 and refuses to replace a binary installed by a package manager, an AppImage or a container.
- 👷 release: Drafts are built from version tags instead of every push to `main`, with `SHA256SUMS`, provenance attestations and a server image on GHCR. A `seanime-bin` Arch package installs from the release archives. See `docs/INSTALL.md`, `docs/DISTRIBUTION.md` and `docs/RELEASING.md`.
- 👷 ci: Actions are pinned by commit SHA, workflows and shell scripts are linted, Dependabot covers actions, modules and base images, and the Go job also tests `handlers`, `goja_bindings` and `shared_platform`.
- 🚚 layout: Installers live in `packaging/linux` and `packaging/windows`, container files in `deploy/docker`, and the deployment guide is `deploy/README.md`, installed as `DEPLOYMENT.md`.
- ✨ mobile: Crash reports and startup failures are recorded (upstream 4f406fe8f).
- 🚨 lint: Code from the upstream picks passes golangci-lint's `errcheck` again: ignored `Close`, `resolve` and `reject` errors are discarded explicitly. No behaviour change.
- 📦 build: pnpm replaces npm. `pnpm install` and `pnpm run <script>` replace `npm ci` and `npm run`, and `package.json` pins the pnpm version. The packages keep their versions, except that duplicate copies of picomatch and ws are gone. Only esbuild may run an install script, and no dependency may add instructions for coding agents. The vaul fix moves from patch-package to pnpm, and `run-script-os` is patched to call pnpm. `seanime-web` declares four packages it imported without listing them. Options after the script name now reach the Linux installer. The release SBOM also lists the web build tools. CI, both Dockerfiles, the PKGBUILD, the installers and `scripts/` follow.
- 🦺 deps: The Security workflow's vulnerability findings are fixed. Go: brotli 1.2.8, go-jose 4.1.6, gobwas/ws 1.6.1, klauspost/compress 1.20.4, echo 4.16.4, pion/dtls 3.1.14 and `golang.org/x/net` 0.64.0. CI builds on Go 1.27.5, which fixes three `net/http` vulnerabilities in 1.27.2. npm (lockfile only): cross-spawn 7.1.2, follow-redirects 1.16.3, parse5 8.1.1 and zod 4.6.7. The unused `streamcache` dependency is gone.
- 🦺 plugins: Approving a plugin's settings change covers only that exact value. The prompt shortens long values, and the shortened text also identified the approval, so for three minutes a different value with the same beginning was saved without asking again.
- 💄 player: The playback-speed slider's track is visible (it used Tailwind 3 class syntax).
- 🔥 deploy: The Kubernetes manifests in `deploy/k8s/` are removed; this fork is not deployed on Kubernetes. Docs that pointed at the pod spec as the reference hardening posture now point at `server.Dockerfile`.
- 🔀 upstream: Fixes and features from upstream v3.10.3 to v3.10.5 are cherry-picked (each commit records its upstream hash). Player: volume boost up to 300% with a limiter (Shift+Up/Down), a playback-speed slider, Anime4K memory-leak and cleanup fixes, subtitles no longer disappearing after seeking, VTT lines with custom placement kept, HLS startup no longer refreshing the source, and the Back button minimising the player instead of leaving the page. Playback: direct play serves the episode that was asked for, progress updates when a playback session is replaced, watch-history items are no longer deleted, debrid autoplay no longer reuses a stale torrent, the torrent-stream `Last-Modified` header is correct, and plugin playback events carry the playback state. Library and lists: last-updated and date-added sort/filter options, missing episodes shown when episode metadata is unavailable, 200-episode playlists. Torrents: batch search for airing anime, best releases no longer forced to batch, qBittorrent file names in file selection, the client started before file selection. Mediastream: embedded fonts with spaces in their names extract correctly. InSight takes character data from Tenrai instead of Jikan (still through the stealth `CategoryOfficialAPI` client). Plugins: native modals from actions, marketplace UI events, and setting values shown in permission prompts. Manga: MyAnimeList link, smoother keyboard scrolling, idle cursor hiding. Security: mpv/IINA sockets, the screenshot folder and custom hardware-acceleration profiles count as privileged settings, and screenshots are written only as bare file names inside the configured folder (through `os.OpenRoot`). v3.10.5: Real-Debrid requests are sent as urlencoded forms instead of multipart, Discord rich presence is fixed, a runtime error in the plugin APIs is fixed, and the `5rahim/torrent` fork is bumped to v0.1.6. Left out: version bumps, upstream's dependency bumps (this fork's own upgrades supersede them), everything for mpv-core and Denshi (not in this fork), and upstream's origin-based guard for screenshots, which the fork's capability model replaces.
- 🐛 codegen: `_test.go` files under `internal/handlers` are no longer read as route handlers, so documented tests and test helpers stop showing up as empty groups in `handlers.json` and `endpoint.types.ts`.
- ⬆️ deps: npm production dependencies clear `npm audit --audit-level=high` again: seroval 1.6.11 (through solid-js 1.9.17), shell-quote 1.12.0 (through concurrently 10.0.6, which pins it) and source-map-js 1.2.2.
- 🦺 security: `web.Dockerfile` runs Caddy as a non-root user (uid 10001, as in the Seanime image) instead of root, which also clears Trivy's DS-0002 in the Security workflow. Ports 80 and 443 still bind through the Caddy binary's `cap_net_bind_service`. Fresh `caddy_data`/`caddy_config` volumes pick up the ownership; volumes a root Caddy already wrote to need a one-time `chown`, see "Serving the UI separately" in `WEB_DEPLOYMENT.md`.
- 🐛 codegen: A generated file that fails to close now fails `go generate ./codegen`, like a failed write already did, instead of leaving a possibly truncated file behind a successful run. This and the other golangci-lint findings in the fork's own code are fixed (unchecked closes on read-only archives, response bodies and multipart parts, `os.Unsetenv` in tests, two staticcheck simplifications), so the Lint workflow's Go job passes. `.golangci.yml` now reports every finding: the default caps (3 identical messages, 50 per linter) had hidden 5 of the fork's 32.
- 🐛 build: `scripts/package.sh` no longer asks for a GitHub password. makepkg 7 ignores `~/.gitconfig`, so the `gh auth git-credential` helper never ran and git prompted (`ksshaskpass`) while fetching the private `seanime-extensions` source. When the GitHub CLI is signed in, the script now gives makepkg a git config (through `MAKEPKG_GIT_CONFIG`) that uses it for `https://github.com`, still including makepkg's own config.
- ✨ server: The web UI can be served by a separate web server. Building with `-tags=noembedweb` (or `server.Dockerfile --build-arg EMBED_WEB=false`, which then skips the Node build) gives an API-only binary that needs no `web/` directory. A new `GET /api/v1/auth/session-check` lets the web server gate the bundle the way Seanime does: with OIDC on, page loads without a session are redirected to `/login` and other requests get a 401. `web.Dockerfile`, `example.decoupled.Caddyfile` and `docker-compose.decoupled.example.yml` set this up with Caddy; see "Serving the UI separately" in `WEB_DEPLOYMENT.md`. The single-binary build is unchanged and stays the default. API-only mode used to be detected by `fs.Sub` failing, which never happens, so the branch was dead; the server now checks for `web/index.html`.
- 🐛 build: `server.Dockerfile` builds again. It used `golang:1.26` while `go.mod` requires 1.27, and the image's `GOTOOLCHAIN=local` refuses to fetch a newer toolchain. Both Dockerfiles now copy every root `.go` file instead of only `main.go`.
- 👷 ci: The release and security workflows build with Go 1.27.1 like the test and lint workflows, instead of 1.26.4/1.26.5 (the release build only worked because Go fetched the 1.27 toolchain `go.mod` asks for on the fly, and govulncheck ran on an older toolchain than the one shipped). The release draft is named with the `name` input; `release_name` is not an input of `softprops/action-gh-release@v2` and was ignored.
- 📦 build: Linux AppImages. Every release draft now carries `seanime-<v>_Linux_x86_64.AppImage` and `seanime-<v>_Linux_arm64.AppImage` with `.sha256` files, built from the systray binaries by `packaging/appimage/build.sh`; running one starts the server with its tray icon and opens the web interface. The release is gated on secrets: gitleaks scans the source tree and this fork's commits before anything is published, and each AppImage is checked from the outside for an exact file list and scanned (including the binary's strings, which hold the embedded web bundle) before it is uploaded; an image that fails is deleted. All tools are pinned by SHA-256. Build jobs run read-only with no secrets; only the release job can write. Detached GPG signatures (`.asc`) are added when the optional `APPIMAGE_GPG_PRIVATE_KEY` / `APPIMAGE_GPG_PASSPHRASE` secrets are set.
- ✨ stealth: Outbound requests can go through the cloak-backend gateway, which replays them with a real Firefox network fingerprint (curl_cffi) and solves Cloudflare-style challenges in Camoufox, reusing the clearance cookies afterwards. It is off until `[stealth] enabled = true` in `config.toml` (`url`, `token`, or `SEANIME_STEALTH_URL`/`SEANIME_STEALTH_TOKEN`). Extension `fetch` follows `extensionMode`: `fallback` (the default) sends the request directly and retries once through the gateway only when the answer is a challenge page, `always` routes everything, `off` never does. A new per-call option `fetch(url, { stealth: true | false })` overrides the mode. `officialAPIs = true` also routes AniList, MyAnimeList, animap, Jikan, the filler list and the image proxy. Debrid, torrent clients, media players, the updater, translators and video streams always stay direct. The gateway side (Camoufox replacing CloakBrowser, curl_cffi, the new `POST /proxy`) lives in `seanime-extensions/cloak-backend`.
- 📦 build: Arch Linux packaging. `packaging/arch/PKGBUILD` builds `seanime-git` (the server, launcher, desktop entry, icons and a systemd user unit) and `seanime-cloak-backend-git` (the gateway in a self-contained venv under `/opt`, with its own user unit that downloads the Camoufox browser on first start). `makepkg -si` from that directory installs both.
- ⬆️ deps: Go modules are on their latest releases, and the Go toolchain is 1.27 (CI and `api.Dockerfile` follow). Two holds: `chromedp` stays on v0.16.0, because v0.17+ is a generics rewrite of every call in the ChromeDP extension binding; and the `anacrolix/dht` and `anacrolix/stm` modules stay where the `5rahim/torrent` fork needs them.
- ⬆️ deps: npm packages are on their latest majors (jotai 3, react-resizable-panels 4, motion 14, Vitest 5, TypeScript 7, date-fns 4 and others), except `@tanstack/react-table`, which stays on v8: v9 is a rewrite of the API the datagrid is built on. The resizable-panel wrapper adapts the v4 API to the existing call sites (numeric sizes are still percentages, and `autoSaveId` still persists the layout). `tailwind-scrollbar-hide` 4 is ESM-only and is imported instead of `require()`d. `lodash`, used directly but previously only present as a transitive dependency, is now declared. These upgrades rewrite `go.mod`/`go.sum` and `package-lock.json`, so the next upstream merge will conflict there: take upstream's changes and re-run the upgrade.
- 📦 build: Arch Linux entry points `scripts/setup.sh`, `dev.sh`, `build.sh`, `install.sh` and `package.sh`, the same commands as the author's other Arch-packaged projects, wrapping the npm scripts and `install-linux.sh` and safe to drive from Ansible (`--deps` lists the pacman packages, no prompts without a terminal, logs on stderr, result paths on stdout). `scripts/package.sh` builds the split `packaging/arch/PKGBUILD` from the checkout's committed HEAD (through `PKG_SOURCE`; plain `makepkg` still builds GitHub).
- ✨ manga: Downloaded chapters carry full ComicInfo metadata. The CBZ archives written by the downloader held only the series title, chapter title, number and page list, so external readers (Komga, Kavita, Tachiyomi/Mihon, Panels) showed them as bare files. The `ComicInfo.xml` now also has the summary, year, total chapter count, genres, non-spoiler AniList tags, authors (`Writer`) and artists (`Penciller`), main characters, age rating and the right-to-left manga flag from AniList, plus what the manga source scraped for that chapter: its scanlation group (`Translator`), its language, and its page URL alongside the AniList one in `Web`. A `Notes` line records the source and chapter id. Series metadata is resolved once per download batch, and every lookup is best-effort, so an AniList failure costs fields, not the download. Authors come from a small custom AniList query rather than a new generated one, which would have meant regenerating the AniList client. The metadata is stored with the queue item, so it survives a restart before the chapter downloads, and items queued before this change still download with the old, minimal ComicInfo. Local-library repacks and uploads are unchanged.
- 🔨 build: `npm run build` now cleans old output (new `npm run clean`: `web/`, `dist/`, `seanime-web/out`) and regenerates the Go → TypeScript contract before building, so a build can no longer embed a stale web bundle or ship out-of-date generated types. The duplicate entrypoints are gone: `seanime-web/Makefile` (`make build-web`, same as `build:embed`), `mprocs.yaml` (same as `npm run dev`) and the `dist:windows` alias (use `npm run build:all`).
- 📝 docs: Documentation is consolidated. `CONTEXT.md` and `docs/adr/` are folded into `internal/AGENTS.md`, the completed `docs/plans/` directory and two empty upstream READMEs are removed, the systemd section of `WEB_DEPLOYMENT.md` points to `installer/linux/README.md` instead of repeating it, the Linux installer README and `DEVELOPMENT_AND_BUILD.md` are shorter, the AGENTS.md files no longer restate the root CI table, and `CONTRIBUTING.md` names the right upstream remote.

## v3.10.2-fork.2

- 📝 docs: Added the phased plan in `docs/plans/2026-09-upstream-sync-browser-relay/` for merging upstream v3.10.3, a browser relay that runs extension requests in the user's own browser session through a companion extension (with direct fetch and cloak-backend as fallbacks), and the cloak-backend error-handling fixes.
- ⚡️ extensions: The extensions page is lighter. The code editor (CodeMirror with its merge view, about 550 kB before compression) was a static import of every installed-extension card, so opening the page loaded it even though it is only used inside the code modal; it is now split out and loaded when that modal opens. Each card's details modal also ran six mutation hooks per card while closed — they now mount with the modal. The installed list no longer re-filters the whole collection five times per render or does a linear lookup per card for its update and config state, the extensions query is no longer evicted from the cache on every unmount (`gcTime: 0`) with three components reading it, search input is deferred so typing stays responsive on long lists, and off-screen marketplace cards skip layout and paint (`content-visibility`). The five near-identical type sections on each tab are rendered from one list, the icon markup repeated across four cards is one component, and the marketplace card lives in its own file, which also removes an import cycle between the list, the add-extension modal and the marketplace. Invalid extensions can be removed in bulk, and the permission list of a plugin no longer nests `<p>` elements.
- ✨ extensions: Failing extensions are detected, and can be disabled automatically. Load-time problems already surfaced as invalid extensions, but a provider that loaded fine and then failed at runtime — a scraper whose site changed, an API that went away — was only ever visible in the log, and on the extensions page it looked healthy. Every provider call now goes through one choke point (`callClassMethod`) that records its outcome, and after 5 consecutive failures the extension is reported as failing: the extensions page lists it in its own group with the last error, the sidebar badge counts it, and an `extension-failing` event raises a toast. A cancelled call does not count, since that means the caller went away, and a success or a reload clears the state. An opt-in "Auto-disable failing extensions" switch disables it instead, through the same persisted disable the UI uses, so it is re-enabled the usual way. Built-in extensions are never auto-disabled. Two bugs that hid failures are fixed with it: seven provider methods (torrent `search`/`smartSearch`, manga `search`/`findChapters`/`findChapterPages`, online streaming `findEpisodes`/`findEpisodeServer`) discarded the error from the call and returned an empty result, so a broken source looked like one that found nothing; and an extension that threw an `Error` was reported as `promise rejected: map[]`, because an Error object exports to an empty map — its message is now kept.
- 🔧 updater: Updates come from this fork. The release check went to `seanime.app` first and fell back to `5rahim/seanime` on GitHub, and the download allowlist accepted only those two sources, so a fork build was offered, and would install, the upstream release in its place. It now asks `api.github.com/repos/carneirofc/seanime/releases/latest` directly, a non-2xx reply is an error instead of an empty release, and only `carneirofc` release assets pass `ValidateReleaseUrl`. The `seanime.app` stable and canary channels and the GitHub-status probe that could switch to them are gone; a stored `updateChannel` is ignored, and the selector is removed from the settings page. The in-app changelog and API docs are read from the fork, as are the installer, updater `latest.json` script, release-notes and issue-template links. The announcements feed is disabled until the fork has one — upstream announcements do not describe fork builds — and announcements filtered by OS are now actually filtered: the filtered list was computed and then discarded in favour of the unfiltered one.
- 🐛 extensions: A marketplace checked out on the server's filesystem lists, installs and reloads like a remote one. Relative `manifestURI` entries were already resolved against the marketplace file's own location, but a listing entry is a pointer to a manifest rather than a manifest, and it was returned to the UI exactly as written. A monorepo listing carries little more than an id and a path, so the entry arrived with no `type` — and the marketplace page renders five fixed groups keyed on it, so such an entry was counted as a result and then drawn nowhere at all, which is what made this look like the endpoint returning nothing. Entries are now completed from the manifest they point at (bounded to 8 concurrent fetches, payload download skipped), with any value the listing did supply winning, and entries that still cannot be shown or installed are dropped with a log line instead of rendered as blank, uninstallable cards: no name, an unknown type or language, a manifest that is not there, an id that is not a usable filename. A `null` element in the listing used to panic the whole request through an unguarded dereference and surface as "Could not get marketplace extensions". Icons, readmes and websites are fetched by the browser rather than the server, so a relative one is resolved only against a remote marketplace and dropped against a local one, where it would otherwise resolve to a path on the server's disk and render as a broken image.
- 🐛 extensions: An installed extension records where it was actually fetched from. `installExtensionData` wrote whatever `manifestURI` the manifest declared about itself, which in a monorepo layout is relative — or absent, since the manifest's location is not the manifest's business. The installed extension then had no usable source: "reload from source" failed with "has no source to reload from", and the twelve-hourly update check either skipped it or fired an HTTP request at a relative path, unattended. `payloadURI` had the same shape of problem from the other end — it was resolved to download the payload and then stored unresolved, so the four fallbacks in `GetExtensionPayload` that re-read it (an invalid extension, a disabled one read back off disk) had no base to resolve against and could never recover the code. Both are now stored resolved.
- 🦺 extensions: Pointing the marketplace at a local path requires the `extensions` capability. The handler's comment said local marketplaces were gated behind privileged extension management; the code never called the guard, so on a server deployment any caller that reached the API could have the server read an arbitrary path and hand back whatever parsed as a JSON array. Installing from that marketplace already required the capability, so the listing now matches. A plain local install is granted every capability by default and is unaffected. The marketplace query parameter is also no longer percent-decoded twice, which corrupted any path containing a literal `%`.
- 🐛 scanner: Hidden, private and adult list entries can be matched again. The scan built its candidate media from `AnimeCollectionWithRelations`, and that query has the blind spot `ReconcileHiddenAnimeEntries` exists to work around: an entry flagged `hiddenFromStatusLists` is filed under the user's custom lists instead of its status group, and one hidden while belonging to no custom list is not returned at all. Only the plain collection was ever repaired — `GetAnimeCollectionWithRelations` returns the client response untouched — so those entries were absent from the matcher's candidates and could not be matched however the files were named. It was never a scoring problem, which is why lowering the matching threshold or renaming folders did not help, and why "Resolve unmatched media" could still find them: suggestions search all of AniList and manual matching fetches the media by id, neither going through the collection. This affected a whole class of library rather than an edge case, because `MakeAdultEntriesPrivate` defaults to on and sets `hiddenFromStatusLists` on every adult entry it privatizes. The scanner now takes those entries from the plain collection it is already handed, so no extra AniList request is involved; they carry the `baseAnime` fragment, so a recovered entry contributes itself but not its relation tree. Fixed with it: entries taken from that collection — custom source media included — were dropped again whenever legacy enhanced mode rebuilt the media list from the cache they are never written to.
- 🐛 scanner: A media carrying no title no longer panics the whole scan. `NewMediaContainer` dereferenced `Title` unguarded while building its legacy title slices, two lines after the block above it correctly checked the same field for nil. `NormalizedMedia.Title` is left nil when the source media had no title at all, which a custom source or the offline database can produce, so one such entry took down the scan instead of being skipped.
- 🐛 scanner: Files nested under a franchise folder match their own entry instead of the parent's. A layout like `JoJo's Bizarre Adventure/{Part 1 Phantom Blood, Part 3 Stardust Crusaders}/` or `Slayers/{Slayers, Slayers Next}/` names an AniList entry twice: once on the folder that groups the franchise and once on each subfolder. The matcher already trusted parent folder titles less, but only by a flat two points, and a parent whose name is an exact AniList title scores up to twenty — against twelve for a subfolder whose title is merely a token subset of its own entry's — so the parent won, and every episode in every subfolder landed on the same media. `calculateBaseTitleScore` made it worse by handing the parent a further four points it did not apply the penalty to. Such folders are now identified from the shape of the library itself, with no setting or user-authored rule involved, and their title is demoted to a hint: it still finds candidates and now also favours entries of the same franchise, but it can only name the match when nothing more specific clears the threshold. That last part matters, since `Part 1 Phantom Blood/` is reachable *only* through the parent's title; the fallback is decided across all candidates rather than per candidate, because the wrong candidate is precisely the one that scores badly without the parent. A parent whose title the subfolder merely abbreviates or extends (`Re Zero kara Hajimeru Isekai Seikatsu/ReZero S03/`, `One Punch Man Series/One Punch Man/`) keeps its full weight — the test for that is token-based, not fuzzy, because string similarity reads "Monogatari Series" and "Bakemonogatari" as the same thing, which is the very case it has to tell apart.
- 🐛 scanner: Season and part markers are read off the folder closest to the file. Both `getFileSeason` and `GetTitleVariations` walked the folder chain from the outermost folder inwards and took the first marker they found, so a file in `Franchise S2/Franchise S3/` was matched as season 2 — the grouping folder's number beat the one on the folder that actually names the entry. Layouts where only the outer folder carries the marker (`Bungou Stray Dogs 5th Season/Bungou Stray Dogs/`) or where the two folders split season and part between them (`Attack on Titan Season 3/Part 2/`) are unaffected, and the filename still takes precedence over every folder.
- 🐛 anilist: List entries hidden from the status lists come back. AniList files an entry flagged `hiddenFromStatusLists` under the user's custom lists instead of its status group — and under nothing at all when the user keeps no custom list — which their own docs warn about (*"Do not skip over the user's custom lists […] you could very likely miss entries that are only available in the custom lists"*). Seanime skipped them anyway: `FilterOutCustomAnimeLists` kept only the groups with a status, dropping every custom list **and every entry that lived only there**. Such an entry then existed nowhere the app looks — no library row, no Continue Watching, no schedule, no auto-downloader — and its local files were worse off than unmatched ones, since a non-zero media id also keeps them out of the unmatched list. It is reached easily: "Privatize adult entries" and the adult-privacy default both set `hiddenFromStatusLists` alongside `private`, so Seanime was hiding entries from itself. Two changes fix it. Entries returned only inside a custom list are now folded into the status group matching their own status rather than discarded, without duplicating a media that is in both and without disturbing the raw collection the My Lists page reads. And because folding cannot recover what AniList never sent, each refresh also asks `Page.mediaList` for the entries whose media is *not* one of the ones just received: `mediaId_not_in` makes that a single small request when nothing is missing, and returns the stragglers complete with their media when something is. It is advisory — a failure leaves the collection exactly as fetched. Note that `pageInfo.total` is not usable under that filter (AniList reports a constant 5000), so the paging is driven by the returned entries and `hasNextPage`.
- 🐛 anilist: The remaining list mutations omit nil arguments too. `UpdateMediaListEntry` was fixed for this, but `UpdateMediaListEntryProgress`, `UpdateMediaListEntryRepeat` and `DeleteEntry` still went through the generated client and its fixed-shape variables map, so an unset argument was sent as `null`. The path that actually hit it is the offline queue: a queued progress update carries no status, so every replay went out as `SaveMediaListEntry(progress: n, status: null)` and AniList rejected it — unattended, on a retry timer, with nobody watching. The three now build their own variables map, and their debug log lines no longer dereference a media ID that the plugin-visible hook events are free to null.
- ⚡️ perf: Cached values are expired lazily instead of by a goroutine each. Every `result.Cache` write spawned a goroutine that slept out the whole TTL (30 minutes by default) before deleting the key — one live goroutine per cached entry, across the metadata, suggestion, tag and stats caches. Reads already drop what they find expired, so the timers are replaced by that plus a periodic sweep. This also fixes a real expiry bug: re-setting a key left the previous timer running, so a value refreshed shortly before its TTL elapsed was deleted moments later by the timer belonging to the value it replaced. The AniList file cache's bounded buckets also stop loading and unmarshalling the entire bucket on every write, and evict the oldest entry rather than whichever key a randomized map range yielded first.
- 🐛 anilist: Errors are classified by the status AniList replied with rather than by what their text contains. `404` and `429` were matched as substrings anywhere in the message, so a failure mentioning media `14042` read as a missing media and a real outage went uncounted; the same matching decided what could be queued for replay. Both now go through the `*clientv2.ErrorResponse` status, with the substring list kept only for transport errors that carry no status at all.
- 🐛 anilist: A single auth-shaped error no longer ends the session. `isAnilistAuthError` matched "invalid token" or "user not found" anywhere in an error's text and logged out on the first hit, blanking the stored account row — so any transient AniList error quoting those words signed the user out. It now requires a status AniList actually sent (a 401, or the 400 it answers a dead token with) and two consecutive failures, with any successful request in between resetting the count. Relatedly, the cache-only circuit breaker no longer wipes its whole failure window on every success, so it can still trip under the partial degradation it exists for instead of only during a total outage.
- 🐛 anilist: The collection caches are keyed per account. `AnimeCollection`, `AnimeCollectionWithRelations` and `MangaCollection` accepted a username and then discarded it when building the cache key, while `AnimeCollectionTags` did not — and the file cache lives in one per-install directory. Signing in as a second AniList account therefore read, and then overwrote, the first account's collection at the same key. Logging in or out now also clears the account-scoped buckets, so a previous account's collection does not sit on disk indefinitely. Custom queries are keyed on a hash of the token they are sent with as well as their body, instead of on the raw body alone, which could serve a query issued under one account's credentials a response cached under another's. Fixed with them: the offline fallback that reads a media out of the cached relations collection built its key with the wrong prefix, so it could never hit.
- 🐛 anilist: Collection tracking no longer stampedes or races. The interval timestamp was stamped after the fetch finished rather than before it started and was written from a goroutine while the request path read it, so every caller arriving during a refresh also passed the interval check and launched its own full anime + manga collection request. That landed precisely during a library scan, which checks collection membership once per media. The timestamp is now atomic and stamped up front, and a refresh is single-flighted.
- 🐛 anilist: Queued list updates give up instead of retrying forever, and no longer block live ones. An update AniList would never accept was retried every five minutes for the life of the install; it is now dropped after 8 attempts or 7 days, with a toast naming the media so the change is not lost silently. The sync lock is also taken per entry rather than around the whole batch — held for the batch, a user's episode-progress update waited behind every queued entry ahead of it, each allowed 20 seconds — and overlapping sync ticks are skipped rather than queued behind each other.
- 🐛 util: The global log buffer guards itself. Every logger writes into one shared `bytes.Buffer`, but the mutex was taken only when draining it to a file, leaving the writes racing — any two goroutines logging at once. This made `go test -race` unusable across much of the server.
- 🐛 library: Concurrent local-file updates no longer lose each other. Every caller read the same shared slice through `db_bridge.GetLocalFiles`, mutated the same `*anime.LocalFile` values in place and wrote the whole blob back under the id it had read: a data race on the package's globals and on the file structs themselves (the race detector reports it), and a silently dropped change whenever two requests overlapped — locking the library while another request matched a file, say. Local files are now published as an immutable snapshot that readers share without copying, and every change goes through `db_bridge.MutateLocalFiles`, which copies, mutates the copy and persists it with the whole read-modify-write serialized. Slow work stays outside the lock: manual matching hydrates metadata first and applies only the resulting swap. Also fixed an inverted condition in the plugin API's `saveLocalFiles`, which replaced every local file the plugin did *not* pass with a nil entry and wrote that to the database.
- ✨ settings: The AniList media cache duration is configurable. How long anime and manga details are served from the cache before AniList is asked again was a 24-hour constant, and it is the main lever against the API's rate limit — a library scan sends one request per entry of every media's relation tree. It is now a setting under Settings → Server → App, next to the AniList caching toggle, with `0` keeping the 24-hour default. List and progress data is unaffected: it is always fetched fresh.
- 📝 docs: The developer docs describe the tree as it actually is. `DEVELOPMENT_AND_BUILD.md` had drifted far enough to mislead: it named port `43001` for the development Go server in five places when `dev:go` and the web client's localhost routing both use `43000`, required Go 1.23 against a `go.mod` on 1.26.5, pointed at `seanime-web/api/generated/` for emitted types (the path is `src/api/generated/`), gave the codegen command as `go generate ./codegen/main.go` where every other doc in the repo says `go generate ./codegen`, located the AniList queries in an `internal/anilist/` that does not exist, called the frontend bundler Vite two lines after correctly calling it Rsbuild, and documented a `scripts/record_anilist_fixtures` helper that is not in the tree at all. It also claimed the server rejects a relative `--datadir`, which contradicted its own earlier paragraph and stopped being true when relative paths were fixed. The installer, codegen and testing sections are now pointers to `installer/*/README.md`, `codegen/README.md` and `internal/AGENTS.md`, which carry the same material accurately, taking the file from 341 lines to 209. The `go generate`/never-`go run` warning that was restated in five files is now stated once in `codegen/README.md` and cross-linked; `CONTRIBUTING.md` gains the two generated paths and the one test-helper builder its lists were missing; and a stray `</content>` tag left by an editing tool is gone from `CONTEXT.md` and both ADRs.

- ✨ installer: Seanime installs on Linux the way it already did on Windows. `install-linux.sh` is the counterpart of `install-windows.ps1`: per-user by default, no root, binary in `~/.local/bin`, an XDG desktop entry and hicolor icons (16–256 px, downscaled from `internal/icon/logo.png`) in `~/.local/share`, and the data directory left wherever the server itself would put it — `~/.config/Seanime` — rather than relocated next to the binary as the Windows installer does, so reinstalling to a different prefix never moves a byte of library. The menu entry does not run `seanime` directly, because the server is headless and a bare `Exec=` would look to whoever clicked it like nothing happened: an installed `seanime-launch` checks whether the port already answers, starts the server under `setsid` if not, polls the public `/api/v1/status` — the endpoint `server.Dockerfile` already uses as its healthcheck, with a probe that accepts a 401 so it also works against an OIDC instance — and only then hands the URL to `xdg-open`. It passes **only** `--datadir` and reads the address out of `config.toml` instead, because the server rewrites that file whenever `--host`/`--port` or `SEANIME_SERVER_HOST`/`PORT` differ from the stored value, and a launcher that repeated them would overwrite a hand-edited config on every launch. `Terminal` is not a key the Desktop Entry specification allows inside an action group (`desktop-file-validate` rejects it outright), so the "Start in a terminal" action re-execs the launcher inside whichever emulator the machine actually has, picking the right argument form per emulator rather than assuming everything takes `-e`. `--server-url` adds a second, client-only entry that starts nothing and opens a remote instance, with the URL in one editable file that a reinstall never touches. `--systemd` installs a deliberately *un*sandboxed user unit — a desktop server has to be able to spawn the media player into the session. `--system` installs to `/usr/local` with a `seanime` service user and a unit hardened to match the posture `deploy/k8s/deployment.yaml` already sets, and seeds a `config.toml` containing `capabilities = []`: without that line a bare-metal server with no proxy, external URL or OIDC configured yet looks like a local desktop install to `ResolveDefaultCapabilities` and starts with `exec`, `filesystem`, `extensions`, `selfupdate` and `nakama-host` all granted. `--uninstall` removes the binary, entries, icons, PATH file and unit, and deliberately keeps the data directory, the settings file and the service user. `npm run build:install` and `npm run install:linux` dispatch to it through the same `run-script-os` pattern the Windows scripts use, which means — as with `install:windows` — options have to go to the script directly: npm rejects an unrecognised flag before `run-script-os` can forward it.
- 🐛 anilist: Privacy-only list updates no longer fail with a 400. "Privatize adult entries" sets nothing but `private` and `hiddenFromStatusLists`, but the generated client's variables map is fixed-shape, so every unset argument still went on the wire as `null` — and AniList applies an integer validation rule to `scoreRaw` and `progress` whenever those keys are present, rejecting the whole mutation with `The score raw must be an integer`. `UpdateMediaListEntry` now omits nil arguments instead of sending them as null, which is what `UpdateEntryParams` already documented about itself and what AniList reads as "leave this field alone". Every caller that fills the fields in is unaffected: the edit modal always sends a score and progress (falling back to `0`) and sends an unset date as absent rather than null, so null and omitted were equivalent for them. Two knock-on effects are fixed with it. A 400 is no longer counted toward the cache layer's API-health threshold, so a library with four or more public adult entries stops tripping "the AniList API is experiencing issues" and dropping the whole integration into cache-only mode over what is a malformed request, not an outage; and a 400 is no longer queued for offline replay, where it would have been retried every ten seconds forever. Also fixed a nil dereference in the mutation's own debug log, reachable from the queue-sync path that passes no media ID.
- 🐛 anilist: Your AniList profile no longer goes stale until you sign out and back in. The viewer — username, avatar, banner and profile options — was fetched exactly once, at login, and frozen into the account row that `/api/v1/status` rebuilds its response from on every page load, so changing your avatar on anilist.co left Seanime showing the old one indefinitely; the ten-minute collection cron refreshed both media collections but never the account behind them. It is now refetched once on startup and from that same cron. Four details carry the weight. The refresh is throttled to once an hour against `viewer_updated_at` — a column this fork's schema already carried, and nothing read — so a ten-minute tick almost always makes no AniList request at all; a persisted timestamp rather than an in-memory one, so restarting repeatedly cannot turn it into a hot loop. That throttle is the point: a banner image is not worth adding to the request pressure several recent changes here went to reduce, and a 429 stalls every other request until the reset header allows one. It goes through the raw AniList client rather than the platform's cache layer, which both avoids being served the cached viewer it exists to replace and keeps it away from that layer's invalid-token callback — a substring match on the error text, which wipes the account row; a background poll must not be able to sign you out because AniList was briefly unreachable, so a failure here is logged and otherwise ignored. It runs off the boot path, since the viewer query can block for as long as a rate-limit reset window. And it only tells the browser anything when the viewer actually changed, by re-marshalling and comparing bytes before emitting the invalidation the client already listens for — the stored token is carried through the write, which overwrites every column. Separately, the AniList stats behind the sidebar profile popover were cached under a constant key with a one-hour TTL and never cleared, so signing in as a different account served the previous account's anime count and hours watched for up to an hour; they are now keyed by username.
- 🦺 codegen: The generated API contract now ships runtime zod schemas, and responses are checked against them during development. `codegen` emits a schema for every generated type, a request-body schema for every mutation, a `z.enum` plus values array for each of the 57 string-literal unions, and an endpoint→schema lookup; `seanime-web` consults it at the single point where a response used to become typed data through an unchecked `as T`. It is a probe, never a guard — a mismatch is logged once per endpoint through the existing dev-only validation reporter and the original data is returned untouched, so a schema that is itself wrong cannot break a working screen. Production is unaffected: the dynamic import sits inside a development-only branch, so the bundler drops the schema chunk entirely (23.7 kB gzipped, measured). Two details carry the weight — optional fields are `.nullish()` rather than `.optional()`, because Go marshals a nil pointer, slice or map as `null` rather than omitting the key and over half of all generated fields are optional that way; and objects are loose, so a field the generator does not know about is preserved rather than silently stripped. A generated, type-only assertion file makes the schemas and the TypeScript types unable to drift: add a field to a Go struct without regenerating and the frontend typecheck fails.
- ⚡ anilist: The tag map behind the list and library filters no longer costs a whole-collection AniList query on every refresh. Three layers were discarding it in step: the cache layer fetched it network-first even though its bucket is permanent and tags are immutable; `invalidateCollectionCaches` emptied that bucket after every list-entry mutation; and the handlers held it in package globals that a refresh callback set to `nil`. Since a collection refresh runs on a cron *and* after every edit, changing your episode progress threw the map away and queued a second full `MediaListCollection` fetch purely to read tag names — a significant share of the 429s this client saw. The map is now reconciled instead of rebuilt: it is diffed against the already-in-memory collection, and only media that genuinely joined the collection are fetched, one small `GetMediaTagsById` query per 50 ids (falling back to the single full query when the delta is large enough that chunking would cost more). The common case makes no AniList request at all. The frontend hooks also carry a `staleTime`, so revisiting the lists or library page no longer re-asks the server.
- 🏗️ anilist: `TestCacheLayerLogsOutOnInvalidToken` no longer panics the whole `shared_platform` test binary. It hand-built a `CacheLayer` without a logger, and `checkAndUpdateWorkingState` logs the raw error before logging out, so the nil dereference aborted the process and every other test in the package — including the new collection-tag cache tests — never ran.
- 🐛 anilist: Fixed a data race on the collection tag caches. `tagsCache` and `mangaTagsCache` were package globals read from HTTP handler goroutines and set to `nil` from the `go f()` refresh callbacks with no synchronisation. They were also unkeyed, so signing into a different AniList account served the previous account's tags until the next refresh. Both are now one `result.Cache` keyed by media type and username, with a TTL so community edits to a media's tags are still picked up.
- ⚡ anilist: Media detail responses no longer carry tag text that nothing renders. `AnimeDetailsById` and `MangaDetailsById` requested all nine `MediaTag` fields for each of a media's 20-40 tags, including a multi-sentence `description` — none of which is displayed; the tag list renders a name badge. `description` and `userId` are dropped; `category`, `rank` and the two spoiler flags are kept, because the type reaches third-party plugins through the `GetAnimeDetails` hook event and narrowing it further would break them. This shrinks both the responses and the on-disk `anime-details` cache entries.
- 🦺 codegen: The `gofmt` pass over the generated `internal/events/endpoints.go` is no longer allowed to fail silently, and a request body that embeds a type no longer panics the generator. The `gofmt` result was discarded, so a missing or failing `gofmt` produced an unformatted file that differs from a contributor's regeneration — failing the codegen freshness check with nothing to explain why. The embedded-field crash was latent: no handler embeds a type in its `body` struct today, but the loop indexed the field's first name unconditionally, unlike the equivalent loop for top-level structs.
- 🐛 codegen: Request body field descriptions are no longer duplicated in the generated frontend types. The parser appended to the comment slice while ranging over it, so each line was emitted twice with a blank line between — visible in `endpoint.types.ts` as a JSDoc block that repeated itself on `SearchTorrent.type` and `TorrentstreamStartStream.preload`.
- 🏗️ codegen: The generator now has a test suite — 256 cases over the type mapping, the handler doc-comment grammar (`@summary`/`@route`/`@param`/`@returns`), struct and alias extraction, the reference graph (including the cycles its visited-set guard exists for), and golden files for the emitted TypeScript. A determinism suite runs the whole pipeline ten times and compares bytes, which is the property the "Codegen up to date" CI job silently depends on: several stages iterate Go maps before emitting, and a dropped sort would otherwise surface as an intermittently red CI job on unrelated pull requests. Two pre-existing inconsistencies are pinned by tests that document them rather than quietly fixed — `[]byte` becomes `Array<string>` in TypeScript while its Go type is recorded as `string` (an unreachable guard; fixing it would retype 41 committed frontend fields), and body-field descriptions are emitted twice.
- 🏗️ codegen: The generator is now testable and fails loudly. Every knob that decides how Go types are named and which ones reach the frontend — the per-package type prefixes, the three lists of extra structs to include, the endpoint-key acronym repairs — moved into a single `codegen/internal/config.go`, and the Go→TypeScript scalar table that was copy-pasted into three functions (and had already drifted between them) is declared once. Errors are returned rather than swallowed: `ExtractStructs` used to print a message and exit 0 on a failed walk, writing a truncated `public_structs.json` that would then be committed as the API contract, and every `WriteString` in the package discarded its error, so a full disk produced a half-written file and a successful build. Handler doc-comment parsing (`@summary`/`@route`/`@param`/`@returns`) and request-body extraction came out of a 240-line `filepath.Walk` closure into named functions. Also deleted `GenerateHandlerHookEvents`, 146 lines that nothing called. Generated output is byte-for-byte unchanged.
- 🐛 server: `--datadir` and `SEANIME_DATA_DIR` accept a relative path again, resolved against the directory the server was started from. Only absolute paths were allowed, so `npm run dev` and `mprocs` — both of which pass `--datadir=./dev-datadir` — could not start at all. Path values inside `config.toml` may now be relative too; those resolve against the data directory rather than the launch directory, since `config.toml` lives inside it and the launch directory differs between the installer, the systray and a systemd unit. `config.toml` still stores the `$SEANIME_DATA_DIR/...` placeholders rather than resolved paths, so a data directory stays relocatable, and a path that names no directory at all (an unset variable, or `.`) is now rejected outright instead of quietly turning the current directory into the data directory. `~` is not expanded. This also closes a gap where `offline.dir`, `offline.assetDir` and `torrent.dir` reached the writable-roots confinement list unresolved.
- ✨ manga: You can now upload `.zip`/`.cbz` archives straight into the local manga library, and have the library matched to your AniList entries automatically. A new "Local manga library" panel (manga library ⋮ menu) lists every series folder with its chapter count, uploads an archive into a new or existing series, maps series to entries by hand, and deletes them. Uploaded archives are re-packaged into flat CBZs with pages renamed in reading order, so an arbitrary download reads correctly regardless of how it was laid out; an archive containing one folder per chapter is split into a chapter each. The scan matches each folder name against your manga collection, maps the confident matches, and reports the rest with the closest candidates so you can finish by hand — a folder is never mapped to an entry another folder already claims, and mappings you made yourself are left alone unless you ask for a re-match.
- ✨ manga: Chapters written into the local library now carry a `ComicInfo.xml` document, so external readers (Komga, Kavita, Tachiyomi, YACReader, …) see the series, chapter and volume numbers, summary, genres, year, AniList link, reading direction and per-page dimensions instead of an unlabelled pile of images. The metadata comes from the AniList entry the series maps to, falling back to the folder and file names when nothing is mapped. Page geometry is measured from the bytes actually written rather than trusted from the source.
- ✨ manga: Added "Rebuild as CBZ" for a local series — it rewrites the stored chapter files in place as proper CBZs (pages flattened into reading order, junk entries dropped, loose `.zip` files renamed to `.cbz`) and refreshes their metadata, which is also how you update a series' metadata after mapping it to a different entry. Chapters are rewritten one at a time and each rewrite is atomic; formats Seanime cannot read (`.cbr`, `.pdf`), unreadable archives and rewrites that would overwrite a different chapter are reported as skipped rather than touched.
- ✨ manga: Local chapters can now be downloaded — one chapter as a CBZ, or a whole series as a zip of CBZ files. The download normalizes as it streams, so a folder of loose images or a hand-made `.zip` comes out as a proper CBZ with metadata while the stored files are left exactly as they are. The chapter list in the local library panel shows each file's format, size and whether it already carries metadata.
- 🐛 manga: Local chapters stored with their pages inside a folder are no longer unreadable. Pages are addressed by filename, but were registered under their full path inside the archive, so every page of a nested CBZ answered "page not found"; duplicate filenames across folders are now disambiguated too.
- 🐛 manga: Local chapter pages are ordered by page number rather than by filename, so an archive whose pages are not zero-padded no longer shows page 10 before page 2.
- 🐛 manga: Re-mapping a manga to a different source manga now survives a restart. Each mapping was inserted as a new row rather than replacing the previous one, so once the in-memory cache was gone the stale mapping was the one found.
- 🦺 security: The AniList access token no longer lingers in the URL after signing in. AniList returns it in the fragment (`/auth/callback#access_token=…`) and the manual-entry form puts it there too; the app read it and left it, so it stayed in the address bar and in browser history for good — surviving sign-out — and the issue recorder captures page URLs, so it could ride along into a public bug report. The fragment is now cleared before the token is used.
- 🦺 security: The AniList access token is redacted from exported logs and issue reports. The anonymizer only knew about credentials stored in settings, and this one lives on the account row, so nothing scrubbed it. It could get there in the first place because the database logger printed failing queries with their values interpolated — those queries carry the token, the media-player and torrent-client passwords and the Nakama passwords. The logger now prints placeholders, and the token is redacted alongside the settings credentials. The translation API key was also missing from the redaction set.
- 🦺 security: Extensions can no longer be handed the AniList token silently. Switching Seanime's AniList client to an extension-chosen endpoint (`$anilist.useCustomApi`) attaches the user's token whenever the extension supplies no credential of its own, but the consent prompt only mentioned authentication when the extension volunteered it — so the case that hands over the account was the quiet one. The prompt now states which credential travels to the endpoint, and requests to it go through the same dial-time filter as other outbound traffic, so a custom endpoint cannot point at loopback, the LAN or a cloud metadata service. The `$fetch` binding no longer receives the token at all; an extension that needs it still asks for the `anilist-token` permission and reads it through `$database`.
- 🦺 security: Plugin webviews no longer receive the AniList token. The guard that was supposed to strip it discarded its own result, so any string a plugin sent through a webview channel went to the iframe unmasked. Fixing it also fixes a second bug in the same block: with no AniList account connected the guard matched the empty string against everything and silently dropped every structured message a plugin sent.
- 🦺 security: The server credential no longer travels in the `/events` websocket URL. A websocket handshake cannot carry headers, so in password mode the browser put the hashed server password — the same value `X-Seanime-Token` carries, and therefore a credential for the whole API — in the query string. Seanime's own access log skips `/events` and redacts `token=` anyway, but the reverse proxy in front of it logs the full request line, and the URL also lands in browser history. Clients now exchange the credential for a short-lived, `/events`-scoped ticket at `/api/v1/auth/ws-ticket` and send that instead; tickets minted for a logged-in browser are bound to that session. The raw hash is still accepted so non-browser clients keep connecting.
- 🦺 security: Failed requests no longer print the server credential to the browser console. Both the query and mutation error paths logged the whole `AxiosError`, which carries `config.headers` — and that is where the client puts `X-Seanime-Token`.
- 🦺 security: Credential fields are no longer captured into session replays. The qBittorrent, Transmission and debrid API-key inputs in the setup wizard were the last unmasked ones, which mattered beyond shoulder-surfing: the issue reporter masks recorded input by type, so anything typed there was recorded verbatim into the replay users attach to public bug reports. The recorder now also masks every `textarea`, which is how the AniList access token is entered — that one cannot be a password input.
- 🦺 security: The AniList access token is no longer part of the client-facing user object. `/api/v1/status` overwrote it with `"HIDDEN"` on the way out, one forgotten assignment away from shipping the real token; the field is now excluded from serialization outright and has left the API type.
- 💥🦺 security: Privileged actions are now granted by `server.capabilities` in `config.toml` instead of being inferred from the request. Previously, filesystem browsing, process spawning, extension installation and self-update were unlocked by a request that *looked* local — a private source address plus a loopback `Host` and `Origin`. Every one of those inputs is chosen by the caller, and inside a container orchestrator every peer is on a private address, so anyone able to open a socket to the server could forge them and reach `open-in-explorer`, `install-update`, extension installation from an arbitrary URL, and arbitrary filesystem paths. The heuristic is removed; grant `"exec"`, `"filesystem"`, `"extensions"`, `"selfupdate"` and/or `"nakama-host"` explicitly (`"all"`/`"none"` shorthands available). **Breaking:** a local install with no reverse proxy, external URL or OIDC still defaults to everything granted, but any proxy-fronted or OIDC deployment now starts with all of them denied — add the ones you need. Origin checks remain, but only to reject cross-site requests, never to authorize one.
- 🦺 security: An empty Nakama host password no longer authenticates. `subtle.ConstantTimeCompare` reports two zero-length inputs as equal, so a host-mode server with no password accepted any request with an absent or empty `X-Seanime-Nakama-Token` — reaching the library listing, per-entry file listing, file streaming and debrid URL endpoints without a session, in both password and OIDC modes. Host mode additionally requires the `nakama-host` capability, and the settings API now refuses to enable it with a password shorter than 8 characters.
- 🦺 security: Outbound request filtering is now enforced at dial time on the address actually being connected to, rather than on the URL string beforehand. This closes DNS rebinding (a name that answered publicly for the check and privately for the connection) and covers redirect chains, which were previously followed to wherever they pointed. Resolution failures now fail closed instead of being treated as permission, and carrier-grade NAT (`100.64.0.0/10`) and IPv6 unique-local (`fc00::/7`) are refused alongside the existing ranges. Applies to the video and image proxies, extension `fetch`, direct streams and the extension marketplace.
- 🦺 security: `ffmpeg`/`ffprobe`, media-player and torrent-client executables are validated before being spawned — they must exist, be executable, and must not live inside any directory Seanime itself writes to (data dir, caches, download and library roots). Otherwise a file planted through the ordinary download or extract paths could be selected as the transcoder over the settings API. The same check applies to plugin `$os.cmd`, which additionally now requires the `exec` capability: an extension manifest declaring `sh` with a wildcard argument list was previously self-authorizing code execution.
- 🦺 security: Stored credentials are no longer readable over the API. `/api/v1/status`, `/api/v1/settings`, `/api/v1/debrid/settings`, the `settings` websocket broadcast and the plugin `$app.settings` binding returned the full settings blob, so any authenticated session — or any installed extension — could read the VLC, qBittorrent and Transmission passwords, the translation and debrid API keys, and both Nakama passwords. The Nakama host password is itself an authentication credential for this server's peer endpoints, so reading it was an escalation. Those fields now leave the server as a placeholder; settings forms round-trip it unchanged (saving does not clear them), typing a new value replaces it, and emptying the field still clears it.
- 🦺 security: Media query tokens (`?token=`) are now capped at 6 hours instead of 24, and the cap is enforced on validation as well as on minting — in password mode the browser holds the signing secret and picked its own expiry, so a token could previously claim any lifetime it liked. Tokens minted for a logged-in browser are additionally bound to that login session, so signing out or letting the session lapse revokes every media URL minted under it. Tokens minted without a request context (the URLs handed to external players) stay unbound, as they have no session to bind to.
- ✨ deploy: Added `deploy/k8s/` — reference Kubernetes manifests for an OIDC-protected, ingress-fronted deployment. The pod runs non-root with a read-only root filesystem, all capabilities dropped, `seccompProfile: RuntimeDefault` and no service-account token, in a namespace enforcing the `restricted` Pod Security Standard; the media volume is mounted read-only. NetworkPolicies admit only the ingress controller and confine egress to publicly routable addresses, excluding RFC 1918, carrier-grade NAT and `169.254.0.0/16` — the same boundary the server enforces at dial time, but enforced by the CNI, outside the process that extension code runs in. Requires a CNI that implements NetworkPolicy; Flannel silently ignores it.
- 💥 server: With OIDC configured, an empty `server.trustedProxies` is now a startup failure rather than a warning. Without it, client IPs — and therefore rate limiting and audit logging — are whatever the caller claims. Set it to your reverse proxy's address or CIDR, or set `server.oidc.allowInsecure` for local development.
- ✨ auth: Added generic OIDC login (`[server.oidc]` in `config.toml`) — the whole app can now be gated behind any OpenID Connect identity provider (Keycloak, Authelia, Pocket ID, Dex, Google, …) with an explicit allowlist of subjects/usernames. Sessions are server-side (SQLite-backed, sliding expiry with an absolute cap) and carried by a `__Host-` HttpOnly/Secure/SameSite=Lax cookie; the OAuth flow uses state + nonce + PKCE and discards IdP tokens after identity verification. To sign in with GitHub, front it with an OIDC IdP such as Dex or Authelia (GitHub's own OAuth2 is not OIDC). See `WEB_DEPLOYMENT.md`.
- 🦺 security: While OIDC login is active the server password is disabled entirely, secure mode is forced to at least `hardened`, and the following protections apply: unauthenticated clients only ever receive a minimal login shell (the SPA bundle, `/assets`, `/manga-downloads` and `/offline-assets` are session-gated), CORS no longer reflects arbitrary origins with credentials, state-changing requests pass a `Sec-Fetch-Site`/Origin CSRF check, browser security headers (nosniff, frame-ancestors 'none', Referrer-Policy, Permissions-Policy, HSTS) are set, OIDC endpoints are rate-limited, and media query tokens are signed with a per-boot secret (minted server-side via `/api/v1/auth/media-token`).
- 🦺 security: Enabled request body-size limits on control-plane mutations (previously written but unwired)
- 🦺 security: Media HMAC query tokens are now scoped — `/api/v1/auth/media-token` only mints tokens for media/streaming endpoints, and `?token=` auth is only honored on those endpoints, so a leaked media URL can no longer act as a general API credential
- 🦺 security: Credentials no longer reach the log files — sensitive query values (`token`, `code`, `state`, `password`, `secret`, `client_id`) are redacted from access-log lines, and exported/anonymized logs additionally scrub OIDC `code`/`state` values
- 🦺 security: Password, websocket-token and Nakama host-password checks now use constant-time comparison
- 💥 Removed the Electron desktop app (`seanime-denshi`), the Qt PoC frontend (`seanime-qt`) and all desktop-specific build variants — the project now ships the Go server (systray or headless builds) + web UI only. The `-tags=nosystray` binaries are now simply the headless builds. Desktop-only web features went with it: the MpvCore (libmpv) built-in player UI, Electron cast integration, the Denshi settings tab, and the `--desktop-sidecar` server flag.
- ✨ server: The standalone Linux server now shows a system-tray icon like Windows does — icon, tooltip, and a menu to open the web UI, anime library, data directory, and log directory, plus Quit. Built on the existing `fyne.io/systray` dependency (pure-Go D-Bus/StatusNotifierItem on Linux, so no cgo). The standalone Linux download ships this tray build. Headless deployments (systemd, no D-Bus) should use the `nosystray` binary. macOS remains headless.
- ✨ anilist: Added per-entry privacy controls — the list-entry editor now has "Private" (hide from other AniList users) and "Hide from status lists" toggles for both anime and manga, threaded through a new `UpdateEntryParams` on the platform and the `SaveMediaListEntry` mutation; entries fetched from AniList now surface `private`/`hiddenFromStatusLists`, with a lock badge on private entry cards
- ✨ anilist: Added an "adult privacy" policy — a new "Make adult titles private by default" setting (enabled by default) makes newly-added adult (`isAdult`) entries default to private + hidden from status lists on AniList; existing entries are never re-forced, and a deliberate later choice always persists
- ✨ anilist: Added an adult-exposure alert — an inline warning in the entry editor and a session-dismissible collection banner ("N adult titles are publicly visible") on the anime and manga libraries, with a one-click "Make all private" bulk action (`/api/v1/anilist/privatize-adult-entries`); the alert is independent of the setting and reflects real exposure
- 🔀 Merged upstream 5rahim/seanime v3.10.2 into the fork (41 upstream commits); the fork version is now `3.10.2-fork.1`
- ✨ manga: Adopted upstream's server-synced manga preferences and source-refresh job, while keeping the fork's manual source-match flow; provider auto-search stays opt-in, so UI-driven loads still ask you to pick a source (`ErrMangaMatchRequired`)
- 📝 docs: Rewrote the `AGENTS.md` files to describe the actual stack — the frontend docs still described Next.js 15 / React 18 / the App Router after the migration to Rsbuild + TanStack Router, and both subproject files printed a codegen command (`go run ./codegen`) that resolves its relative paths outside the repository
- 🏗️ build: The root npm scripts are platform-agnostic and, more to the point, they run again. `dev`, `build`, `build:api` and `build:installer` all shelled out to PowerShell scripts — `go-run-windows.ps1`, `build-seanime-web.ps1`, `build-api.ps1` and `installer/build.ps1` — that were never committed, so they failed on Windows too, not just on Linux and macOS. `npm run build` is now `build:web` → `build:embed` (copy `seanime-web/out` into the root `web/` that `//go:embed all:web` reads) → `build:api`, using the same headless static build as CI and both Dockerfiles, and emitting `dist/seanime` or `dist\seanime-windows-amd64.exe`. `npm run dev` runs the Go server itself, against the gitignored `dev-datadir/`. `install:windows` and `build:installer` stay Windows-only — the latter now invoking the Inno Setup compiler directly — and exit with an explanation elsewhere
- 🐛 build: `npm run dev` no longer restarts the Go server forever without ever serving a request. The `nodemon --ignore` globs were unquoted, so a POSIX shell expanded them into the surrounding argument list before nodemon parsed them and most of the codegen output went unignored — each codegen run retriggered the next, and the Go watcher restarted on `internal/events/endpoints.go` as well. The globs are quoted (on Windows `cmd.exe` never expanded them, so this only ever broke on Unix) and the Go watcher ignores the generated file
- 👷 ci: Added a `Test` workflow — `go test` (with a documented exclusion list for packages needing gitignored AniList fixtures or a local config), Vitest, and a codegen-freshness check that fails when `go generate ./codegen` changes the tree
- 👷 ci: Added Biome linting for the web, scoped to files changed in a PR; rules with a large inherited backlog are disabled with their counts recorded in `seanime-web/biome.jsonc`. The formatter is configured to match house style but deliberately not enforced
- 🦺 manga: Filters persisted in `localStorage` are now validated on read — `sourceProvider` was added to a persisted type, so entries written before it existed had `undefined` where the type promised a `string`
- 🦺 player: Media-core preferences stored by an older version are now validated field by field instead of being spread through a `Partial` cast, so a value of the wrong type falls back to its default rather than reaching player state
- 🦺 plugins: Websocket frames and third-party plugin batch payloads are now schema-checked at the boundary (`seanime-web/src/lib/validation/`); malformed frames are dropped and a bad event in a batch no longer throws inside the listener loop, taking every other listener on that frame with it
- 🦺 codegen: Regenerated stale handler metadata and removed a dead `--skipHandlerHookEvents` flag whose generator call had been commented out
- 🦺 tests: Fixed two `manga-preferences` tests left failing by the v3.10.2 upstream merge, and taught Vitest the `@/` path alias so tests can import modules with runtime `@/` imports

## v3.10.2

- ⚡️ Perf (Directstream): Improved torrent streaming handling
  - Prevents delayed HTTP responses on large torrents
  - Faster seeks and piece prioritization
- ⚡️ Torrent Search: Reduced cache TTL and automatic retries
- 🦺 TorBox: Fixed download link filename encoding
- 🦺 Issue Recorder: Upgraded rrweb to fix session replay
- 🦺 Autoselect: Fixed language parsing
- 🦺 MpvCore: Fixed autonext on video end
- 🦺 AniList: Restrict retries to 429 errors only

## v3.10.1

- ⚡️ Manga: Made the refresh button more prominent
- 🦺 Cache layer: Fixed logging out on invalid token
- 🦺 UI: Fixed manga list disappearing due to unread only option (regression)
- 🦺 Plugins: Fixed DOM observe method incorrectly firing twice

## v3.10.0

- ⚡️ Manga: Improved source refresh
  - Refresh saved sources, find missing sources, or compare all installed providers
  - Retry failed entries or find alternatives when a source stops working
- ⚡️ Built-in Players: Configure extra chapters to skip
  - Custom patterns for auto-skip, skip buttons, and timeline highlighting
- ⚡️ VideoCore: Faster and more reliable subtitles
- ⚡️ Torrent: Optional availability badges for recently released episodes
- ⚡️ Online Streaming: Improvement to reliability
  - Refresh stale source urls before switching providers
  - Keep provider, server, quality, audio, and subtitle choices during recovery
  - Remember HLS quality between episodes
  - Respect provider defaults and per-anime subtitle choices
  - Support subtitles that require provider headers
- ⚡️ Denshi: Restore scroll position on Search and Lists
- ⚡️ Denshi: Export MpvCore logs from Video Playback settings
- ⚡️ Plugins: Show badge counts for unpinned tray plugins
- ⚡️ Plugins: Added APIs for custom Discord Rich Presence activities and AniList avatar URLs
- 🦺 Transcoding / Direct Play: Fixed codec and container detection and stopped reusing stale media containers
- 🦺 MpvCore: Fixed the player background color
- 🦺 Nakama: Fixed watch parties using custom-source media
- 🦺 VideoCore: Fixed stale playback sessions blocking a new client
- 🦺 MPV/IINA: Restoring watch progress now waits until media is ready
- 🦺 Cache: Fixed deleted file cache entries remaining active in memory
- 🦺 UI: Fixed some visual bugs
- ⬆️ MpvCore: Updated mpv-prism to 0.1.8
  - Better support for dual-gpu setups
  - Fixed startup race causing infinite loading
  - Fixed logging on Windows
- ⬆️ Updated dependencies

## v3.9.1-fork.3

- ✨ extensions: Install extensions from the local filesystem — `file://` URIs and absolute paths are now accepted anywhere an extension URL is (manifest, payload, repository, marketplace), reading from disk instead of over HTTP
- ✨ extensions: Added "Reload from source" — re-fetches an installed extension's manifest and payload from its source and reinstalls regardless of version, so in-place edits to local extensions are picked up (version-based update checks miss them)
- ✨ extensions: Added a local file browser for picking a manifest/repository file, backed by a new `/api/v1/file-selector` endpoint, wired into the web "Add extension" flow
- ✨ seanime-qt: Added a native file picker to the "Add extension" dialog for installing from a local manifest, plus a "Reload from source" action on the Extensions page

## v3.9.1-fork.2

- ✨ seanime-qt: Added a proof-of-concept Qt/QML desktop frontend (library browser + detail viewer) built with PySide6, using only Qt libraries so it can be ported to C++ Qt; connects to the existing Go REST API
- ✨ seanime-qt: Added an in-app AniList login flow (embedded QtWebEngine view) using the OAuth authorization-code grant — captures the redirect `code`, exchanges it for an access token at AniList's token endpoint, and authenticates against `/api/v1/auth/login`
- ✨ seanime-qt: Added a live "find in library" filter (client-side `QSortFilterProxyModel` over the library grid)
- ✨ seanime-qt: Added an advanced AniList search (queries `/api/v1/anilist/list-anime`) with filters mirroring the web UI — sort, genres (multi-select), format, season, year, status, and minimum score — plus "Load more" pagination; results open in the detail view
- ✨ seanime-qt: Expanded the Discover feed into multiple carousels like the web UI — Trending, Top of the Season, Best of Last Season, Coming Soon, Trending Movies, and Missed Sequels (`/api/v1/anilist/list-anime` and `/api/v1/anilist/list-missed-sequels`); the current/previous season is computed client-side
- ✨ seanime-qt: Expanded the detail page toward web-UI parity — banner, metadata (score, status, format, season/year, episode count, duration, next-airing countdown), genre chips, relations, recommendations, and characters (via `/api/v1/anilist/media-details/:id`) — plus interactive AniList list editing (status/score/progress via `/api/v1/anilist/list-entry`) and per-episode mark-watched/unwatch (via `/api/v1/library/anime-entry/update-progress`)
- ✨ seanime-qt: Added a Profile view (AniList avatar, banner, username, and local library count from `/api/v1/status`)
- ✨ seanime-qt: Cache the AniList access token locally (QSettings, scoped per server) and silently re-authenticate on connect, so the browser login isn't required every launch; rejected/expired tokens are dropped from the cache automatically
- 🦺 seanime-qt: Fixed a cascade of "Cannot read property … of null" QML errors on exit by tearing down the QML engine before the controller; also handle Ctrl+C cleanly and quiet the embedded browser's console/Chromium log noise
- 🦺 seanime-qt: The library's empty state now distinguishes a failed load (e.g. an expired AniList token) from a genuinely empty library, showing the error plus "Log in with AniList" / "Retry" actions instead of a misleading "Library is empty."
- ✨ seanime-qt: Added a left sidebar navigation (mirroring the web frontend) — logo, Home/Discover/Search/Profile items with active highlighting, connection status, and a user/login chip; page switching replaces the content root while detail/login push on top
- 🤖 seanime-qt: Added an agent-control harness so Claude Code can drive the app for development/debugging — an opt-in in-app control server (`SEANIME_QT_AGENT=1`) that screenshots, dumps the QML tree, injects clicks/typing/keys, reports keyboard focus and accessibility interfaces, invokes controller slots, and captures logs, plus an MCP server (`seanime-qt-mcp`, registered via repo `.mcp.json`) that manages the app lifecycle and exposes these as tools
- ♿ seanime-qt: Made the custom controls accessible and keyboard-operable — sidebar nav items, the user/login chip, and poster cards now expose proper `Accessible` button roles/names, are reachable via Tab with a visible focus ring, and activate with Enter/Space; poster grids and Discover carousels support arrow-key navigation with Enter to open; clickable non-button elements show a pointing-hand cursor
- ✨ seanime-qt: Added manga support — a manga library grid (`/api/v1/manga/collection`), a manga detail page (`/api/v1/manga/entry/:id`) with a per-provider chapter list (`/api/v1/extensions/list/manga-provider`, `/api/v1/manga/chapters`), and a long-strip (continuous vertical scroll) reader (`/api/v1/manga/pages`, images routed through `/api/v1/image-proxy` so provider request headers are applied) with read-progress tracking on scroll-to-end (`/api/v1/manga/update-progress`)
- ✨ seanime-qt: Added a Settings screen to edit the server's settings (`PATCH /api/v1/settings`), mirrored from `/api/v1/status`, and persist client connection preferences (host, port, token) to disk so they survive restarts
- ✨ seanime-qt: Introduced a shared `Theme` QML singleton (registered via `qmldir`) so colors and spacing are defined once and reused across every view
- 💄 seanime-qt: Applied the `Theme` tokens across every view (removing hardcoded colors) and matched the palette to the Seanime web frontend (near-black background, indigo `#6152df` accent); added motion and depth throughout — animated hover states, poster cards that lift with a GPU elevation shadow (`MultiEffect`), a staggered fade-in as grids/carousels populate, `StackView` page transitions (slide+fade on push, cross-fade on page switches), an animated active-nav accent bar, a slide-in error banner, and fade/scale entrances for the genre and list-entry dialogs
- 🦺 seanime-qt: Fixed an advanced-search crash — the filter object arriving from QML as a `QJSValue` is now unwrapped to a plain dict before use
- 💄 seanime-qt: Added an Appearance settings pane (client-local, applied live and persisted via QSettings) to control the UI — font size/scale (80–150%), spacing density (compact/comfortable/spacious), dark/light theme, and accent color (preset swatches or custom hex), with a live preview and reset-to-defaults; the `Theme` singleton now derives every token from these prefs (font/control sizes from the scale, spacing from the density, a full light palette selectable by mode, and the accent family derived from the chosen colour), and `Main.qml` bridges the persisted prefs into `Theme` on startup and on change since a QML singleton can't read the `app` context property itself
- 💄 seanime-qt: Added a "Poster size" slider to the Appearance pane (70–140%, client-local and persisted) that resizes poster cards live across every grid — the anime and manga libraries, search, and the split media grids; the `Theme` singleton now owns the poster grid cell size (`posterCellWidth`/`posterCellHeight` derived from the pref) and `AnimeCard`'s poster fills the cell so it scales proportionally instead of at a fixed height
- 💄 seanime-qt: Redesigned the advanced search view for clarity — a titled header with a live result count, a search field with an inline magnifier and clear (×) button, and the filters grouped into a distinct panel with active genre/tag selections shown as removable chips and a "Clear" action; results now auto-run on any filter change (title debounced), a busy indicator shows while a query is in flight, and the empty state adapts between a welcome prompt and "No results"
- 🦺 seanime-qt: Fixed the search view's broken initial layout — a stray "Load more" button that rendered over the empty-state text (the empty grid and its footer no longer compete for layout), and softened the results populate animation to a single fade so a full page appears smoothly; backed by a new `searchBusy` flag on the controller that is set when a search/page starts and cleared on results or error


## v3.9.1

- 🦺 VideoCore/MpvCore: Fixed preferred track selection
- 🦺 VideoCore/MpvCore: Enforce absolute path for screenshot dir
- 🦺 VideoCore: Fixed subtitles not appearing until after cycling
- 🦺 Nakama: Fixed online streaming watch parties (regression)
- 🦺 MpvCore: Fixed watch parties not working
- 🦺 Library: Update library size stats after a scan
- 🦺 Nakama: Send media to peers and host relay, fixes custom sources
  - Progress tracking is still not supported
- 🦺 Nakama: Fixed interference with connected peers not in watch party
- 🦺 Plugins: Fixed missing fields in Discord RPC API event payload
- 🦺 Plugins: Fixed tray icon badge state handling after remounts
- 🦺 Torrent Download: Fixed filename detection when downloading file
- 🦺 Manga: Workaround for AVIF file type when downloading
- 🦺 MpvCore: Fixed logging on Windows
- 🦺 MpvCore: Updated mpv-prism to 0.1.1
  - Linux: Removed bundled graphics libraries
  - Linux: Fixed EGL not working for certain configs
  - Linux: Fixed flickering issues when using shaders
  - Linux: Potential fix for GPU mismatches
  - Windows: Fixed UNC path handling
  - Windows: Potential fix for GPU mismatches
- 🦺 UI: Fixed minor UI bugs

## v3.9.0

- 🎉 Denshi: New libmpv-based Built-in Player (Experimental)
  - Enable in 'Settings > Video Playback'
  - Hardware-accelerated rendering directly in the app viewport (no external window)
  - Flawless codec and subtitle support on all platforms
  - Supports many 'mpv.conf' options and shaders
- ⚡️ UI: New splashcreen, updated components and colors
- ⚡️ Torrent Streaming: Up to 20% faster startup depending on seeding
- ⚡️ Debrid Streaming: Up to 5 seconds faster launch for cached streams
- ⚡️ UI: Support for alt + mouse wheel horizontal scrolling on carousels
- ⚡️ VideoCore: Support for screenshot directory
- ⚡️ Plugins: Added new ChromeDP APIs
- ⚡️ Discord: Seanime logo no longer displayed in Rich Presence
- ⚡️ Debrid: Premiumize support #845
- 🦺 Torrent Streaming: Fixed batch selection
- 🦺 VideoCore: Ability to exit fullscreen when next stream is loading
- 🦺 MPV/IINA: Fixed progress tracking dropping when media path is temporarily unavailable #836
- 🦺 AllDebrid: Fixed batch torrent streaming #841
- 🦺 Manga: Fixed unnecessary image proxy
- 🦺 Torrent Streaming: More accurate download progress reporting
- 🦺 Nakama: Refresh collection when turning off host library sharing
- 🦺 Torrent Client: Fixed runtime error when display name is null
- 🦺 Torrent Client: Use classic file-based downloading instead of memory-mapped files
- 🦺 Mobile: Potential fixes for debrid downloading
- ⬆️ Updated Electron to 42.4.0
  - Fixes AC3/EAC3 audio support detection on Windows for HTML5 player
  - Fixes security vulnerabilities
- ⬆️ Upgraded to Rust-based React Compiler

## v3.8.7-fork.2

- ✨ Search: Replaced the tags combobox with a grouped tags modal (browse by category, hover for descriptions)
- ✨ Watchlists: Added local groupings and watchlists to organize anime and manga (stored in the browser)

## v3.8.7

- ⚡️ VideoCore: Improved hls.js error handling
- 🦺 iOS: Fixes for media paths
- 🦺 UI: Fixed media entry modal number inputs
- 🦺 Torrent: Fixed search caching #827
- ⬆️ Updated hls.js

## v3.8.6

- 🦺 Fixed settings regression introduced in v3.8.5

## v3.8.5

- 🦺 Built-in Torrent Client: Fixed runtime error causing by pausing
- 🦺 Built-in Torrent Client: Added in-memory map fallback
- 🦺 VideoCore: Potential fix for body pointer events
- 🦺 Manga: Potential fix for image format and size detection failing
- 🏗️ Core: Improved support for gomobile

## v3.8.4

- ✨ Built-in torrent client (Experimental)
  - Only available as a feature flag
- ⚡️ Transcode: Support for Low-power Intel QSV
- ⚡️ Manga: Support for zooming
- ⚡️ AniList: Support for animated profile pictures
- ⚡️ Plugin: Added dropdown actions for manga
- ⚡️ Plugin: Option to change fetch redirect policy
- ⚡️ VideoCore(Perf): Optimized subtitle parsing
- 🦺 VideoCore: Fixed keybinds handling and input focus in mini player
- 🦺 Extension: Fixed unified code diff
- 🏗️ Core: Experimental support for gomobile

## v3.8.3

- ⚡️ Plugins: ctx.appSettings now includes debrid, torrent streaming and transcode settings
- ⚡️ Torrent streaming: Option to preload next stream (Unstable)
- 🦺 Scanner: Fixed runtime error caused by concurrent file checking
- 🦺 VideoCore: Fixed autonext skipping playlist episodes
- 🦺 VideoCore: Fixed playback failure when replaying fully downloaded torrent stream
- 🦺 VideoCore: Fixed occasional bugs caused by new React19 ref handling
- 🦺 VideoCore(Perf): Throttle torrent stream subtitle events to avoid UI lag
- 🦺 VideoCore(Perf): Throttle thumbnail scrobbling requests
- 🦺 Torrentstream: Dropping torrent removes them on disk immediately
- 🦺 MPV: Potential fix for stale events causing incorrect progress updates
- 🦺 MPV: Generate fresh IPC sockets for each launch to avoid collisions
- 🏗️ MPV: Refactored error messages handling
- 🏗️ VideoCore: Use View Transitions for mini player transitions
- 🏗️ Torrentstream: Fully downloaded files now stream from file on disk directly
- 🏗️ UI: Replaced drawer components and built-in player drawer to avoid layout thrashing

## v3.8.2

- 🦺 VideoCore: Fixed audio selection
- 🦺 VideoCore: Fixed auto next for local files
- 🦺 VideoCore: Disallow miniplayer in fullscreen app mode
- 🦺 VideoCore: Fixed torrent stream playback cancellation logic
- 🦺 VideoCore: Refactored escape key handling
- 🦺 Manga: Fixed incorrect progress updates on next chapter
- 🦺 Schedule: Fixed incorrect timezone in modals
- 🦺 Hide Spoilers: Fixed torrent selection modal handling
- 🦺 Issue Recorder: Fixed query error serialization
- 🦺 Torrent Search: Fixed runtime error causing fewer results
- 🦺 Core: Disabled request body limits
- 🦺 Denshi: Skip inital view transition on content load

## v3.8.1

- 🦺 Online streaming: Fixed sidebar visibility in fullscreen mode

## v3.8.0

- ✨ Torrent Search: Search from multiple providers at once
  - Seanime can now aggregate torrent results from multiple providers
- ⚡️ Subtitle Translator: Support for OpenAI-compatible local LLMs
- ⚡️ UI: Route preloading and faster transitions
  - Media entries in your collection will open virtually instantly
  - Media pages loading time has been reduced by 40%
- ⚡️ Denshi: Window position and size are now remembered
- ⚡️ VideoCore: Auto-import local subtitle files
  - The native player will now automatically import subtitle files from the same directory as the video file
- ⚡️ External Player Link: New '{subtitleUrl}' placeholder for local sub files
- ⚡️ UI: Ability to hide spoilers
  - New '/spoilers' command to toggle spoilers on/off for a specific anime
- ⚡️ Online streaming: New HTTP/1-based video proxy
- ⚡️ Online streaming: Option to automatically cycle through providers
  - Seanime can now try providers until a working one is found
- ⚡️ Extensions: Ability to disable extensions
- ⚡️ Streaming: Ability to delete previous batch selection
- ⚡️ Debrid: Improved downloading handling
  - Fixes some edge cases encountered while downloading from TorBox and RD
- ⚡️ Plugins: More APIs
  - 'ctx.settings', 'ctx.auth', 'ctx.extensions' to securily manage the app systems
- ⚡️ Settings: New 'Extension Secure Mode'
  - Confirmation prompts whenever an extension tries to perform a sensitive action
- 🦺 qBittorrent: Fixed support for 5.2.x
- 🦺 Cache mode: Queued updates are deleted on manual mutation
- 🦺 VideoCore: Potential fix for duplicated subtitles
- 🦺 VideoCore: Potential fix for media session not being ended
- 🦺 Online streaming: Fixed video source selection
- 🦺 Online streaming: Fixed occasional HTTP/2 related errors
- 🦺 Plugins: Faster reads for '$storage' and '$store'
- 🦺 UI: Fixed some UI issues
- 🦺 Auto Downloader: Fixed handling of debrid downloads
- 🦺 Manga: Fixed chapter page image height
- 🦺 Core: Fixed handling of stale cookies
- ⬆️ Updated Go to 1.26.2

## v3.7.1

- ⚡️ Cache mode: Ability to update entries in the cache (Experimental)
  - You can now update progress while AniList is down. Data will be auto-synced when AniList is back online.
- ⚡️ VideoCore: Ability to save screenshots to disk
- ⚡️ Plugin: Added more APIs
  - Added '$shared' API for sharing pure functions between hooks and runtimes
  - Added 'ctx.jobs', 'ctx.settings', 'ctx.cache' for less boilerplate
  - Added '$debug' API for looking at plugin logs on the client
- 🦺 Cache mode: Fixed certain queries bypassing the cache layer
- 🦺 Home: Fixed 'not authenticated' errors for local accounts
- 🦺 Torrentstream: Fixed 'Disable IPV6' option not working
- 🦺 Plugin: Fixed potential crash caused by concurrent shared map writes
- 🦺 Torrentstream: Fixed HEAD requests
- 🦺 MPV: Fixed player launch when using '--terminal=no --really-quiet'
- 🦺 Auto-select: Fixed form fields showing empty values after saving
- 🦺 Settings: Fixed form fields showing empty values after saving
- 🦺 UI: Fixed some UI issues

## v3.7.0

- 🔒 BREAKING: Non-local instances now require a server password (Read the docs for more info).
- ⚡️ Search: Support for tags #614
- ⚡️ Plugins: New APIs and Hooks
  - Added VideoCore play methods (#699) and skip data manipulation
  - Added API to register an episode tab
  - Added Auto Downloader, Torrent search hooks
  - Added Playback, Scanner, Debrid, Torrent streaming, Torrent search, Auto-select API methods
- ⚡️ Home Screen: Added 'Repeating' filter for 'My lists'
- ⚡️ Windows: Use user-default explorer application
- ⚡️ Denshi: Right-click context menu for inputs
- ⚡️ VideoCore: Increased subtitle parsing speed for local files
- ⚡️ Denshi Player: Fullscreen with double click instead of double right-click
- ⚡️ Search: Global search no longer filters out adult entries
- 🦺 Denshi: Fixed blank screen after server reconnection
- 🦺 Playback: Fixed stale data being used for events
- 🦺 Transcoder: Potential fix for 10bit issues with NVENC (?)
- 🦺 Continuity: Fixed potential progress being ignored
- 🦺 Scanner: Fixed unrelated roman numerals being treated as seasons
- 🦺 Video Proxy: Fixed slow non-HLS video proxy #710
- 🦺 Plugin: Fixed $storage API returning stale data
- 🦺 VideoCore: Fixed screenshots with Anime4K
- 🔒 Security overhaul
  - Added `securemode = "strict"` which disables certain actions and plugin capabilities
  - Config: Added `server.accessAllowlist` `server.trustedProxies` and `server.externalUrl` (Experimental)
  - Improved Electron security for renderers
  - Added security checks for server-side Electron macOS updater
  - Improved client identity security checks
- 🏗️ Denshi: App startup no longer relies on websocket connection

## v3.6.1

- 🦺 In-App Player: Fixed deadlock caused by stream cancellation
  - Cancelling a stream no longer cause future stream requests to hang (regression)
  - It is now possible to cancel a stream while metadata is being loaded
- 🏗️ VideoCore: Refactored stream cancellation logic

## v3.6.0

- ⚡️ Anime: Paste magnet link anywhere to stream or download
- ⚡️ Auto-Select: Improved scoring and comparison logic
- ⚡️ Manga: Resume page position
- ⚡️ Playlist: Option to select all episodes for a media
- ⚡️ Plugins: Added ctx.dom.clipboard API
- ⚡️ Denshi: Pause video on minimize/hide
- ⚡️ Transcoder: Refactored to enhance performance and maintanability
- 🦺 Auto Downloader: Fixed potential duplicate downloads with Debrid
- 🦺 Debrid Streaming: Fixed HTTP streaming memory leaks
- 🦺 External Player: Fixed issues with playback status tracking being carried over
- 🦺 Playlist: Fixed episode selection for anime without metadata
- 🦺 Schedule Calendar: Fixed potential issues with timezones
- 🦺 Local Account: Fixed local lists not being uploaded to AniList
- 🦺 Local Account: Fixed runtime error caused by empty lists
- 🦺 Local Account: Refresh active media periodically to avoid stale metadata
  - Note: This can cause rate limiting issues. If you have a lot of media, an AniList account is recommended
- 🦺 Auto Downloader: Fixed 'Download now' for queued items
- 🦺 VideoCore: Fixed some streaming logic errors
- 🦺 VideoCore: Fixed handling of AniSkip chapters
- 🦺 Media Card: Fixed list data missing from manga cards on certain pages
- 🦺 Auto downloader: Fixed runtime error caused by faulty extensions
- 🏗️ Refactored most unit tests, removed outdated tests
- ⬆️ Migrated to React 19
- ⬆️ Updated dependencies

## v3.5.2

- ⚡️ Built-in Player: Improved performance
  - Reduced lag caused by animations and subtitle streaming
- ⚡️ Added "Check for updates" button
- ⚡️ Added Update Channels (Experimental)
  - Github (Default), Seanime (GitHub alternative), Seanime Canary (Alpha/Beta releases)
- ⚡️ Issue Recorder: Reduced final size by deduplicating content
- ⚡️ Qbittorrent: Added re-authentication mechanism
- 🔒 Server: Fixed various security issues
- 🦺 MKV Parser: Fixed handling of chapters from multiple editions
  - Fixes out-of-sync seekbar
- 🦺 Rsbuild: Added missing node polyfills
  - Fixes "Copy stream URL" (regression)
- 🦺 UI: Fixed PageWrapper forward ref
  - Fixes home carousel items not loading
- 🦺 Library: Fixed missing episodes not refreshing after toggling notifications
- 🦺 Anime: Fixed entry list and library data not showing up in carousels
- 🏗️ Server: Added update channel fallback

## v3.5.1

- ✨ Denshi: Added desktop app settings
  - Close to tray, Open in background, Open at login
- ⚡️ Scanner: Improved handling of batch folder titles
  - Fixed cases where generic batch folder titles could cause incorrect matches downstream
- ⚡️ Extensions: Added $scannerUtils helper API
  - Provides utility functions manipulating media titles and building search queries
- ⚡️ VideoCore: Custom subtitle delay controls #628
- ⚡️ Server: Automatically log out of AniList when token is invalid
- 🦺 Server: Fixed incorrect "Completed" status on progress update for unauthenticated users
- 🦺 Server: Don't count AniList 404 errors as API failures
- 🦺 Scanner: Fixed hydration rules runtime error #632
- 🦺 VideoCore: Fixed potential layout thrashing
- 🏗️ Server: Redact username in logs and issue reports
- 🏗️ DX: Fixed Tailwind HMR

## v3.5.0

- ✨ New Library Scanner
  - Context-aware matching that no longer relies solely on fuzzy matching
  - Improved accuracy for title variations, smarter parsing and comparisons
  - Better handling of multi-season anime, movies and specials
- ✨ Scanner: Configuration
  - Add rules to fully customize matching and hydration behavior
- ✨ Improved Issue Recorder
  - Issue Recorder now records the UI, allowing to reproduce issues more easily
  - Ability to attach screenshots and notes to recordings
- ⚡️ Scanner: Added support for Anime Offline Database
  - Enhanced matching will now use the Anime Offline Database to improve accuracy
- ⚡️ New Transcoding/Direct Play media player
  - Video playback using transcoding/direct play will now use Seanime's custom player (VideoCore)
- ⚡️ Updated LibASS Renderer (Jassub)
- ⚡️ Theming: Added toggle for restoring blur effects
- ⚡️ Improved filename parser
- ⚡️ Super Update: Added 'start=' enumeration support
- ⚡️ VideoCore: Stats for nerds
  - View file path, codecs, playback info with the keybind 'Z'
- ⚡️ VideoCore: Character Lookup
  - Quickly lookup characters while watching with the keybind 'H'
- ⚡️ Sidebar: 'Search' button now redirects to the search page
  - Use 's' keybind for quick search access
- ⚡️ Denshi: Click on tray icon to toggle visibility #599
- ⚡️ Password inputs are now masked by default
- ⚡️ Internal: Revamped Scan Log Viewer
- ⚡️ Internal: Revamped Issue Log Analyzer
  - Added Session Replays for easier debugging
- 🦺 Auto Downloader: Fixed handling of custom episode offsets
- 🦺 Auto-select: Removed year filter for batch searches #612
- 🦺 Manga: Disable 'Continue Reading' button when next chapter is unavailable
- 🦺 VideoCore: Fixed previous/next episode keybinds
- 🦺 Scanner: Fixed episode normalization when AniList has more episodes than AniDB
- 🦺 Scanner: Refresh anime collection after scanning
- 🦺 Library Explorer: Fixed bulk un-ignore option not showing up
- 🏗️ UI: Decreased internal AniList rate limiter burst size
- 🏗️ Server: Decreased internal AniList rate limiter burst size
- 🏗️ TorBox: Seeding option is no longer overridden
- 🏗️ (BREAKING): Migrated Frontend from Next.js to Tanstack Router+Rsbuild/Rspack
  - 10x faster build times
  - Up to 3x faster hot reloading on heavy components
- ⬆️ Updated dependencies
- ⬆️ Updated Go to 1.26

## v3.4.2

- 🦺 Auto Downloader: Skip watched episodes (regression)

## v3.4.1

- 🦺 Auto Downloader: Fixed resolution preference causing no results to be returned
- 🦺 Performance: Removed heavy background blurring and glow effects
- 🦺 Torrent Search: Reverted 'special' provider inclusion in batch searches
- 🦺 My Lists: Fixed library badge not showing up

## v3.4.0

- ✨️ New Auto Downloader
  - Up to 10x more torrents will be compared in a single run
  - Added ability to select multiple other indexers/providers for specific rules
  - Added new constraints: Min seeders, Min size, Max size, Excluded terms
  - Added suggestions for rule parameters
  - Added ability to simulate runs to test specific rules
  - New 'Default Provider' setting
- ✨️ Auto Downloader: Profiles
  - Ability to apply filters globally or set up a scoring system for torrents
  - Ability to delay downloads in order to fetch better torrents
  - Each profile can have its own set of preferred params (providers, codecs, etc...)
  - Each rule can have a specific profile or inherit global ones
- ✨️ Auto-select is now fully customizable
  - Ability to choose and rank providers/indexers, release groups, codecs, etc. 
  - Ability to prefer/avoid/block specific codecs, sources, languages
  - Ability to exclude terms
- ⚡️ Improved UI Performance
  - Increased fluidity on heavy pages
  - Up to 2x reduction in FPS drops when navigating
- ⚡️ Improved torrent filename parsing
- ⚡️ Torrent Search: 'Special' provider will be included in batch search
- ⚡️ Anime Library: Locked files are shelved if their library path is missing
  - This is useful when using external drives
- 🦺 Library Explorer: Reload anime entry after super update
- 🦺 Plugins: Fixed DOM events not firing when reloading tab
- 🏗️ BREAKING: Removed 'Default Auto-select Provider' setting from 'Torrent Provider'
  - Use auto-select customization instead
- 🏗️ Plugins: Webview API is now stable

## v3.3.1

- ⚡️ Logs retrived from the UI are now anonymized
- ⚡️ UI: Prevent sidebar from overflowing by automatically unpinning menu items
- ⚡️ Plugins: Updated APIs
  - Added Viewport methods to DOM API
  - Added tooltip option for Button Actions
  - Updated and added new methods to Webview API
  - Added AbortContext
- 🦺 Offline: Fixed runtime error caused by disabling offline mode
- 🦺 Plugins: Fixed Webview API (window, hide/close, dragging), Tray events
- 🦺 Manga: Fixed pages not loading if server password is removed
- 🦺 Scanner: Remove episode title from filename when detecting file type 
- 🦺 Manga: Prevent malformed data returned by extension from crashing UI
- 🦺 Fixed minor UI issues

## v3.3.0

- ✨️ Plugins: New Webview API (Alpha)
  - It is now possible to create new screens, widgets, in plugins
- ✨️ Built-in Player: Subtitle Track Translation (Alpha)
  - Supports DeepL and OpenAI for on-the-fly subtitle track translation
- ⚡️ Metadata Parent: Link standalone Specials to a parent anime
  - Allow standalone Special entries to inherit AniDB metadata from the parent anime #509
- ⚡️ Plugins: New Tray components and UI context APIs
- ⚡️ AllDebrid Support - @GabrielNunesIT
- ⚡️ Library Explorer: Ability to delete files #561
- ⚡️ Extensions: View code changes before updating extension
- ⚡️ Library path selection for download destination - @Ari-03
- ⚡️ Auto Downloader: Filter for media selection - @umag
- ⚡️ Updated 'Aired Recently' layout #541
- ⚡️ Torrent List: Added filter and sorting options
- ⚡️ Auto Downloader: Ability to remove rules for no longer airing shows #528
- 🔒 Plugins: Security changes
  - New "unsafe flags" required for script and link manipulation in the DOM
  - Domain whitelisting required for network access in plugins
  - Plugins using unsafe flags can only be updated manually
- 🦺 Built-in Player: Fixed progress update on first watch
- 🦺 Real Debrid: Fixed non-zipped downloads appearing under '.tmp-' folders
- 🦺 VLC: Fixed progress tracking on Linux #566
- 🦺 Auto Downloader: Fixed default provider not being overridden when absent
- 🦺 Fixed potential panic caused by 'include in library' feature #571
- 🏗️ Nakama and Cloud Rooms are now stable
- ⬆️ Updated dependencies

## v3.2.5

- 🦺 Online Streaming: Fixed default server not being selected

## v3.2.4

- ⚡️ Plugins: Enhanced API stability across tabs
  - DOM and Screen APIs are now stable across multiple tabs
  - Eliminated conflicting DOM events causing UI crashes
- 🦺 Custom Sources: Fixed media not appearing in collection on restart
- 🏗️ Server: Load custom sources synchronously before AniList data is fetched

## v3.2.3

- ✨️ Nakama: Cloud Rooms (Public Beta)
  - Host watch parties without exposing your server to the internet.
  - Communication between the host and peers is managed by Seanime's Rooms API
  - Note: This feature might be restricted or removed in the future.
- 🦺 Online streaming: Fixed missing AniSkip data
- 🦺 VideoCore: Fixed custom fonts not applying
- 🦺 Torrent streaming: Fixed auto play starting wrong torrent in some cases
- 🦺 Nakama: Fixed peers kicked out of watch party when playback ends
- 🦺 Nakama: Restrict skip actions when watch party is active
- 🏗️ Settings: Updated Nakama settings layout

## v3.2.2

- 🦺 Denshi Player: Fixed double progress updates
- 🦺 Denshi Player: Fixed request deadlock after pre-stream error
- 🦺 UI: Minor fixes
- 🏗️ Plugins: Updated and fixed some APIs

## v3.2.1

- 🦺 Denshi Player: Fixed scrollbar appearing in fullscreen after selecting torrent
- 🦺 Plugins: Refactored Storage API to avoid stale data issues
- 🦺 Streaming: Fixed duplicated episode dropdown menu
- 🦺 Online Streaming: Fixed video sources ignoring selected server
- 🦺 Online Streaming: Fixed playback reloading when toggling autoplay
- 🦺 Plugins: Fixed Action API setters using old props
- 🏗️ Denshi: Disabled hardware media key handling
- 🏗️ Plugins: Sort actions by extension ID

## v3.2.0

- ✨️ Nakama: Watch party support for online streaming (Experimental)
- ✨️️ Nakama: Watch party chat
- ⚡️ Online Streaming: Import external subtitle files
- ⚡️ Nakama: Improved watch party support with built-in player
- ⚡️ Plugins: New VideoCore API for interacting with built-in players
- 🦺 Online Streaming: Fixed ASS subtitles from providers
- 🦺 Nakama: Fixed playlists for shared library episodes
- 🦺 Home screen: Fixed genre selector for anime library
- 🦺 Online Streaming: Fixed page z-index
- 🏗️ Nakama: Refactored watch party & relay mode handling
  - Relay server no longer launches torrent streams
- 🏗️ VideoCore: Shared event system for Denshi player and online streaming

## v3.1.0

- ✨️ Online Streaming: New player with added features (Experimental)
  - Supports common subtitle formats including ASS/SSA
  - Anime4K sharpening support
  - SRT/VTT soft subs to ASS conversion support
  - Preview thumbnails
  - Preferences (language, audio, keybinds)
- ✨ Denshi Player: New features and improvements
  - PGS subtitle support (Experimental)
  - ASS subtitle customization
  - Custom ASS font support
  - Blacklist subtitle names
  - Subtitle delay support
  - Faster thumbnail generation
- ⚡️ Server: TLS support @Ju1-js
- ⚡️ Extensions: Added ChromeDP headless browser API
- 🦺 Video Proxy: Fixed playlist failing at integer conversion
- 🦺 Continue Watching: Add entries without metadata when streaming
- 🦺 Plugins: Updated API
  - Added Pre/PostDeleteEntry hooks
  - Added '$anilist.ClearCache()' and 'ctx.anime.clearEpisodeMetadataCache()'
- 🏗️ iOS: Update PWA icon
- ⬆️ Updated Go, Next.js and dependencies

## v3.0.8

- 🦺 Extensions: Fixed "incompatible or obsolete" extension error on startup (regression)

## v3.0.7

- ⚡️ Manga Reader: Added visual feedback for selected settings #525
- 🦺 Local Manga: Fixed rare runtime crash when loading pages 
- 🦺 Fixed custom sources for local accounts
- 🦺 Custom sources: Fixed potential resource leak
- 🦺 Extensions: Fixed drawer component for tray plugins
- 🏗️ Refactoring: Fixed shared module thread-safety and runtime module updates
  - Fixes issues when switching offline mode on/off at runtime
  - Fixes issues when logging in/out at runtime
- 🏗️ iOS: Update PWA icon 

## v3.0.6

- 🦺 Server: Fixed -datadir flag (regression)

## v3.0.5

- ⚡️ Denshi: Added "Play externally" context menu option to episode cards
- ⚡️ Nakama: Added support for sharing custom source media
  - Shared episodes from custom sources are not supported by playlists
- ⚡️ Denshi: Alt/Cmd+Arrow keys for navigation
- 🦺 Denshi Player: Fixed parsing of Matroska files (missing subtitle tracks)
- 🦺 Manga: Fixed "reload sources" not working
- 🦺 Schedule: Fixed schedule breaking due to custom sources
- 🦺 Nakama: Fixed "Resolve hidden media" appearing on peer's home screen
- 🦺 Offline: Fixed local chapters being ignored when syncing
- 🦺 Extensions: Fixed "View extension code" when downloading code
- 🦺 Server: Fixed image proxy
- 🏗️ Denshi: Implemented new Matroska Parser
- 🏗️ Server: Added -host, -port, -password, -disable-password, -disable-features [list], -disable-all-features flags

## v3.0.4

- ⚡️ Extensions: Increased custom source ID limit (Breaking)
- 🦺 Extensions: Fixed adding custom sources to collection (Breaking)

## v3.0.3

- ⚡️ Extensions: Added "notes" field to extension manifest for additional info
- 🦺 Anime: Display download button when no default torrent provider is selected
- 🦺 Marketplace: Fixed empty custom source lists
- 🦺 Video Proxy: Fixed certain URIs not being rewritten
- 🦺 Custom sources: Fixed "Resolve hidden media" 
- 🏗️ Denshi Player: Use default or forced subtitle/audio tracks
- 🏗️ Denshi Player: Added "off" option for subtitles
- 🏗️ Denshi Player: Show error message when subtitle format isn't supported
- 🏗️ Server: Updated tray icon

## v3.0.2

- ⚡️ Extensions: Increased custom source media ID limit
- 🦺 Extensions: Fixed Go to JS attribute mappings
- 🦺 Debrid streaming: Fixed single-file torrents being added to selection history
- 🦺 Extensions: Fixed "view code" when granting permissions
- 🦺 Denshi: Fixed youtube trailer embeds
- 🦺 Fix: Include more formats in anime relations
- 🦺 Scanner: Less aggressive 'Special' episode detection
- 🦺 Transcoding: Fixed some LibASS renderer issues
- 🏗️ Streaming: Renamed "Using previous selection" to "Auto-selecting from previous torrent"
- 🏗️ Streaming: Automatically disable "auto-select" when it fails
- 🏗️ Anime: Keep download button visible on all views
- 🏗️ Fixed 32-bit builds (integer overflow)

## v3.0.1

- ⚡️ Home Screen: New "My Lists" and "Missed Sequels" items
- ⚡️ Denshi Player: Add external subtitles (Experimental)
- ⚡️ Manga: Option to overwrite all selected sources with default provider
- 🦺 Denshi Player: Fixed subtitle & audio selection for RealDebrid
- 🦺 Denshi: Force single instance of the client
- 🦺 Denshi Player: Fixed some ASS subtitle signs being skipped
- 🦺 Denshi Player: Fixed dragging/pasting subtitle files
- 🦺 Manga: Fixed refreshing all sources
- 🦺 Real Debrid: Fixed auto play 404 errors
- 🦺 Denshi Player: Fixed updating number values for keybinds
- 🦺 Denshi Player: Fixed handling of auto select errors
- 🦺 Fixed editing entries when logged off AniList
- 🦺 Fixed issues with default torrent provider
- 🦺 Fix: Undo automatic trailers
- 🦺 MPV/Iina: Don't append next episode if auto next is off
- 🦺 Fix: Potential database locking issues
- 🦺 Fixed some UI issues
- 🏗️ Security(Server Passcode): Added authentication to proxy endpoints
- 🏗️ Security: Granting plugin permissions requires two-way handshake
- 🏗️ Security: Ability to view plugin code before granting permissions
- 🏗️ Auto Downloader: Ability to choose all media
- 🏗️ Extensions: Added $store API to content provider extensions
- 🏗️ Added single instance warning to crash screen

## v3.0.0

- 📝 BREAKING: Seanime Desktop is now deprecated. Download the new desktop client https://seanime.app/download
- 🎉 Seanime Denshi: New desktop client & built-in player
  - Seanime Denshi (based on Electron) replaces Seanime Desktop (based on Tauri)
  - New built-in player for local/torrent/debrid streaming
  - New player supports ASS/SSA subtitles, importing subtitle files, Anime4K Upscaling
  - PiP, Mini player, keybinds and more
- 🎉 Custom Sources: New extension type for adding custom media
  - Seanime now no longer limited to AniList!
  - Add custom sources to watch/read anything you want (even non-anime series)
  - Create and share your own custom sources
- 🎉 Library Explorer: New way to manage your scanned library
  - Global view of all files in your anime libraries
  - Search, match, unmatch, edit files faster than ever before
  - Support for renaming files (PowerRename-like) and editing metadata in bulk
- 🎉 Playlists: New playlist system with support for all playback types (Experimental)
  - Quickly add an episode to a playlist from the right click menu
  - Playlists now support torrent/debrid/online streaming, transcoding and can switch between them
  - Playlists now support external player links
- 🎉 New cache layer for zero downtime
  - All requests are now automatically cached to disk
  - Seanime will keep working as usual when AniList is temporarily down
- ⚡️ Library management improvements:
  - Unmatched files: Integrated search & preview for faster matching
- ⚡️ Torrent/Debrid streaming improvements:
  - Auto play next episode now works when episode file is selected manually
  - Files are now selected automatically based on index after the first one is selected manually
  - Manual file selection is now easier with a redesigned interface
- ⚡️ Plugins: Tray plugins can now be displayed as drawers
- ⚡️ MPV/Iina: Next local file episode is automatically appended to player's playlist
- ⚡️ Torrent client: Select files to download from batches
- ⚡️ Online Streaming: Previous/Next button #161
- 🦺 Offline: Fixed syncing issues where non-downloaded episodes' images were downloaded
- 🦺 Manga: Fixed reading downloaded chapters when no provider is selected
- 🦺 Plugin(DOM): Fixed some DOM APIs not working
- 🏗️ BREAKING: Removed all built-in extensions

## v2.9.10

- ⚡️ Plugins: Added Schedule and Filler management hooks
- 🦺 TorBox: Fixed streaming uncached torrents
- 🦺 Nakama (Sharing): Do not share unmatched entries
- 🦺 Nakama (Sharing): Fixed unwatched count in detailed library view
- 🦺 Server Password: Fixed auth redirection on iOS
- 🦺 Server: Update anime collection in modules when manually refreshing
- 🦺 Torrent/Debrid streaming: Lowered episode list cache duration

## v2.9.9

- 🦺 Fixed torrent streaming for desktop players

## v2.9.8

- 🦺 External Player Link: Fixed torrent streaming links
- 🦺 VLC, MPC-HC: Fixed input URI encoding
- 🦺 M3u8 Proxy: Potential fix for missed rewrites
- 🦺 Server Password: Do not load page before authentication
- 🦺 Online streaming: Do not always restore fullscreen
- 🦺 Fixed some UI bugs

## v2.9.7

- ⚡️ Nakama: Better default titles with MPV
- ⚡️ External Player Links: New variables for custom scheme #345
  - {mediaTitle}, {episodeNumber}, {formattedTitle}, {scheme}
- 🦺 Fixed Auto Downloader not working with Debrid 
- 🦺 Auto Play: Use same torrent when playback is started from previous selection
- 🦺 Nakama: Fixed external player link starting playback on system player 
- 🦺 Online streaming: Fixed m3u8 Proxy skipping some URIs #396
- 🦺 Fixed VLC progress tracking for local file playback #398
- 🦺 Plugin Hooks: Fixed some events being ignored 
- 🦺 Online streaming: Invalidate all episode queries when emptying cache
- 🏗️️ Online streaming: Display errors in the UI

## v2.9.6

- 🦺 Fixed server crash caused by navigating to 'Schedule' page

## v2.9.5

- ⚡️ Updated Discord RPC: Media title used as activity name, links
- ⚡️ Offline mode: Option to auto save currently watched/read media locally #376
- ⚡️ Offline mode: Bulk select media to save locally #377
- ⚡️ Metadata: Prefer TVDB title when AniDB isn't up-to-date
- ⚡️ Scan summaries: Search input for filenames
- 🦺 Potential fixes for high memory usage and app slowdowns
- 🦺 Torrent list: Fixed 'Stop seeding all' button pausing downloading torrents
- 🦺 Playground: Fixed UI crash caused by console logs
- 🦺 Scanner: Fixed matching being messed up by "Part" keyword in filenames
- 🦺 Parser: Fixed folder names with single-word titles being ignored
- 🦺 Online streaming: Don't hide button for adult entries
- 🦺 Online streaming: Fixed wrong episode selection when page is loaded #384
- 🦺 Potential fix for auto play not being canceled
- 🦺 Nakama: Fixed host's list data being added to anime that aren't in the collection
- 🦺 External Player Link: Fixed incorrect stream URL when server password is set
- 🦺 Media player: Use filepaths for comparison when loading media instead of filenames
- 🦺 Nakama: Fixed case sensitivity issue when comparing file paths on Windows
- 🦺 Fixed external player links by encoding stream URL if it contains a query parameter #387
- 🦺 Playlists: Fixed playlist deletion
- 🏗️ Slight changes to the online streaming page for more clarity
- 🏗️ Settings: Added memory profiling to 'logs' section
- 🏗️ Anime: Removed (obsolete) manual TVDB metadata fetching option
- 🏗️ Perf(Extensions): Do not download payload when checking for updates

## v2.9.4

- ⚡️ Migrated to Seanime's own anime metadata API
- ⚡️ Release calendar: Watch status is now shown in popovers
- 🦺 Fixed schedule missing some anime entries due to custom lists
- 🦺 Watch history: Fixed resumed playback not working for local files
- 🦺 Fixed streaming anime with no AniList schedule and no episode count
- 🦺 Fixed 'Upload local lists to AniList' button not working
- 🦺 Fixed repeated entries in 'Currently watching' list on the AniList page

## v2.9.3

- ⚡️ Plugins: Added Textarea component, 'onSelect' event for input/textarea
- 🦺 Fixed release calendar missing long-running series
- 🦺 Include in Library: Fixed 'repeating' entries not showing up

## v2.9.2

- ⚡️ Discover: Added 'Top of the Season', genre filters to more sections
- ⚡️ Nakama: Detailed library view now available for shared library
- ⚡️ TorBox: Optimized TorBox file list query - @MidnightKittenCat
- ⚡️ Episode pagination: Bumped number of items per page to 24
- 🦺 Nakama: Fixed dropdown menu not showing up for shared anime
- 🦺 Nakama: Base unwatched count on shared episodes
- 🦺 Scanner: Fixed modal having 'Use anilist data' checked off by default
- 🦺 UI: Revert to modal for AniList entry editor on media cards
- 🦺 Plugins: Allow programmatic tray opening on mobile
- 🦺 Fixed incorrect dates in AniList entry editor #356
- 🦺 UI: Revert incorrect video element CSS causing pixelation #355

## v2.9.1

- 🦺 Server Password: Fixed token validation on public endpoints
- 🦺 Server Password: Fixed login from non-localhost, HTTP clients #350
- ⚡️ Release calendar: Option to disable image transitions
- ⚡️ Manga: Double page offset keybindings - @Ari-03
- 🦺 Plugin: Fixed newMediaCardContextMenuItem and other APIs
- 🦺 Fixed IINA settings not being applied
- 🏗️ Downgraded Next.js and React Compiler
  - Potential solution for client-side rendering errors #349

## v2.9.0

- 🎉 New feature: Nakama - Communication between Seanime instances
  - You can now communicate with other Seanime instances over the internet
- 🎉 Nakama: Watch together (Alpha)
  - Watch (local media, torrent or debrid streams) together with friends with playback syncing
  - Peers will stream from the host with synchronized playback
- 🎉 Nakama: Share your anime library (Alpha)
  - Share your local anime library with other Seanime instances or consume your remote library
- ✨ Local account
  - By default, Seanime no longer requires an AniList account and stores everything locally
- ✨ Server password
  - Lock your exposed Seanime instance by adding a password in your config file
- ✨ Manga: Local source extension (Alpha)
  - New built-in extension for reading your local manga (CBZ, ZIP, Images)
- ✨ New schedule calendar
- ✨ macOS: Support for IINA media player
- ✨ Toggle offline mode without restarting the server
- ✨ New getting started screen
- ⚡️ Discord: Pausing anime does not remove activity anymore
- ⚡️ UI: New setting option to unpin menu items from the sidebar
- ⚡️ UI: Added pagination for long episode lists
- ⚡️ Online streaming: Episode number grid view
- ⚡️ Performance: Plugins: Deduplicate and batch events
- ⚡️ Discord: Added option to show media title in activity status (arRPC only) - @kyoruno
- ⚡️ PWA support (HTTPS only) - @HyperKiko
- ⚡️ MPV/IINA: Pass custom arguments
- ⚡️ Discord: Keep activity when anime is paused
- ⚡️ UI: Updated some animations
- 🦺 Fixed multiple Plugin API issues
- 🦺 Goja: Added OpenSSL support to CryptoJS binding
- 🦺 Fixed filecache EOF error
- 🦺 Fixed offline syncing

## v2.8.5

- 🦺 Fixed scraping for manga extensions
- 🦺 Library: Fixed bulks actions not available for unreleased anime
- 🦺 Auto Downloader: Button not showing up for finished anime
- 🦺 Online streaming: Fixed 'auto next episode' not working for some anime

## v2.8.4

- ⚡️ Plugin development improvements
    - New Discord Rich Presence event hooks
    - New bindings for watch history, torrent client, auto downloader, external player link, filler manager
    - Plugins in development mode that experience a fatal error can now be reloaded multiple times
    - Uncaught exceptions are now correctly logged in the browser devtool console
- 🦺 Fixed macOS/iOS client-side exception caused by 'upath' #238
- 🦺 Removed 'add to list' buttons in manga download modal media cards
- 🦺 Manga: Fixed reader keybinding editing not working on macOS desktop
- 🦺 Fixed AniList page filters not persisting
- 🦺 Fixed 'Advanced Search' input not being emptied when resetting search params
- 🦺 Extensions: Fixed caught exceptions being logged as empty objects
- 🦺 Fixed extension market button disabled by custom background image
- 🦺 Fixed Plugin APIs
    - Fixed DOM manipulation methods not working
    - Correctly remove DOM elements created by plugin when unloaded
    - Fixed incorrectly named hooks
    - Fixed manga bindings for promises
    - Fixed select and radio group tray components
    - Fixed incorrect event object field mapping (Breaking)
- 🏗️ Frontend: Replace 'upath' dependency

## v2.8.3

- ⚡️ Updated Playground 
- ⚡️ Discover page: Play the trailer on hover; carousel buttons 
- 🦺 Playground: Fix online streaming search options missing media object
- 🦺 Discord: Fixed anime rich presence displaying old episodes
- 🦺 Discord: Fixed manga rich presence activity #282
- 🦺 Library: Fixed anime unwatched count for shows not in the library
- 🦺 Library: Fixed filtering for shows not in the library
- 🦺 Library: Fixed 'Show unwatched only' filter
- 🦺 Torrent search: Fixed Nyaa batch search with 'any' resolution
- 🏗️ Torrent Search: Truncate displayed language label number

## v2.8.2

- ✨ UI: Custom CSS support
- ✨ In-app extension marketplace
    - Find extensions to install directly from the interface
- ⚡️ Discord: Rich Presence anime activity with progress track
- ⚡️ Torrent: New 'Nyaa (Non-English)' built-in extension with smart search
- ⚡️ Torrent search: Added labels for audio, video, subtitles, dubs
- ⚡️ Torrent search: Improved non-smart search UI
- ⚡️ Extensions: Built-in extensions now support user preferences
  - API Urls are now configurable for some built-in extensions
- ⚡️ Extensions: Auto check for updates with notification
- ⚡️ Extensions: Added media object to Online streaming search options
- ⚡️ Extensions: User config (preferences) now accessible with '$getUserPreference' global function
- ⚡️ UI Settings: Color scheme live preview #277
- ⚡️ Manga: Fullscreen toggle on mobile (Android) #279
- 🦺 Library: Fixed genre selector making library disappear #275
- 🦺 Online streaming: Fixed search query being altered
- 🦺 Fixed offline mode infinite loading screen (regression from v2.7.2) #278
- 🦺 Extensions: Fixed playground console output #276
- 🦺 Extensions: Fixed JS extension pool memory leak
- 🦺 Extensions: Fixed Plugin Actions API
- 🏗️ Removed Cloudflare bypass from ComicK extension
- 🏗️ Extensions: Deprecated 'getMagnetLinkFromTorrentData' in favor of '$torrentUtils.getMagnetLinkFromTorrentData'
- 🏗️ Plugins: New 'ctx.anime' API
- 🏗️ Server: Use binary (IEC) measurement on Windows and Linux #280
- 🏗️ Extensions: Updated and fixed type declaration files
- 🏗️ Extensions: New 'semverConstraint' field

## v2.8.1

- 🦺 Fixed runtime error when launching the app for the first time
- 🦺 Fixed torrent search episode input
- 🦺 Fixed update popup showing empty "Updates you've missed"

## v2.8.0

- 🎉 Plugins: A powerful new way to extend and customize Seanime
    - Build your own features using a wide range of APIs — all in JavaScript.
- ✨ Playback: Faster media tracking, better responsiveness
    - Faster autoplay, progress tracking, playlists
- ✨ Torrent streaming: Improved performance and responsiveness
    - Streams start up to 2x faster, movies start up to 50x faster
- ✨ Server: DNS over HTTPS support
- ✨ Manga: Refresh all sources at once #233
- ✨ Library/Streaming: Episode list now includes specials included by AniList in main count
- ✨ Torrent search: Sorting options #253
- ✨ Debrid streaming: Improved stream startup time
- ✨ Library: New 'Most/least recent watch' sorting options (w/ watch history enabled) #244
- ✨ Extensions: Ability to edit the code of installed extensions
- ⚡️ Streaming: Added Nyaa as a fallback provider for auto select
- ⚡️ Manga: Unread count badge now takes into account selected scanlator and language
- ⚡️ Torrent list: Stop all completed torrents #250
- ⚡️ Library/Streaming: Improved handling of discrepancies between AniList and AniDB
- ⚡️ Library: Show episode summaries by default #265
- ⚡️ UI: Option to hide episode summaries and episode filename
- ⚡️ AniList: Option to clear date field when editing entry
- ⚡️ Extensions: New 'Update all' button to update all extensions at once 
- ⚡️ Extensions: Added 'payloadURI' as an alternative to pasting extension code
- ⚡️ Extensions: 'Development mode' that allows loading source code from a file in the manifest
- ⚡️ Torrent streaming: Option to change cache directory
- ⚡️ Manga: Selecting a language will now filter scanlator options and vice versa
- ⚡️ Discover page: Context menu for 'Airing Schedule' items #267 - @kyoruno
- ⚡️ Added AniList button to preview modals #264 - @kyoruno
- 🦺 Fixed AnimeTosho smart search #260
- 🦺 AutoPlay: Fixed autoplay starting erroneously
- 🦺 Scanner: Fixed local file parsing with multiple directories
- 🦺 Scanner: Fixed resolved symlinks being ignored #251
- 🦺 Scanner: Removed post-matching validation causing some files to be unmatched #246
- 🦺 Library: Fixed 'unwatched episode count' not showing with 'repeating' status
- 🦺 Library: Fixed incorrect episode offset for some anime
- 🦺 Torrent search: Fixed excessive API requests being sent during search query typing
- 🦺 Parser: Fixed crash caused by parsing 'SxExxx-SxExxx'
- 🦺 Video Proxy: Fixed streaming .mp4 media files - @kRYstall9
- 🦺 Extensions: Fixed bug causing invalid extensions to be uninstallable from UI
- 🦺 Extensions: Fixed concurrent fetch requests and concurrent executions
- 🏗️ Debrid streaming changes
    - Added visual feedback when video is being sent to media player
    - Removed stream integrity check for faster startup
- 🏗️ Refactored websocket system
    - New bidirectional communication between client and server
    - Better handling of silent websocket connection closure
- 🏗️ Refactored extension system
    - Usage of runtime pools for better performance and concurrency
    - Improved JS bindings/bridges
- 🏗️ Web UI: Added data attributes to HTML elements
- 🏗️ Offline mode: Syncing now caches downloaded chapters if refetching
- 🏗️ BREAKING(Extensions): Content provider extension methods are now run in separate runtimes
    - State sharing across methods no longer works but concurrent execution is now possible
- ⬆️ Migrated to Go 1.24.1
- ⬆️ Updated dependencies

## v2.7.5

- 🦺 Extensions: Fixed runtime errors caused by concurrent requests
- 🦺 Manga: Removed light novels from manga library #234
- 🦺 Fixed torrent stream overlay blocking UI #243
- 🏗️ Server: Removed DNS resolver fallback

## v2.7.4

- 🚑️ Fixed infinite loading screen when launching app for the first time
- ⚡️ External player link: Option to encode file path to Base64 (v2.7.3) 
- 🦺 Desktop: Fixed startup failing due to long AniList request (v2.7.3) 
- 🦺 Debrid: Fixed downloading to nonexistent destination (v2.7.3) 
- 🦺 Anime library: Fixed external player link not working due to incorrect un-escaping (v2.7.3) 
- 🦺 Small UI fixes (v2.7.3) 
- 🏗️ Server: Support serving Base64 encoded file paths (v2.7.3)

## v2.7.3

- ⚡️ External player link: Option to encode file path to Base64 
- 🦺 Desktop: Fixed startup failing due to long AniList request #232
- 🦺 Debrid: Fixed downloading to nonexistent destination #237
- 🦺 Anime library: Fixed external player link not working due to incorrect un-escaping #240
- 🦺 Small UI fixes
- 🏗️ Server: Support serving Base64 encoded file paths

## v2.7.2

- 🦺 Fixed error alert regression
- 🦺 Anime library: Fixed downloading to library root #231
- 🦺 Fixed getting log file contents on Linux
- 🏗️ Use library for 'copy to clipboard' feature

## v2.7.1

- ⚡️ Transcoding: Support for Apple VideoToolbox hardware acceleration
- ⚡️ Manga: New built-in extension
- 🦺 Fixed hardware acceleration regression
- 🦺 Fixed client cookie regression causing external player links to fail
- 🦺 Fixed Direct Play regression #224
- 🦺 Anime library: Fixed selecting multiple episodes to download at once #223
- 🦺 Desktop: Fixed copy to clipboard
- 🦺 Fixed UI inconsistencies
- 🏗️ Extensions: Removed non-working manga extension
- 🏗️ Improved logging in some areas
- 🏗️ Desktop: Refactored macOS fullscreen

## v2.7.0

- ✨ Updated design
- ✨ Command palette (Experimental)
  - Quickly browse, search, perform actions, with more options to come
  - Allows navigation with keyboard only #46
- ✨ Preview cards
  - Preview an anime/manga by right-clicking on a media card
- ✨ Library: Filtering options #210
  - Filter to see only anime with unseen episodes and manga with unread chapters #175 (Works if chapters are cached)
  - New sorting options: Aired recently, Highest unwatched count, ...
- ✨ New UI Settings
  - 'Continue watching' sorting, card customization
  - Show unseen count for anime cards #209
- ⚡️ Torrent/Debrid streaming: 'Auto play next episode' now works with manually selected batches #211
  - This works only if the user did not select the file manually
- ⚡️ Server: Reduced memory usage, improved performance
- ⚡️ Discord Rich Presence now works with online & media streaming
- ⚡️ 'Continue watching' UI setting options, defaults to 'Aired recently'
  - BREAKING: Manga unread count badge needs to be reactivated in settings
- ⚡️ Torrent streaming: Slow seeding mode #200
- ⚡️ Debrid streaming: Auto-select file option
- ⚡️ Quick action menu #197
  - Open preview cards, more options to come
- ⚡️ Revamped Settings page
- ⚡️ Anime library: Improved Direct Play performance
- ⚡️ Quickly add media to AniList from its card
- 🦺 Torrent streaming: Fixed auto-selected file from batches not being downloaded #215
  - Fixed piece prioritization
- 🦺 Debrid streaming: Fixed streaming shows with no AniDB mapping 
- 🦺 Anime library: 'Remove empty directories' now works for other library folders
- 🦺 Anime library: Download destination check now takes all library paths into account
- 🦺 Online streaming: Fixed 'auto next' not playing the last episode
- 🦺 Server: Fixed empty user agent header leading to some failed requests 
- 🦺 Anime library: Ignore AppleDouble files on macOS #208
- 🦺 Manga: Fixed synonyms not being taken into account for auto matching
- 🦺 Manga: Fixed genre link opening anime in advanced search
- 🦺 Extension Playground: Fixed anime torrent provider search input empty value
- 🦺 Continuity: Ignore watch history above a certain threshold
- 🦺 Online streaming: Fixed selecting highest quality by default
- 🦺 Fixed Auto Downloader queuing same items
- 🦺 Manga: Fixed pagination when filtering by language/scanlator #217
- 🦺 Manga: Fixed page layout overflowing on mobile
- 🦺 Torrent streaming: Fixed incorrect download/upload speeds
- 🦺 Anime library: Fixed special episode sorting
- 🏗️ Server: Migrated API from Fiber (FastHTTP) to Echo (HTTP)
- 🏗 External media players: Increased retries when streaming
- 🏗 Torrent streaming: Serve stream from main server
- 🏗 Watch history: Bumped limit from 50 to 100 
- 🏗 Integrated player: Merged both online & media streaming players
  - BREAKING: Auto play, Auto next, Auto skip player settings have been reset to 'off'
- 🏗 Renaming and Removals
  - Scanner: Renamed 'matching data' checkbox
  - Torrent/Debrid streaming: Renamed 'Manually select file' to 'Auto select file'
  - Removed 'Use legacy episode cards' option
  - 'Fluid' media page header layout is now the default
- ⬆️ Migrated to Go 1.23.5
- ⬆️ Updated dependencies

## v2.6.2

- ⚡️ Advanced search: Maintain search params during navigation #195
- 🦺 Torrent streaming: Fixed playback issue
- 🦺 Auto Downloader: Fixed list not updating correctly after batch creation
- 🔧 Torrent streaming: Reverted to using separate streaming server

## v2.6.1

- ⚡️ Anime library: Filtering by year now takes into account the season year
- ⚡️ Torrent streaming: Custom stream URL address setting #182
- 🦺 Scanner: Fixed duplicated files due to incorrect path comparison
- 🦺 Use AniList season year instead of start year for media cards #193
- 🏗️ Issue recorder: Increase data cap limit

## v2.6.0

- ✨ In-app issue log recorder
  - Record browser, network and server logs from an issue you encounter in the app and generate an anonymized file to send for bug reports
- ⚡️ Auto Downloader: Added support for batch creation of rules #180
- ⚡️ Scanner: Improved default matching algorithm
- ⚡️ Scanner: Option to choose different matching algorithms
- ⚡️ Scanner: Improved filename parser, support for SxPx format
- ⚡️ Scanner: Reduced log file sizes and forced logging to single file per scan
- ⚡️ Improved Discover manga page
- ⚡️ New manga filters for country and format #191
- ⚡️ Torrent streaming: Serve streams from main server (Experimental)
  - Lower memory usage, removes need for separate server
- ⚡️ Auto deletion of log files older than 14 days #184
- ⚡️ Online streaming: Added 'f' keybinding to restore fullscreen #186
- 💄 Media page banner image customization #185
- 💄 Media banner layout customization
- 💄 Updated user interface settings page
- 💄 Updated some styles
- 💄 Added 'Fix border rendering artifacts' option to UI settings
- 🦺 Fixed Auto Downloader form #187
- 🦺 Streaming: Fixed auto-select for media with very long titles
- 🦺 Fixed torrent streaming on VLC
- 🦺 Fixed MPV resumed playback with watch continuity enabled
- 🦺 Desktop: Fixed sidebar menu item selection
- 🏗️ Auto Downloader: Set minimum refresh interval to 15 minutes (BREAKING)
  - If your refresh interval less than 15 minutes, it will be force set to 20 minutes. Update the settings accordingly.
- 🏗️ Moved 'watch continuity' setting to 'Seanime' tab

## v2.5.2

- 🦺 Fixed SeaDex extension #179
- 🦺 Fixed Auto Downloader title comparison
- 🦺 Fixed m3u8 proxy HTTP/2 runtime error on Linux
- 🦺 Fixed Auto Downloader array fields
- 🦺 Fixed online streaming error caused by decimals
- 🦺 Fixed manual progress tracking cancellation
- 🦺 Fixed playback manager deadlock
- 🦺 Desktop: Fixed external player links
- 🦺 Desktop: Fixed local file downloading (macOS)
- 🦺 Desktop: Fixed 'open in browser' links (macOS)
- 🦺 Desktop: Fixed torrent list UI glitches (macOS)
- 🏗️ Desktop: Added 'reload' button to loading screen
- ⬆️ Updated filename parser
  - Fixes aggressive episode number parsing in rare cases
- ⬆️ Updated dependencies
- 🔑 Updated license to GPL-3.0

## v2.5.1

- 💄 Updated built-in media player theme
- 🦺 Fixed Auto Downloader form fields (regression)
- 🦺 Fixed online streaming extension API url (regression)
- ⬆️ Migrated to Go 1.23.4
- ⬆️ Updated dependencies

## v2.5.0

- ⚡️ UI: Improved rendering performance
- ⚡️ Online streaming: Built-in Animepahe extension (Experimental)
- ⚡️ Desktop: Automatically restart server process when it crashes/exits
- ⚡️ Desktop: Added 'Restart server' button when server process is terminated
- ⚡️ Auto progress update now works for built-in media player
- ⚡️ Desktop: Back/Forward navigation buttons #171
- ⚡️ Open search page by clicking on media genres and ranks #172
- ⚡️ Support for AniList 'repeat' field #169
- ⚡️ Ignore dropped anime in missing episodes #170
- ⚡️ Improved media player error logging
- ⚡️ Online streaming: m3u8 video proxy support
- ⚡️ Ability to add to AniList individually in 'Resolve unknown media'
- 🦺 Fixed TorBox failed archive extraction
- 🦺 Fixed incorrect 'user-preferred' title languages
- 🦺 Fixed One Piece streaming episode list
- 🦺 Added workaround for macOS video player fullscreen issue #168
  - Clicking 'Hide from Dock' from the tray will solve the issue
- 🦺 Fixed torrent streaming runtime error edge case
- 🦺 Fixed scanner 'Do not use AniList data' runtime error
- 🦺 Fixed Transmission host setting not being applied
- 🦺 Javascript VM: Fixed runtime panics caused by 'fetch' data races
- 🦺 Online streaming: Fixed scroll to current episode
- 🦺 Online streaming: Fixed selecting highest/default quality by default
- 🦺 Fixed UI inconsistencies
- 🏗️ Removed 'Hianime' online streaming extension
- 🏗️ Real Debrid: Select all files by default
- 🏗️ UI: Improved media card virtualized grid performance
- 🏗️ Javascript VM: Added 'url' property to fetch binding
- 🏗️ Reduced online streaming cache duration
- 🏗️ Core: Do not print stack traces concurrently
- 🏗️ UI: Use React Compiler (Experimental)
- ⬆️ Updated dependencies

## v2.4.2

- ⚡️ 'Include in library' will keep displaying shows when caught up
- ⚡️ Settings: Open data directory button
- 🦺 Desktop: Fixed authentication issue on macOS
- ⚡️ Desktop: Force single instance
- ⚡️ Desktop: Try to shut down server on force exit
- ⚡️ Desktop: Disallow update from Web UI
- 🦺 Desktop: Fixed 'toggle visibility'
- 🦺 Desktop: Fixed 'server process terminated' issue

## v2.4.1

- ⚡️ Desktop: Close to minimize to tray
  - The close button no longer exits the app, but minimizes it to the system tray
  - Exit the app by right-clicking the tray icon and selecting 'Quit Seanime'
- ⚡️ Qbittorrent: Custom tag settings #140
- 🦺 Fixed Linux server requiring libc
- 🦺 Desktop: Fixed 'toggle visibility'

## v2.4.0

- 🚀 Desktop app
  - You can now download the new desktop app for Windows, macOS, and Linux
  - The desktop app is a standalone GUI that embeds its own server
- 🦺 Anime library: Fixed toggle lock button
- 🦺 Torrent streaming: Fixed file previews
- 🏗️ Rename 'enhanced scanning'
- 🔨 Updated release workflow

## v2.3.0

- ✨ Real-Debrid support for streaming and downloading
- ⚡️ Manga: Unread chapter count badge
- ⚡️ HTTPS support for qBittorrent and Transmission
- ⚡️ Online streaming: Theater mode
- 🦺 Scanner: Fixed NC false-positive edge case
- 🦺 Fixed pause/resume action for qBittorrent v5 #157
- 🏗️ Added fallback update endpoint & security check
- 🏗️ Fixed update notification reliability
- 🏗️ Fixed cron concurrency issue


## v2.2.3

- 🦺 Offline: Fixed episode images not showing up without an internet connection
  - Remove and add saved series again to fix the issue
- 🦺 Offline: Download only used images
- 🦺 Debrid streaming: Fixed MPV --title flag
- 🦺 Debrid streaming: Fixed stream cancellation
- ⚡️ Media streaming: Custom FFmpeg hardware acceleration options
- 🏗️ Moved filename parser to separate package

## v2.2.2

- ✨ Debrid Streaming: Auto select (Experimental)
- ⚡️ Scanner: Improved episode normalization logic
- ⚡️ Debrid Streaming: Retry mechanism for stream URL checks
- ⚡️ Online streaming: New "Include in library" setting
- ⚡️ Online streaming: Show fetched image & filler metadata on episode cards
- ⚡️ Settings: Torrent client "None" option
- 💄 UI: Integrated online streaming view in anime page
- 🦺 Fixed custom background images not showing up #148
- 🦺 Fixed external player link for downloaded Specials/NC files #139
- 🦺 Fixed "contains" filter for Auto Downloader #149
- 🏗️ Merged "Default to X view" and "Include in library" settings for torrent & debrid streaming
- 🏗️ Made library path optional for onboarding and removable in settings
- 🏗️ Updated empty library screen
- 🏗️ Fix Go toolchain issue #150

## v2.2.1

- ⚡️ New getting started page
- ⚡️ Auto Downloader: Added 'additional terms' filter option
- 🦺 Torrent streaming: Fixed auto-select runtime error
- 🦺 Fixed auto-scanning runtime error
- 🦺 Fixed issue with inexistant log directory
- 🦺 Torrent streaming: Fixed runtime error caused by missing settings
- 🦺 Fixed scan summaries of unresolved files not showing up

## v2.2.0

- 🎉 New offline mode
    - New local data system with granular updates, removing the need for re-downloading metadata each time. Option for automatic local data refreshing. Support for media streaming. Better user interface for offline mode.
- 🎉 Debrid support starting with TorBox integration
    - TorBox is now supported for downloading/auto-downloading and streaming torrents.
    - Automatic local downloading once a torrent is ready
- 🎉 Watch continuity / Resumable playback
    - Resume where you left off across all playback types (downloaded, online streaming, torrent/debrid streaming)
- ✨ Support for multiple library directories
- ✨ Export & import anime library data
- ⚡️ Improved scanner and matcher
    - Matcher now prioritizes distance comparisons to avoid erroneous matches
- ⚡️ Extensions: User configs
- ⚡️ Improved Auto Downloader title comparisons #134
    - New ‘Verify season’ optional setting to improve accuracy if needed
- ⚡️ Online streaming: Manual match
- ⚡️ Torrent streaming: Change default torrent client host #132
- ⚡️ JS Extensions: Torrent data to magnet link global helper function #138
- ⚡️ Media streaming: Direct play only option
- ⚡️ Built-in player: Discrete controls (Hide controls when seeking)
- ⚡️ Built-in player: Auto skip intro, outro
- ⚡️ Support for more video extensions #144
- 🦺 Fixed Semver version comparison implementation (affects migrations)
- 🦺 Fixed Auto Downloader form #133
- 🦺 Fixed ‘continue watching’ button for non-downloaded media #135
- 🦺 Fixed Hianime extension
- 🦺 Fixed specials not working with external player link for torrent streaming #139
- 🦺 Fixed some specials not being streamable
- 🏗️ Refactored metadata provider code
- 🏗️ New documentation website

## v2.1.1

- ✨ Discover: New 'Schedule' and 'Missed sequels' section
- ⚡️ Self update: Replace current process on Linux #114
- ⚡️ Auto play next episode now works for torrent streaming (with auto-select enabled)
- ⚡️ Anime media cards persist list data across pages
- 🦺 Fixed duplicated playback events when 'hide top navbar' is enabled #117
- 🦺 Fixed UI inconsistencies & layout shifts due to scrollbar
- 🦺 Fixed anime media card trailers
- 🦺 Fixed nested popovers not opening on Firefox
- 🏗️ UI: Added desktop-specific components for future desktop app
- 🏗️ Added separate build processes for frontend

## v2.1.0

- ✨ Manage logs from the web interface
- ✨ Extensions: Improved Javascript interpreter
  - New Cheerio-like HTML parsing API
  - New CryptoJS API bindings
- ✨ Extensions: Typescript/Javascript Playground
  - Test your extension code interactively from the web interface
- ✨ AnimeTosho: 'Best release' filter
- ✨ Manga: New built-in "ComicK (Multi)" extension
  - Supports language & scanlator filters
- ✨ Auto play next episode for Desktop media players
  - Enable this in the media player settings
- ✨ Manga extension API now support language & scanlator filters
- ⚡️ Playlist creation filters
- ⚡️ Unmatch select files instead of all
- ⚡️ New option to download files to device #110
- ⚡️ Progress modal key bindings #111
  - 'u' to update progress & 'space' to play next episode
- 🦺 Extensions Fixed JS runtime 'fetch' not working with non-JSON responses
- 🦺 qBittorrent login fix
- 🏗️ Updated extension SDK
  - Breaking changes for third-party extensions

## v2.0.3

- ✨ Settings: Choose default manga source
- 🦺 Fixed 'resolve unmatched' feature
  - Fixed incorrect hydration when manually resolving unmatched files
- 🦺 Torrent streaming: Fixed external player link on Android
- 🦺 UI: Display characters for undownloaded anime
- 🏗️ Updated extension SDK

## v2.0.2

- ✨ Ignore files
- ⚡️ Improved 'resolve unmatched' feature
  - Select individual files to match / ignore
  - Suggestions are fetched faster
- 🦺 Torrent streaming: Fixed MPV cache
- 🦺 Fixed manual match overwriting locked files
- 🦺 Fixed episode summaries

## v2.0.1

- ✨ Torrent streaming: Show previously selected torrent
- ✨ Support for AniList 'repeating' status
- 🦺 Fixed External Player Link not working on Android
- 🦺 Fixed UI inconsistencies
- 🦺 Fixed SeaDex provider

## v2.0.0

- 🎉 Extension System
  - Create or install torrent provider, online streaming, and manga source extensions
  - Support for JavaScript, TypeScript, and Go
  - Easily share extensions by hosting them on GitHub or any public URL
  - Extensions are sandboxed for security and have access only to essential APIs
- 🎉 Windows System Tray App
  - Seanime now runs as a system tray app on Windows, offering quick and easy access
- 🎉 External Media Player Link (Custom scheme)
  - Open media in external player apps like VLC, MX Player, Outplayer, and more, using custom URL schemes
  - Stream both downloaded media and torrents directly to your preferred player that supports custom schemes
- ✨ Torrent Streaming Enhancements
  - Stream torrents to other devices using the external player link settings
  - Manually select files for torrent streaming (#103)
  - View torrent streaming episodes alongside downloaded ones in your library
  - Improved handling of Specials & Adult content (#103)
  - Torrent streaming now passes filenames to media players (#99)
  - Option to switch to torrent streaming view if media isn't in your library
- ⚡️ Enhanced Auto Downloader
  - Improved accuracy with a new option to filter by release group using multiple queries
- ✨ UI Enhancements
  - Customize your experience with new user interface settings
  - Updated design for media cards, episode cards, headers, and more
- ✨ Manga Enhancements
  - Manually match manga series for more accurate results
  - Updated page layout
- ✨ Notifications
  - Stay informed with new in-app notifications
- ⚡️ Smart Search Improvements
  - Enhanced search results for current torrent providers
  - Reduced latency for torrent searches
- ⚡️ Media Streaming Enhancements
  - Defaults to the cache directory for storing video segments, removing the need for a transcode directory
- ⚡️ Library Enhancements
  - Filter by title in the detailed library view (#102)
  - More options for Discord Rich Presence (#104)
- 🦺 Bug Fixes & Stability
  - Fixed incorrect listing on the schedule calendar
  - Resolved runtime error when manually syncing offline progress
  - Resolved runtime error caused by torrent streaming
  - Corrected links on the AniList page's manga cards
- 🏗️ Logging & Output
  - Continuous logging of terminal output to a file in the logs directory
  - FFmpeg crashes are now logged to a file
  - Enforced absolute paths for the `-datadir` flag
- 🏗️ Codebase Improvements
  - Refactored code related to the AniList API for better consistency
  - Enhanced modularity of the codebase for easier maintenance
  - Updated release workflow and dependencies

## v1.7.3

- ⚡️ Perf: Optimized queries
  - Start-up time is reduced
  - Editing list entries has lower latency
  - Fetching larger AniList collections is now up to 5 times faster
- 💄 UI: Updated components
  - Larger media cards
  - Updated episode grid items
  - Use AniList color gradients for scores
  - Improved consistency across components
- ⚡️ Automatically add new media to AniList collection when downloading first episode
- 🦺 Transmission: Escape special characters in password 
- 🦺 UI: Escape parentheses in image filenames

## v1.7.2

- ⚡️ Scanner: Support more file extensions
- ⚡️ Removed third-party app startup check if the application path is not set
- 🦺 Auto update: Fixed update deleting unrelated files in the same directory
- 🦺 Media streaming: Fixed direct play using wrong content type #94
- 🦺 Torrent streaming: Fixed inaccurate file download percentage for batches #96

## v1.7.1

- 🦺 Media streaming: Fixed direct play returning the same file for different episodes
- 🦺 Torrent streaming: Fixed playing individual episode from batch torrents #93
- 🦺 Torrent streaming: Fixed panic caused by torrent file not being found
- 🦺 Fixed crash caused by terminating MPV programmatically / stopping torrent stream
- 🦺 Fixed 'manga feature not enabled' error when opening the web interface #90
- 🦺 Fixed manga list being named 'watching' instead of 'reading'
- 🦺 Media streaming: Fixed 'file already closed' error with direct play
- 🦺 Torrent streaming: Fixed persistent loading bar when torrent stream fails to start
- 🦺 Schedule: Fixed calendar having inaccurate dates for aired episodes
- 🦺 Media streaming: Fixed byte range request failing when video player requests end bytes first (direct play)
- 🏗️ Media streaming: Refactored direct play file cache system
- 🏗️ Scan summaries: Use preferred titles
- 🏗️ Internal refactoring for code consistency

## v1.7.0

- ✨ Improved anime library page
  - New detailed view with stats, filters and sorting options
- ✨ Revamped manga page
  - Updated layout with dynamic header and genre filters
  - Page now only shows current, paused and planned entries
- ✨ Improved 'Schedule' page: New calendar view for upcoming episodes
- ✨ Improved 'Discover' page: Support for manga
- ✨ Improved 'AniList' page
  - Updated layout with new filters, sorting options and support for manga lists
  - New stats section for anime and manga
- ✨ Global search now supports manga
- ✨ Online streaming: Added support for dubs
- ✨ Media streaming: Auto play and auto next #77
- ⚡️ 'None' option for torrent provider #85
	- This option disables torrent-related UI elements and features
- ⚡️ Torrent streaming: Added filler metadata
- ⚡️ Ability to fetch metadata for shows that are not in the library
- ⚡️ MPV: Added retry mechanism for connection errors
- ⚡️ Perf: Improved speed when saving settings
- ⚡️ Perf: Virtualize media lists for better performance if there are many entries
- ⚡️ Transcoding: Option to toggle JASSUB offscreen rendering
- ⚡️ Online streaming: Refactored media player controls
- ⚡️ UI: Improved layout for media streaming & online streaming
- ⚡️ UI: Added indicator for missing episodes on media cards
- 🦺 Media streaming: Fixed direct play #82
- 🦺 Media streaming: Fixed font files not loading properly
- 🦺 Transcoding: Set default hardware accel device to auto on Windows
- 🦺 Torrent streaming: Fixed manual selection not working with batches #86
- 🦺 Online streaming: Fixed episode being changed when switching providers
- 🦺 Playlists: Fixed list not updating when a playlist is started
- 🦺 UI: Make global search bar clickable on mobile
- 🦺 Online streaming: Fixed Zoro provider
- 🦺 Fixed terminal errors from manga requests
- ⬆️ Updated dependencies

## v1.6.0

- 🚀 The web interface is now bundled with the binary
  - Seanime now ships without the `web` directory
  - This should solve issues with auto updates on Windows
- 🎉 Media streaming: Direct play support
  - Seanime will now, automatically attempt to play media files directly without transcoding if the client supports the codecs
- ✨ Metadata: View filler episodes #74
  - Fetch additional metadata to highlight filler episodes
- ✨ Setting: Refresh library on startup
- ⚡️ Scanner: Support for symbolic links
- 🚀 Transcoding: JASSUB files are now embedded in the binary
  - No need to download JASSUB files separately unless you need to support old browsers
- 🦺 Media streaming: Fixed subtitle rendering issues
  - This should solve issues with subtitles not showing up in the media player
- 🦺 Scanner: Fixed runtime error when files aren't matched by the autoscanner
- 🦺 Media streaming: Fixed JASSUB on iOS
- 🦺 Fixed crash caused by concurrent logs
- 🏗️ BREAKING: Media streaming: Metadata extraction done using FFprobe only
- 🔨 Updated release workflow
- ⬆️ Updated dependencies

## v1.5.5

- ⚡️ Manga reader fullscreen mode (hide the bar)
  - You can now toggle the manga reader bar by clicking the middle of the page or pressing `b` on desktop
  - Click the cog icon to toggle the option on mobile
- ⚡️ Changed manga reader defaults based on screen size
  - Clicking `Reset defaults for (mode)` will now take into account the screen size
- 🦺 Fixed list not updating after editing entry on 'My lists' page
- 🦺 Fixed manga list not updating after deleting entry
- 🦺 Fixed score and recommendations not updating when navigating between series

## v1.5.4

- ⚡️ Added episode info to Torrent Streaming view #69
- ⚡️ Custom anime lists are now shown in 'My Lists' page #70
- 🦺 Fixed active playlist info not showing up on the web UI
- 🦺 Torrent streaming: Fixed manual selection not working when episode is already watched
- 🦺 Torrent Streaming: Fixed transition

## v1.5.3

- ✨ Self update (Experimental)
  - Update Seanime to the latest version directly from the web UI
- 🦺 Media streaming: Fixed issue with media player not using JASSUB #65
- 🦺 Online streaming: Fixed progress syncing #66
- 🦺 Fixed .tar.gz decompression error when downloading new releases on macOS
- 🦺 Fixed some layout issues
- 🏗️ Changed default subtitle renderer styles on mobile #65
- 🏗️ Use binary path as working directory variable by default
  - Fixes macOS startup process and other issues
- 🏗️ Added `server.usebinarypath` field to config.toml
  - Enforces the use of binary path as working directory variable
  - Defaults to `true`. Set to `false` to use the system's working directory
- 🏗️ Removed `-truewd` flag
- 🏗️ Disabled Fiber file compression

## v1.5.2

- 🦺 Fixed transcoding not starting (regression in v1.5.1)
- 🦺 Fixed Discover page header opacity issues
- 🦺 Fixed runtime error caused by missing settings
- 🏗️ Reduced latency when reading local files

## v1.5.1

- ⚡️ Reduced memory usage
- ⚡️ Automatic Transcoding cache cleanup on server startup
- 🚀 Added Docker image for Linux arm64 #63
- 🚑️ Fixed occasional runtime error caused by internal module
- 💄 UI: Improved stream page layouts
- 🦺 Fixed Transcode playback error when switching episodes
- 🦺 Fixed MPV regression caused by custom path being ignored
- 🦺 Fixed hanging request when re-enabling Torrent streaming after initialization failure
- 🦺 Fixed error log coming from Torrent streaming internal package
- 🦺 Fixed 'change default AniList client ID' not working
- 🏗️ Moved 'change default AniList client ID' to config.toml
- 🔨 Updated release workflow

## v1.5.0

This release introduces two major features: Transcoding and Torrent streaming.
Thank you to everyone who has supported the project so far.

-  🎉 New: Media streaming / Transcoding (Experimental)
    - Watch your downloaded episodes on any device with a web browser using dynamic transcoding
    - Support for hardware acceleration (QSV, NVENC, VAAPI)
    - Dynamic quality selection based on bandwidth (HLS)
- 🎉 New: Torrent streaming (Experimental)
    - Stream torrents directly from the server to your media player
    - Automatic selection with no input required, click and play
    - Auto-selection of single episodes from batch torrents
    - Support for seeding in the background after streaming
- ✨ Added ability to view studios' other works
  - Click on the studio name to view some of their other works
- ✨ Added settings option to open web UI & torrent client on startup
- ⚡️ Updated terminal logs
- ⚡️ Improved support for AniList score options #51
  - You can now use decimal scores
- ⚡️ Added ability to change default AniList client ID for authentication
- 💄 UI: Moved UI customization page to the settings page
- 💄 UI: Improved data table component on mobile devices
- 🦺 Fixed failed websocket connection due to protocol mismatch #50
- 🏗️ Playback blocked on secondary devices unless media streaming is enabled
- 🏗️ Online streaming is stable
- 🏗️ Refactored MPV integration

## v1.4.3

- ⚡️ Manga: Improved pagination
  - Pagination between chapters downloaded from different sources is now possible
- ⚡️ Manga: Source selection is now unique to each series
- ⚡️ Manga: Added page container width setting for reader
- ⚡️ UI: Improved handling of custom colors
  - Added additional preset color options 
  - Fixes #43
- ⚡️ Missing episodes are now grouped per series to avoid clutter
- 🦺 Fixed slow animation when loading manga page
- 🦺 Fixed some UI inconsistencies
- 🏗️ Removed playback state logs

## v1.4.2

- 🎉 Customize UI colors
  - You can now easily customize the background and accent colors of the UI
- ✨ Docker image
  - Seanime is now available as a Docker image. Check DOCKER.md for more information
- ⚡️ Added '--truewd' flag to force to Seanime use the binary's directory as the working directory
  - This solves issues encountered on macOS
- ⚡️ Environment variables are now read before initializing the config file
	- This solves issues with setting up Docker containers
- 🦺 Fixed episode card size setting being ignored in anime page
- 🦺 Fixed incorrect 'releasing' badge being shown in media cards when hovering

## v1.4.1

- ✨ Play random episode button
- ⚡️ Scanner: Improved absolute episode number detection and normalization
- 🦺 MPV: Fixed multiple instances launching when using 'Play next episode'
- 🦺 Progress tracking: Fixed progress overwriting when viewing already watched episodes with 'Auto update' on
- 🦺 Manga: Fixed disappearing chapter table
- 🦺 Scanner: Fixed panic caused by failed episode normalization
- 🦺 Offline: Disable Auto Downloader when offline
- 🦺 Manga: Fixed download list not updating properly
- 🦺 Offline: Fixed crash when snapshotting entries with missing metadata
- 💄 Removed legacy anime page layout
- 💄 Fixed some design inconsistencies
- 🏗️ Scanner: Generate scan summary after manual match
- 🏗️ Core: Refactored web interface codebase
  - New code structure
  - More maintainable and less bloated code
  - Code generation for API routes and types

## v1.4.0

- 🎉 New feature: Offline mode
    - Watch anime/read manga in the ‘offline view’ with metadata and images
    - Track your progress and manage your lists offline and sync when you’re back online
- 🎉 New feature: Download Chapters (Experimental)
    - Download from multiple sources without hassle
    - Persistent download queue, interruption handling, error detection
- ✨ Manga: Added more sources
    - Mangadex, Mangapill, Manganato
- ✨ Anime: Improved NSFW support
    - Search engine now supports Nyaa Sukebei
    - Hide NSFW media from your library
- ⚡️ Manga: Improved reader
    - Reader settings are now unique to each manga series
    - Automatic reloading of failed pages
    - Progress bar and page selection
    - Support for more image formats
- ⚡️ Added manga to advanced search
- ⚡️ Unified chapter lists with new toggles
- 💄 New settings page layout
- 💄 Added fade effect to media entry banner image
- 🦺 Scanner: Force media ID when resolving unmatched files
- 🦺 Manga: Fixed page indexing for Mangasee
- 🦺 Fixed incorrect start dates
- 🦺 Progress tracking: Fixed incorrect progress number being used when Episode 0 is included
- 🦺 UI: Fixed issues related to scrollbar visibility
- 🏗️ Core: Built-in image proxy
- ⬆️ Updated Next.js & switched to Turbopack

## v1.3.0

- ✨ Discord Rich Presence
    - Anime & Manga activity + options to disable either one #30
    - Enable this in your settings under the ‘Features’ section
- ✨ Command line flags
    - Use `--datadir` to override the default data directory and use multiple Seanime instances
- ✨ Overhauled Manga Reader
    - Added ‘Double Page’ layout
    - Page layout customization
    - Pagination key bindings
    - Fixes spacing issues #31
    - Note: This introduces breaking changes in the cache system, the migration will be handled automatically.
- ⚡️MAL manga progress syncing
- ⚡️Enable/Disable or Blur NSFW search results
- 🦺 Fixed MAL anime progress syncing using wrong IDs
- 🦺 Fixed MAL token refreshing
- 🦺 Fixed error toasts on authentication
- 🏗️ Removed built-in ‘List Sync’ feature
    - Note: Use MAL-Sync instead
- 🏗️ Refactored config code
- 🏗️ Implemented automatic version migration system
    - Some breaking changes will be handled automatically

## v1.2.0

- 🎉 New feature: Manga (Experimental)
	- Read manga chapters and sync your progress
- ✨ Added "Best releases" filter for Smart Search
  - Currently powered by SeaDex with limited results
- ⚡️ Improved TVDB mappings for missing episode images
- ⚡️ Added YouTube embeds for trailers
- 🦺 Fixed TVDB metadata reloading
  - You can now reload TVDB metadata without having to empty the cache first 
- 🏗️ Improved Discover page
  - Reduced number of requests to AniList with caching
  - Faster loading times, lazy loading, more responsive actions
- 🏗️ Improved file cacher (Manga/Online streaming/TVDB metadata)
  - Faster I/O operations by leveraging partitioned buckets
  - Less overhead and memory usage

## v1.1.2

- ✨ Added support for TVDB images
    - Fix missing episode images by fetching complementary TVDB metadata for specific media
- ⚡️ Improved smart search results for AnimeTosho
- ⚡️ Unresolved file manager sends fewer requests
- 🚑️ Fixed runtime error caused by Auto Downloader
- 🚑️ Fixed bug introduced in v1.1.1 making some pages inaccessible
- 🦺 Removed ambiguous "add to collection" button
- 🦺 Fixed start and completion dates not showing when modifying AniList entries on "My Lists" pages
- 🦺 Fixed Auto Downloader skipping last episodes
- 🦺 Fixed smart search torrent previews
- 🦺 Fixed trailers
- 🏗️ Refactored episode metadata code

## v1.1.1

This release introduced a major bug, skip to v1.1.2+

- ✨ Added support for TVDB images
    - Fix missing episode images by fetching complementary TVDB metadata for specific media
- ⚡️ Improved smart search results for AnimeTosho
- ⚡️ Unresolved file manager sends fewer requests
- 🚑️ Fixed runtime error caused by Auto Downloader
- 🦺 Fixed Auto Downloader skipping last episodes
- 🦺 Fixed smart search torrent previews
- 🦺 Fixed trailers
- 🏗️ Refactored episode metadata code

## v1.1.0

- 🎉 New feature: Online streaming
    - Stream (most) anime from online sources without any additional configuration
- ✨ Added “Play next episode” button in progress modal
- ✨ Added trailers
- ⚡️Improved torrent search for AnimeTosho
- ⚡️Improved auto file section for torrent downloads
    - Seanime can now select the right episode files in multi-season batches, and will only fail when it can’t tell seasons apart
    - Feature now available for Transmission v4
- ⚡️ Custom background images are now visible on all pages
- ⚡️ Added ability to un-match in unknown media resolver
- 🦺 Fixed authentication #26
- 🦺 Fixed torrent name parsing edge case #24
- 🦺 Fixed ‘resume torrent’ button for qBittorrent client #23
- 🦺 Fixed files with episode number ‘0’ not appearing in Playlist creation
- 🦺 Fixed panic caused by torrent search for anime with no AniDB metadata
- 🦺 Fixed incorrect in-app settings documentation for assets #21
- 🦺 Fixed anime title text clipping #22
- 🦺 Fixed frontend Playlist UI issues
- 🦺 Added in-app note for auto scan
- 🏗️ Playlists are now stable
- 🏗️ Refactored old/unstable code
- 🏗️ Refactored all tests

## v1.0.0

- 🎉 Updated UI
  - Smoother navigation
  - Completely refactored components
  - Some layout changes
- 🎉 New feature: Transmission v4 support (Experimental)
- 🎉 New feature: UI Customization
  - Customize the main pages to your liking in the new UI settings page
  - Note: More customization options will be added in future releases
- 🎉 New feature: Playlists (Experimental)
  - Create a queue of episodes and play them in order, (almost) seamlessly
- 🎉 New feature: Auto scan
  - Automatically scan your library for new files when they are added or removed
  - You don't need to manually refresh entries anymore
- ⚡️ Refactored progress tracking
  - Progress tracking is now completely server-side, making it more reliable
- ⚡️ Improved MPV support
  - MPV will now play a new file without opening a new instance
- ⚡️ Added ability to remove active torrents
- 🏗️ Updated config file options
  - The logs directory has been moved to the config directory and is now configurable
  - The web directory path is now configurable (though not recommended to change it)
  - Usage of environment variables for paths is now supported
- 🏗️ Updated terminal logs
- 🏗️ Refactored torrent handlers
- 🦺 "Download missing only" now works with AnimeTosho
- 🦺 Fixed client-side crash caused by empty scan summary
- 🦺 Various bug fixes and improvements
- ⬆️ Updated dependencies

## 0.4.0

- 🎉 Added support for **AnimeTosho**
  - Smart search now returns more results with AnimeTosho as a provider
  - You can change the torrent provider for search and auto-download in the in-app settings
  - Not blocked as often by ISPs #16
- ✨ Added ability to silence missing episode notifications for specific media
- ⚡️ Improved scanning accuracy
  - Fixed various issues related to title parsing, matching and metadata hydration 
- ⚡️ Improved runtime error recovery during scanning
  - Scanner will now try to skip problematic files instead of stopping the entire process
  - Stack traces are now logged in scan summaries when runtime errors occur at a file level, making debugging easier
- ⚡️ Auto Downloader will now add queued episode magnets from the server
- 💄 Minor redesign of the empty library page
- 🦺 Fixed issue with static file serving #18
- 🦺 Fixed panic caused by episode normalization #17
- ⬆️ Updated dependencies
- ⬆️ Migrated to Go 1.22
- 🔨 Updated release workflow

## 0.3.0

- 🏗️ **BREAKING:** Unified server and web interface
  - The web interface is now served from the server process instead of a separate one
  - The configuration file is now named `config.toml`
  - This update will reset your config variables (not settings)
- 🏗️ Handle runtime errors gracefully
  - Seanime will now try to recover from runtime errors and display the stack trace
- ⚡️ Support for different server host and port
  - Changing the server host and port will not break the web interface anymore
- ✨ Added update notifications
  - Seanime will now check for updates on startup and notify you if a new version is available (can be disabled in settings)
  - You can also download the update from the Web UI
- ⚡️ Added ability to download ".torrent" files #11
- ⚡️ Improved MPV support
  - Refactored the implementation to be less error-prone
  - You can now specify the MPV binary file path in the settings
- 🦺 Fixed bug causing scanner to keep deleted files in the database
- 🦺 Fixed UI issues related to Auto Downloader notification badge and scanner dialog
- 🦺 Fixed duplicated UI items caused by AniList custom lists
- 🏗️ Refactored web interface code structure
- ⬆️ Updated dependencies

## 0.2.1

- ✨ Added MPV support (Experimental) #5
- 🦺 Fixed issue with local storage key value limit
- 🦺 Fixed crash caused by incorrect title parsing #7
- 🦺 Fixed hanging requests caused by settings update #8

## 0.2.0

- 🎉 New feature: Track progress on MyAnimeList
  - You can now link your MyAnimeList account to Seanime and automatically update your progress
- 🎉 New feature: Sync anime lists between AniList and MyAnimeList (Experimental)
  - New interface to sync your anime lists when you link your MyAnimeList account
- 🎉 New feature: Automatically download new episodes
  - Add rules (filters) that specify which episodes to download based on parameters such as release group, resolution, episode numbers
  - Seanime will automatically parse the Nyaa RSS feed and download new episodes based on your rules
- ✨ Added scan summaries
  - You can now read detailed summaries of your latest scan results, allowing you to see how files were matched
- ✨ Added ability to automatically update progress without confirmation when you finish an episode
- ⚡️ Improved handling of AniList rate limits
  - Seanime will now pause and resume requests when rate limits are reached without throwing errors. This fixes the largest issue pertaining to scanning.
- ⚡️ AniList media with incorrect mapping to AniDB will be accessible in a limited view (without metadata) instead of being hidden
- ⚡️ Enhanced scanning mode is now stable and more accurate
- 💄 UI improvements
- 🦺 Fixed various UX issues
- ⬆️ Updated dependencies

## 0.1.6

- 🦺 Fixed crash caused by custom lists on Anilist

## 0.1.5

- 🚑️ Fixed scanning error caused by non-existent database entries
- ⬆️ Updated dependencies

## 0.1.4

- ⚡️ Added ability to resolve hidden media
  - Before this update, media absent from your Anilist collection would not appear in your library even if they were successfully scanned.
- 🦺 Fixed crash caused by manually matching media
- 🦺 Fixed client-side crash caused by an empty Anilist collection
- 🦺 Fixed rate limit issue when adding media to Anilist collection during scanning
- 🦺 Fixed some UX issues
- ⬆️ Updated dependencies

## 0.1.3

- ✨ Added scanner logs
  - Logs will appear in the `logs` folder in the directory as the executable
- ⚡️ New filename parser
- ⚡️ Improved standard scanning mode accuracy
  - The scanner now takes into account media sequel/prequel relationships when comparing filenames to Anilist entries
- 🦺 Fixed unmatched file manager
- 🏗️ Refactored code and tests
- ⬆️ Updated dependencies
- 🔨 Updated release workflow

## 0.1.2

- 🚑️ Fixed incorrect redirection to non-existent page

## 0.1.1

- ✨ Added ability to hide audience score
- ✨ Added ability to delete Anilist list entries
- ✨ Added ability to delete files and remove empty folders
- 🦺 Fixed issue where the app would crash when opening the torrent list page
- 🦺 Fixed minor issues

## 0.1.0

- 🎉 Alpha release
