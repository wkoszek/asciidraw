# The `.adraw` file format

This file covers the `.adraw` format for people who edit drawings by hand,
script them, or read them with other tools. For using asciidraw, see
[README.md](README.md).

An `.adraw` file is YAML containing a list of pages, each with a list of
objects. `.yaml` and `.yml` extensions work identically and are
preserved. Coordinates are 0-based columns and rows from the top left,
and styles are stored by name for easy hand editing. asciidraw starts
every file it saves with a comment naming its version and linking here;
YAML ignores it, and so does asciidraw when it reads the file:

```yaml
# created with asciidraw v0.6.3 - https://github.com/wkoszek/asciidraw/. File format: https://raw.githubusercontent.com/wkoszek/asciidraw/main/README.adraw.md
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
