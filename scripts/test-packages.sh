#!/bin/sh
# Install each Linux package from dist/ in a fresh container, and check it:
# the version, the man page, a real export, and a clean uninstall.
#
#   scripts/test-packages.sh            every package, after make release or make snapshot
#   scripts/test-packages.sh deb apk    just these kinds
#
# Needs Docker. On an arm64 Mac, amd64 runs under emulation, so it is slower.
set -eu

cd "$(dirname "$0")/.."
version=$(sed -n 's/.*"version":"\([^"]*\)".*/\1/p' dist/metadata.json)
[ -n "$version" ] || { echo "✗ No dist/metadata.json. Run make snapshot or make release first."; exit 1; }
kinds=${*:-deb rpm apk arch}

# run image platform pattern install list remove
#
# The pattern finds the package by its machine, so the version in its name,
# which each format spells its own way (0.6.1~next, 0.6.1_next), never has
# to be guessed. A missing package fails here: Docker would otherwise turn
# the missing path into an empty folder and mount that.
#
# The man page is checked in the package's file list, not on disk: slim
# images (Debian, Ubuntu, Arch) are set up to skip man pages on install.
run() {
	set -- "$1" "$2" "$(cd dist && ls $3 2>/dev/null | head -1)" "$4" "$5" "$6"
	[ -n "$3" ] || { echo "no package in dist/ for this; was it built?"; return 1; }
	echo "$3 on $1 ($2)"
	docker run --rm --platform "$2" \
		-v "$PWD/dist/$3:/pkg/$3:ro" -v "$PWD/examples/boxes.adraw:/drawing.adraw:ro" \
		"$1" sh -c "
set -e
$4 /pkg/$3 >/dev/null 2>&1
v=\$(asciidraw --version)
case \"\$v\" in *$version*) ;; *) echo \"  ✗ version: \$v\"; exit 1 ;; esac
$5 | grep -q /usr/share/man/man1/asciidraw.1.gz || { echo '  ✗ no man page in the package'; exit 1; }
cd /tmp
asciidraw export /drawing.adraw out.md >/dev/null && test -s out.md
asciidraw export /drawing.adraw out.png >/dev/null && test -s out.png
echo \"  \$v, man page, export to .md and .png: ok\"
$6 >/dev/null 2>&1
if [ -e /usr/bin/asciidraw ]; then echo '  ✗ still installed'; exit 1; fi # not command -v: sh caches the old path
echo '  removed: ok'
"
}

fails=0
try() { run "$@" || { echo "  ✗ failed"; fails=$((fails + 1)); }; }

for k in $kinds; do
	case $k in
	deb)
		try debian:stable-slim linux/arm64 "asciidraw_*_arm64.deb" "apt-get install -y" "dpkg -L asciidraw" "apt-get remove -y asciidraw"
		try ubuntu:latest linux/amd64 "asciidraw_*_amd64.deb" "apt-get install -y" "dpkg -L asciidraw" "apt-get remove -y asciidraw"
		;;
	rpm)
		try fedora:latest linux/arm64 "asciidraw-*.aarch64.rpm" "dnf install -y" "rpm -ql asciidraw" "dnf remove -y asciidraw"
		try fedora:latest linux/amd64 "asciidraw-*.x86_64.rpm" "dnf install -y" "rpm -ql asciidraw" "dnf remove -y asciidraw"
		;;
	apk)
		try alpine:latest linux/arm64 "asciidraw_*_aarch64.apk" "apk add --allow-untrusted" "apk info -L asciidraw | sed s,^,/," "apk del asciidraw"
		try alpine:latest linux/amd64 "asciidraw_*_x86_64.apk" "apk add --allow-untrusted" "apk info -L asciidraw | sed s,^,/," "apk del asciidraw"
		;;
	arch) # the official image is amd64 only
		try archlinux:latest linux/amd64 "asciidraw-*-x86_64.pkg.tar.zst" "pacman -U --noconfirm" "pacman -Ql asciidraw" "pacman -R --noconfirm asciidraw"
		;;
	*)
		echo "✗ unknown kind $k; use deb, rpm, apk or arch"
		exit 2
		;;
	esac
done
[ "$fails" -eq 0 ] || { echo "✗ $fails failed"; exit 1; }
echo "All packages install, run and remove cleanly."
