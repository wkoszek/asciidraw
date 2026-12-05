#!/bin/sh
# Build the flake in a Nix container, the way a Nix user would, and check
# it: the build with the tests, asciidraw --version, the man page, a run
# of the default.nix route, nix flake check, and nixfmt on the Nix files.
#
#   scripts/nix-check.sh     (make nixcheck)
#
# When go.mod or go.sum changed, vendorHash in nix/package.nix is stale and
# the build fails; this writes the right hash in and builds again. It also
# writes flake.lock the first time. Needs Docker, not Nix.
set -eu

cd "$(dirname "$0")/.."
image=nixos/nix
nix() { # run a script in the container, with flakes on and the repo at /src
	docker run --rm -v "$PWD:/src" -w /src \
		-e NIX_CONFIG="experimental-features = nix-command flakes" "$image" sh -c "$1"
}

build='nix build path:/src#default --no-link --print-out-paths 2>&1'
out=$(nix "$build") || true
if printf '%s\n' "$out" | grep -q 'hash mismatch'; then
	got=$(printf '%s\n' "$out" | sed -n 's/.*got: *\(sha256-[A-Za-z0-9+/=]*\).*/\1/p' | tail -1)
	[ -n "$got" ] || { printf '%s\n' "$out" | tail -20; exit 1; }
	echo "vendorHash was stale; nix/package.nix now has $got"
	sed -i.bak "s|vendorHash = .*;|vendorHash = \"$got\";|" nix/package.nix && rm nix/package.nix.bak
	out=$(nix "$build") || true
fi
path=$(printf '%s\n' "$out" | grep '^/nix/store/' | tail -1)
[ -n "$path" ] || { printf '%s\n' "$out" | tail -20; echo "✗ the flake didn't build"; exit 1; }

nix "
set -e
nix build path:/src#default --no-link --print-out-paths >/dev/null 2>&1
p=\$(nix build path:/src#default --no-link --print-out-paths)
\$p/bin/asciidraw --version
test -s \$p/share/man/man1/asciidraw.1.gz && echo 'man page: ok'
nix flake check path:/src 2>&1 | grep -v '^warning: unknown flake output' | tail -3
nix-build /src/default.nix --no-out-link >/dev/null 2>&1 \\
	-I nixpkgs=\$(nix eval --raw path:/src#inputs.nixpkgs.outPath 2>/dev/null || echo channel:nixos-unstable) \\
	&& echo 'default.nix: ok'
nix run nixpkgs#nixfmt -- --check /src/flake.nix /src/default.nix /src/nix/package.nix && echo 'nixfmt: ok'
"
echo "The flake builds; nix run github:wkoszek/asciidraw will work once this is pushed."
