# Windows installer

> For Linux, see [`../linux/README.md`](../linux/README.md) — a shell installer that adds an
> XDG desktop entry, hicolor icons and an optional systemd service.

[`install.ps1`](./install.ps1) installs an already-built binary for the current user
(shortcuts, optional PATH entry) without producing an installer:

```powershell
pnpm run install:windows                       # no options
powershell -NoProfile -ExecutionPolicy Bypass -File .\packaging\windows\install.ps1 -AddToPath -DesktopShortcut
```

[`seanime.iss`](./seanime.iss) is an [Inno Setup](https://jrsoftware.org/isinfo.php) 6 script that
packages the built Seanime server into a double-click `setup.exe` with an uninstaller, Start Menu /
Desktop shortcuts, optional sign-in autostart, and Add/Remove Programs registration.

The Seanime server binary already embeds the web UI, so the installer ships a single self-contained
executable.

## Prerequisites

- **Inno Setup 6** — provides the `ISCC.exe` compiler. Install with:
  ```
  winget install JRSoftware.InnoSetup
  ```
  Make sure `ISCC.exe` is on `PATH` (or call it by full path).
- A **built server binary** at `dist\seanime-windows-amd64.exe` (run `pnpm run build`).

## Building the installer

From the repository root:

```bash
# Build the app, then package the installer
pnpm run build:all

# Or, if the binary is already built
pnpm run build:installer
```

Or invoke the compiler directly (lets you pass the real version):

```bash
iscc /DAppVersion=3.8.7 packaging\windows\seanime.iss
```

The result is written to `dist\seanime-setup-<version>.exe`.

## Install behavior

- **Per-user install** (no administrator rights). Default location:
  `%LOCALAPPDATA%\Programs\Seanime` — you can change it in the wizard (e.g. `J:\seanime`).
- **Data lives in `<install dir>\data`.** The shortcuts launch the server with
  `--datadir "<install dir>\data"`, so installing to `J:\seanime` uses `J:\seanime\data`. No `.cmd`
  launcher needed.
- **Desktop icon is created by default** (you can untick it). A Start Menu entry is always created.
- Optional "start automatically when I sign in" task (a per-user `Run` registry entry, removed on
  uninstall).
- Registered in **Add/Remove Programs** with an uninstaller. User data in `data` is intentionally
  **left in place** on uninstall.

## Silent install / uninstall

```bash
seanime-setup-3.8.7.exe /VERYSILENT /SUPPRESSMSGBOXES /NORESTART
"%LOCALAPPDATA%\Programs\Seanime\unins000.exe" /VERYSILENT
```
