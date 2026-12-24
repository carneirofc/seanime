#!/usr/bin/env bash
# Check that DIR holds exactly the assets of a release, then write DIR/SHA256SUMS over them.
#
#   packaging/release/checksums.sh VERSION DIR
#
# The self-updater looks the archives up by name (GetReleaseName in internal/updater/check.go),
# so a missing or renamed one must stop the release.

set -euo pipefail

version=${1:?usage: checksums.sh VERSION DIR}
dir=${2:?usage: checksums.sh VERSION DIR}

expected=(
	PKGBUILD
	"seanime-${version}.spdx.json"
	"seanime-${version}_Linux_arm64.AppImage"
	"seanime-${version}_Linux_arm64.tar.gz"
	"seanime-${version}_Linux_install.tar.gz"
	"seanime-${version}_Linux_x86_64.AppImage"
	"seanime-${version}_Linux_x86_64.tar.gz"
	"seanime-${version}_MacOS_arm64.tar.gz"
	"seanime-${version}_MacOS_x86_64.tar.gz"
	"seanime-${version}_Windows_x86_64.zip"
	"seanime-setup-${version}.exe"
)

cd -- "$dir"
rm -f SHA256SUMS
if ! diff -u <(printf '%s\n' "${expected[@]}" | LC_ALL=C sort) <(find . -mindepth 1 -printf '%P\n' | LC_ALL=C sort) >&2; then
	printf 'checksums.sh: the assets differ from the expected list (- expected, + found)\n' >&2
	exit 1
fi
sha256sum -- "${expected[@]}" >SHA256SUMS
cat SHA256SUMS
