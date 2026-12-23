#!/usr/bin/env bash
# Write DIR/PKGBUILD, the seanime-bin package for the release archives in DIR.
#
#   packaging/release/pkgbuild.sh VERSION DIR

set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
version=${1:?usage: pkgbuild.sh VERSION DIR}
dir=${2:?usage: pkgbuild.sh VERSION DIR}

sum() {
	local line
	line=$(sha256sum -- "$dir/seanime-${version}_Linux_$1.tar.gz")
	printf '%s' "${line%% *}"
}

install=$(sum install) x86_64=$(sum x86_64) arm64=$(sum arm64)
# The body also holds @VERSION@, as a template placeholder of its own.
sed -e "s/^_version=@VERSION@$/_version=$version/" \
	-e "s/@SHA256_INSTALL@/$install/" \
	-e "s/@SHA256_X86_64@/$x86_64/" \
	-e "s/@SHA256_ARM64@/$arm64/" \
	"$ROOT/packaging/arch-bin/PKGBUILD.in" >"$dir/PKGBUILD"
