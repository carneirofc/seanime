# Distribution

How this fork's builds reach users: which channels exist, how they are versioned, updated and
verified, and what is left out on purpose. Install commands are in [`INSTALL.md`](INSTALL.md),
the release procedure in [`RELEASING.md`](RELEASING.md).

## Channels

Pushing a `vX.Y.Z` tag on `main` runs `.github/workflows/release-draft-new.yml`, which builds
every channel but the last two from that commit.

| Channel | Platforms | Published by |
| --- | --- | --- |
| Archives `seanime-<v>_<OS>_<arch>` | Linux and macOS amd64/arm64, Windows amd64 | tag, then publishing the draft |
| `seanime-setup-<v>.exe` | Windows amd64 | same |
| AppImage | Linux amd64/arm64 | same |
| `PKGBUILD` (`seanime-bin`) | Arch x86_64/aarch64 | same; `makepkg` downloads the archives |
| `seanime-<v>_Linux_install.tar.gz` | installer and templates for the Linux archives | same |
| `ghcr.io/carneirofc/seanime:<v>` | Linux amd64/arm64 | the tag alone: public before the draft is |
| `ghcr.io/carneirofc/seanime:latest` | | publishing the draft (`release-published.yml`) |
| `seanime-git` | Arch | nobody: built locally with `scripts/package.sh` |
| `seanime-cloak-backend-git` | Arch | nobody: built locally with `scripts/package-cloak-backend.sh` |

Every release also has `SHA256SUMS` and an SPDX SBOM of the Go and npm dependencies. The
Compose stacks in `deploy/docker/` build the image from the checkout by default.

- The archives, setup, AppImages and `seanime-bin` share one binary per platform, the
  system-tray variant. Without a desktop session it runs headless, so there is no separate
  server build. `pnpm run build` on Linux, and so `seanime-git`, includes the tray too. The
  container image compiles it out.
- `seanime-git` builds from public sources. `seanime-cloak-backend-git`, the optional stealth
  gateway, needs the private `seanime-extensions` repository, so only the maintainer can build it.

## Versioning

Plain [SemVer](https://semver.org/), `X.Y.Z`, counted by this fork alone since 4.0.0. It says
nothing about upstream's numbers. The upstream release the fork is synced to is recorded next
to it, as `UpstreamVersion`, and the server prints both when it starts.

Raise the first number that applies, judged by what someone who runs Seanime notices:

| Raise | When |
| --- | --- |
| **major** | They have to act, or cannot go back: a data migration the previous version cannot read, a removed or renamed option in `config.toml`, a stricter default that stops a working setup, a change that breaks working extensions or plugins, or a package, file or service that is renamed or dropped |
| **minor** | Something is new and nothing breaks: features, settings, additions for extensions, an upstream sync |
| **patch** | Only fixes, security fixes and dependency updates included |

- **Release candidates** are `X.Y.Z-rc.N`. They rank below `X.Y.Z`, so whoever tries one is
  offered the final release. They are GitHub pre-releases, which the updater never offers and
  which do not move the image's `latest` tag. Pacman packages write them as `4.1.0rc1`,
  because pacman ranks `4.1.0.rc.1` above `4.1.0`. No other suffix is accepted.
- Never reuse a number. If a published release is broken, publish the next patch.
- Versions up to 3.10.2 were `X.Y.Z-fork.N`, where `X.Y.Z` was upstream's. All of them rank
  below 4.0.0.

`internal/constants/constants.go` defines both versions, and nothing else does.
`packaging/release/version.sh` changes them and keeps `CHANGELOG.md` in step. CI fails when the
two disagree, and the release workflow also compares the tag.

### The upstream version

Raise `UpstreamVersion` (`version.sh upstream X.Y.Z`) once everything up to that release is
merged or cherry-picked; what was left out belongs in the changelog. These use it instead of
the fork's version:

| Where | Why |
| --- | --- |
| `semverConstraint` of extensions, `$app.getVersion` for plugins | They are written against upstream's releases. `<4` means upstream's 4, not ours |
| Nakama hosts and peers, the rooms service | They insist on equal versions, the messages are upstream's, and so is the service. A change to these messages in the fork alone needs a protocol version of its own |

The updater, the migrations in `internal/core/migrations.go`, the packages, and the headers
sent to the metadata and debrid services use the fork's version. A migration or tour picked from
upstream therefore needs the fork version that ships it, not upstream's number.

## Updates

The server asks GitHub for the latest published release of this repository. Drafts and
pre-releases are never offered. *Update now* and `--update` download the platform's archive, compare it with the
SHA-256 GitHub publishes for it, and replace the executable.

That is only right where nothing else owns the file. Elsewhere the updater stops before it
changes anything, leaves the server running, and logs what to do instead
(`internal/updater/managed.go`):

| Installed as | Self-update | How to update |
| --- | --- | --- |
| Archive, `install.sh` per user, macOS | yes | in the app |
| Windows setup | yes | in the app, or the new setup |
| Arch package | refused: `/usr/bin` belongs to pacman | new `PKGBUILD` |
| AppImage | refused: the image is read-only | replace the file |
| Container | refused: the change would vanish with the container | pull the new tag |
| `install.sh --system` | refused: the sandbox makes `/usr` read-only | re-run the installer |

The new-version notice appears everywhere, since it is just as useful there. *Do not check
for updates* in the settings turns it off.

## Verification

| Question | Answered by |
| --- | --- |
| Did the download arrive intact? | `SHA256SUMS`; `makepkg` and the self-updater check on their own |
| Did this repository's workflow build it, from which commit? | build-provenance attestations on every asset and on the image: `gh attestation verify` |
| What is in it? | the SBOM asset; the image has its own attached |
| Is a secret in it? | gitleaks over the source and fork history, and over the AppImage contents, before anything is published |

`SHA256SUMS` sits next to the files it describes, so it is no protection against someone who
can edit the release. The attestation is: it is signed with a short-lived Sigstore certificate
tied to the workflow, and there is no key to steal. AppImages additionally get detached GPG
signatures when the `APPIMAGE_GPG_PRIVATE_KEY` secret is set.

The build tools are pinned as well: actions by commit, AppImage tools by SHA-256, pnpm and
the npm and Go modules by the version in `package.json` and the lockfiles. Go archives are reproducible for the same commit, Go toolchain and
web bundle.

## Out of scope

- **Code signing** for Windows and notarization for macOS. Both need paid certificates tied to
  an identity. The cost is a SmartScreen or Gatekeeper prompt, which `INSTALL.md` explains.
- **Windows on Arm** builds. The x64 build runs there in emulation, and a native one needs a
  second cgo toolchain.
- **AUR, winget, Homebrew, Flathub, deb/rpm.** Each adds a review process and one more thing to
  update per release. The generated `PKGBUILD` is ready for the AUR (`makepkg --printsrcinfo`)
  if that changes.
- **Mobile apps and the upstream desktop client**, which are upstream's.
- **Kubernetes manifests.** The fork is not deployed there.
