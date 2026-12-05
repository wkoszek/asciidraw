# asciidraw todo

Stuff to do to get it where I'd like it to be.

## 1. Housekeeping

- [x] Make it a git repo: Gitea (tig.koszek.com), mirrored to GitHub.
- [x] Add `.github/repo.diaml`.
- [x] Write a README: what it is, install, keys, file formats.
- [ ] Second outside review of the README with `agy` (its quota ran out on
      2026-11-20; a cold-read agent stood in).
- [x] Pick a license: BSD 2-Clause.

## 2. UI widget palette

Stamp ready-made pieces instead of building them from boxes and text. Each
is one object you can move, resize and relabel. Put them in the ^T menu
under a third heading, "Widgets".

- [x] Button `[ OK ]`
- [x] Checkbox `[x]` and radio button `(•)`
- [x] Input field `[__________]`
- [x] Dropdown `[ Choose  v ]`
- [x] Tabs
- [x] Scrollbar
- [x] Progress bar `[████░░░░]`
- [x] Window with a title bar

## 3. Select several shapes

- [x] Drag a rectangle around shapes to select them.
- [x] Shift-click to add a shape to the selection.
- [x] Move, copy, cut and delete the whole selection.
- [x] Group, so a dialog and its buttons move as one piece.

## 4. Arrows that stay attached

- [x] An arrow that starts or ends on a box's edge stays attached when the
      box moves.

## 5. Labels that belong to boxes

- [x] Text typed inside a box moves with the box.
- [x] Center a label in its box.
- [x] Grow a box to fit its label.

## 6. Clean crossings

- [x] Where lines meet, draw `┼ ├ ┬` (or `+` in ASCII) instead of letting
      one shape overwrite the other.

## 7. Smaller things

- [x] Bring to front and send to back, maybe `[` and `]`.
- [x] Reorder shapes by dragging rows in the panel.
- [x] Duplicate in place, with an offset, in one key.
- [x] Real text editing: arrow keys, and typing in the middle of a line.
- [x] A canvas bigger than the window, with scrolling.
- [x] `?` opens a help screen with every key.
- [x] Fill patterns `░▒▓` for shaded areas.
- [x] Autosave, so a crash or a closed window loses nothing.

## 8. Drawings inside docs

- [ ] ^E updates a drawing inside an existing Markdown file, between
      marker comments, instead of writing a separate `.md`.

## 9. Release it everywhere

The config is in place (`.goreleaser.yaml`, `scripts/macos-sign.sh`). Each
release publishes to GitHub, the Homebrew tap, Scoop and winget; AUR joins
with `PUBLISH_AUR=1`. What's left is mostly accounts, repos and testing on
real machines.

### Ship v0.1.0

- [x] Commit the palette work that is still uncommitted. GoReleaser won't
      release from a dirty tree.
- [x] Re-tag v0.1.0 at that commit (`git tag -f -a v0.1.0 -m v0.1.0`). The
      tag hasn't been pushed, so moving it is safe.
- [x] Make `wkoszek/asciidraw` public on GitHub. Set `visibility: public` in
      `.github/repo.diaml`.
- [x] `git push tig main v0.1.0`, then check that the mirror carried both the
      commit and the tag to GitHub.
- [x] `make release`.
- [x] Check the release page: 13 archives (not the 15 expected), deb,
      rpm, apk, Arch packages, checksums.txt.

### Install it on real machines

Each of these has only been built, not run.

- [ ] macOS: `brew install wkoszek/tap/asciidraw` on Apple silicon and on
      Intel. It must start with no Gatekeeper warning.
- [ ] Linux: `brew install` through Homebrew on Linux (it installs casks).
- [x] Debian and Ubuntu `.deb`, Fedora `.rpm`, Alpine `.apk`, Arch
      `.pkg.tar.zst`. `make pkgtest` installs each in Docker, runs an
      export, and removes it. All pass for 0.5.0, arm64 and amd64.
- [x] `go install github.com/wkoszek/asciidraw@latest`, then
      `asciidraw --version` prints v0.5.0.
- [ ] Windows: unzip and run in Windows Terminal. (The README now names
      the autosave folder, `%LocalAppData%\asciidraw\recover`.)
- [ ] FreeBSD and OpenBSD in a VM.

### Mouse and color in other terminals

asciidraw has only been used in Ghostty.

- [ ] Drag, click, Shift+drag and scroll in iTerm2, Terminal.app, kitty,
      WezTerm, Alacritty, GNOME Terminal, Konsole, Windows Terminal.
- [ ] Inside tmux and GNU screen.
- [ ] Terminal.app has no 24-bit color. See how hex colors look there.
- [ ] Add a "Terminals" table to the README with what works where.

### Clipboard on real systems

So far only unit tests cover `sysclip.go`.

- [ ] Linux under X11 (xclip, xsel) and under Wayland (wl-copy).
- [ ] Windows: PowerShell copy and paste, and box-drawing characters
      surviving the trip.
- [ ] WSL with `powershell.exe`.
- [ ] Over SSH: OSC 52 in Ghostty, iTerm2, kitty, WezTerm, Windows Terminal.
- [ ] tmux with `set -g set-clipboard on`, local and over SSH.

### Turn on the extra channels

- [x] Scoop: `wkoszek/scoop-bucket` is public, started at 0.5.0, and
      `make release` updates it from 0.6.1 on. `scoop install` is in the
      README.
- [ ] winget: the fork is `wkoszek/winget-pkgs`, and `make release` opens
      a PR for each version. The first,
      https://github.com/microsoft/winget-pkgs/pull/497405, waits
      for the Microsoft CLA (agree in a comment on the PR) and a moderator.
      It passed their validation pipeline on the first try.
      Add `winget install wkoszek.asciidraw` to the README once it merges.
- [ ] AUR: make an account on aur.archlinux.org and add the public half of
      the key `aur-wkoszek` in the 1Password vault `bot-inbox`
      (`ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAILdggAjKZnthcrr0GDqQowtMhrf3/IfaCve5R2Em2kUt`).
      Then `make release PUBLISH_AUR=1`, or flip `PUBLISH_AUR` in the
      Makefile. The PKGBUILD builds and passes namcap in an Arch container.
      Add `yay -S asciidraw-bin` to the README.
- [x] Nix, upstream: `flake.nix` and `default.nix`, so
      `nix run github:wkoszek/asciidraw` works. `make nixcheck` builds it
      in Docker and fixes `vendorHash` after `go.mod` changes; run it then.
- [ ] Nix, in nixpkgs: https://github.com/NixOS/nixpkgs/pull/597755 was
      closed. RossSmyth: the package doesn't meet
      https://github.com/NixOS/nixpkgs/tree/master/pkgs#quick-start-to-adding-a-package
      yet (too new, too few users, and sent by its own author), so keep the
      expression upstream and come back once the tool matures. Best if a
      user other than me sends it.
- [ ] MacPorts: a Portfile using the Go port group.
- [ ] Chocolatey, if Windows users ask. Scoop and winget cover most of them.

### Get into the distros themselves

These take a maintainer and weeks of review. Most need the project to look
alive first: a few releases, stars, an issue tracker.

- [ ] homebrew-core: needs about 75 stars or 30 forks and a stable release.
      homebrew-core wants a formula that builds from source, not a cask.
      The draft is `packaging/homebrew/asciidraw.rb`: `go build`, the man
      page, and a test that exports a box. It is at 0.5.0; bump the URL
      and sha256 when submitting, and run `brew audit --new --strict`
      (that needs `brew trust` on a local tap first).
- [ ] Alpine: a package in `aports` under testing. This is the easiest
      official distro.
- [ ] Arch: move from AUR to the extra repo once a packager adopts it.
- [ ] Debian, and through it Ubuntu: file an ITP bug and package it with the
      Debian Go team. tcell is already in Debian. Debian 13 ships Go 1.24,
      which matches `go.mod`.
- [ ] Fedora: a package review request. EPEL after that.
- [ ] FreeBSD ports, OpenBSD ports, pkgsrc for NetBSD.
- [ ] Watch https://repology.org/project/asciidraw to see who has it.

### What packagers will ask for

- [x] A man page, `asciidraw.1`, in mdoc. It ships in the archives, the cask,
      the deb, rpm, apk and Arch packages, and the AUR package.
- [x] CHANGELOG.md. `make release` uses the tag's section as the release
      notes.
- [x] A source tarball with vendored modules. Debian, Fedora and nixpkgs
      build offline. Each release has `_source.tar.gz` and `_vendor.tar.gz`;
      together they build and pass the tests with no network.
- [ ] Sign checksums.txt (cosign or GPG) and attach an SBOM.
- [x] More targets: linux/riscv64, linux/386, linux/loong64. Debian and
      Alpine build them.
- [ ] Run the tests on macOS and Windows, not only Linux. The Gitea runner is
      Linux only.

### Let people find it

- [ ] A demo GIF in the README, made with `vhs`.
- [x] GitHub description and topics.
- [ ] A GitHub social preview image.
- [ ] Decide where public bug reports go. tig is private, so either open
      GitHub issues or say where to write.
- [ ] Post it: Show HN, r/commandline, lobste.rs, Terminal Trove, the
      awesome-tui and awesome-cli-apps lists.

## Formats

Exports to:

- [x] SVG
- [x] PNG
- [x] JPG
- [x] PIC (manual pages), checked with `groff -p`
- [x] Graphviz, checked with `dot` and `neato -n`
- [x] TeX/LaTeX, as TikZ, checked with `xelatex`
- [x] HTML

## Subcommands

We need to add:

- [x] asciidraw export <file> <output>
- [x] asciidraw convert <file> <output>
