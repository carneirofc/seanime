# Installing Seanime (fork builds)

Every release of [carneirofc/seanime](https://github.com/carneirofc/seanime/releases) offers
the same server, web UI included, in several forms:

| You have | Use | Updates |
| --- | --- | --- |
| Arch Linux | [`seanime-bin` or `seanime-git` package](#arch-linux) | pacman |
| Another Linux desktop | [AppImage](#appimage), or [binary + installer](#linux-binary) | new file / self-update |
| A Linux server without containers | [binary + installer, `--system`](#as-a-system-service) | re-run the installer |
| Docker or Podman | [`ghcr.io/carneirofc/seanime`](#container) | pull the new tag |
| Windows | [`seanime-setup-<version>.exe`](#windows) | self-update or new setup |
| macOS | [binary](#macos) | self-update |
| None of these fit | [build from source](#from-source) | `git pull`, rebuild |

> [!NOTE]
> Checksums, attestations, AppImages, the `PKGBUILD`, the Linux installer archive and the
> container image exist **from v4.0.0 on**. Older releases carry only the archives and the
> Windows setup. If the [latest release](https://github.com/carneirofc/seanime/releases/latest)
> is still a 3.x version, build [from source](#from-source); on Arch Linux, as
> [`seanime-git`](#from-source-seanime-git).
>
> The self-updater in v3.9.1-fork.3 and earlier looks at the upstream project, so it does not
> offer 4.0.0. Update those by hand once, in the same way as a first installation. Your data
> and settings are kept.
>
> **From 3.x to 4.0.0**: back up the data directory first. A server that other machines can
> reach without a login no longer starts until its `config.toml` says that this is intended; see
> the *Breaking* entries in the [changelog](../CHANGELOG.md).

`ffmpeg` is optional and enables transcoding; the container image includes it.

## Download and verify

The Linux and macOS commands below assume a POSIX shell with the version in `V`:

```sh
V=4.0.0                # without the leading v; see the releases page
base=https://github.com/carneirofc/seanime/releases/download/v$V
```

After downloading, check the files against the release's checksums, in the same directory:

```sh
curl -fLO "$base/SHA256SUMS"
sha256sum -c --ignore-missing SHA256SUMS          # macOS: shasum -a 256 -c --ignore-missing SHA256SUMS
```

That catches a broken download. To check who built a file, use the
[GitHub CLI](https://cli.github.com/) (`gh auth login` first). It proves that this
repository's release workflow produced exactly these bytes:

```sh
gh attestation verify <file> --repo carneirofc/seanime \
  --signer-workflow carneirofc/seanime/.github/workflows/release-draft-new.yml
```

## Arch Linux

Both packages install the server, a menu entry, icons and a systemd user unit. Install
`base-devel` first.

### Release binary: `seanime-bin`

Each release from v4.0.0 on has a `PKGBUILD` with its checksums filled in; nothing is compiled.
While the latest release is older, the download below fails with a 404.

```sh
mkdir -p ~/seanime-bin && cd ~/seanime-bin
curl -fLO https://github.com/carneirofc/seanime/releases/latest/download/PKGBUILD
makepkg -si
```

### From source: `seanime-git`

Builds the current state of `main`, from public sources only:

```sh
git clone https://github.com/carneirofc/seanime.git && cd seanime
scripts/package.sh -si
```

### Using it

Start it from the application menu, or as a service:

```sh
systemctl --user enable --now seanime.service
```

- **Upgrade**: repeat the commands (`git pull` instead of `git clone`), then
  `systemctl --user try-restart seanime.service`.
- **Uninstall**: `systemctl --user disable --now seanime.service`, then
  `sudo pacman -Rs seanime-bin` (or `seanime-git`).

The packages mention an optional stealth gateway, `seanime-cloak-backend-git`. Its sources are
in a private repository, and Seanime works without it.

## AppImage

For `x86_64` and `arm64`. It needs no installation, runs with a tray icon and opens the web
interface once the server is ready.

```sh
curl -fLO "$base/seanime-${V}_Linux_x86_64.AppImage"
chmod +x "seanime-${V}_Linux_x86_64.AppImage"
"./seanime-${V}_Linux_x86_64.AppImage"
```

If your system has no FUSE, put `APPIMAGE_EXTRACT_AND_RUN=1` in front of the last command.

- **Upgrade**: quit Seanime from the tray, download the new file, delete the old one.
- **Uninstall**: delete the file.

## Linux binary

One static executable, for `x86_64` and `arm64` (replace `x86_64` below).

```sh
mkdir -p "seanime-$V" && cd "seanime-$V"
curl -fLO "$base/seanime-${V}_Linux_x86_64.tar.gz"
curl -fLO "$base/seanime-${V}_Linux_install.tar.gz"
curl -fLO "$base/SHA256SUMS" && sha256sum -c --ignore-missing SHA256SUMS
tar -xzf "seanime-${V}_Linux_x86_64.tar.gz"
./seanime                                         # run it in place, or install it:

tar -xzf "seanime-${V}_Linux_install.tar.gz"
packaging/linux/install.sh --systemd              # ~/.local/bin, menu entry, user service
```

`packaging/linux/install.sh --help` lists the options; without `--systemd` you get the menu
entry only. See [`packaging/linux/README.md`](../packaging/linux/README.md) for what goes where.

- **Upgrade**: use *Update now* in the web interface, `seanime --update`, or repeat the
  steps with the new version, in a new directory and with the same options. The installer keeps
  your settings and restarts a running service.
- **Uninstall**: `packaging/linux/install.sh --uninstall`.

### As a system service

With the two archives extracted as above:

```sh
sudo packaging/linux/install.sh --system
systemctl status seanime
```

This creates a `seanime` user, keeps the data in `/var/lib/seanime` and runs a sandboxed unit
that listens on loopback only. Read [`deploy/README.md`](../deploy/README.md) before making it
reachable from other machines. It cannot update itself: repeat the steps with the new version.
Uninstall with `sudo packaging/linux/install.sh --system --uninstall`.

## Container

Images are `linux/amd64` and `linux/arm64`, tagged with the version. `latest` is the newest
published release. The commands are the same for `docker` and `podman`:

```sh
podman run -d --name seanime --restart unless-stopped \
  -p 127.0.0.1:43211:43211 \
  -v seanime-data:/data \
  -v /path/to/media:/media:ro \
  "ghcr.io/carneirofc/seanime:$V"
```

- The container runs as uid 10001. A named volume works as it is. To use a host directory
  with rootless Podman, add `--userns=keep-id:uid=10001,gid=10001`; with Docker,
  `sudo chown 10001:10001` it.
- Drop `:ro` if Seanime should download into the library.
- `-p 43211:43211` would expose a server without a login to your network. For that, use the
  Compose stack with TLS and OIDC in [`deploy/README.md`](../deploy/README.md#docker-and-podman).

Verify the image with
`gh attestation verify "oci://ghcr.io/carneirofc/seanime:$V" --repo carneirofc/seanime`.

- **Upgrade**: `podman pull` the new tag, `podman rm -f seanime`, and run the command again.
  The data stays in the volume.
- **Uninstall**: `podman rm -f seanime`. `podman volume rm seanime-data` also deletes the data.

## Windows

Download `seanime-setup-<version>.exe` from the
[latest release](https://github.com/carneirofc/seanime/releases/latest) and run it. It
installs for the current user, without administrator rights. The files are not code-signed,
so SmartScreen warns: check the file first, then choose *More info > Run anyway*.

```powershell
$V = "4.0.0"
$base = "https://github.com/carneirofc/seanime/releases/download/v$V"
Invoke-WebRequest "$base/seanime-setup-$V.exe" -OutFile "seanime-setup-$V.exe"
Invoke-WebRequest "$base/SHA256SUMS" -OutFile SHA256SUMS
$hash = (Get-FileHash "seanime-setup-$V.exe" -Algorithm SHA256).Hash
if (Select-String -Quiet -SimpleMatch "$hash  seanime-setup-$V.exe" SHA256SUMS) { "OK" } else { "MISMATCH" }
```

`seanime-<version>_Windows_x86_64.zip` is the bare executable, if you prefer to place it
yourself. Windows on Arm runs the same files through its x64 emulation.

- **Upgrade**: use *Update now* in the web interface, or run the new setup. After a
  self-update, *Installed apps* keeps showing the version the setup installed.
- **Uninstall**: *Settings > Apps > Installed apps*. The data is left in place.

## macOS

```sh
arch=arm64             # Apple silicon; x86_64 for Intel
curl -fLO "$base/seanime-${V}_MacOS_$arch.tar.gz"
tar -xzf "seanime-${V}_MacOS_$arch.tar.gz"
./seanime
```

The binary is not notarized. If you downloaded it with a browser, macOS blocks it until you
run `xattr -d com.apple.quarantine seanime`; files fetched with `curl` are not affected.

- **Upgrade**: *Update now* in the web interface, `./seanime --update`, or download again.
  A self-update starts the new version without your command-line flags.
- **Uninstall**: delete the file.

## From source

Needs [Go](https://go.dev/doc/install) 1.27+, [Node.js](https://nodejs.org/) 24,
[pnpm](https://pnpm.io/installation) 12 and git.

```sh
git clone https://github.com/carneirofc/seanime.git && cd seanime
pnpm install
pnpm run build            # dist/seanime (dist\seanime-windows-amd64.exe on Windows)
pnpm run install:linux    # or install:windows; or run the binary where it is
```

To build a release instead of the current state, `git checkout v$V` before `pnpm install`. More in
[`DEVELOPMENT_AND_BUILD.md`](../DEVELOPMENT_AND_BUILD.md). Upgrade with `git pull` and the last
three commands.

## First run

Open <http://127.0.0.1:43211>. The first start takes longer while the database is created.

Everything Seanime stores (`config.toml`, database, logs, extensions) is in its data directory:

| Installed as | Data directory |
| --- | --- |
| Linux, any per-user form | `~/.config/Seanime` |
| Linux, `--system` | `/var/lib/seanime` |
| Container | `/data`, the `seanime-data` volume above |
| Windows setup | `data` in the installation directory (`%LOCALAPPDATA%\Programs\Seanime`) |
| Windows, bare executable | `%APPDATA%\Seanime` |
| macOS | `~/Library/Application Support/Seanime` |

`--datadir` or `SEANIME_DATA_DIR` choose another one. To change the address or port, edit
`[server]` in `config.toml` and restart. Uninstalling never deletes the data directory; back it
up before an upgrade if you want to be able to go back, since newer versions migrate it.
