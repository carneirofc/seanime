#!/usr/bin/env bash
# Tests install.sh in a throwaway home directory. Needs Go, to build stand-ins for the server.
#
# systemctl is a stub that only records its arguments: the real one would reach the user's
# own service manager through XDG_RUNTIME_DIR, whatever HOME says.

set -euo pipefail

repo=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failed=0
version=$(sed -n 's/^[[:space:]]*Version[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' \
	"$repo/internal/constants/constants.go" | head -n 1)

mkdir -p "$work/server" "$work/stubs"
cat >"$work/server/main.go" <<'GO'
package main

import "fmt"

var version string

func main() { fmt.Printf("| Seanime | %s | Saisei based on upstream 3.10.5\n", version) }
GO
# server VERSION DEST: an executable that prints the same header as the server.
server() {
	mkdir -p "$(dirname "$2")"
	(cd "$work/server" && CGO_ENABLED=0 GO111MODULE=off go build -ldflags "-X main.version=$1" -o "$2" main.go)
}
server "$version" "$work/new"
server 3.10.2-fork.2 "$work/old"

cat >"$work/stubs/systemctl" <<'SH'
#!/bin/sh
echo "$*" >>"$SYSTEMCTL_LOG"
SH
for name in update-desktop-database gtk-update-icon-cache kbuildsycoca6 kbuildsycoca5; do
	printf '#!/bin/sh\nexit 0\n' >"$work/stubs/$name"
done
cat >"$work/stubs/magick" <<'SH'
#!/bin/sh
cp "$1" "$4" # magick SOURCE -resize SIZE DEST
SH
chmod +x "$work"/stubs/*

# tree checkout|release: a fresh copy of what install.sh reads, in $tree, and an empty $home.
tree() {
	tree=$work/tree home=$work/home
	rm -rf "$tree" "$home"
	mkdir -p "$tree/internal/constants" "$tree/internal/icon" "$tree/packaging" "$home"
	cp -R "$repo/packaging/linux" "$tree/packaging/"
	cp "$repo/internal/constants/constants.go" "$tree/internal/constants/"
	cp "$repo/internal/icon/logo.png" "$tree/internal/icon/"
	[[ $1 == release ]] || cp "$repo/go.mod" "$tree/"
}

run() {
	env -i PATH="$work/stubs:$PATH" HOME="$home" XDG_RUNTIME_DIR="$work" SYSTEMCTL_LOG="$work/systemctl.log" \
		sh "$tree/packaging/linux/install.sh" "$@" 2>&1
}

passes() {
	output=$(run "$@") || { printf 'FAIL (%s): install.sh %s:\n%s\n' "$name" "$*" "$output"; failed=1; }
}

# fails TEXT ARG...: the installer stops, says TEXT and installs nothing.
fails() {
	local text=$1
	shift
	if output=$(run "$@") || [[ $output != *"$text"* || -e $home/.local/bin/seanime ]]; then
		printf 'FAIL (%s): install.sh %s: expected "%s", got:\n%s\n' "$name" "$*" "$text" "$output"
		failed=1
	fi
}

says() { [[ $output == *"$1"* ]] || { printf 'FAIL (%s): no "%s" in:\n%s\n' "$name" "$1" "$output"; failed=1; }; }
installed() { cmp -s "$1" "$home/.local/bin/seanime" || { printf 'FAIL (%s): another binary is installed\n' "$name"; failed=1; }; }
# has FILE TEXT
has() { grep -Fq -- "$2" "$1" || { printf 'FAIL (%s): no "%s" in %s\n' "$name" "$2" "$1"; failed=1; }; }

name='a binary in the root of a checkout is not used'
tree checkout
cp "$work/old" "$tree/seanime"
fails "No Seanime binary found"
cp "$work/new" "$tree/seanime"
fails "No Seanime binary found"

name='a build of another version is not used'
tree checkout
mkdir "$tree/dist" && cp "$work/old" "$tree/dist/seanime"
fails "is version 3.10.2-fork.2, but these files are for $version"

name='a current build is used'
cp "$work/new" "$tree/dist/seanime"
passes
installed "$work/new"
says "Seanime $version installed"

name='an explicit binary may have another version, and the installer says which'
tree checkout
passes --binary "$work/old"
installed "$work/old"
says 'Seanime 3.10.2-fork.2 installed'

name='release archives are installed from where they were unpacked'
tree release
fails "No Seanime binary found"
cp "$work/old" "$tree/seanime"
fails "is version 3.10.2-fork.2"
cp "$work/new" "$tree/seanime"
passes
installed "$work/new"

name='an upgrade keeps the settings'
tree release
data=$home/library/seanime-data
passes --binary "$work/old" --datadir "$data" --port 4321 --systemd
printf 'edited = true\n' >>"$data/config.toml"
printf 'database' >"$data/seanime.db"
printf 'SEANIME_BROWSER_CMD=firefox\n' >>"$home/.config/seanime/launcher.env"
before=$(cat "$data/config.toml" "$data/seanime.db" "$home/.config/seanime/launcher.env")
cp "$work/new" "$tree/seanime"
passes --systemd
installed "$work/new"
[[ $before == "$(cat "$data/config.toml" "$data/seanime.db" "$home/.config/seanime/launcher.env")" ]] ||
	{ printf 'FAIL (%s): settings changed\n' "$name"; failed=1; }
has "$home/.config/systemd/user/seanime.service" "--datadir $data"
has "$home/.local/bin/seanime-launch" "$data"
has "$home/.local/share/applications/seanime.desktop" "xdg-open $data"
[[ ! -e $home/.config/Seanime ]] || { printf 'FAIL (%s): created a second data directory\n' "$name"; failed=1; }

name='another --datadir does not silently split launcher and service'
passes --datadir "$home/elsewhere"
says "SEANIME_DATA_DIR in $home/.config/seanime/launcher.env was left as-is"

name='edits to the unit survive an upgrade'
unit=$home/.config/systemd/user/seanime.service
printf '[Service]\nReadWritePaths=%s\nReadWritePaths=/srv/media\nNice=5\n' "$data" >"$unit"
passes --systemd
has "$unit.d/media.conf" 'ReadWritePaths=/srv/media'
has "$unit.old" 'Nice=5'
says "$unit.old"
passes --systemd
[[ $(grep -c '^ReadWritePaths=/srv/media$' "$unit.d/media.conf") == 1 ]] ||
	{ printf 'FAIL (%s): media path repeated\n' "$name"; failed=1; }
has "$unit.old" 'Nice=5'

name='uninstalling keeps the data'
passes --uninstall
[[ -e $data/seanime.db && ! -e $home/.local/bin/seanime && ! -e $unit ]] ||
	{ printf 'FAIL (%s)\n' "$name"; failed=1; }

[[ $failed == 0 ]] && echo 'install.sh: all tests passed'
exit "$failed"
