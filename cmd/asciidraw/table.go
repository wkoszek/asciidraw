package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// A table is rows of cells with lines between the columns:
//
//	┌──────┬───────┐
//	│ Name │ Value │
//	├──────┼───────┤
//	│ a    │ 1     │
//	│ b    │ 2     │
//	└──────┴───────┘
//
// Text holds the rows, cells split by tabs. Each column is at least as
// wide as its widest cell. Value
// picks the lines between rows: one under the first row, one between every
// row, or none. Space steps through them.
//
// A drag on a corner makes the table wider, sharing the room out among the
// columns, or taller, with more empty rows. It never gets narrower than
// its text, and never loses a row with text in it.
//
// Enter, or a click on a selected table, edits a cell. Tab and Shift-Tab
// go to the next and previous cell, Enter to the cell below; past the last
// one they add a row. ^R and ^L add a row below and a column to the right,
// ^K and ^W delete the row and the column. ^F sets the column left,
// centered or right. Pasting text fills the cells:
// a tab goes to the next cell, a new line to the next row.

const (
	rulesHeader = iota // a line under the first row
	rulesAll           // a line between every row
	rulesNone          // no lines between rows
	rulesModes
)

var rulesNames = []string{"a line under the first row", "a line between every row", "no lines between rows"}

const minCellW = 3 // an empty cell is still big enough to click

func isTable(kind string) bool { return kind == "table" }

// newTable makes a table with cols columns and rows rows, the first row
// headings.
func newTable(cols, rows int) []string {
	head := make([]string, cols)
	for c := range head {
		head[c] = fmt.Sprintf("Col %d", c+1)
	}
	if cols == 2 {
		head = []string{"Name", "Value"}
	}
	out := []string{strings.Join(head, "\t")}
	for r := 1; r < rows; r++ {
		out = append(out, strings.Repeat("\t", cols-1))
	}
	return out
}

// tableCells gives the cells, every row as long as the longest.
func (o object) tableCells() [][]string {
	n := 1
	var rows [][]string
	for _, line := range o.Text {
		r := strings.Split(line, "\t")
		n = max(n, len(r))
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		rows = [][]string{{""}}
	}
	for i := range rows {
		for len(rows[i]) < n {
			rows[i] = append(rows[i], "")
		}
	}
	return rows
}

func (o *object) setCells(rows [][]string) {
	o.Text = o.Text[:0:0]
	for _, r := range rows {
		o.Text = append(o.Text, strings.Join(r, "\t"))
	}
	o.fitTable()
}

// tableGrid is where a table's lines run: the x of each column line, the y
// of each row of text, and whether a line runs above each row of text.
type tableGrid struct {
	colX  []int // the left line of each column, then the right edge
	rowY  []int // each row of text
	ruleY []int // every line across, top and bottom included
}

// colWidths is how wide each column's text is: its widest cell, but at
// least minCellW.
func (o object) colWidths() []int {
	cells := o.tableCells()
	ws := make([]int, len(cells[0]))
	for c := range ws {
		ws[c] = minCellW
		for _, r := range cells {
			ws[c] = max(ws[c], runeLen(r[c]))
		}
	}
	return ws
}

// naturalWidth is the narrowest the table can be: its text, a space each
// side of every cell, and the lines.
func naturalWidth(ws []int) int {
	w := 1
	for _, cw := range ws {
		w += cw + 3
	}
	return w
}

// grid lays the table out. A table wider than its text, from a drag on a
// corner, shares the extra columns out evenly, the leftmost first.
func (o object) grid() tableGrid {
	cells := o.tableCells()
	ws := o.colWidths()
	if extra := o.X1 - o.X0 + 1 - naturalWidth(ws); extra > 0 {
		for c := range ws {
			ws[c] += extra / len(ws)
			if c < extra%len(ws) {
				ws[c]++
			}
		}
	}
	var g tableGrid
	x := o.X0
	for _, w := range ws {
		g.colX = append(g.colX, x)
		x += w + 3 // a space each side, and the line
	}
	g.colX = append(g.colX, x)
	y := o.Y0
	g.ruleY = append(g.ruleY, y)
	for r := range cells {
		if r > 0 && (o.Value == rulesAll || o.Value == rulesHeader && r == 1) {
			y++
			g.ruleY = append(g.ruleY, y)
		}
		y++
		g.rowY = append(g.rowY, y)
	}
	g.ruleY = append(g.ruleY, y+1)
	return g
}

// fitTable keeps the table at least as wide as X1 asks, and never
// narrower than its text, and sets Y1 to the bottom of its last row. The
// top left corner stays put.
func (o *object) fitTable() {
	o.Value = min(max(o.Value, 0), rulesModes-1)
	o.X1 = o.X0 + max(o.X1-o.X0+1, naturalWidth(o.colWidths())) - 1
	g := o.grid()
	o.Y1 = g.ruleY[len(g.ruleY)-1]
}

// resizeTable is a drag on a corner to (x, y). The opposite corner stays
// put; the table takes the width and height between them, but never less
// than its text needs, so a drag past that corner stops the table at its
// smallest instead of turning it over.
func (o *object) resizeTable(h handle, x, y int) {
	fx, fy := o.X0, o.Y0 // the corner that stays
	if !h.x1 {
		fx = o.X1
	}
	if !h.y1 {
		fy = o.Y1
	}
	w, ht := max(x-fx+1, 1), max(y-fy+1, 1)
	if !h.x1 {
		w = max(fx-x+1, 1)
	}
	if !h.y1 {
		ht = max(fy-y+1, 1)
	}
	o.X0, o.Y0, o.X1, o.Y1 = 0, 0, w-1, 0
	o.stretchTable(ht)
	left, top := fx, fy
	if !h.x1 {
		left = fx - (o.X1 - o.X0)
	}
	if !h.y1 {
		top = fy - (o.Y1 - o.Y0)
	}
	o.move(max(left, 0), max(top, 0))
}

// stretchTable is a corner drag that asked for height h: rows can't
// stretch, so the table gains empty rows at the bottom until it is that
// tall, or loses empty ones until it fits. A row with text stays.
func (o *object) stretchTable(h int) {
	o.fitTable()
	for o.Y1-o.Y0+1 < h {
		o.Text = append(o.Text, strings.Repeat("\t", len(o.colWidths())-1))
		o.fitTable()
	}
	for len(o.Text) > 1 && o.Y1-o.Y0+1 > h && strings.Trim(o.Text[len(o.Text)-1], "\t ") == "" {
		o.Text = o.Text[:len(o.Text)-1]
		o.fitTable()
	}
}

func drawTable(c *canvas, o object, st boxStyle) {
	g := o.grid()
	x1, y1 := o.X1, o.Y1
	isRule := map[int]bool{}
	for _, y := range g.ruleY {
		isRule[y] = true
	}
	isCol := map[int]bool{}
	for _, x := range g.colX {
		isCol[x] = true
	}
	for y := o.Y0; y <= y1; y++ {
		for x := o.X0; x <= x1; x++ {
			var arms uint8
			if isRule[y] {
				if x > o.X0 {
					arms |= armL
				}
				if x < x1 {
					arms |= armR
				}
			}
			if isCol[x] {
				if y > o.Y0 {
					arms |= armU
				}
				if y < y1 {
					arms |= armD
				}
			}
			if arms != 0 {
				c.line(x, y, arms, st)
			} else {
				c.set(x, y, ' ') // the cells are solid, so a click on one finds the table
			}
		}
	}
	for r, row := range o.tableCells() {
		for col, s := range row {
			x := g.cellX(o, col, s)
			for i, ch := range []rune(s) {
				c.set(x+i, g.rowY[r], ch)
			}
		}
	}
}

// cellAt finds the cell at (x, y), if there is one there.
func (o object) cellAt(x, y int) (row, col int, ok bool) {
	g := o.grid()
	row = slices.Index(g.rowY, y)
	if row < 0 {
		return 0, 0, false
	}
	for c := 0; c+1 < len(g.colX); c++ {
		if x > g.colX[c] && x < g.colX[c+1] {
			return row, c, true
		}
	}
	return 0, 0, false
}

func (o object) tableLabel() string {
	cells := o.tableCells()
	return fmt.Sprintf("%-6s %d×%d %q", "Table", len(cells[0]), len(cells), strings.TrimSpace(cells[0][0]))
}

// ---- editing ----

// The typing cursor in a table: a.tl is the row, a.tcol the column, and
// a.tc the place in the cell.

func (a *app) editTable(i, row, col int) {
	a.typing, a.edit, a.typed = true, i, false
	a.setSelection([]int{i}, i)
	a.tl, a.tcol = row, col
	a.tc = runeLen(a.objs[i].tableCells()[row][col])
	a.say("Tab next cell, Enter below; ^R ^L add row, column; ^K ^W delete; ^F align.")
}

func (a *app) editingTable() bool {
	return a.typing && a.edit >= 0 && a.edit < len(a.objs) && isTable(a.objs[a.edit].Kind)
}

func (a *app) tableCursor() (int, int) {
	o := a.objs[a.edit]
	g := o.grid()
	return g.cellX(o, a.tcol, o.tableCells()[a.tl][a.tcol]) + a.tc, g.rowY[a.tl]
}

// ---- alignment ----

// Each column sits left, centered or right in its cells: one letter per
// column in Align, l, c or r. A column with no letter sits left.

var colAlignNames = map[byte]string{'l': "left", 'c': "centered", 'r': "right"}

func (o object) colAlign(col int) byte {
	if col < len(o.Align) {
		return o.Align[col]
	}
	return 'l'
}

// setAlign gives column col the alignment a, and drops the letters that
// change nothing.
func (o *object) setAlign(col int, a byte) {
	b := []byte(o.Align)
	for len(b) <= col {
		b = append(b, 'l')
	}
	b[col] = a
	o.Align = strings.TrimRight(string(b), "l")
}

// cellX is where text s starts in column col.
func (g tableGrid) cellX(o object, col int, s string) int {
	x, room := g.colX[col]+2, g.colX[col+1]-g.colX[col]-3-runeLen(s)
	switch o.colAlign(col) {
	case 'c':
		x += room / 2
	case 'r':
		x += room
	}
	return x
}

// alignColumn is ^F: the column under the cursor goes left, centered,
// right, and round again.
func (a *app) alignColumn() {
	a.typeSnapshot()
	o := &a.objs[a.edit]
	next := map[byte]byte{'l': 'c', 'c': 'r', 'r': 'l'}[o.colAlign(a.tcol)]
	o.setAlign(a.tcol, next)
	a.say(fmt.Sprintf("Column %d: %s. ^F for the next.", a.tcol+1, colAlignNames[next]))
}

// moveAligns keeps the letters with their columns when one is added at
// col (add true) or deleted there.
func (o *object) moveAligns(col int, add bool) {
	b := []byte(o.Align)
	for len(b) <= col {
		b = append(b, 'l')
	}
	if add {
		b = slices.Insert(b, col, 'l')
	} else {
		b = slices.Delete(b, col, col+1)
	}
	o.Align = strings.TrimRight(string(b), "l")
}

// changeCells replaces the cells with what f makes of them, with an undo
// step for the first change in a run of typing, and puts the cursor back in
// range.
func (a *app) changeCells(f func([][]string) [][]string) {
	a.typeSnapshot()
	o := &a.objs[a.edit]
	o.setCells(f(o.tableCells()))
	cells := o.tableCells()
	a.tl = min(max(a.tl, 0), len(cells)-1)
	a.tcol = min(max(a.tcol, 0), len(cells[0])-1)
	a.tc = min(max(a.tc, 0), runeLen(cells[a.tl][a.tcol]))
	a.reattach(nil) // lines on its sides follow its new size
}

// goCell moves to a cell, with the cursor at the end of its text.
func (a *app) goCell(row, col int) {
	cells := a.objs[a.edit].tableCells()
	a.tl, a.tcol = row, col
	a.tc = runeLen(cells[row][col])
}

func (a *app) addRow(at int) {
	a.changeCells(func(cells [][]string) [][]string {
		return slices.Insert(cells, at, make([]string, len(cells[0])))
	})
}

func (a *app) addCol(at int) {
	a.changeCells(func(cells [][]string) [][]string {
		for r := range cells {
			cells[r] = slices.Insert(cells[r], at, "")
		}
		return cells
	})
	a.objs[a.edit].moveAligns(at, true)
}

// nextCell goes to the next cell, adding a row after the last one.
func (a *app) nextCell() {
	cells := a.objs[a.edit].tableCells()
	switch {
	case a.tcol+1 < len(cells[0]):
		a.goCell(a.tl, a.tcol+1)
	case a.tl+1 < len(cells):
		a.goCell(a.tl+1, 0)
	default:
		a.addRow(len(cells))
		a.goCell(a.tl+1, 0)
	}
}

// cellBelow goes down a row, adding one under the last.
func (a *app) cellBelow() {
	if a.tl+1 >= len(a.objs[a.edit].tableCells()) {
		a.addRow(a.tl + 1)
	}
	a.goCell(a.tl+1, a.tcol)
}

// tableRune types into the cell. A tab and a new line, from a paste, move
// on to the next cell and the next row.
// pasteCells fills the cells from the cursor's cell with rows of text,
// cells split by tabs, the way a spreadsheet takes a paste: each one
// replaces what was there, and the table grows to hold them all.
func (a *app) pasteCells(text string) {
	text = strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	lines := strings.Split(text, "\n")
	r0, c0 := a.tl, a.tcol
	a.changeCells(func(cells [][]string) [][]string {
		for i, line := range lines {
			for j, s := range strings.Split(line, "\t") {
				r, c := r0+i, c0+j
				for len(cells) <= r {
					cells = append(cells, make([]string, len(cells[0])))
				}
				for len(cells[0]) <= c {
					for k := range cells {
						cells[k] = append(cells[k], "")
					}
				}
				cells[r][c] = s
			}
		}
		return cells
	})
	last := strings.Split(lines[len(lines)-1], "\t")
	a.goCell(r0+len(lines)-1, c0+len(last)-1)
}

func (a *app) tableRune(r rune) {
	switch r {
	case '\t':
		a.nextCell()
	case '\n':
		a.cellBelow()
		a.goCell(a.tl, 0)
	case '\r':
	default:
		a.changeCells(func(cells [][]string) [][]string {
			s := []rune(cells[a.tl][a.tcol])
			cells[a.tl][a.tcol] = string(slices.Insert(s, a.tc, r))
			return cells
		})
		a.tc++
	}
}

func (a *app) tableKey(ev *tcell.EventKey) {
	cells := a.objs[a.edit].tableCells()
	cell := []rune(cells[a.tl][a.tcol])
	switch ev.Key() {
	case tcell.KeyEscape:
		a.stopTyping()
	case tcell.KeyRune:
		a.tableRune(ev.Rune())
	case tcell.KeyTab:
		a.nextCell()
	case tcell.KeyBacktab:
		switch {
		case a.tcol > 0:
			a.goCell(a.tl, a.tcol-1)
		case a.tl > 0:
			a.goCell(a.tl-1, len(cells[0])-1)
		}
	case tcell.KeyEnter:
		a.cellBelow()
	case tcell.KeyUp:
		if a.tl > 0 {
			a.tl--
			a.tc = min(a.tc, runeLen(cells[a.tl][a.tcol]))
		}
	case tcell.KeyDown:
		if a.tl+1 < len(cells) {
			a.tl++
			a.tc = min(a.tc, runeLen(cells[a.tl][a.tcol]))
		}
	case tcell.KeyLeft:
		switch {
		case a.tc > 0:
			a.tc--
		case a.tcol > 0:
			a.goCell(a.tl, a.tcol-1)
		}
	case tcell.KeyRight:
		switch {
		case a.tc < len(cell):
			a.tc++
		case a.tcol+1 < len(cells[0]):
			a.tcol, a.tc = a.tcol+1, 0
		}
	case tcell.KeyHome:
		a.tc = 0
	case tcell.KeyEnd:
		a.tc = len(cell)
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if at := a.tc; at > 0 {
			a.tc-- // first: changeCells keeps the cursor inside the shorter cell
			a.changeCells(func(cells [][]string) [][]string {
				cells[a.tl][a.tcol] = string(slices.Delete(cell, at-1, at))
				return cells
			})
		}
	case tcell.KeyDelete:
		if a.tc < len(cell) {
			a.changeCells(func(cells [][]string) [][]string {
				cells[a.tl][a.tcol] = string(slices.Delete(cell, a.tc, a.tc+1))
				return cells
			})
		}
	case tcell.KeyCtrlR:
		a.addRow(a.tl + 1)
		a.goCell(a.tl+1, a.tcol)
	case tcell.KeyCtrlL:
		a.addCol(a.tcol + 1)
		a.goCell(a.tl, a.tcol+1)
	case tcell.KeyCtrlK:
		if len(cells) == 1 {
			a.sayErr("A table keeps at least one row. x deletes the table.")
			return
		}
		row := a.tl
		a.changeCells(func(cells [][]string) [][]string { return slices.Delete(cells, row, row+1) })
		a.goCell(a.tl, a.tcol)
	case tcell.KeyCtrlW:
		if len(cells[0]) == 1 {
			a.sayErr("A table keeps at least one column. x deletes the table.")
			return
		}
		col := a.tcol
		a.changeCells(func(cells [][]string) [][]string {
			for r := range cells {
				cells[r] = slices.Delete(cells[r], col, col+1)
			}
			return cells
		})
		a.objs[a.edit].moveAligns(col, false)
		a.goCell(a.tl, a.tcol)
	case tcell.KeyCtrlF:
		a.alignColumn()
	}
}

// nextRules is Space on a table: the next way of drawing lines between rows.
func (o *object) nextRules() string {
	o.Value = (o.Value + 1) % rulesModes
	o.fitTable()
	return rulesNames[o.Value]
}
