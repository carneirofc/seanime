#!/usr/bin/env bash
# Print the release notes for a version: its CHANGELOG.md section and how to verify the
# downloads.
#
#   packaging/release/notes.sh VERSION
#
# Uses "## v<VERSION>", or "## Unreleased" (with a warning) when that section is missing.

set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
version=${1:?usage: notes.sh VERSION}
version=${version#v}

section() {
	awk -v title="## $1" '
		/^## / { if (found) exit; found = ($0 == title || index($0, title " ") == 1); next }
		found
	' "$ROOT/CHANGELOG.md"
}

notes=$(section "v$version")
if [[ -z ${notes//[[:space:]]/} ]]; then
	printf '::warning::CHANGELOG.md has no "## v%s" section; using "## Unreleased".\n' "$version" >&2
	notes=$(section Unreleased)
fi

notes="${notes#"${notes%%[![:space:]]*}"}" # leading blank lines

# GitHub rejects bodies over 125,000 characters.
if [[ ${#notes} -gt 120000 ]]; then
	notes="${notes:0:120000}

…truncated, see CHANGELOG.md."
fi

cat <<NOTES
## What's new?

$notes

## Install and verify

See [docs/INSTALL.md](https://github.com/carneirofc/seanime/blob/v$version/docs/INSTALL.md). Container image: \`ghcr.io/carneirofc/seanime:$version\`.

\`\`\`sh
sha256sum -c --ignore-missing SHA256SUMS
gh attestation verify <file> --repo carneirofc/seanime
\`\`\`

---
[Open an issue](https://github.com/carneirofc/seanime/issues/new/choose)
NOTES
