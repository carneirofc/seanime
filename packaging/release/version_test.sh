#!/usr/bin/env bash
# Tests version.sh on a throwaway copy of the files it reads.

set -euo pipefail

here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/packaging/release" "$work/internal/constants"
cp "$here/version.sh" "$work/packaging/release/"
failed=0

# tree VERSION SECTION...: constants.go with VERSION, and a changelog with these sections.
tree() {
	printf 'var (\n\tVersion   = "%s"\n)\nconst (\n\tUpstreamVersion = "3.10.5"\n\tVersionName = "Saisei"\n)\n' \
		"$1" >"$work/internal/constants/constants.go"
	shift
	{ printf '# Changelog\n'; [[ $# -eq 0 ]] || printf '\n## %s\n\n- entry\n' "$@"; } >"$work/CHANGELOG.md"
}

version() { "$work/packaging/release/version.sh" "$@" 2>&1; }

passes() {
	local output
	output=$(version "$@") || { printf 'FAIL: version.sh %s: %s\n' "$*" "$output"; failed=1; }
}

# fails TEXT ARG...: the command fails and says TEXT.
fails() {
	local text=$1 output
	shift
	if output=$(version "$@") || [[ $output != *"$text"* ]]; then
		printf 'FAIL: version.sh %s: expected "%s", got: %s\n' "$*" "$text" "$output"
		failed=1
	fi
}

is() { [[ $1 == "$2" ]] || { printf 'FAIL: expected "%s", got "%s"\n' "$2" "$1"; failed=1; }; }
sections() { sed -n 's/^## //p' "$work/CHANGELOG.md" | paste -sd ' '; }

# Before the first release, and the release itself.
tree 4.0.0 Unreleased v3.10.2-fork.2
is "$(version)" 4.0.0
passes check
fails 'prepare the release' check v4.0.0
passes set 4.0.0
is "$(sections)" 'v4.0.0 v3.10.2-fork.2'
passes check v4.0.0
fails 'the tag is v4.0.1' check v4.0.1
fails 'the tag is v3.10.6' check v3.10.6
fails 'nothing under "## Unreleased"' set 4.0.1

# Work after a release, a candidate, then the final release.
tree 4.0.9 Unreleased v4.0.9 v3.10.5
passes check
fails 'does not come after' set 4.0.9
fails 'does not come after' set 4.0.8
passes set 4.0.10-rc.9
passes set 4.0.10-rc.10
fails 'comes before' set 4.0.10-rc.9
is "$(sections)" 'Unreleased v4.0.9 v3.10.5'
passes check v4.0.10-rc.10
passes set 4.0.10
is "$(sections)" 'v4.0.10 v4.0.9 v3.10.5'
passes check v4.0.10

# Forms that are not ours.
tree 4.0.0 Unreleased v3.10.2-fork.2
for bad in 3.11.0 4.0 4.0.0-fork.1 4.0.0-rc.0 4.0.0-beta.1 04.0.0 v4.0.0; do
	fails 'is not X.Y.Z' set "$bad"
done
is "$(version)" 4.0.0

# Files that disagree.
tree 4.0.0 Unreleased v4.1.0
fails 'already has a section for 4.1.0' check
tree 4.1.0-rc.1 v4.1.0
fails 'already has a section for 4.1.0' check
tree 4.1.0 v4.0.0
fails 'nothing under "## Unreleased"' check
tree 3.10.2-fork.2 Unreleased v3.10.2
fails 'not X.Y.Z' check

tree 4.0.0 Unreleased v3.10.2-fork.2
passes upstream 3.11.0
is "$(sed -n 's/.*UpstreamVersion = //p' "$work/internal/constants/constants.go")" '"3.11.0"'
is "$(version)" 4.0.0
fails 'usage' upstream 3.11.0-rc.1

[[ $failed == 0 ]] && echo 'version.sh: all tests passed'
exit "$failed"
