# Distribution

How this fork's builds reach users: which channels exist, how they are versioned, updated and
verified, and what is left out on purpose. Install commands are in [`INSTALL.md`](INSTALL.md),
the release procedure in [`RELEASING.md`](RELEASING.md).

## Channels

Pushing a `vX.Y.Z-fork.N` tag runs `.github/workflows/release-draft-new.yml`, which builds
every channel but the last from that commit.

| Channel | Platforms | Published by |
| --- | --- | --- |
| Archives `seanime-<v>_<OS>_<arch>` | Linux and macOS amd64/arm64, Windows amd64 | tag, then publishing the draft |
| `seanime-setup-<v>.exe` | Windows amd64 | same |
| AppImage | Linux amd64/arm64 | same |
| `PKGBUILD` (`seanime-bin`) | Arch x86_64/aarch64 | same; `makepkg` downloads the archives |
| `seanime-<v>_Linux_install.tar.gz` | installer and templates for the Linux archives | same |
| `ghcr.io/carneirofc/seanime:<v>` | Linux amd64/arm64 | the tag alone: public before the draft is |
| `ghcr.io/carneirofc/seanime:latest` | | publishing the draft (`release-published.yml`) |
| `seanime-git`, `seanime-cloak-backend-git` | Arch | nobody: built locally with `scripts/package.sh` |

Every release also has `SHA256SUMS` and an SPDX SBOM of the Go and npm dependencies. The
Compose stacks in `deploy/docker/` build the image from the checkout by default.

- The archives, setup, AppImages and `seanime-bin` share one binary per platform, the
  system-tray variant. Without a desktop session it runs headless, so there is no separate
  server build. The container image compiles the tray out.
- `seanime-git` needs the private `seanime-extensions` repository for the stealth gateway, so
  it is the maintainer's channel. `seanime-bin` is the one for everybody else.

## Versioning

`vX.Y.Z-fork.N`: `X.Y.Z` is the upstream release the fork is synced to, and `N` counts fork
releases on top of it, starting at 1 again for each new `X.Y.Z`. For example
`v3.10.5-fork.1`, `v3.10.5-fork.2`, then `v3.11.0-fork.1`.

- It is valid SemVer, and `util.CompareVersion` ranks it the way the updater needs:
  `3.10.2-fork.2 < 3.10.5-fork.1`, and `fork.9 < fork.10` because `N` is compared as a number.
  Plain `3.10.5` is a special case: SemVer puts it above `3.10.5-fork.1`, but a fork build
  does not treat its own upstream base as an update. Tests: `TestUpdater_CompareVersion`.
- The base says which upstream release was synced, whether merged or cherry-picked. What was
  left out belongs in the changelog.
- **No release candidates.** `-fork.3-rc.1` and `-fork.3.rc.1` both rank *above* `-fork.3`, so
  their users would never be offered the final release. Test with a dry run instead. The
  workflow refuses any other form of tag.
- Never reuse a number. If a published release is broken, publish the next `N`.
- Pacman does not allow `-` in versions, so packages use `3.10.5.fork.1`.

The tag is the source of truth: release builds link it into `constants.Version`. The value in
`internal/constants/constants.go` names builds from source, and the release commit sets it to
the same version.

## Updates

The server asks GitHub for the latest published release of this repository. Drafts are never
offered. *Update now* and `--update` download the platform's archive, compare it with the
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
