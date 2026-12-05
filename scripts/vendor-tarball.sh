#!/bin/sh
# Write build/asciidraw_VERSION_vendor.tar.gz: every Go module asciidraw
# needs, as a vendor/ folder. Debian, Fedora and nixpkgs build offline; with
# this next to the source tarball they need no network.
#
#   scripts/vendor-tarball.sh 0.5.0
#
# The same commit gives the same bytes: sorted names, owner root, and every
# file dated to the commit.
set -eu

[ $# -eq 1 ] || { echo "usage: vendor-tarball.sh VERSION" >&2; exit 2; }
cd "$(dirname "$0")/.."
out="build/asciidraw_$1_vendor.tar.gz"
mkdir -p build
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

go mod vendor -o "$tmp/vendor"
stamp=$(git log -1 --format=%cd --date=format:%Y%m%d%H%M.%S)
find "$tmp/vendor" -exec touch -h -t "$stamp" {} +
(cd "$tmp" && find vendor -print | LC_ALL=C sort >list)

if tar --version 2>/dev/null | grep -q GNU; then
	owner="--owner=0 --group=0 --numeric-owner"
else # bsdtar, as on macOS; COPYFILE_DISABLE keeps out the ._ files
	owner="--uid 0 --gid 0 --uname root --gname root"
	export COPYFILE_DISABLE=1
fi
# shellcheck disable=SC2086 # owner is a list of flags
(cd "$tmp" && tar $owner --no-recursion -cf - -T list) | gzip -9n >"$out"
echo "Wrote $out"
