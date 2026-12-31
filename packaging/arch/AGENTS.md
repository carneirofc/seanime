# Arch Linux packaging

## Purpose

Native Arch packages: the server, built from source or from a release binary, and the optional
stealth gateway.

## Ownership

- `PKGBUILD` (with `seanime.install`) — `seanime-git`: `/usr/bin/seanime` (web UI embedded),
  the `seanime-launch` launcher, desktop entry, hicolor icons, `seanime.service` (systemd user
  unit). Built by `scripts/package.sh`.
- `seanime-cloak-backend/PKGBUILD` (with its unit and `cloak-backend.sh`) —
  `seanime-cloak-backend-git`: a relocatable uv venv in `/opt/seanime-cloak-backend` (from
  `seanime-extensions/cloak-backend/uv.lock`), `/usr/bin/cloak-backend`,
  `seanime-cloak-backend.service`. Built by `scripts/package-cloak-backend.sh`.
- Checksums of the local sources are pinned in the `PKGBUILD` next to them.
- `../arch-bin/PKGBUILD.in` — `seanime-bin`, the release binary with the same launcher, desktop
  entry, icons and unit. `../release/pkgbuild.sh` fills in the version and checksums, and the
  release attaches the result. It has no gateway.

## Local Contracts

- `PKGBUILD` uses public sources only. The gateway's repository is private, so nothing of it
  may become a source or a hard dependency of the server package.
- The launcher, desktop entry and user unit are rendered from `../linux/*.in` by
  `_render`. They are not copied. A new `@PLACEHOLDER@` there needs a substitution in `_render`,
  here and in `../arch-bin/PKGBUILD.in`.
- Package paths: the data dir is `~/.config/Seanime` and launcher settings are in
  `~/.config/seanime/launcher.env`, matching `packaging/linux/install.sh` user mode. Gateway settings are
  in `~/.config/seanime/cloak-backend.env` (`CLOAK_*`).
- `pkgver` of `seanime-git` comes from `internal/constants/constants.go`, not from tags: this
  package builds any commit. In `seanime-bin` it is the release tag. Both write `4.1.0-rc.1` as
  `4.1.0rc1`, because pacman ranks `4.1.0.rc.1` above `4.1.0`.
- The gateway has the version of its own project. `epoch=1` stays: installs from when it
  shared the server's version could not be upgraded without it.
- The Camoucat browser (Camoufox before its rename) is not packaged. The gateway unit's
  `ExecStartPre` downloads the build that the locked `camoucat` pins (1.3 GB) when it is missing:
  on first start and after an update that moves the pin. It goes to `~/.cache/camoucat`, or to an
  existing `~/.cache/camoufox`, where the old build stays next to it.
- `check()` runs the import of that `ExecStartPre` in the built venv. Keep it on one line as
  `-c "from MODULE import NAME; ..."`.
- The venv is tied to the system Python minor version. Bump `pkgrel` after a Python upgrade.
  The gateway needs Python 3.11 or newer, and its locked `camoucore` one below 3.15.

## Work Guidance

- After editing a local source file, run `updpkgsums`, then regenerate `.SRCINFO` with
  `makepkg --printsrcinfo > .SRCINFO` before publishing to the AUR.
- Keep `depends` of the gateway in step with what Camoucat's Firefox links against.

## Verification

```bash
scripts/package.sh -f                  # the committed HEAD, runs check(); prints the package
scripts/package-cloak-backend.sh -f    # needs access to seanime-extensions
namcap packaging/arch/PKGBUILD PACKAGE
```

For `seanime-bin`, run `../release/pkgbuild.sh VERSION DIR` on a directory of release archives and
`makepkg` in a copy of it: makepkg uses archives that are already there.

## Child Index

None.
