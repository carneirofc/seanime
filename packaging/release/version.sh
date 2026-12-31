#!/usr/bin/env bash
# The version: internal/constants/constants.go defines it, CHANGELOG.md and the tag follow.
#
#   packaging/release/version.sh                    print it
#   packaging/release/version.sh check [TAG]        fail when constants.go, CHANGELOG.md and TAG
#                                                   disagree (CI runs this)
#   packaging/release/version.sh set VERSION        prepare a release: 4.1.0, or 4.1.0-rc.1 for
#                                                   a release candidate
#   packaging/release/version.sh upstream VERSION   record a finished upstream sync
#
# `set` writes constants.go. For a release it also turns "## Unreleased" in CHANGELOG.md into
# "## vVERSION"; a candidate leaves it alone, because the final release still needs it.
# When to raise which number: docs/DISTRIBUTION.md, "Versioning".

set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
CONSTANTS=$ROOT/internal/constants/constants.go
CHANGELOG=$ROOT/CHANGELOG.md
number='(0|[1-9][0-9]*)'
upstream_form="^$number\.$number\.$number$"
# Lower majors are upstream's and those of the X.Y.Z-fork.N releases.
form="^([4-9]|[1-9][0-9]+)\.$number\.$number(-rc\.[1-9][0-9]*)?$"

die() {
	printf 'version.sh: %s\n' "$*" >&2
	exit 1
}

# constant NAME: its value in constants.go.
constant() {
	sed -n "s/^[[:space:]]*$1[[:space:]]*=[[:space:]]*\"\([^\"]*\)\".*/\1/p" "$CONSTANTS" | head -n 1
}

write_constant() {
	sed -i "s/^\([[:space:]]*$1[[:space:]]*=[[:space:]]*\)\"[^\"]*\"/\1\"$2\"/" "$CONSTANTS"
}

# newer A B: whether A comes after B. sort -V puts "~" before the end of a version, which is
# where a pre-release belongs.
newer() {
	local a=${1/-/\~} b=${2/-/\~}
	[[ $a != "$b" && $(printf '%s\n' "$a" "$b" | LC_ALL=C sort -V | tail -n 1) == "$a" ]]
}

# The newest version that has a section in CHANGELOG.md.
newest_released() {
	sed -n 's/^## v\([^[:space:]]*\).*/\1/p' "$CHANGELOG" | head -n 1
}

# section TITLE: whether CHANGELOG.md has text under "## TITLE".
section() {
	awk -v title="## $1" '
		/^## / { found = ($0 == title || index($0, title " ") == 1); next }
		found && NF { text = 1 }
		END { exit !text }
	' "$CHANGELOG"
}

check() {
	local tag=$1 version upstream released
	version=$(constant Version)
	upstream=$(constant UpstreamVersion)
	released=$(newest_released)
	[[ $version =~ $form ]] ||
		die "Version in constants.go is '$version', not X.Y.Z or X.Y.Z-rc.N with X from 4 on"
	[[ $upstream =~ $upstream_form ]] || die "UpstreamVersion in constants.go is '$upstream', not X.Y.Z"
	[[ -z $tag || $tag == "v$version" ]] || die "the tag is $tag, but constants.go says $version"

	if [[ $version == "$released" ]]; then
		section "v$version" || die "CHANGELOG.md says nothing under \"## v$version\""
		return
	fi
	newer "$version" "$released" ||
		die "constants.go says $version, but CHANGELOG.md already has a section for $released"
	[[ -z $tag || $version == *-rc.* ]] ||
		die "CHANGELOG.md has no \"## v$version\"; prepare the release with: version.sh set $version"
	section Unreleased ||
		die "$version is not released, and CHANGELOG.md has nothing under \"## Unreleased\""
}

set_version() {
	local version=$1 current released
	current=$(constant Version)
	released=$(newest_released)
	[[ $version =~ $form ]] || die "'$version' is not X.Y.Z or X.Y.Z-rc.N with X from 4 on"
	newer "$version" "$released" || die "$version does not come after $released, the newest in CHANGELOG.md"
	! newer "$current" "$version" || die "$version comes before $current, the version in constants.go"
	section Unreleased || die "CHANGELOG.md has nothing under \"## Unreleased\""
	write_constant Version "$version"
	[[ $version == *-rc.* ]] || sed -i "s/^## Unreleased[[:space:]]*$/## v$version/" "$CHANGELOG"
	check ''
}

case ${1:-} in
'') constant Version ;;
check) check "${2:-}" ;;
set) set_version "${2:?usage: version.sh set VERSION}" ;;
upstream)
	[[ ${2:-} =~ $upstream_form ]] || die "usage: version.sh upstream X.Y.Z"
	write_constant UpstreamVersion "$2"
	;;
-h | --help) sed -n '2,/^$/s/^# \{0,1\}//p' "$0" ;;
*) die "unknown command: $1 (see --help)" ;;
esac
