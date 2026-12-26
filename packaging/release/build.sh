#!/usr/bin/env bash
# Build the release archives. The release workflow runs this; so does a local dry run.
#
#   pnpm run build:web && pnpm run build:embed        # the UI to embed, once
#   packaging/release/build.sh [--version V] [--outdir DIR] TARGET...
#
# TARGET is linux-amd64, linux-arm64, darwin-amd64, darwin-arm64, windows-amd64, or
# linux-install: packaging/linux/install.sh with the files it needs, for people (and the
# Arch seanime-bin package) who have a released binary but no checkout.
# --version defaults to the one in internal/constants/constants.go; CI passes the tag.
#
# For each target this writes to DIR (default dist/release):
#   seanime-<V>_<OS>_<arch>.tar.gz|zip   the archive the self-updater and users download
#   seanime-<V>_Linux_install.tar.gz     for linux-install
#   bin/<target>/seanime[.exe]           the same binary, for the AppImage and the installer
#
# Version and commit time are linked in, paths are trimmed, and archive metadata is fixed,
# so the same commit, Go toolchain and web/ content give the same bytes.
#
# All targets are the system-tray variant; on Linux it runs without a tray (or a D-Bus
# session) just as well. Windows needs cgo and g++-mingw-w64-x86-64: without cgo the
# torrent client silently switches to other uTP and piece-storage implementations.

set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
CONSTANTS=seanime/internal/constants

die() {
	printf 'release/build.sh: %s\n' "$*" >&2
	exit 1
}

version='' outdir=$ROOT/dist/release targets=()
while [[ $# -gt 0 ]]; do
	case $1 in
	--version) version=${2:?--version needs a value}; shift 2 ;;
	--outdir) outdir=${2:?--outdir needs a value}; shift 2 ;;
	-h | --help) sed -n '2,/^$/s/^# \{0,1\}//p' "$0"; exit 0 ;;
	-*) die "unknown option: $1" ;;
	*) targets+=("$1"); shift ;;
	esac
done
[[ ${#targets[@]} -gt 0 ]] || die "no target given (see --help)"

if [[ -z $version ]]; then
	version=$(sed -n 's/^[[:space:]]*Version[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' \
		"$ROOT/internal/constants/constants.go" | head -n 1)
fi
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || die "not a version: '$version'"
[[ -f $ROOT/web/index.html || ${targets[*]} == linux-install ]] || die "web/ has no UI to embed: run pnpm run build:web && pnpm run build:embed"

epoch=${SOURCE_DATE_EPOCH:-$(git -C "$ROOT" log -1 --format=%ct)}
build_time=$(date -u -d "@$epoch" +%Y-%m-%dT%H:%M:%SZ)
mkdir -p "$outdir"
outdir=$(cd -- "$outdir" && pwd)

# tar_gz DEST DIR FILE...: an archive of files in DIR with fixed metadata.
tar_gz() {
	local dest=$1 dir=$2
	shift 2
	tar -C "$dir" --sort=name --mtime="@$epoch" --owner=0 --group=0 --numeric-owner \
		--mode='u=rwX,go=rX' -cf - "$@" | gzip -9n >"$dest"
}

# The files keep their paths, so install.sh finds them the way it does in a checkout, and
# finds the server when a Linux archive is extracted into the same directory.
linux_install() {
	local dest=$1 stage
	local files=(
		LICENSE
		deploy/README.md
		deploy/config.example.toml
		internal/constants/constants.go
		internal/icon/logo.png
		packaging/linux/README.md
		packaging/linux/install.sh
		packaging/linux/seanime-launch.in
		packaging/linux/seanime-remote.desktop.in
		packaging/linux/seanime.desktop.in
		packaging/linux/seanime.system.service.in
		packaging/linux/seanime.user.service.in
		packaging/linux/server-config.toml.in
	)
	stage=$(mktemp -d)
	(cd "$ROOT" && cp --parents -- "${files[@]}" "$stage/")
	# install.sh reads the version from here.
	sed -i 's/^\([[:space:]]*Version[[:space:]]*=[[:space:]]*\)"[^"]*"/\1"'"$version"'"/' \
		"$stage/internal/constants/constants.go"
	tar_gz "$dest" "$stage" "${files[@]}"
	rm -rf "$stage"
}

# archive BINARY DEST: a tar.gz or zip holding only the binary, with fixed metadata.
archive() {
	local binary=$1 dest=$2
	rm -f "$dest"
	case $dest in
	*.tar.gz)
		tar_gz "$dest" "$(dirname "$binary")" "$(basename "$binary")"
		;;
	*.zip)
		python3 - "$binary" "$dest" "$epoch" <<-'PY'
			import os, sys, time, zipfile
			binary, dest, epoch = sys.argv[1:]
			info = zipfile.ZipInfo(os.path.basename(binary), time.gmtime(int(epoch))[:6])
			info.create_system = 3
			info.external_attr = 0o100755 << 16
			info.compress_type = zipfile.ZIP_DEFLATED
			with open(binary, "rb") as f, zipfile.ZipFile(dest, "w") as z:
			    z.writestr(info, f.read(), compresslevel=9)
		PY
		;;
	esac
}

for target in "${targets[@]}"; do
	if [[ $target == linux-install ]]; then
		linux_install "$outdir/seanime-${version}_Linux_install.tar.gz"
		printf '%s\n' "$outdir/seanime-${version}_Linux_install.tar.gz"
		continue
	fi

	ldflags="-s -w -X $CONSTANTS.Version=$version -X $CONSTANTS.BuildTime=$build_time"
	binary=$outdir/bin/$target/seanime
	case $target in
	linux-amd64) asset=Linux_x86_64.tar.gz ;;
	linux-arm64) asset=Linux_arm64.tar.gz ;;
	darwin-amd64) asset=MacOS_x86_64.tar.gz ;;
	darwin-arm64) asset=MacOS_arm64.tar.gz ;;
	windows-amd64)
		asset=Windows_x86_64.zip
		binary+=.exe
		ldflags+=" -H=windowsgui -extldflags '-static'"
		;;
	*) die "unknown target: $target" ;;
	esac

	printf '==> %s %s\n' "$version" "$target" >&2
	(
		cd "$ROOT"
		export GOOS=${target%-*} GOARCH=${target#*-} CGO_ENABLED=0
		if [[ $GOOS == windows ]]; then
			export CGO_ENABLED=1 CC=${CC:-x86_64-w64-mingw32-gcc} CXX=${CXX:-x86_64-w64-mingw32-g++}
			for tool in "$CC" "$CXX"; do
				command -v "$tool" >/dev/null || die "$tool not found (Debian/Ubuntu: g++-mingw-w64-x86-64)"
			done
		fi
		go build -trimpath -ldflags "$ldflags" -o "$binary" .
	)
	# -X on a name that does not exist (or is a constant) is not an error, so check.
	grep -aqF -- "$version" "$binary" || die "$binary does not contain version $version"

	archive "$binary" "$outdir/seanime-${version}_$asset"
	printf '%s\n' "$outdir/seanime-${version}_$asset"
done
