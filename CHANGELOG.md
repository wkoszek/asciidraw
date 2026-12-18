# Changelog

Each release gets a section here, newest first. `make release` copies the
section for the tag being released into the GitHub release notes, so write it
before you tag.

## v0.7.0 (2026-12-18)

### New

- Every saved drawing starts with a comment that names the asciidraw
  version that wrote it and links to the project and the file format.

### Changed

- The Go sources moved to `cmd/asciidraw/`. The install command is now
  `go install github.com/wkoszek/asciidraw/cmd/asciidraw@latest`. The old
  path no longer installs a binary.

### Fixed

- Bring more / better docs.

## v0.6.2 (2026-12-05)

asciidraw itself is the same as 0.6.1. This release adds Nix.

- Nix: `nix run github:wkoszek/asciidraw` tries it, and
  `nix profile install github:wkoszek/asciidraw` keeps it. NixOS and
  home-manager configs can use the flake's overlay; `nix-build` works
  without flakes. Built this way, `asciidraw --version` prints the commit.

## v0.6.1 (2026-12-04)

asciidraw itself is the same as 0.6.0; this release is about getting it
to more places.

- Windows: `scoop bucket add wkoszek https://github.com/wkoszek/scoop-bucket`,
  then `scoop install wkoszek/asciidraw`. Each release updates it, and
  also proposes the new version to winget.
- Every Linux package, `.deb`, `.rpm`, `.apk` and Arch, was installed and
  run in a fresh container before this release: Debian, Ubuntu, Fedora,
  Alpine and Arch.
- For packagers: the release has the source, and every Go module it
  needs in a tarball of its own, so it builds with no network.

## v0.6.0 (2026-12-04)

- Shapes take names. Select one, press `m` and type a name such as
  `sidebar`: the panel row reads `Box sidebar` rather than its size and
  position, and status messages use it too. `/` finds names. They save
  with the drawing as `name:` and never show on the canvas or in an
  export.

## v0.5.0 (2026-12-04)

- Lines and arrows take labels. Select one, press Enter and type: the
  label sits on the middle of the line, `──── yes ────>`, and moves and
  saves with it.
- Three new shapes: a diamond for decisions, a cylinder for databases,
  and a note with a folded corner. They take labels and lines attach to
  them. A diamond grows until its label fits inside its sides. To make
  room in the ^T menu, styles sit three to a row and arrowheads on one.
- `^F`, while typing in a table, sets the column left, centered or right.
- The Pen fills: `b`, then a click fills the area under it. `i` picks up
  a cell's character and colors into the current slot. Shift-drag paints
  a straight line.
- `/` finds text anywhere in the drawing, on every page: loose text,
  labels, widgets and table cells. `n` and `N` go to the next and
  previous match.
- `z` shows the whole page shrunk to fit the window. Move the blue
  rectangle with the arrow keys, or click, to go somewhere else.
- Three new exports, drawn from the shapes rather than the characters:
  PIC for troff and man pages, LaTeX as a TikZ picture, and Graphviz,
  where shapes are nodes and joined arrows are edges. Tick them on the
  new Draw row in `S`, or name a `.pic`, `.tex` or `.dot` file with
  `asciidraw export`.

## v0.4.0 (2026-12-04)

- The Table tool draws rows of cells with lines between the columns.
  Click to stamp one, or drag to get one that size. Press Enter on a
  selected table, or click a cell, to type in it. Tab and Enter move to
  the next cell and the one below, and add a row past the last one. ^R
  and ^L add a row or a column, ^K and ^W delete them. Pasting text with
  tabs, as from a spreadsheet, fills the cells. Space changes the lines
  between rows. Drag a corner to make room before you type: wider shares
  the space among the columns, taller adds empty rows.
- Lines and arrows bend as often as you like. A selected line shows a
  `+` in the middle of each stretch; drag it to pull out a bend. Drag a
  bend to move it, or back in line to drop it. Every bend is a corner,
  and an end on a shape's side still meets it squarely. The drawing file
  saves them as `bends`.
- `f` and `F` flip the selection left to right and top to bottom. `r` and
  `R` turn it a quarter turn either way. Labels move to the matching spot,
  lines keep their bends and stay attached, and paint characters turn
  too: `╱` becomes `╲`.
- Two new styles: heavy (`┏━┓`) and dashed (`┌╌┐`). `t` and the ^T menu
  reach them, and PNG and SVG export draw them as real lines.
- asciidraw remembers the tool, the style, the arrowheads, bend or
  straight, the Pen slot and the panel. It saves them on quit to
  `~/.config/asciidraw/prefs.yaml` and reads them on start.

## v0.3.0 (2026-12-04)

- The Pen paints free-hand with any character. Pick it from ^T, or press
  `1` to `9` or `0` to pick one of ten slots and the Pen with it. A bar at
  the bottom right of the canvas shows the slots in their own colors.
  Click a slot again, right-click it, or press `e` to change its
  character, text color and background. Type the character, click one,
  or give a code point with ^U, such as `U+2588`. Each stroke is one
  shape, so it moves, recolors and undoes like any other. With the Pen,
  right-drag rubs out painted cells. The slots save with the drawing.
- Lines and arrows can run straight at any angle. Pick straight under
  Lines and arrows in ^T. A 45° line draws as `╲` or `╱`; shallower and
  steeper ones draw as runs of `─` or `│` joined by slants. Shift snaps
  a straight line to across, down or a clean slant. Straight lines attach
  to shapes and follow them. The drawing file saves the choice as
  `route: straight`.
- A click that opens a prompt, such as the hex color slot in the C
  picker, no longer swallows the next click.
- The README is rewritten to read more easily.

## v0.2.0 (2026-11-25)

- ^S asks for a name every time, starting with the drawing's own name and
  the cursor before the extension. Enter saves in place; Backspace and a
  `2` turn `fle1.adraw` into `fle2.adraw`. Typing in any prompt can now
  move the cursor with Left, Right, Home and End.
- A line whose ends attach to the same kind of side, such as the tops of
  two boxes, makes a U with two turns instead of running along the edges.
- The ^T menu picks arrow heads: on the end, the start, both or neither.
  Picking one picks the Arrow tool and changes the selected arrows. The
  drawing file saves the choice as `heads`.
- With the Line or Arrow tool, press anywhere on a shape and drag to
  another shape to join them. Both shapes light up while you drag. An end
  dropped inside a shape moves to the middle of the side that faces the
  other end. A press on a shape no longer moves it with these tools.
- `a` lines up the selected shapes by their edges or centers, or spreads
  them out evenly. A window lists the choices, with pictures for
  spreading out, and you can click one. `[`, `|` and `]` line up left
  edges, centers and right edges; `^`, `-` and `_` line up top edges,
  middles and bottom edges. `x` and `y` spread the shapes out with equal
  gaps. `X` and `Y` space their centers evenly instead.
- `T` places the label in a box or an oval in one of nine spots, such as
  top left or bottom right. The drawing file stores any spot but center as
  `place`.
- Pages. `>` and `<` move between them, and so do `.` and `,`. `>` on
  the last page starts a new one, unless the last page is empty. `+`
  copies a page to a new page after it. Each page has its own undo.
- Pages are named `0`-`9`, `a`-`z`, `A`-`Z`, so a drawing holds up to 62.
  The bottom right corner shows five names at a time and marks the current
  one. Click a name to go to that page.
- ^E exports each page in its own code block, leaving out empty pages at
  the end.
- `L` opens a library of ready-made pieces, in two tabs. The builtin tab
  has a login dialog, a register dialog, a browser window, a four-pane web
  app and an open file dialog. The custom tab reads `.adraw`, `.yaml`,
  `.md` and `.txt` files from `~/.config/asciidraw/library/`, or from
  `$XDG_CONFIG_HOME/asciidraw/library/` if that is set.
- Drawings are now `.adraw` files. ^S adds `.adraw` to a name typed with
  no extension, and `asciidraw mock` opens `mock.adraw`, or starts it.
  They hold the same YAML as before, and `.yaml` and `.yml` files still
  open and save under their own names.
- `asciidraw export <file>` writes each format saved in the drawing's
  export settings into the drawing's folder, without opening it. These
  are the same files ^E writes. To write just one format, add an output
  name, such as `mock.png`. Its extension picks the format. `export`
  won't write over its own input, and exits with 2 if it would.
  `--font`, `--theme` and `--pages` override the saved export settings
  for this run.
- `asciidraw convert <file> <output>` writes a drawing (`.adraw` or
  `.yaml`) from a drawing, a Markdown file or a text file.
- More Linux builds: 32-bit x86 (386), RISC-V and LoongArch.
- Layers. Each page has up to 62 layers, named `0`-`9`, `a`-`z`,
  `A`-`Z`. Press `l`, then a layer name, to move the selection there. `H`
  hides or shows a layer, and `K` locks or unlocks it. Hidden layers
  aren't drawn or exported; clicks go through locked ones. The panel's
  `L` column shows each shape's layer.
- SVG and HTML export, in the `S` settings and in `asciidraw export`.
  SVG draws lines as shapes, so they stay sharp at any zoom. HTML puts
  the picture in a `<pre>` block, with each shape in its own color.
- PNG and JPEG export. `S` opens the export settings. There you pick the
  formats ^E writes and the font size for images, 12px by default.
- The settings also pick a light or dark theme for images, and one file
  for all pages or a file per page, such as `mock_page0.png`. They are
  saved in an `export` section of the drawing file.
- The `S` settings window ends in Save and Cancel buttons. Save saves the
  whole drawing to its file. Cancel, or Esc, brings back the settings you
  had when you opened the window. Enter presses the button under the
  cursor, and means Save on any other row.
- PNGs are stored with a small list of colors when the picture allows,
  so a screen-sized drawing usually makes a PNG of a few kilobytes.
- The drawing file is now a list of pages (`version: 2`). Older files open
  as one page. v0.1.0 doesn't check the version, so it opens a version 2
  file as an empty drawing; don't save over the file from v0.1.0. From now
  on, asciidraw refuses a file newer than the version it knows.

## v0.1.0 (2026-11-22)

The first release.

### Drawing

- Drag to draw boxes, ovals, lines and arrows. Click to type text.
- Four styles: ascii, line, round and double. `t` switches the selected
  shapes between them.
- Widgets: button, checkbox, radio button, input field, dropdown, tabs,
  scrollbar, progress bar, and a window with a title bar.
- Boxes and ovals hold a label that moves with them.
- Lines and arrows attach to boxes, ovals and widgets, and follow them when
  they move or change size.
- Where lines and box edges meet, they join with `┼`, `┤`, `┬` and the
  like, in the drawing's style.
- Fill areas with eight shades, `░ ▒ ▓ █ . : % #`. Space steps through them.
- Text and background colors: the terminal's own colors, any hex color, and
  a palette of 16 colors saved with the drawing.

### Editing

- Select several shapes with Shift-click or a rectangle, and group them.
- Copy, cut, paste, duplicate, undo and redo.
- Bring shapes to the front or send them to the back, from the keys or by
  dragging rows in the panel.
- The canvas is bigger than the window and scrolls.
- `?` shows a summary of the keys.

### Files

- `^S` saves the drawing as YAML that is easy to edit by hand.
- `^E` exports the picture as Markdown.
- Open a `.txt` or `.md` file to bring in its picture.
- Every 30 seconds, unsaved changes go to a recovery copy. Open the same
  drawing after a crash, and the copy comes back.

### Systems and packages

- Runs on macOS, Linux, Windows, FreeBSD, OpenBSD and NetBSD.
- Copy and paste use the system clipboard on each of them. Over SSH, copy
  uses OSC 52, and paste uses what you copied in asciidraw.
- Packages: a Homebrew cask, `.deb`, `.rpm`, `.apk` and Arch packages, and
  archives for every system. The macOS binary is signed and notarized.
- `--version`, `--help`, and a man page.
- BSD 2-Clause license.
