# Seanime Agents

Root file = coordination index for the repo. Subproject ownership + workflows live in the
nearest `AGENTS.md`.

## Subprojects

- Go backend: `internal/AGENTS.md`.
- Frontend: `seanime-web/AGENTS.md`.
- Arch Linux packaging (one PKGBUILD for seanime, one for the cloak-backend gateway):
  `packaging/arch/AGENTS.md`.
- Linux AppImages (release build, artifact verification, secret scanning):
  `packaging/appimage/AGENTS.md`.

## Layout

Build, dev and test commands are `pnpm run` scripts at the root (cross-platform);
`scripts/*.sh` wrap them for Arch automation. `DEVELOPMENT_AND_BUILD.md` is the
command reference. Keep the root to source, manifests and top-level docs:

- `deploy/` — running Seanime as a server: `config.example.toml`, `docker/`
  (Dockerfiles, Compose, Caddyfiles; build context is the repo root).
  `deploy/README.md` is the deployment and security guide.
- `packaging/` — installing it on a machine: `linux/` (install script + `*.in` templates
  shared with the Arch PKGBUILD), `windows/` (install script + Inno Setup), `arch/`,
  `arch-bin/`, `appimage/`, `release/` (what the release workflow runs). Index in
  `packaging/README.md`.
- `docs/` — `INSTALL.md` for users, `DISTRIBUTION.md` for channels, versioning and
  verification, `RELEASING.md` for the release procedure. A channel added or dropped changes
  all three.
- A new deployment or packaging artifact goes in one of those, not at the root. Moving one
  means updating `package.json`, `scripts/`, the PKGBUILD, the workflows and the docs that
  reference it (`git grep` the old path).

## Scope

- Repo-level coordination only.
- Update the subproject `AGENTS.md` when responsibilities, entrypoints, or local workflows change.

## Fork context

This repository is a fork that tracks upstream `5rahim/seanime`. That constraint shapes the
quality gates below: **this fork's own changes are held to the full standard, while the
inherited upstream backlog is not a merge blocker.** Changes that rewrite files wholesale
(a formatter, a broad regeneration) conflict with every upstream pull and are avoided.

## Version

`internal/constants/constants.go` defines the fork's `Version` (plain SemVer from 4.0.0 on) and
the `UpstreamVersion` it is synced to. Change them with `packaging/release/version.sh`, never by
hand. Compare with upstream's numbers only through `UpstreamVersion`. Rules:
`docs/DISTRIBUTION.md`, "Versioning".

## Code quality

Conventions for contributors — coding style, testing helpers, PR expectations, AI
disclosure — live in `CONTRIBUTING.md`. This section covers only the automated gates.

| Gate | Where | Scope |
| --- | --- | --- |
| `go vet`, `golangci-lint` | `.github/workflows/lint.yml` | Lines this fork changed (`--new-from-merge-base=upstream/main`) |
| TypeScript typecheck (`tsgo`) | `.github/workflows/lint.yml` | Whole frontend; must stay at zero |
| Biome lint | `.github/workflows/lint.yml` | Files changed in the PR only |
| `go test` | `.github/workflows/test.yml` | All packages except a documented exclusion list |
| API-only build (`noembedweb`) | `.github/workflows/test.yml` | Root package compiles without the embedded UI |
| Vitest | `.github/workflows/test.yml` | Whole frontend |
| Version in `constants.go` and `CHANGELOG.md` agree | `.github/workflows/lint.yml` | `packaging/release/version.sh check`; the release workflow also compares the tag |
| Linux installer | `.github/workflows/test.yml` | `packaging/linux/install_test.sh` |
| Codegen freshness | `.github/workflows/test.yml` | Fails if `go generate ./codegen` changes the tree |
| Vulnerability + secret scanning | `.github/workflows/security.yml` | Whole repo, plus a weekly schedule |
| actionlint, zizmor, shellcheck | `.github/workflows/lint.yml` | All workflows and Dependabot config; `scripts/` and `packaging/` shell scripts |
| Release secret scan (gitleaks) | `.github/workflows/release-draft-new.yml` | Source tree + fork commits before publishing; every AppImage's contents |

Workflows pin actions by full commit SHA with a version comment (Dependabot moves both), grant
permissions per job, and pass expressions to `run:` through `env:`. Every workflow except
`release-published.yml` can be started by hand on a branch.

Two gates are deliberately narrower than they look, and both are documented where they live:

- **`go test` excludes 11 packages.** Some need AniList fixtures or a local config that are
  gitignored by design; others fail on `main` for their own reasons. See "Testing" in
  `internal/AGENTS.md` for the breakdown and how to run them locally.
- **Biome lints only files changed in a PR.** Its `--changed` works at file granularity, not
  line granularity like golangci-lint, so a wider base would re-flag the whole inherited
  tree. Noisy rules with large backlogs are switched off with counts recorded in
  `seanime-web/biome.jsonc`. The formatter is configured but intentionally not enforced.

Not enforced yet, with the cost of each measured in `seanime-web/tsconfig.json`:
`noUncheckedIndexedAccess`, `noUnusedLocals`, `noUnusedParameters`.

## Generated files

Never hand-edit. Regenerate and commit instead.

- `codegen/generated/`, `internal/events/endpoints.go`, `seanime-web/src/api/generated/`,
  `seanime-web/src/app/(main)/_features/plugin/generated/` — from `go generate ./codegen`,
  run from the repo root, never `go run`. See [`codegen/README.md`](codegen/README.md).
- `seanime-web/src/routeTree.gen.ts` — from the TanStack Router plugin during dev/build.
