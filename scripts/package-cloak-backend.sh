#!/usr/bin/env bash
# Build the Arch package of the stealth gateway from
# packaging/arch/seanime-cloak-backend/PKGBUILD and print its path. It clones the private
# seanime-extensions repository, with the GitHub CLI's login when there is one. The server
# does not need this package (scripts/package.sh).
#
#   scripts/package-cloak-backend.sh          build (an unchanged commit is not built again)
#   scripts/package-cloak-backend.sh -si      also install missing dependencies, then it
#   scripts/package-cloak-backend.sh --deps   its dependencies of every kind, one per line
#   ARCH_BUILD_DIR=DIR                        where makepkg works
source "$(dirname -- "${BASH_SOURCE[0]}")/lib.sh"
help_option "$@"
ARCH_RECIPE=$ROOT/packaging/arch/seanime-cloak-backend
if [[ ${1:-} == --deps ]]; then
  pkgbuild_packages
  exit 0
fi

# package_arch copies all of packaging/arch and runs makepkg at its top; this recipe is one
# directory further down.
makepkg() { (cd "${ARCH_RECIPE##*/}" && command makepkg "$@"); }
# Empty: the recipe has a source of its own, not this checkout.
PKG_SOURCE='' package_arch "$@"
