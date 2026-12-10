# asciidraw

Draw ASCII and Unicode diagrams in the terminal with the mouse.

asciidraw turns rough ideas into diagrams without leaving the console.
You draw in the terminal with the mouse and save to a human-readable
`.adraw` YAML file.

The text drawings are small and paste cleanly into design docs, code
comments, issues, or AI prompts (token-efficient). When you need an
image, export to Markdown, PNG, JPEG, SVG, or HTML.

Drag to draw boxes, ovals, lines, and arrows; click to type. For UI
mockups, asciidraw includes widgets such as buttons, checkboxes, input
fields, and tabs. Each shape remains an independent object that you can
move, resize, copy, or delete. Because `.adraw` is plain YAML, you can
script around asciidraw and read or write drawings yourself.

```
╭──────────────────╮                ╭────────────────╮
│  Login           │───────────────>│  Dashboard     │
│  [ user      ]   │                ╰────────────────╯
╰──────────────────╯
```

![asciidraw demo](website/asciidraw-demo.gif)

Requires a terminal with mouse reporting. Runs on macOS, Linux,
Windows, and the BSDs.

## Install

On macOS or Linux, with Homebrew:

```sh
brew install wkoszek/tap/asciidraw
```

Homebrew core accepts repositories with at least 225 GitHub stars and
30 days of history; once listed, this becomes `brew install asciidraw`.

On Windows, with [Scoop](https://scoop.sh):

```powershell
scoop bucket add wkoszek https://github.com/wkoszek/scoop-bucket
scoop install wkoszek/asciidraw
```

Prebuilt packages for Debian, Ubuntu, Fedora, Alpine, and Arch are on
the [releases page](https://github.com/wkoszek/asciidraw/releases). Each
installs the binary and the man page. Download the one for your system
and machine, then, in the folder you saved it to:

```sh
sudo apt install ./asciidraw_*_amd64.deb                # Debian, Ubuntu
sudo dnf install ./asciidraw-*.x86_64.rpm               # Fedora, RHEL
sudo apk add --allow-untrusted asciidraw_*_x86_64.apk   # Alpine
sudo pacman -U asciidraw-*-x86_64.pkg.tar.zst           # Arch
```

The releases page also has `.tar.gz` archives for macOS, Linux, and the
BSDs, and a `.zip` for Windows. For packagers, each release has the
source and, separately, every Go module it needs
(`asciidraw_<version>_vendor.tar.gz`), so it builds with no network.

With [Nix](https://nixos.org), on Linux or macOS:

```sh
nix run github:wkoszek/asciidraw                 # try it once
nix profile install github:wkoszek/asciidraw     # keep it
```

The flake also has an overlay, `overlays.default`, for a NixOS or
home-manager configuration. Without flakes, `nix-build` in a checkout
builds it, and `nix-env -if .` installs it. Either way you get the man
page too. `asciidraw --version` prints the commit it was built from.

With Go 1.24 or newer:

```sh
go install github.com/wkoszek/asciidraw@latest
```

Go installs the binary into `$GOBIN` if set, or `$(go env GOPATH)/bin`
(usually `~/go/bin`). Ensure that directory is on your `PATH`.

`asciidraw --version` prints the version; `man asciidraw` opens the
manual. (`go install` installs only the binary, not the man page.)

## Run

```sh
asciidraw              # new untitled drawing
asciidraw mock.adraw   # open an existing drawing, or create it
asciidraw mock         # same: opens or creates mock.adraw
asciidraw notes.md     # import a diagram from Markdown or plain text
```

Two subcommands run headlessly without opening the UI:

```sh
asciidraw export mock.adraw                # formats enabled in the file
asciidraw export mock.adraw mock.png       # PNG only; also .md .jpg .svg .html .pic .tex .dot
asciidraw export --font 16 --theme dark mock.adraw mock.png
asciidraw convert notes.md notes.adraw     # or notes.yaml
```

`export` renders a drawing to Markdown, PNG, JPEG, SVG, or HTML. With
one argument, it writes every format enabled in the drawing's export
settings (`S`) into the drawing's directory (the same files `^E` writes
interactively; see [Export](#export)). With an output path, it writes
only the format matching its extension. Flags must precede file names;
they override saved settings for that run without modifying the file:

- `--font N`: font size in pixels for non-Markdown formats (default 12).
- `--theme light|dark`: color theme.
- `--pages together|split`: write all pages into one file, or one file
  per non-empty page (`mock_page0.png`, `mock_page1.png`, ...). Page
  names run `0`-`9`, `a`-`z`, `A`-`Z`. Trailing empty pages are omitted;
  if only one page remains, the output keeps the plain name.

`convert` imports a `.md` or `.txt` file into a drawing, or converts
between `.yaml` and `.adraw` (the contents are identical; only the file
name changes).

Both subcommands overwrite existing files without prompting and print
each path written. `export` refuses to overwrite its own input (to
export `notes.md` to Markdown, name another output such as
`notes-out.md`). Exit codes: `0` on success, `1` on I/O error, `2` on
invalid flags, unknown extensions, or input/output collision.

**Notation:** `^T` means `Ctrl+T`. Uppercase keys (`L`, `C`, `T`, `S`,
`H`, `K`) mean `Shift`. Single-letter commands apply when not typing;
press `Esc` to leave text entry.

## Drawing

- **Drag** on empty space to draw with the current tool.
- **Click** on empty space to type (`Enter` for a new line, `Esc` to
  finish). With the Erase tool, a click deletes instead. Clicking inside
  a box or oval edits its label (see [Labels](#labels)).
- **Right-drag** a rectangle to delete every shape it touches, from any
  tool but the Pen. The Erase tool does the same with a left drag. With
  the Pen, right-drag rubs out painted cells (see [Pen](#pen)).
- **`^T`** opens the tool menu: tools (Box, Oval, Diamond, Cylinder,
  Note, Line, Arrow, Fill, Pen, Table, Erase, Select), styles (`ascii`,
  `line`, `round`, `double`, `heavy`, `dashed`, three to a row), widgets,
  and **Lines and arrows**: how lines run (**bend**, the default, or
  **straight**) and arrowheads (`──>` default, `<──`, `<─>`, or none).
  Navigate with arrow keys, `Space` to select, `Enter` to select and
  close, `Esc` to close, or click a row. The status bar previews each
  style. Choosing an arrowhead switches to the Arrow tool; choosing bend
  or straight switches to the Line tool unless the Arrow tool is on.
  Either one updates any selected lines and arrows.
- **Hold `Shift`** while dragging a box or oval to constrain it to a
  square or circle. On a straight line, `Shift` snaps it to straight
  across, straight down, or a clean slant of one row per column.

Because a terminal cell is roughly twice as tall as it is wide, a circle
10 rows high is about 20 columns wide.

A loose line runs horizontally from the press point, makes one turn, and
runs vertically to the release point; drag straight across or down for a
straight line. Arrows add a head at the end, start, or both. Lines can
also attach to shapes and route around them automatically (see
[Attached lines](#attached-lines)).

Pick **straight** under Lines and arrows in `^T` for lines at any angle.
A straight line runs from the press point to the release point. A slope
of one row per column draws as `╲` or `╱` all the way (`\` and `/` in
ascii). A shallower line draws as runs of `─` joined by `╲`; a steeper
one, as runs of `│`. An arrowhead points the way the line mostly runs.
Straight lines attach to shapes too, and their ends follow the shapes,
but they never route around them. Where a slant meets or crosses a box
edge, the edge stays whole.

### Line labels

A line or arrow can carry a label, such as `yes` on a flowchart arrow.
Select the line and press **`Enter`**, then type. The label sits on the
middle of the line with a space each side, so the line breaks around it:

```
──── yes ────>
```

Click the label of a selected line to type in it again. It moves, copies
and saves with the line. Delete every letter and the label goes; the
line stays.

### Bends

A line or arrow can bend as many times as you like. Select it, and a
`+` marks the middle of each stretch. Drag a `+` to pull a new bend out
of the line there. A selected line shows its bends highlighted; drag one
to move it. Drag a bend back in line with its neighbors, or onto one,
and it goes away. Drag the line anywhere else to move it whole, bends
and all.

Each bend is a corner. A line that bends runs from bend to bend across
and then up or down, turning at every bend; where an end is attached to
the side of a shape, it still leaves or reaches that side squarely. A
straight line runs from bend to bend at any angle. When an attached
shape moves, the line's ends follow it and the bends stay put.

Where lines and shape borders meet, they join while remaining separate
shapes. Move one away and the join disappears:

```
┌─────┐             ┌─────┐
│     │             │     │
│  ┌──┼──┐    ──────┤     │
│  │  │  │          │     │
└──┼──┘  │          └──┬──┘
   │     │             │
   └─────┘             │
```

Crossing lines form `┼` (`line`, `round` and `dashed`), `╬` (`double`),
`╋` (`heavy`), or `+` (`ascii`). A line ending squarely on an edge away from a corner forms a
T (`┤`, `┬`, etc.); start away from the box and end on the edge, or drag
an endpoint onto the edge. Box borders, window borders, and tall button
borders all join this way. Where two styles meet, the last-drawn shape
determines the join style.

Arrowheads, text, labels, and oval curves do not join; they paint in
stacking order. Markdown export preserves joins exactly as shown.

## Widgets

Nine ready-made UI widgets are available: button, checkbox, radio
button, input field, dropdown, tabs, progress bar, scrollbar, and
window.

```
button   checkbox           radio        dropdown
[ OK ]   [x] Remember me    (•) Option   [ Choose     ▼ ]

input field                 progress bar
[user______________]        [█████░░░░░░░░]  40%

tabs
│ Home │ Settings │ About │
│      └──────────┴───────┘
```

Widgets sit in the right column of the `^T` menu. Pick one, close the
menu with `Esc`, then click empty space for its default size or drag to
size it. Drag a corner later to resize.

Some widgets constrain their height: checkboxes and radio buttons are
always one row high and fit their label. Buttons are one row high unless
dragged to 3 or more rows, where they become a bordered box with a
centered label.

Click a widget to select it:

- **`Enter`** edits its value in the status bar (`Enter` saves, `Esc`
  cancels). For tabs, separate names with commas. For a progress bar or
  scrollbar, enter a number from 0 to 100 (handle position on a
  scrollbar).
- **`Space`** toggles a checkbox or radio button, advances the active
  tab, or adds 10 to a progress bar or scrollbar (wrapping from 100 back
  to 0).

Radio buttons are independent; checking one does not uncheck others.

A window's interior is empty space. Switch to a drawing tool such as Box
before drawing inside it; while Window is active, clicking places another
window. Shapes inside a window do not move with it unless grouped (see
[Groups](#groups)).

New widgets inherit the active style and keep it. In `ascii`, widgets
use plain characters such as `#` and `.` for progress bars. Widgets
export to Markdown like any other shape.

## The library

**`L`** opens the library of reusable pieces with two tabs,
`[ builtin | custom ]`. Left and Right switch tabs, Up and Down select a
piece, the right pane shows a preview, and `Esc` closes the dialog.

`Enter` inserts the piece at the last pointer position on the canvas. It
stays selected as one group so you can drag it into place; `^Z` removes
it. With the mouse, click once to preview and a second time to insert.

The `builtin` tab provides five web UI templates:

- login dialog
- register dialog
- empty browser window with an address bar
- four-pane web app (sidebar, list, content, right sidebar)
- open file dialog

The `custom` tab reads `~/.config/asciidraw/library/` (or
`$XDG_CONFIG_HOME/asciidraw/library/`), created the first time you press
`L`. Each file defines one piece:

- `.adraw` or `.yaml`: a drawing file (first page only).
- `.txt`: a single text shape containing the whole file.
- `.md`: a single text shape containing the first backtick-fenced code
  block, or the whole file if none exists.

Unreadable files remain listed with the reason shown in the preview. The
directory is re-read every time you open the library, so new files
appear without restarting.

To create a custom piece, draw it and save it with `^S` into the library
directory (for example, `~/.config/asciidraw/library/card.adraw`).
Dashes display as spaces. Entries sort by file name; a leading number
and dash set the order without appearing in the name (`1-card.adraw`
displays as `card`). Zero-pad numbers past nine (`01-card.adraw`),
since `10-` sorts before `2-`.

## Editing shapes

- **Click** a shape to select it; click selected text again to edit it.
- **`Enter`** on a selected box, oval, or text shape starts editing with
  the cursor at the end.
- **While typing**, arrow keys move the cursor rather than the shape,
  `Home` and `End` jump to the line ends, characters insert at the
  cursor, `Backspace` and `Delete` erase before and after it, and
  `Enter` splits the line.
- **Drag** a shape's edge to move it.
- **Drag** a box corner or a line endpoint to resize it. A selected oval
  marks its invisible bounding corners with `+`.
- **`Tab` / `Shift+Tab`** cycle through shapes; arrow keys nudge the
  selection.

### Labels

With the Box, Oval, Line, or Arrow tool active, click the empty interior
of a box or oval to type a label (`Enter` for a new line, `Esc` to
finish). Labels default to centered (`T` changes placement) and move,
copy, and delete with their shape.

```
+-----------+
|           |
|    OK     |
|           |
+-----------+
```

If a label outgrows its shape, the shape expands right and down to fit.
You cannot drag a shape smaller than its label, and deleting text does
not shrink it back; drag a corner for that.

To edit an existing label, select the shape and click a character in the
label (if grouped, click once more first), or select it and press
`Enter`. Backspacing all characters removes the label while leaving the
shape intact.

The side panel lists labels alongside their shapes. Widget labels edit
in the status bar (see [Widgets](#widgets)).

To place independent text inside a shape, `Shift+click` its empty
interior. That text is a separate shape and does not move with the box
unless grouped.

#### Label position

Select one or more boxes or ovals and press **`T`** to open a 3x3
placement picker:

```
[ top left    ] [ top center    ] [ top right    ]
[ center left ] [ center        ] [ center right ]
[ bottom left ] [ bottom center ] [ bottom right ]
```

Arrow keys preview each position live on the canvas. `Enter` accepts,
`Esc` restores the original position, clicking a button picks and
closes, and clicking outside keeps the arrow-selected position. The
number keys work like a keypad (`7` top left, `5` center, `3` bottom
right) to pick and close in one keystroke.

Left- and right-aligned labels leave one blank column from the border;
inside ovals, labels sit slightly farther in to clear the curve. If a
label fills its shape, alignment takes effect once you enlarge the
shape. Lines, widgets, and standalone text in the selection are
unaffected. One `^Z` undoes the move.

In YAML, placement is stored as `place` (e.g., `place: top left`) and
omitted for center. Arrows similarly store `heads: start`, `heads: both`,
or `heads: none`, omitting `heads` for the default end arrowhead. A
straight line or arrow stores `route: straight`; a line that bends
leaves `route` out.

### Attached lines

With the Line or Arrow tool, press on one shape and drag to another.
Both shapes highlight during the drag and attach on release. With these
tools, pressing on a shape starts a line rather than moving it; clicking
a border without dragging still selects the shape. Lines attach to
boxes, widgets, and oval bounding boxes, not to text or other lines.

Attachment point depends on where you press or release:

- On an edge, or the empty cell just outside it: stays at that exact
  cell.
- Farther inside: snaps to the midpoint of the side facing the other
  end. A plain end joins as a T; an arrowhead sits one cell outside so
  it stays visible.
- Both ends inside the same shape: remains loose, so you can draw lines
  inside boxes.

```
╭─────────╮
│  Login  │────────────╮             ╭─────────╮
╰─────────╯            │             │  Home   │
                       ╰────────────>│         │
                                     ╰─────────╯
```

When a shape moves or resizes, attached endpoints keep their side and
offset, clamped if the side shrinks.

Attached lines route from their endpoint sides:

- **Left to right, or top to bottom:** two turns at the midpoint, as
  above.
- **Horizontal side to vertical side:** one turn.
- **Matching sides (such as two tops):** a U-bend extending two cells
  past the farther endpoint:

```
    +-----------------+
    |                 |
    |                 v
  +---+             +---+
  |   |             |   |
  +---+             +---+
```

  To draw one, start just above one box and end just above the other.

Modifying attachments:

- Drag an endpoint onto a shape to attach it (click twice first if the
  line is grouped).
- Drag an endpoint away from its shape to detach it. Moving a line on
  its own (by mouse or arrow keys) re-evaluates both ends at the new
  position.
- Moving a line together with its shapes preserves attachments.
- Deleting a shape detaches only that end; the line stays and may
  re-route.
- Pasting a line keeps attachments only to shapes pasted with it.

Attachments are saved in the file and restored by undo.

### The panel

The right-hand panel lists every shape. Hover over a row to highlight
its shape, click to select, `Shift+click` to toggle selection, and drag
rows up or down to change stacking order. **`^O`** toggles the panel; it
hides automatically when the terminal is narrower than 72 columns.

A row describes its shape from what the shape holds: a box's label, or
its size and position when it has none. To give a row a clearer name,
select one shape and press **`m`**. Type a name such as `sidebar` and
press `Enter`; the row then reads `Box sidebar`. The prompt starts with
the current name, so `^U` and `Enter` take it away. Names never appear
on the canvas or in exports, `/` finds them, and they are saved with the
drawing.

### Stacking order

Shapes render in panel order, top to bottom, so lower rows paint over
higher ones.

- **`]`** brings selected shapes to the front (bottom of the list);
  **`[`** sends them to the back (top of the list). Grouped shapes move
  with their group.
- Drag a panel row down to place it below the drop target, or up to
  place it above.

### Layers

Each page supports up to 62 layers, named `0`-`9`, `a`-`z`, `A`-`Z`.
Every shape belongs to one layer (`0` by default). Higher layers draw
over lower ones; `]` and `[` reorder shapes within their own layer.

New, pasted, and library shapes land on the current layer (`0`
initially). `^D` keeps each duplicate on its source shape's layer.

Layer commands take a single-character layer name as a second key (for
example, `l2`; `Esc` cancels):

- **`l` + name**: move selected shapes to the top of that layer and
  make it current (with nothing selected, switch current layer only).
- **`H` + name**: hide or show a layer. Hidden layers are not drawn,
  clickable, or exported.
- **`K` + name**: lock or unlock a layer. Locked layers are drawn and
  exported, but clicks pass through to shapes beneath them. `^A`, `Tab`,
  marquee selection, and clicks on groups containing locked members skip
  them. Lock a background layer to draw over it safely.

asciidraw warns if the current layer is hidden or locked.

In the panel, the `L` column shows each shape's layer: dim when hidden,
red when locked, and unselectable in either state. Whenever layer state
differs from plain layer `0`, the status bar reports it (for example,
`layer 2 hide:5 lock:0`).

`^Z` undoes moving shapes between layers, not hiding or locking. Both
flags save per page.

### Diamond, cylinder, note

Three more shapes for flowcharts and architecture drawings. Drag them like
boxes, click inside to type a label, and attach lines to them:

```
      ╱╲           ╭──────────╮     ┌─────────╲
   ╱      ╲        │╰────────╯│     │          ╲
╱    Yes?    ╲     │          │     │   todo   │
╲            ╱     │  Users   │     │          │
   ╲      ╱        │          │     └──────────┘
      ╲╱           ╰──────────╯
```

- A **diamond** is a decision. Its sides slant evenly, and it grows until
  its label sits inside them. `Shift` while dragging gives it the even,
  45-degree look. Its width stays even, so its tips sit in the middle.
- A **cylinder** is a database or a store. The rim under its top keeps
  its label off the top two rows. In `ascii` it draws with `.` and `'`.
- A **note** is a page with its top right corner folded down.

### Fill

Drag a rectangle with the Fill tool to shade an area. New fills go to
the back. Select a fill by clicking a visible part or its panel row,
then press **`Space`** or **`t`** to cycle shades: `░ ▒ ▓ █`, then ASCII
`. : % #`, then back to `░`. All are standard characters requiring no
special font. Fills never intercept clicks meant for a box above them.

### Pen

The Pen paints free-hand with any character. Pick it from `^T`, or
press a digit: `1` to `9` and `0` pick one of ten slots and the Pen
with it. A bar at the bottom right of the canvas shows the slots, each
drawn in its own colors. Click a slot to pick it.

Drag to paint. A fast drag still fills every cell along the way. The
Pen paints over shapes; it never moves them. Right-drag rubs out
painted cells, and leaves other shapes alone.

Each stroke, from press to release, is one shape. Select it with the
Select tool (`v`) or the panel, then move it, recolor it with `C`, or
delete it like any other shape. `^Z` takes back a whole stroke.

To change a slot, click it again, right-click it, or press **`e`**. The
editor has three rows:

- **Char**: type any key to make it the character, or click one of the
  characters offered. `^U` asks for a code point, such as `2588` or
  `U+2588` for `█`. A character must take one cell; wide ones, such as
  `中`, are turned away. A space paints only the background.
- **Text** and **Back**: the default, your 16 palette colors, and a
  slot for a hex color. `^X`, or a click on that slot, asks for one.

A preview shows the result. Arrow keys move, `Enter` keeps the slot,
`Esc` puts it back, and a click outside keeps it. Changing a slot
leaves strokes already painted as they are. The slots are saved with
the drawing.

Three more things the Pen does:

- **`b`** turns on the bucket. A click fills the area under it with the
  current slot: every cell joined to it, side by side, that shows the
  same character on the same background. A box's inside fills up to its
  border. On open canvas, the fill stops at the edge of the drawing or
  the window, whichever is bigger, and says so. `b` again goes back to
  painting. The fill is one stroke, so one `^Z` takes it back.
- **`i`** is the eyedropper. Click any cell, and its character, text
  color and background go into the current slot. Then it's back to
  painting.
- **`Shift`-drag** paints a straight line from where you pressed, at any
  angle.

`Esc` ends the bucket and the eyedropper.

### Tables

Pick **Table** from `^T` and click to stamp a table with two columns and
three rows, or drag to get a table that size, with a column for every
ten cells of the drag:

```
┌──────┬────────┐
│ City │ People │
├──────┼────────┤
│ Rome │ 2.8M   │
│ Oslo │ 0.7M   │
└──────┴────────┘
```

Each column is at least as wide as its widest cell. To make room before
you type, drag a corner of a selected table, like a box's. The opposite
corner stays put. Wider shares the extra room out evenly among the
columns. Taller adds empty rows, since a row of text can't stretch, and
shorter takes empty rows off the bottom. A table never gets narrower than
its text, never loses a row with text in it, and keeps its width as you
type. Lines attach to its sides and follow it as it changes size.

Press **`Enter`** on a selected table, or click a cell of one, to type
in a cell:

| Key | Action |
|---|---|
| `Tab` / `⇧Tab` | next / previous cell; past the last cell, a new row |
| `Enter` | the cell below; past the last row, a new row |
| arrows, `Home`, `End` | move in the cell, and on to the next one |
| `^R` / `^L` | add a row below / a column to the right |
| `^K` / `^W` | delete the row / the column |
| `^F` | set the column left, centered or right |
| `Esc` | stop typing |

Pasting text with tabs or new lines, such as cells copied from a
spreadsheet, fills the cells from the cursor's cell, adding rows and
columns as needed. **`Space`** on a selected table steps through the
lines between rows: one under the first row, one between every row, or
none. `t` changes its style like any shape's.

### Colors

Select one or more shapes and press **`C`** to open the color dialog. It
has three rows: **Text** (lines and letters), **Back** (background), and
**Pal** (your 16-color palette).

- Up and Down move between rows; Left and Right preview colors live on
  the selected shapes (mouse clicks also work).
- `Enter` keeps the changes, `Esc` restores the originals, and clicking
  outside keeps them.
- Changes apply to all selected shapes, including group members. Text
  and background colors change independently.

Text and Back each offer ten built-in choices: `··` (terminal default,
removing any explicit color) plus black, red, green, yellow, blue,
magenta, cyan, white, and gray, drawn from your terminal's theme.

For an exact color, press **`#`** in the dialog. The status bar prompts
for 3 or 6 hex digits (`ff8800` or `f80`, with `#` prefilled); press
`Enter` to apply. If the row already uses a hex color, its code is
prefilled for editing (`Backspace` erases, `Esc` cancels, invalid codes
are rejected). On Text and Back, the hex color appears as an extra
swatch at the end of the row (one per row; a new hex color replaces it).
24-bit terminals such as Ghostty render hex colors accurately; others
fall back to the nearest supported color.

Backgrounds fill the interior of boxes, windows, and oval curves. On
lines, text, fills, and widgets, the background sits only behind the
characters.

A selected shape displays the selection highlight for its foreground
while keeping its background. Deselect, or open `C`, to inspect true
foreground colors. The side panel displays a swatch beside each colored
shape.

Colors work in every style, including `ascii`. Undo restores previous
colors in one step; copy, paste, and `^D` preserve them. Markdown export
drops colors.

YAML stores `fg` and `bg` by name (`fg: red`) or quoted hex
(`fg: "#ff8800"`). Keep the quotes so YAML does not treat `#` as a
comment. Hand-edited `#FF8800` and `#f80` are accepted and normalized to
`#ff8800`.

#### Your palette

The `Pal` row holds 16 customizable colors (four grays and twelve bright
colors by default).

A palette swatch applies to either Text or Back depending on how you
entered the row: pressing Down from Back targets the background;
pressing Up from Text (wrapping to the bottom) targets text. The line
below the palette shows the active target. Press `Space` on `Pal` to
switch target and apply, or click `Text` or `Back` before clicking a
swatch.

To edit a palette slot, highlight it and press **`p`** (or click
**[ p Palette ]**). A 19-column color grid opens above the dialog: one
column of grays from white to black, and 18 hues in six shades from
light to dark. Arrow keys preview live:

- `Enter`, `Space`, or a click updates the palette slot and closes the
  grid (`Enter` again keeps the color on the shapes).
- `Esc` or a click outside closes the grid without changing the slot.
- Pressing `#` on the `Pal` row enters a hex code for that slot.

Shapes store their own copy of each color; changing a palette slot later
does not recolor existing shapes.

Custom palettes save as a `palette` list of up to 16 named or quoted hex
colors in YAML (omitted until modified; omitted slots keep their
defaults). `^N` keeps the current palette across new drawings. `Esc` in
the color dialog restores both the palette and the shapes. Undo does not
revert palette edits.

### Flip and turn

**`f`** flips the selected shapes left to right and **`F`** flips them
top to bottom. **`r`** turns them a quarter turn clockwise and **`R`**
counterclockwise. They turn inside the rectangle around the selection,
which keeps its top left corner.

- A box or oval label moves with its spot: top left becomes top right.
- Lines keep their bends and their arrowheads, and ends attached to
  shapes that turned stay attached.
- Text moves but still reads left to right.
- A Pen stroke turns cell by cell, and its character turns too where it
  has a turned twin: `╱` and `╲`, `▀` and `▐`, `┌` and `┐`.

A cell is about twice as tall as it is wide, so a turned drawing looks
stretched. A box too narrow for its label after a turn grows to fit it.
Flipping twice, or turning and turning back, gives back the drawing; `^Z`
undoes any of them.

### Duplicate

**`^D`** duplicates the selected shapes 2 columns right and 1 row down
(`d` cuts). The duplicates remain selected so you can move them into
place, preserving internal groups and attachments without touching the
clipboard.

## Selecting multiple shapes

- **`Shift+click`** adds or removes a shape from the selection (except
  with the Erase tool).
- **`v`** switches to the Select tool. Drag a marquee on empty space to
  select every shape enclosed by it (hold `Shift` to add to the current
  selection). Press `v` again to return to your previous tool.
- **`^A`** selects all shapes; **`Esc`** clears the selection (if
  typing, the first `Esc` exits typing and the second clears).

Dragging any selected shape or pressing arrow keys moves the whole
selection. `y` copies, `d` cuts, `x` deletes, and `p` pastes at the
pointer. Resizing requires a single selected shape.

### Groups

Select two or more shapes and press **`g`** to group them:

- Clicking any member selects the whole group, so a window and its
  controls move together.
- `Shift+click` adds or removes the whole group.
- The side panel labels grouped shapes (for example, `g1`).

To edit one member without ungrouping, click it once to select the
group, then click it again to select only that shape.

Press **`g`** with one complete group selected to ungroup it. If the
selection mixes a group with other shapes, `g` merges them into one new
group. Groups do not nest, save with the drawing, and duplicate as
independent groups when pasted.

### Align and distribute

Select two or more shapes and press **`a`** to open the alignment dialog
(with icons for distribution). Press one key or click an option:

| Key | Action | Aliases |
|---|---|---|
| `[` | align left edges | `h`, `←` |
| `\|` | align horizontal centers (stack in a column) | `c` |
| `]` | align right edges | `l`, `→` |
| `^` | align top edges | `k`, `↑` |
| `-` | align vertical centers (sit in a row) | `m` |
| `_` | align bottom edges | `j`, `↓` |
| `x` | distribute horizontally with equal gaps | |
| `X` | distribute horizontally with equal center spacing | |
| `y` | distribute vertically with equal gaps | |
| `Y` | distribute vertically with equal center spacing | |

`Esc`, any unmapped key, or a click outside cancels; clicking empty
space inside the dialog does nothing.

Each operation moves shapes along one axis only: left alignment shifts
to the leftmost edge, top alignment shifts to the highest edge, and `|`
and `-` align to the center of the selection's bounding box.

Distribution requires at least three shapes. `x` keeps the shapes with
the leftmost and rightmost left edges fixed and equalizes the gaps
between them; `X` keeps the leftmost and rightmost centers fixed and
equalizes center-to-center spacing. `y` and `Y` do the same vertically.
For equal-sized shapes, `x` and `X` produce identical results. Because
cells cannot be split, some gaps may differ by one cell; if the shapes
do not fit, they overlap.

A selected group acts as one shape; an individually selected group
member moves alone. Loose attached lines are excluded and follow their
shapes. One `^Z` undoes the entire operation.

## Keys

When not typing, these vim-style single-letter commands apply:

| Key | Action | Equivalent |
|---|---|---|
| `y` | copy | `^C` |
| `d` | cut | `^X` |
| `p` | paste at pointer | `^V` |
| `x` | delete without modifying clipboard | `Del` |
| `g` | group or ungroup | `^G` |
| `v` | toggle Select tool | |
| `t` | cycle style of selected shapes (`ascii`, `line`, `round`, `double`, `heavy`, `dashed`) | |
| `f` / `F` | flip the selection left to right / top to bottom | |
| `r` / `R` | turn the selection a quarter turn clockwise / counterclockwise | |
| `]` / `[` | bring to front / send to back | |
| `C` | set text and background colors | |
| `T` | set label position in boxes and ovals | |
| `a` | align or distribute selected shapes (takes a second key) | |
| `>` / `<` | next / previous page | `.` / `,` |
| `+` | duplicate current page after itself and switch to it | |
| `l` + name | move selection to layer (or switch current layer) | |
| `H` + name | hide or show layer | |
| `K` + name | lock or unlock layer | |
| `1`-`9`, `0` | pick a Pen slot, and the Pen | |
| `e` | edit the current Pen slot | |
| `b` / `i` | Pen: fill an area / pick up a cell's look | |
| `m` | name the selected shape (see [The panel](#the-panel)) | |
| `/` | find text (see [Find](#find)) | |
| `n` / `N` | next / previous match | |
| `z` | see the whole page (see [Overview](#overview)) | |

Copying also writes the plain-text rendering of the selection to the
system clipboard for other programs (see
[The clipboard](#the-clipboard)). Paste checks the system clipboard
first: if it contains text from another app, it creates a new text shape
at the pointer (or inserts at the cursor while typing); otherwise it
pastes the shapes last copied in asciidraw.

| Key | Action |
|---|---|
| `^S` | save |
| `^E` | export (see [Export](#export)) |
| `S` | export settings (formats, font size, theme, pages) |
| `L` | open library |
| `^N` | new drawing |
| `^Z` / `^Y` | undo / redo |
| `^T` | tools, styles, widgets, and arrowheads |
| `^A` | select all |
| `^O` | toggle side panel |
| `^D` | duplicate selection |
| `^Q` | quit |
| `?` | show help screen |

If you have unsaved changes, `^N` and `^Q` warn you; press the key again
to confirm.

## Pages

A drawing can hold up to 62 pages (for example, one screen of an app per
page). New drawings start with one page.

- **`>`** (or `.`) moves to the next page, creating an empty page at the
  end unless the last page is already empty.
- **`<`** (or `,`) moves to the previous page.
- **`+`** duplicates the current page immediately after itself and
  switches to it, which is useful for drawing the next state of a
  screen. `+` cannot be undone with `^Z`.

Pages are named `0`-`9`, `a`-`z`, `A`-`Z`. At 62 pages, `>` and `+`
report the limit in the status bar.

The bottom-right corner displays a sliding window of five page names
(such as `Pages:01234`), with the current page in yellow and uncreated
pages dim. Click any bright name to jump to it.

Each page has its own shapes and undo history. To copy shapes between
pages, press `y`, switch pages, and press `p`.

Leaving an empty last page removes it (unless you drew and erased there,
preserving undo/redo); saving also strips trailing empty pages. Middle
pages cannot be deleted yet; clear one with `^A` then `x`. `^E` exports
all pages.

## Scrolling

The canvas is unbounded.

- Over the canvas, the mouse wheel scrolls vertically and `Shift+wheel`
  scrolls horizontally. Over the panel, the wheel scrolls the shape
  list.
- When not typing, `PgUp` and `PgDn` scroll by half a window, and `Home`
  returns to the top left.
- Dragging past the window edge scrolls automatically; typing follows
  the cursor.

Whenever the viewport is not at `0,0`, the status bar shows the top-left
origin (for example, `view 3,6`).

### Overview

**`z`** shrinks the whole page to fit the window. Each cell on screen
stands for a square block of the drawing and shows its most telling
character, a piece of line if it has one, so outlines stay readable.
The part you were looking at shows as a blue rectangle. Move it with the
arrow keys and press `Enter` or `z` to go there, or click a spot to go
straight to it. `Esc` goes back to where you were. If the page already
fits, `z` says so.

### Find

**`/`** asks what to find, then goes to the first match: in loose text,
box and shape labels, line labels, widgets, table cells and shape
names, on every page. **`n`** goes to the next match and **`N`** back,
round from the end to the start. A match is selected and scrolled into
view, on its own page, and the status bar says which match it is. Case
doesn't matter.
Shapes on hidden or locked layers are left out, since they can't be
selected.

## Autosave

Every 30 seconds, and when the terminal closes, asciidraw writes unsaved
changes to a recovery file. The drawing's own file only changes on `^S`
or Save in the export settings, limiting crash loss to at most 30
seconds.

Reopening that drawing loads the recovery file and reports it; press
`^S` to keep the changes and delete the recovery file. Confirming `^Q`
or `^N` twice discards unsaved changes and deletes the recovery file.

Recovery files live in:

- macOS: `~/Library/Caches/asciidraw/recover/`
- Linux and the BSDs: `~/.cache/asciidraw/recover/`
- Windows: `%LocalAppData%\asciidraw\recover\`

Untitled drawings share `untitled.yaml`, which reloads the next time you
run `asciidraw` with no arguments. Concurrent untitled sessions share
this file; the last write wins.

## Preferences

asciidraw remembers how you left it: the tool, the style, the arrowheads,
bend or straight, the Pen slot, and whether the panel shows. It writes
them on quit to `~/.config/asciidraw/prefs.yaml`
(`$XDG_CONFIG_HOME/asciidraw/prefs.yaml` if that is set) and reads them
on start. A setting it doesn't know, it reports and skips; the rest
still apply. A drawing's own things, such as its palette and pens, stay
in the drawing.

## Files

**`^S`** saves the drawing. It always prompts for a name, prefilled with
the current file name so `Enter` saves in place. Names without an
extension get `.adraw`.

The cursor starts just before the extension so versioning is fast: in
`file1.adraw`, press `Backspace`, type `2`, and hit `Enter` to save as
`file2.adraw`. `file1.adraw` stays untouched and the session switches to
`file2.adraw`. Saving over another existing file asks for confirmation.
In the prompt, `Left`, `Right`, `Home`, and `End` move the cursor,
`Delete` erases under it, `^U` clears the line, and `Esc` cancels.

An `.adraw` file is YAML containing a list of pages, each with a list of
objects. `.yaml` and `.yml` extensions work identically and are
preserved. Coordinates are 0-based columns and rows from the top left,
and styles are stored by name for easy hand editing:

```yaml
version: 2
pages:
  - objects:
      - kind: box
        name: login form
        style: round
        x0: 2
        y0: 1
        x1: 24
        y1: 6
        text:
          - Login
        id: 1
      - kind: text
        x0: 4
        y0: 8
        text:
          - Forgot password?
        id: 2
  - objects:
      - kind: box
        x0: 2
        y0: 1
        x1: 24
        y1: 6
        id: 1
```

In this two-page drawing, the first box's `text` is its label, `name`
is what the panel calls it, and the second object is standalone text.
On page 2, omitting `style` defaults to `ascii`. Each `id` identifies a
shape for line attachments and only needs to be unique within its page.

A Pen stroke is `kind: paint`. It has a `char`, its colors, and a
`mask`: one string per row, starting at `x0`, `y0`, with `#` where the
stroke covers a cell:

```yaml
      - kind: paint
        x0: 3
        y0: 2
        char: ▒
        mask:
          - '###'
          - '  ##'
        fg: '#ef4444'
```

Older `version: 1` files (a top-level `objects` list with no `pages`)
open as a single page and upgrade to `version: 2` on the next save.
Export settings from `S` and the Pen's slots (`pens`, when they differ
from the defaults) are stored in the file as well.

A line's bends are `bends`, in order from start to end, such as
`bends: [[8, 3], [14, 0]]`. Its label is `text`, as for a box. A table has its `x0` and `y0`, and `cells`,
one row per line, such as `- [City, People]`. Its rows set its height.
It has an `x1` only when a drag made it wider than its text, and an
`align` with a letter per column (`l`, `c` or `r`) only when a column
isn't left.
Its `value` is the lines between rows: 0 under the first row, 1 between
every row, 2 none.

Opening a `.txt` or `.md` file imports it as a single text shape. For
Markdown, asciidraw extracts the first backtick-fenced code block, or
the whole file if there is none. The first save defaults to the same
base name with `.adraw` (for example, `notes.adraw`), leaving the
original file intact.

## Export

**`^E`** writes every format enabled in the export settings: Markdown,
PNG, JPEG, SVG, HTML, PIC, LaTeX and Graphviz (only Markdown is enabled
by default). For
`mock.adraw` with all formats enabled, it writes `mock.md`, `mock.png`,
`mock.jpg`, `mock.svg`, and `mock.html` in the same directory. Untitled
drawings prompt for a name first.

`^E` asks before overwriting pre-existing files, but silently overwrites
files it already wrote in the same session. Edit the drawing rather than
its exported output. Exporting does not save the drawing (`^S` does).

**`S`** opens the export settings dialog (arrow keys or mouse to
navigate):

- **Write**: the picture formats, Markdown to HTML. Press `Space` to
  toggle one. At least one format, in this row or the next, must remain
  selected.
- **Draw**: the formats drawn from the shapes: PIC, LaTeX and Graphviz.
- **Font**: pixel size for non-Markdown formats: 10, 12, 14, 16, 20, or
  24 (default 12). At 12 px, each cell is 7x15 px in PNG, JPEG, and SVG.
  The dialog shows the resulting pixel dimensions of the current page.
- **Theme**: `light` (dark text on white) or `dark` (light text on near
  black).
- **Pages**: "One file" writes all pages into a single file per format;
  "A file per page" appends the page name (`mock_page0.png`,
  `mock_page1.png`, ...). Single-page drawings always use plain names.

At the bottom are **Save** and **Cancel**:

- **Save** stores the settings and saves the whole drawing to its file
  (prompting for a name only if untitled).
- **Cancel** restores the previous settings.

`Enter` activates the focused button, or triggers Save from any other
row. `Esc`, `q`, `S`, or a click outside cancels.

Settings are stored under an `export` section in the YAML file, omitted
when all values are defaults.

In multi-page exports, Markdown and HTML separate pages into blocks
headed `Page 0`, `Page 1`, and so on; PNG, JPEG, and SVG stack pages
vertically with a thin rule between them. Trailing empty pages are
omitted.

**Format notes:**

- **PNG and SVG** stay small, typically a few kilobytes for a
  full-screen drawing. **JPEG** is usually several times larger because
  it targets photographs rather than line art; monochrome JPEGs are
  written in grayscale to save space.
- **PNG and JPEG** embed the Go Mono font for consistent rendering across
  machines. Box borders, corners, shades, and widget symbols are drawn
  as geometric shapes so lines meet without gaps; arrowheads (`>`) and
  `ascii` `-`, `|`, `+` render as glyphs. Named colors map to fixed
  shades.
- **SVG** draws the same geometric shapes so lines stay crisp at any
  zoom. Text uses the viewer's monospace font with explicit spacing per
  run so columns align in any font.
- **HTML** wraps the drawing in a colored `<pre>` block rendered with
  the browser's monospace font (line joins depend on that font). To
  embed the diagram in another page, copy both the `<style>` tag and the
  `<pre>` block.
- **PIC** (`.pic`) is for troff and groff, such as man pages: run it
  through `groff -p`. **LaTeX** (`.tex`) is a TikZ picture; put
  `\usepackage{tikz}` in your preamble, and use xelatex or lualatex for
  characters outside ASCII. Both draw every shape as real lines,
  rectangles, ellipses and text, one unit per cell, so labels sit where
  they do on screen. Widgets go out as their characters.
- **Graphviz** (`.dot`) writes the drawing as a graph: shapes are nodes,
  with their kind, label, style and colors, and a line or arrow joined
  to a shape at both ends is an edge, with its label. Tables become HTML
  tables. Lines with a loose end, fills and paint have no place in a
  graph and are left out, with a comment that says how many. The nodes
  keep their places for `neato -n`; `dot` lays them out anew.

## Cmd keys in Ghostty

Terminal programs do not see macOS `Cmd` chords directly. To map `Cmd+S`
and `Cmd+N` to `^S` and `^N`, add to `~/.config/ghostty/config`:

```
keybind = super+s=text:\x13
keybind = super+n=text:\x0e
```

Ghostty normally binds `Cmd+N` to open a new window; the second line
overrides that in all programs.

asciidraw requests Shift+drag reporting from the terminal. If
`Shift+drag` still selects text in Ghostty, add
`mouse-shift-capture = true` to the same config file.

## The clipboard

System clipboard integration uses `pbcopy`/`pbpaste` on macOS,
PowerShell on Windows and WSL, and `wl-copy`/`wl-paste` (Wayland) or
`xclip`/`xsel` (X11) on Linux and the BSDs. Copying inside asciidraw
works without them, but pasting text from external apps requires one.

Over SSH, or when those tools are absent or fail, asciidraw writes to
the clipboard via OSC 52, supported by Ghostty, iTerm2, kitty, WezTerm,
Windows Terminal, and recent xterm. Under tmux, enable it with
`set -g set-clipboard on` in `~/.tmux.conf`. OSC 52 is write-only here,
so paste falls back to shapes copied inside asciidraw.

## Development

```sh
make check     # gofmt, go vet, tests with -race
make run       # build and run; make run FILE=mock.adraw opens a file
make snapshot  # build unsigned release packages into dist/
make help      # list all targets
```

The test suite drives the program against a simulated terminal screen:
clicking, dragging, and typing, then verifying shapes and saved files.

### Commits

Commit subjects follow [Conventional Commits](https://www.conventionalcommits.org).
Commits since the last tag determine the next version; the highest bump
wins:

| Subject | Bump | Example |
|---|---|---|
| `fix:` or `perf:` | patch | `v1.2.3` to `v1.2.4` |
| `feat:` | minor | `v1.2.3` to `v1.3.0` |
| any type with `!` (e.g., `feat!:`) | major | `v1.2.3` to `v2.0.0` |

A `BREAKING CHANGE:` line in the body also triggers a major bump (minor
before `v1.0.0`). Other types (`docs`, `test`, `refactor`, `build`,
`ci`, `chore`, `style`, `revert`) do not trigger a release unless
breaking. Optional scopes are allowed (e.g.,
`fix(clipboard): keep tabs when pasting`). Keep subjects to 72
characters or fewer.

Run `make hooks` once per clone to reject non-conforming subjects
locally (git-generated subjects starting with `Merge`, `Revert "`,
`fixup!`, `squash!`, or `amend!` are allowed). CI enforces the same
check on pushes and pull requests to `main`, checking only the newest
commit if the base cannot be determined.

### Releasing

Releasing requires macOS, GoReleaser, `opc`, a Developer ID Application
certificate in the keychain, and a `notarytool` profile (see
`scripts/macos-sign.sh`). It also reads two 1Password tokens:

- `op://infra/github-pat-wkoszek/token`: publish releases on
  `wkoszek/asciidraw` and push to `wkoszek/homebrew-tap`.
- `op://infra/gitea-pat-wkoszek/token`: trigger `tig` to sync the
  GitHub mirror.

Run `make rel` to cut a release. It drafts the new section in
`CHANGELOG.md`, opens it in `$EDITOR` so you can tighten it into plain
sentences, commits the changelog, pushes `main` to `tig`, and runs
`make release`. `make next` previews the next version beforehand.

The same steps individually:

```sh
make next       # print next version and commits since last tag
make changelog  # draft CHANGELOG.md section (edit, then commit)
git push tig main
make release
```

`make release` runs `make check`, tags `HEAD`, pushes the tag to `tig`,
triggers the GitHub mirror, and waits up to two minutes for the tag to
appear. Before tagging, it verifies that:

- you are on `main` with a clean working tree,
- `HEAD` matches `tig/main`, and
- `CHANGELOG.md` contains a section for the new version.

If non-conforming commits prevent automatic version selection,
`make rel` lists them and prints explicit override commands such as
`make rel BUMP=minor`. Pass `BUMP` again on reruns before the tag
exists; if a release fails after tagging, rerunning `make rel` reuses
the tag on `HEAD`.

`make release` copies the changelog section to `build/notes.md` and
invokes GoReleaser (`.goreleaser.yaml`) to build archives and Linux
packages, sign and notarize the macOS binary, publish the GitHub
release, and update the Homebrew tap cask.

Optional distribution channels are enabled via environment variables:
`PUBLISH_SCOOP=1` pushes to `wkoszek/scoop-bucket`, `PUBLISH_WINGET=1`
pushes to `wkoszek/winget-pkgs` and opens a PR on `microsoft/winget-pkgs`
(both require token access to those repositories), and `AUR_KEY` passes
the SSH private key to upload `asciidraw-bin`:

```sh
PUBLISH_SCOOP=1 PUBLISH_WINGET=1 AUR_KEY="$(cat ~/.ssh/aur)" make release
```

`make snapshot` builds every package unsigned into `dist/` without
publishing.

## License

BSD 2-Clause. See [LICENSE](LICENSE).
