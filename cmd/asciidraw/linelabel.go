package main

// A line or an arrow can carry a label, such as "yes" on a flowchart
// arrow. It sits on the middle of the line, centered on it, with a space
// each side so the line breaks around it:
//
//	──── yes ────>
//
// It lives in the line's Text, like a box label, so it moves and copies
// with the line. Enter on a selected line, or a click on its label, types
// it.

// pathCells lists every cell the line runs through, start to end.
func (o object) pathCells() [][2]int {
	if o.straight() {
		return slantCells(o.controlPoints())
	}
	return expand(o.route())
}

// lineMiddle is the cell halfway along the line.
func (o object) lineMiddle() (int, int) {
	cells := o.pathCells()
	m := cells[len(cells)/2]
	return m[0], m[1]
}

// lineLabelStart is where row k of the label starts: centered across the
// middle cell, with the rows centered down it.
func (o object) lineLabelStart(k int) (int, int) {
	mx, my := o.lineMiddle()
	return mx - runeLen(o.Text[k])/2, my - (len(o.Text)-1)/2 + k
}

// lineLabelBox is the rectangle the label covers, its spaces included,
// or ok false when there is no label.
func (o object) lineLabelBox() (x0, y0, x1, y1 int, ok bool) {
	if len(o.Text) == 0 {
		return 0, 0, 0, 0, false
	}
	x0, y0 = 1<<30, 1<<30
	x1, y1 = -1<<30, -1<<30
	for k, line := range o.Text {
		x, y := o.lineLabelStart(k)
		x0, x1 = min(x0, x-1), max(x1, x+runeLen(line))
		y0, y1 = min(y0, y), max(y1, y)
	}
	return x0, y0, x1, y1, true
}

func (o object) onLineLabel(x, y int) bool {
	x0, y0, x1, y1, ok := o.lineLabelBox()
	return ok && x >= x0 && x <= x1 && y >= y0 && y <= y1
}

func drawLineLabel(c *canvas, o object) {
	for k, line := range o.Text {
		x, y := o.lineLabelStart(k)
		for j, r := range []rune(" " + line + " ") { // the spaces break the line
			c.set(x-1+j, y, r)
		}
	}
}

// lineLabelCursor is where the next typed letter goes.
func (o object) lineLabelCursor() (int, int) {
	if len(o.Text) == 0 {
		return o.lineMiddle()
	}
	k := len(o.Text) - 1
	x, y := o.lineLabelStart(k)
	return x + runeLen(o.Text[k]), y
}
