# Packaging

Everything that turns a built Seanime binary into something installed on a machine. Every
format starts from `pnpm run build` (see [`../DEVELOPMENT_AND_BUILD.md`](../DEVELOPMENT_AND_BUILD.md))
or from a release binary; running Seanime as a networked server is covered in [`../deploy/README.md`](../deploy/README.md).

| Directory | Produces | Entry point | Docs |
| --- | --- | --- | --- |
| [`linux/`](linux/) | Per-user or system-wide install: launcher, XDG entry, icons, systemd unit | `pnpm run install:linux`, or `packaging/linux/install.sh --help` | [`linux/README.md`](linux/README.md) |
| [`windows/`](windows/) | Per-user install script, and an Inno Setup `setup.exe` | `pnpm run install:windows`, `pnpm run build:installer` | [`windows/README.md`](windows/README.md) |
| [`arch/`](arch/) | `seanime-git` pacman package; the optional gateway `seanime-cloak-backend-git` in a directory of its own | `scripts/package.sh`, `scripts/package-cloak-backend.sh` | [`arch/AGENTS.md`](arch/AGENTS.md) |
| [`arch-bin/`](arch-bin/) | `seanime-bin`, a `PKGBUILD` that installs the release binary | attached to every release by `release/pkgbuild.sh` | [`arch/AGENTS.md`](arch/AGENTS.md) |
| [`appimage/`](appimage/) | The release AppImages, verified and secret-scanned | `packaging/appimage/build.sh` (CI) | [`appimage/AGENTS.md`](appimage/AGENTS.md) |
| [`release/`](release/) | The version, and the release archives, checksums and notes | `packaging/release/version.sh --help`, `packaging/release/build.sh --help` | [`../docs/RELEASING.md`](../docs/RELEASING.md) |

The `*.in` templates in `linux/` are shared: `linux/install.sh` and both Arch `PKGBUILD`s
render them, so a change there reaches all three.

Install commands for users are in [`../docs/INSTALL.md`](../docs/INSTALL.md); which channels
exist and why is in [`../docs/DISTRIBUTION.md`](../docs/DISTRIBUTION.md).

All scripts here locate the checkout relative to themselves and run from any directory.
