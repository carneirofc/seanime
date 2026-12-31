#!/bin/sh
#
# Installs a built Seanime server binary on Linux — the counterpart of
# packaging/windows/install.ps1.
#
# Copies the binary into an install prefix, installs a launcher, an XDG desktop
# entry with hicolor icons (so it shows up in the KDE/GNOME application menu), and
# optionally a desktop icon, a PATH entry and a systemd service.
#
# The binary is expected to already exist. In a checkout that is dist/seanime: run
# `pnpm run build` first (or pass --build-first). Next to an unpacked release it is the
# server from the release archive.
#
# Three shapes, one script:
#
#   packaging/linux/install.sh                                  per-user desktop install
#   sudo packaging/linux/install.sh --system --systemd          host service install
#   packaging/linux/install.sh --client-only --server-url URL   menu entry for a remote server
#
# See packaging/linux/README.md for what lands where.

set -eu

SCRIPT_PATH=$0
case "$SCRIPT_PATH" in
*/*) TEMPLATE_DIR=$(CDPATH='' cd -- "${SCRIPT_PATH%/*}" && pwd) ;;
*) TEMPLATE_DIR=$(pwd) ;;
esac
# This script lives in packaging/linux/, next to its templates; the checkout is two up.
ROOT_DIR=$(CDPATH='' cd -- "${TEMPLATE_DIR}/../.." && pwd)
ICON_SOURCE="${ROOT_DIR}/internal/icon/logo.png"
CONSTANTS_FILE="${ROOT_DIR}/internal/constants/constants.go"

APP_ID="seanime"
UNIT_NAME="seanime.service"
SERVICE_USER="seanime"
ICON_SIZES="16 22 24 32 48 64 128 256"

# ---------------------------------------------------------------------------
# Logging
# ---------------------------------------------------------------------------

if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
	C_INFO=$(printf '\033[36m')
	C_WARN=$(printf '\033[33m')
	C_ERR=$(printf '\033[31m')
	C_OFF=$(printf '\033[0m')
else
	C_INFO='' C_WARN='' C_ERR='' C_OFF=''
fi

_log() {
	printf '%s[%s] [%s] %s%s\n' "$2" "$(date '+%Y-%m-%d %H:%M:%S')" "$1" "$3" "$C_OFF"
}
info() { _log INFO "$C_INFO" "$*"; }
warn() { _log WARN "$C_WARN" "$*" >&2; }
die() {
	_log ERROR "$C_ERR" "$*" >&2
	exit 1
}

usage() {
	cat <<'EOF'
Install Seanime on Linux.

Usage: packaging/linux/install.sh [flags]

Flags:
  --binary PATH          server binary to install (default: dist/seanime in a checkout,
                         ./seanime next to an unpacked release)
  --prefix DIR           install prefix (default: ~/.local, or /usr/local with
                         --system). Binary goes to <prefix>/bin, desktop entry and
                         icons to <prefix>/share
  --datadir DIR          data directory the launcher passes to --datadir
                         (default: the one of the existing installation, else
                         ~/.config/Seanime, or /var/lib/seanime with --system).
                         Must be an absolute path
  --host ADDR            bind address recorded in the launcher env file (default 127.0.0.1)
  --port N               port recorded in the launcher env file (default 43211)
  --build-first          run `pnpm run build` before installing
  --add-to-path          make <prefix>/bin available on PATH if it is not already
  --desktop-icon         also put a launcher on the desktop
  --no-menu-entry        do not install the application menu entry
  --server-url URL       also install a "Seanime (remote)" entry that opens URL
  --client-only          install no server binary; requires --server-url
  --system               install system-wide with a dedicated service user (needs root)
  --systemd              install a systemd service (a --user unit; implied by --system)
  --uninstall            remove everything this script installed, keeping user data
  -h, --help             show this message
EOF
}

# ---------------------------------------------------------------------------
# Options
# ---------------------------------------------------------------------------

OPT_BINARY=''
OPT_PREFIX=''
OPT_DATADIR=''
OPT_HOST=''
OPT_PORT=''
OPT_SERVER_URL=''
DO_BUILD=0
DO_PATH=0
DO_DESKTOP_ICON=0
DO_MENU_ENTRY=1
DO_CLIENT_ONLY=0
DO_SYSTEM=0
DO_SYSTEMD=0
DO_UNINSTALL=0

need_value() {
	[ "$2" -gt 0 ] || die "$1 requires a value."
}

while [ $# -gt 0 ]; do
	case "$1" in
	--binary) need_value "$1" $(($# - 1)); OPT_BINARY=$2; shift 2 ;;
	--binary=*) OPT_BINARY=${1#*=}; shift ;;
	--prefix) need_value "$1" $(($# - 1)); OPT_PREFIX=$2; shift 2 ;;
	--prefix=*) OPT_PREFIX=${1#*=}; shift ;;
	--datadir) need_value "$1" $(($# - 1)); OPT_DATADIR=$2; shift 2 ;;
	--datadir=*) OPT_DATADIR=${1#*=}; shift ;;
	--host) need_value "$1" $(($# - 1)); OPT_HOST=$2; shift 2 ;;
	--host=*) OPT_HOST=${1#*=}; shift ;;
	--port) need_value "$1" $(($# - 1)); OPT_PORT=$2; shift 2 ;;
	--port=*) OPT_PORT=${1#*=}; shift ;;
	--server-url) need_value "$1" $(($# - 1)); OPT_SERVER_URL=$2; shift 2 ;;
	--server-url=*) OPT_SERVER_URL=${1#*=}; shift ;;
	--build-first) DO_BUILD=1; shift ;;
	--add-to-path) DO_PATH=1; shift ;;
	--desktop-icon) DO_DESKTOP_ICON=1; shift ;;
	--no-menu-entry) DO_MENU_ENTRY=0; shift ;;
	--client-only) DO_CLIENT_ONLY=1; shift ;;
	--system) DO_SYSTEM=1; shift ;;
	--systemd) DO_SYSTEMD=1; shift ;;
	--uninstall) DO_UNINSTALL=1; shift ;;
	-h | --help) usage; exit 0 ;;
	*) usage >&2; die "Unknown option: $1" ;;
	esac
done

[ "$DO_CLIENT_ONLY" -eq 0 ] || [ -n "$OPT_SERVER_URL" ] ||
	die "--client-only needs --server-url: without a binary there is nothing else to open."
[ "$DO_SYSTEM" -eq 0 ] || [ "$(id -u)" -eq 0 ] ||
	die "--system installs outside your home directory; re-run it with sudo."
[ "$DO_SYSTEM" -eq 0 ] || [ "$DO_CLIENT_ONLY" -eq 0 ] ||
	die "--client-only is a per-user install; it has nothing to do system-wide."

[ "$DO_SYSTEM" -eq 0 ] || DO_SYSTEMD=1

case "${OPT_PORT:-43211}" in
'' | *[!0-9]*) die "--port must be a number: ${OPT_PORT}" ;;
esac

# The URL ends up in the settings file, which the launcher sources as shell.
case "$OPT_SERVER_URL" in
*[[:space:]\'\"\\\`\$]*) die "--server-url contains a character that is not valid in a URL: ${OPT_SERVER_URL}" ;;
'' | http://* | https://*) ;;
*) die "--server-url must start with http:// or https://: ${OPT_SERVER_URL}" ;;
esac

# ---------------------------------------------------------------------------
# Paths
# ---------------------------------------------------------------------------

XDG_CONFIG_DIR=${XDG_CONFIG_HOME:-$HOME/.config}

# The data directory an earlier install wrote into its settings file. An update that does not
# repeat --datadir must not move the server to an empty one.
installed_datadir() {
	[ -r "$ENV_FILE" ] || return 0
	sed -n 's/^SEANIME_DATA_DIR=//p' "$ENV_FILE" | tail -n 1 | sed "s/^['\"]//; s/['\"]\$//"
}

if [ "$DO_SYSTEM" -eq 1 ]; then
	PREFIX=${OPT_PREFIX:-/usr/local}
	ENV_FILE=/etc/seanime/seanime.env
	DATA_DIR=${OPT_DATADIR:-$(installed_datadir)}
	DATA_DIR=${DATA_DIR:-/var/lib/seanime}
	UNIT_DIR=/etc/systemd/system
	UNIT_TEMPLATE="${TEMPLATE_DIR}/seanime.system.service.in"
	LAUNCH_MODE=system
else
	PREFIX=${OPT_PREFIX:-$HOME/.local}
	ENV_FILE="${XDG_CONFIG_DIR}/seanime/launcher.env"
	DATA_DIR=${OPT_DATADIR:-$(installed_datadir)}
	# The server's own default when --datadir is omitted (os.UserConfigDir()/Seanime).
	DATA_DIR=${DATA_DIR:-$XDG_CONFIG_DIR/Seanime}
	UNIT_DIR="${XDG_CONFIG_DIR}/systemd/user"
	UNIT_TEMPLATE="${TEMPLATE_DIR}/seanime.user.service.in"
	LAUNCH_MODE=user
fi
if [ "$DO_CLIENT_ONLY" -eq 1 ]; then
	LAUNCH_MODE=remote
fi

case "$PREFIX" in /*) ;; *) die "--prefix must be an absolute path: ${PREFIX}" ;; esac
# The server rejects a data directory that names no directory of its own, so catching
# a relative value here beats failing at first launch (internal/core/config.go).
case "$DATA_DIR" in /*) ;; *) die "--datadir must be an absolute path: ${DATA_DIR}" ;; esac
# Desktop entries, systemd units and the settings file each split on whitespace.
case "${PREFIX}${DATA_DIR}" in
*[[:space:]]*) die "--prefix and --datadir must not contain whitespace: ${PREFIX}, ${DATA_DIR}" ;;
esac

BIN_DIR="${PREFIX}/bin"
SHARE_DIR="${PREFIX}/share"
APP_DIR="${SHARE_DIR}/applications"
ICON_DIR="${SHARE_DIR}/icons/hicolor"
PIXMAP_DIR="${SHARE_DIR}/pixmaps"
DOC_DIR="${SHARE_DIR}/doc/seanime"

BIN_DEST="${BIN_DIR}/seanime"
LAUNCHER_DEST="${BIN_DIR}/seanime-launch"
DESKTOP_DEST="${APP_DIR}/${APP_ID}.desktop"
REMOTE_DESKTOP_DEST="${APP_DIR}/${APP_ID}-remote.desktop"
UNIT_DEST="${UNIT_DIR}/${UNIT_NAME}"
PATH_CONF="${XDG_CONFIG_DIR}/environment.d/10-seanime.conf"

HOST=${OPT_HOST:-127.0.0.1}
PORT=${OPT_PORT:-43211}
REMOTE_URL=$OPT_SERVER_URL

VERSION=unknown
if [ -r "$CONSTANTS_FILE" ]; then
	# Same single source of truth packaging/windows/seanime.iss reads at compile time.
	parsed=$(sed -n 's/^[[:space:]]*Version[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' "$CONSTANTS_FILE" | head -n 1)
	if [ -n "$parsed" ]; then VERSION=$parsed; fi
fi

# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------

have() { command -v "$1" >/dev/null 2>&1; }

# Escape a value for the right-hand side of the s|…|…| commands in render.
sed_value() { printf '%s' "$1" | sed 's/[\\&|]/\\&/g'; }

render() {
	# render <template> <destination> <mode>
	src=$1 dest=$2 mode=$3
	[ -r "$src" ] || die "Missing installer template: ${src}"
	mkdir -p "$(dirname "$dest")"
	sed \
		-e "s|@BIN@|$(sed_value "$BIN_DEST")|g" \
		-e "s|@LAUNCHER@|$(sed_value "$LAUNCHER_DEST")|g" \
		-e "s|@DATADIR@|$(sed_value "$DATA_DIR")|g" \
		-e "s|@ENVFILE@|$(sed_value "$ENV_FILE")|g" \
		-e "s|@VERSION@|$(sed_value "$VERSION")|g" \
		-e "s|@URL@|$(sed_value "$REMOTE_URL")|g" \
		-e "s|@USER@|$(sed_value "$SERVICE_USER")|g" \
		-e "s|@MODE@|$(sed_value "$LAUNCH_MODE")|g" \
		-e "s|@DOCDIR@|$(sed_value "$DOC_DIR")|g" \
		-e "s|@HOST@|$(sed_value "$HOST")|g" \
		-e "s|@PORT@|$(sed_value "$PORT")|g" \
		"$src" >"${dest}.new"
	mv -f "${dest}.new" "$dest"
	chmod "$mode" "$dest"
}

# The version a server binary reports in its header, or nothing if it does not run here.
binary_version() {
	"$1" -h 2>/dev/null </dev/null |
		grep -Eo '[0-9]+\.[0-9]+\.[0-9]+(-[a-z]+\.[0-9]+)?' | head -n 1
}

# The lines of a unit that matter: the version in its description changes every time.
unit_settings() { grep -Ev '^(Description=|#|[[:space:]]*$)' "$1" || true; }

# Install the unit and keep what was changed in the one it replaces: media roots, which this
# installer once said to add there, move to a drop-in, and the old file stays as a copy.
install_unit() {
	old_unit="${UNIT_DEST}.old"
	before=''
	if [ -f "$UNIT_DEST" ]; then
		before=$(unit_settings "$UNIT_DEST")
		cp -f "$UNIT_DEST" "${old_unit}.new"
	fi
	render "$UNIT_TEMPLATE" "$UNIT_DEST" 0644
	info "Installed unit: ${UNIT_DEST}"
	[ -n "$before" ] || { rm -f "${old_unit}.new"; return 0; }

	# Nothing was lost. An .old from an earlier update stays: it may hold unread edits.
	if [ "$before" = "$(unit_settings "$UNIT_DEST")" ]; then
		rm -f "${old_unit}.new"
		return 0
	fi
	mv -f "${old_unit}.new" "$old_unit"
	media_conf="${UNIT_DEST}.d/media.conf"
	grep -E '^(ReadWritePaths|ReadOnlyPaths)=' "$old_unit" | while IFS= read -r line; do
		if grep -Fxq -e "$line" "$UNIT_DEST"; then continue; fi
		if [ ! -e "$media_conf" ]; then
			mkdir -p "${UNIT_DEST}.d"
			printf '%s\n' '# Media roots moved here from the unit by the installer.' '[Service]' >"$media_conf"
			chmod 0644 "$media_conf"
		fi
		grep -Fxq -e "$line" "$media_conf" || printf '%s\n' "$line" >>"$media_conf"
		info "Moved to ${media_conf}: ${line}"
	done
	warn "The unit changed; the previous one is ${old_unit}. If you had edited it, move your"
	warn "changes to a drop-in, which updates leave alone:"
	if [ "$DO_SYSTEM" -eq 1 ]; then
		warn "  sudo systemctl edit ${UNIT_NAME}"
	else
		warn "  systemctl --user edit ${UNIT_NAME}"
	fi
}

refresh_caches() {
	if have update-desktop-database; then
		update-desktop-database "$APP_DIR" >/dev/null 2>&1 || true
	fi
	# gtk-update-icon-cache hard-fails on a theme directory with no index.theme, and a
	# per-user ~/.local/share/icons/hicolor usually has none. It is only needed by GTK
	# apps — Qt/KDE does not read the cache — so skipping it is harmless.
	if have gtk-update-icon-cache && [ -f "${ICON_DIR}/index.theme" ]; then
		gtk-update-icon-cache -qtf "$ICON_DIR" >/dev/null 2>&1 || true
	fi
	# Plasma rebuilds ksycoca on its own, but this makes the entry appear now rather
	# than after the next login. It needs a session bus, so never under --system.
	if [ "$DO_SYSTEM" -eq 0 ]; then
		for kb in kbuildsycoca6 kbuildsycoca5; do
			if have "$kb"; then
				"$kb" >/dev/null 2>&1 || true
				break
			fi
		done
	fi
}

desktop_dir() {
	if have xdg-user-dir; then
		d=$(xdg-user-dir DESKTOP 2>/dev/null || true)
		[ -n "$d" ] && [ "$d" != "$HOME" ] && { printf '%s\n' "$d"; return 0; }
	fi
	[ -d "$HOME/Desktop" ] && { printf '%s\n' "$HOME/Desktop"; return 0; }
	return 1
}

# ---------------------------------------------------------------------------
# Uninstall
# ---------------------------------------------------------------------------

do_uninstall() {
	info "Uninstalling Seanime (prefix: ${PREFIX})"

	if [ -f "$UNIT_DEST" ] && have systemctl; then
		if [ "$DO_SYSTEM" -eq 1 ]; then
			systemctl disable --now "$UNIT_NAME" >/dev/null 2>&1 || true
		else
			systemctl --user disable --now "$UNIT_NAME" >/dev/null 2>&1 || true
		fi
	fi
	rm -f "$UNIT_DEST" "${UNIT_DEST}.old"
	if have systemctl; then
		if [ "$DO_SYSTEM" -eq 1 ]; then
			systemctl daemon-reload >/dev/null 2>&1 || true
		else
			systemctl --user daemon-reload >/dev/null 2>&1 || true
		fi
	fi

	rm -f "$BIN_DEST" "$LAUNCHER_DEST" "$DESKTOP_DEST" "$REMOTE_DESKTOP_DEST" "$PATH_CONF"
	rm -f "${PIXMAP_DIR}/${APP_ID}.png"
	for size in $ICON_SIZES; do
		rm -f "${ICON_DIR}/${size}x${size}/apps/${APP_ID}.png"
	done
	if dd=$(desktop_dir); then
		rm -f "${dd}/${APP_ID}.desktop" "${dd}/${APP_ID}-remote.desktop"
	fi
	if [ "$DO_SYSTEM" -eq 1 ]; then
		# WEB_DEPLOYMENT.md is what older versions of this script installed.
		rm -f "${DOC_DIR}/DEPLOYMENT.md" "${DOC_DIR}/WEB_DEPLOYMENT.md" "${DOC_DIR}/config.example.toml"
		rmdir "$DOC_DIR" 2>/dev/null || true
	fi
	refresh_caches

	info "Removed the binary, launcher, menu entries, icons and service unit."
	info "Kept on purpose:"
	info "  Data directory : ${DATA_DIR}"
	info "  Settings       : ${ENV_FILE}"
	if [ -d "${UNIT_DEST}.d" ]; then info "  Unit drop-ins  : ${UNIT_DEST}.d"; fi
	if [ "$DO_SYSTEM" -eq 1 ] && id -u "$SERVICE_USER" >/dev/null 2>&1; then
		info "  Service user   : ${SERVICE_USER} (it owns files; remove it yourself if you want it gone)"
	fi
}

if [ "$DO_UNINSTALL" -eq 1 ]; then
	do_uninstall
	exit 0
fi

# ---------------------------------------------------------------------------
# Resolve the binary
# ---------------------------------------------------------------------------

if [ "$DO_BUILD" -eq 1 ]; then
	have pnpm || die "pnpm was not found on PATH; cannot --build-first."
	info "Building Seanime (pnpm run build)..."
	(cd "$ROOT_DIR" && pnpm run build) || die "pnpm run build failed."
fi

SOURCE_BINARY=''
if [ "$DO_CLIENT_ONLY" -eq 0 ]; then
	if [ -n "$OPT_BINARY" ]; then
		case "$OPT_BINARY" in
		/*) SOURCE_BINARY=$OPT_BINARY ;;
		*) SOURCE_BINARY="${ROOT_DIR}/${OPT_BINARY}" ;;
		esac
		[ -f "$SOURCE_BINARY" ] || die "Binary not found at --binary: ${SOURCE_BINARY}"
	else
		# In a checkout only dist/ holds build output: a binary in its root is a leftover of
		# unknown age. Only the release archive puts the server next to packaging/.
		if [ -e "${ROOT_DIR}/go.mod" ]; then
			SOURCE_BINARY="${ROOT_DIR}/dist/seanime"
			hint="Build it with 'pnpm run build' or pass --build-first."
		else
			SOURCE_BINARY="${ROOT_DIR}/seanime"
			hint="Unpack the seanime-<version>_Linux_<arch>.tar.gz of the release there."
		fi
		[ -f "$SOURCE_BINARY" ] || die "No Seanime binary found at ${SOURCE_BINARY}. ${hint}"
	fi

	# Cheap guard against pointing at a script, an archive or the wrong file entirely.
	magic=$(od -An -tx1 -N4 "$SOURCE_BINARY" 2>/dev/null | tr -d ' \n')
	[ "$magic" = "7f454c46" ] || die "Not an ELF executable: ${SOURCE_BINARY}"

	found_version=$(binary_version "$SOURCE_BINARY" || true)
	info "Source binary: ${SOURCE_BINARY} (${found_version:-unknown version}, built $(date -r "$SOURCE_BINARY" '+%Y-%m-%d %H:%M'))"
	if [ -z "$found_version" ]; then
		warn "${SOURCE_BINARY} does not report a version; is it built for this machine?"
	elif [ "$found_version" != "$VERSION" ]; then
		[ -n "$OPT_BINARY" ] ||
			die "${SOURCE_BINARY} is version ${found_version}, but these files are for ${VERSION}. ${hint}"
		warn "These files are for ${VERSION}, but the binary is ${found_version}."
		VERSION=$found_version
	fi
fi

[ -d "$TEMPLATE_DIR" ] || die "Installer templates not found at ${TEMPLATE_DIR}; run this script from a Seanime checkout."

# ---------------------------------------------------------------------------
# Service user (system installs only)
# ---------------------------------------------------------------------------

if [ "$DO_SYSTEM" -eq 1 ] && ! id -u "$SERVICE_USER" >/dev/null 2>&1; then
	have useradd || die "useradd not found; create the '${SERVICE_USER}' system user yourself and re-run."
	nologin_shell=/bin/false
	for shell in /usr/sbin/nologin /sbin/nologin /usr/bin/nologin; do
		if [ -x "$shell" ]; then
			nologin_shell=$shell
			break
		fi
	done
	useradd --system --home-dir "$DATA_DIR" --shell "$nologin_shell" \
		--comment "Seanime media server" "$SERVICE_USER"
	info "Created system user: ${SERVICE_USER}"
fi

# ---------------------------------------------------------------------------
# Install
# ---------------------------------------------------------------------------

mkdir -p "$BIN_DIR" "$APP_DIR" "$(dirname "$ENV_FILE")"
# A client-only install runs no server, so it has no state to keep.
if [ "$DO_CLIENT_ONLY" -eq 0 ]; then
	mkdir -p "$DATA_DIR"
fi

if [ "$DO_CLIENT_ONLY" -eq 0 ]; then
	cp -f "$SOURCE_BINARY" "${BIN_DEST}.new"
	mv -f "${BIN_DEST}.new" "$BIN_DEST"
	chmod 0755 "$BIN_DEST"
	size=$(( $(wc -c <"$BIN_DEST") / 1048576 ))
	info "Installed binary: ${BIN_DEST} (${size} MB)"
else
	BIN_DEST=''
fi

render "${TEMPLATE_DIR}/seanime-launch.in" "$LAUNCHER_DEST" 0755
info "Installed launcher: ${LAUNCHER_DEST}"

# Settings file. Never clobbered: a reinstall must not reset a hand-edited URL.
#
# Note what is deliberately NOT in here: SEANIME_SERVER_HOST and SEANIME_SERVER_PORT.
# The server rewrites config.toml whenever either differs from the stored value
# (internal/core/config.go:211), so putting them in a file that both the launcher and
# the systemd unit read would overwrite a hand-edited config on every start. The
# SEANIME_LAUNCH_* names below are read only by the launcher, and only as a fallback
# for the first run, before config.toml exists.
if [ -e "$ENV_FILE" ]; then
	info "Kept existing settings: ${ENV_FILE}"
	if [ "$DO_CLIENT_ONLY" -eq 0 ] && [ -n "$(installed_datadir)" ] && [ "$(installed_datadir)" != "$DATA_DIR" ]; then
		warn "SEANIME_DATA_DIR in ${ENV_FILE} was left as-is; edit it by hand to use ${DATA_DIR}."
	fi
	if [ -n "$REMOTE_URL" ] && ! grep -Fxq -e "SEANIME_REMOTE_URL='${REMOTE_URL}'" \
		-e "SEANIME_REMOTE_URL=${REMOTE_URL}" "$ENV_FILE" 2>/dev/null; then
		warn "SEANIME_REMOTE_URL in ${ENV_FILE} was left as-is; edit it by hand to use ${REMOTE_URL}."
	fi
else
	cat >"$ENV_FILE" <<EOF
# Seanime launcher settings, read by seanime-launch and by the systemd unit.
# Written once at install time; the installer never overwrites this file.

SEANIME_DATA_DIR=${DATA_DIR}

# Where the launcher looks for the web interface before <datadir>/config.toml exists.
# Once it does, config.toml is authoritative and these are ignored — change the
# address there, not here.
SEANIME_LAUNCH_HOST=${HOST}
SEANIME_LAUNCH_PORT=${PORT}

# How long to wait for the server to answer /api/v1/status before giving up. A first
# run builds the database and caches before it starts listening.
SEANIME_LAUNCH_TIMEOUT=90

# Remote server opened by the "Seanime (remote)" menu entry.
SEANIME_REMOTE_URL='${REMOTE_URL}'

# How the web interface is opened. Default: xdg-open. A "%u" is replaced by the URL,
# which is how you get a chromeless app window instead of a browser tab:
# SEANIME_BROWSER_CMD=chromium --app=%u

# Terminal emulator for the "Start in a terminal" action, if detection picks wrong.
# SEANIME_TERMINAL=
EOF
	chmod 0644 "$ENV_FILE"
	info "Wrote settings: ${ENV_FILE}"
fi

# A non-default address has to reach the server through config.toml, for the same
# reason: passing it as a flag or an env var makes the server rewrite that file on
# every launch. Seeding it once, only when there is no config yet, avoids the fight.
if [ "$DO_SYSTEM" -eq 0 ] && [ -n "${OPT_HOST}${OPT_PORT}" ] && [ ! -e "${DATA_DIR}/config.toml" ]; then
	cat >"${DATA_DIR}/config.toml" <<EOF
[server]
host = "${HOST}"
port = ${PORT}
EOF
	chmod 0600 "${DATA_DIR}/config.toml"
	info "Seeded configuration: ${DATA_DIR}/config.toml (${HOST}:${PORT})"
fi

# --- Icons -----------------------------------------------------------------

install_icons() {
	[ -r "$ICON_SOURCE" ] || {
		warn "Icon source not found at ${ICON_SOURCE}; the menu entry will use a generic icon."
		return 0
	}

	converter=''
	if have magick; then
		converter=magick
	elif have convert; then
		converter=convert
	fi

	if [ -z "$converter" ]; then
		# No ImageMagick: hicolor directories are size-specific and the source is
		# 439x439, so it goes to the legacy unsized location instead, which both
		# KDE and GTK still search by icon name.
		mkdir -p "$PIXMAP_DIR"
		cp -f "$ICON_SOURCE" "${PIXMAP_DIR}/${APP_ID}.png"
		chmod 0644 "${PIXMAP_DIR}/${APP_ID}.png"
		info "Installed icon: ${PIXMAP_DIR}/${APP_ID}.png (install ImageMagick for proper hicolor sizes)"
		return 0
	fi

	for size in $ICON_SIZES; do
		dir="${ICON_DIR}/${size}x${size}/apps"
		mkdir -p "$dir"
		"$converter" "$ICON_SOURCE" -resize "${size}x${size}" "${dir}/${APP_ID}.png"
		chmod 0644 "${dir}/${APP_ID}.png"
	done
	sizes_label=$(for s in $ICON_SIZES; do printf '%sx%s,' "$s" "$s"; done)
	info "Installed icons: ${ICON_DIR}/{${sizes_label%,}}/apps/${APP_ID}.png"
}
install_icons

# --- Desktop entries -------------------------------------------------------

if [ "$DO_MENU_ENTRY" -eq 1 ] && [ "$DO_CLIENT_ONLY" -eq 0 ]; then
	render "${TEMPLATE_DIR}/seanime.desktop.in" "$DESKTOP_DEST" 0644
	info "Installed menu entry: ${DESKTOP_DEST}"
fi

if [ -n "$REMOTE_URL" ]; then
	render "${TEMPLATE_DIR}/seanime-remote.desktop.in" "$REMOTE_DESKTOP_DEST" 0644
	info "Installed remote entry: ${REMOTE_DESKTOP_DEST} -> ${REMOTE_URL}"
fi

if [ -n "${XDG_DATA_HOME:-}" ] && [ "$DO_SYSTEM" -eq 0 ] && [ "${XDG_DATA_HOME}" != "$SHARE_DIR" ]; then
	warn "XDG_DATA_HOME is ${XDG_DATA_HOME} but the entry went to ${SHARE_DIR}."
	warn "Re-run with --prefix \"\$(dirname \"\$XDG_DATA_HOME\")\" if it does not appear in your menu."
fi

refresh_caches

# --- Desktop icon ----------------------------------------------------------

if [ "$DO_DESKTOP_ICON" -eq 1 ]; then
	if dd=$(desktop_dir); then
		src=$DESKTOP_DEST
		[ -f "$src" ] || src=$REMOTE_DESKTOP_DEST
		if [ -f "$src" ]; then
			cp -f "$src" "${dd}/$(basename "$src")"
			# Plasma refuses to run a non-executable .desktop dropped on the desktop
			# and shows an "untrusted" prompt; the exec bit is what clears it.
			chmod 0755 "${dd}/$(basename "$src")"
			info "Created desktop icon: ${dd}/$(basename "$src")"
		fi
	else
		warn "No desktop directory found; skipping --desktop-icon."
	fi
fi

# --- PATH ------------------------------------------------------------------

if [ "$DO_PATH" -eq 1 ]; then
	case ":${PATH}:" in
	*":${BIN_DIR}:"*)
		info "Already on PATH: ${BIN_DIR}"
		;;
	*)
		mkdir -p "$(dirname "$PATH_CONF")"
		printf '%s\n' "PATH=${BIN_DIR}:\${PATH}" >"$PATH_CONF"
		info "Wrote ${PATH_CONF}"
		warn "environment.d applies to the graphical session and systemd user services at"
		warn "your next login — not to this shell. For now: export PATH=\"${BIN_DIR}:\$PATH\""
		;;
	esac
fi

# --- System-only setup (must precede starting the service) -----------------

if [ "$DO_SYSTEM" -eq 1 ]; then
	mkdir -p "$DOC_DIR"
	# deploy/README.md gets a name that says what it is once it sits outside deploy/. The
	# unit and the seeded config cite it.
	for doc in README.md:DEPLOYMENT.md config.example.toml:config.example.toml; do
		src="${ROOT_DIR}/deploy/${doc%%:*}"
		if [ -r "$src" ]; then cp -f "$src" "${DOC_DIR}/${doc#*:}"; fi
	done
	rm -f "${DOC_DIR}/WEB_DEPLOYMENT.md" # its name in older versions of this script

	config_dest="${DATA_DIR}/config.toml"
	if [ -e "$config_dest" ]; then
		info "Kept existing configuration: ${config_dest}"
	else
		render "${TEMPLATE_DIR}/server-config.toml.in" "$config_dest" 0640
		info "Seeded configuration: ${config_dest} (capabilities = [], loopback only)"
	fi
	chown -R "${SERVICE_USER}:${SERVICE_USER}" "$DATA_DIR"
	# The settings file stays root's: seanime-launch sources it as shell, for whoever runs
	# it, so the service account must not be able to write to it. systemd reads it as root.
	chown root:root "$ENV_FILE"
	# 0700, owned by the service user — the "restrict data-dir permissions" item in
	# DEPLOYMENT.md. It holds the database, sessions, logs and extensions.
	chmod 0700 "$DATA_DIR"
fi

# --- systemd ---------------------------------------------------------------

if [ "$DO_SYSTEMD" -eq 1 ]; then
	if [ "$DO_CLIENT_ONLY" -eq 1 ]; then
		warn "--client-only installs no server; skipping the systemd unit."
	elif ! have systemctl; then
		warn "systemctl not found; skipping the systemd unit."
	else
		mkdir -p "$UNIT_DIR"
		install_unit
		if [ "$DO_SYSTEM" -eq 1 ]; then
			# restart, not enable --now: that leaves a running service on the old binary.
			systemctl daemon-reload
			systemctl enable "$UNIT_NAME"
			systemctl restart "$UNIT_NAME"
			info "Enabled and started ${UNIT_NAME}"
		else
			systemctl --user daemon-reload
			systemctl --user enable "$UNIT_NAME"
			systemctl --user restart "$UNIT_NAME"
			info "Enabled and started ${UNIT_NAME} (user)"
			info "For it to run when you are not logged in: loginctl enable-linger \"\$USER\""
		fi
	fi
elif [ "$DO_CLIENT_ONLY" -eq 0 ] && [ -f "$UNIT_DEST" ] && have systemctl; then
	# Updating without repeating --systemd: move an already running service to the new binary.
	systemctl --user try-restart "$UNIT_NAME" ||
		warn "Could not restart ${UNIT_NAME}; it still runs the previous version."
fi

# --- Runtime dependency check ----------------------------------------------

have ffmpeg || warn "ffmpeg was not found on PATH. On-the-fly transcoding needs it (package: ffmpeg)."

# ---------------------------------------------------------------------------
# Summary
# ---------------------------------------------------------------------------

info "Seanime ${VERSION} installed."
if [ -n "$BIN_DEST" ]; then info "  Binary    : ${BIN_DEST}"; fi
info "  Launcher  : ${LAUNCHER_DEST}"
info "  Data dir  : ${DATA_DIR}"
info "  Settings  : ${ENV_FILE}"
if [ -n "$REMOTE_URL" ]; then info "  Remote    : ${REMOTE_URL}"; fi

if [ "$DO_SYSTEM" -eq 1 ]; then
	info "Manage it with: systemctl status ${UNIT_NAME}"
	info "Before exposing it beyond this host, read ${DOC_DIR}/DEPLOYMENT.md."
	info "Grant a media root to the unit: systemctl edit ${UNIT_NAME}, then [Service] and ReadWritePaths=/your/media."
elif [ "$DO_CLIENT_ONLY" -eq 1 ]; then
	info "Launch \"Seanime (remote)\" from the application menu."
else
	info "Launch Seanime from the application menu, or run: ${LAUNCHER_DEST}"
	info "To watch the logs live, use the entry's \"Start in a terminal\" action."
fi
