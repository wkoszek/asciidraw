package main

// Three shapes for flowcharts and architecture drawings, each sized by its
// rectangle like a box, with a label inside and room for lines to attach:
//
//	diamond: a decision      cylinder: a database    note: a dog-eared page
//
//	       ╱╲                ╭──────────╮            ┌───────╲
//	     ╱    ╲              │╰────────╯│            │        ╲
//	   ╱  Yes?  ╲            │    DB    │            │  todo  │
//	   ╲        ╱            │          │            │        │
//	     ╲    ╱              ╰──────────╯            └────────┘
//	       ╲╱

// diamondRows gives, for each row of a diamond, the x of its left and
// right edge. The tips pair up on the top and bottom rows, and the sides
// come in by the same number of columns on every row.
func diamondRows(x0, y0, x1, y1 int) [][2]int {
	h := y1 - y0 + 1
	half := (h + 1) / 2 // rows from the top tip to the widest row
	cl := (x0 + x1) / 2
	rows := make([][2]int, h)
	for k := 0; k < half; k++ {
		l := cl
		if half > 1 {
			l = cl - ((cl-x0)*k+(half-1)/2)/(half-1)
		}
		r := x0 + x1 - l
		if r <= l {
			r = l + 1 // an odd width still gets a two-cell tip
		}
		rows[k] = [2]int{l, r}
		rows[h-1-k] = [2]int{l, r}
	}
	return rows
}

func drawDiamond(c *canvas, x0, y0, x1, y1 int, st boxStyle) {
	x0, x1 = order(x0, x1)
	y0, y1 = order(y0, y1)
	if x1-x0 < 3 || y1-y0 < 1 {
		drawBox(c, x0, y0, x1, y1, st) // too small to slant
		return
	}
	rows := diamondRows(x0, y0, x1, y1)
	h := len(rows)
	for k, lr := range rows {
		y := y0 + k
		l, r := st.up, st.down // the top half: ╱ on the left, ╲ on the right
		switch {
		case h%2 == 1 && k == h/2: // the widest row of an odd diamond
			l, r = '<', '>'
		case k >= (h+1)/2:
			l, r = st.down, st.up
		}
		c.set(lr[0], y, l)
		c.set(lr[1], y, r)
	}
}

// inDiamond says whether (x, y) is strictly inside a diamond's edges.
func inDiamond(x0, y0, x1, y1, x, y int) bool {
	if y < y0 || y > y1 {
		return false
	}
	lr := diamondRows(x0, y0, x1, y1)[y-y0]
	return x > lr[0] && x < lr[1]
}

// cylinderStyle is the style a cylinder draws with: rounded where the style
// has nothing rounder, and ' and . in ascii.
func cylinderStyle(st boxStyle) boxStyle {
	switch st.tl {
	case '┌':
		st.tl, st.tr, st.bl, st.br = '╭', '╮', '╰', '╯'
	case '+':
		st.tl, st.tr, st.bl, st.br = '.', '.', '\'', '\''
	}
	return st
}

func drawCylinder(c *canvas, x0, y0, x1, y1 int, st boxStyle) {
	x0, x1 = order(x0, x1)
	y0, y1 = order(y0, y1)
	if x1-x0 < 3 || y1-y0 < 2 {
		drawBox(c, x0, y0, x1, y1, st)
		return
	}
	cs := cylinderStyle(st)
	drawBox(c, x0, y0, x1, y1, cs)
	// The rim: the near edge of the top, just under it.
	c.line(x0+1, y0+1, armU|armR, cs)
	for x := x0 + 2; x < x1-1; x++ {
		c.line(x, y0+1, armL|armR, cs)
	}
	c.line(x1-1, y0+1, armU|armL, cs)
}

func drawNote(c *canvas, x0, y0, x1, y1 int, st boxStyle) {
	x0, x1 = order(x0, x1)
	y0, y1 = order(y0, y1)
	if x1-x0 < 3 || y1-y0 < 2 {
		drawBox(c, x0, y0, x1, y1, st)
		return
	}
	// A box with its top right corner folded down: the top stops two
	// short, a slant cuts across, and the right side starts two down.
	c.line(x0, y0, armR|armD, st)
	for x := x0 + 1; x < x1-1; x++ {
		c.line(x, y0, armL|armR, st)
	}
	c.set(x1-1, y0, st.down)
	c.set(x1, y0+1, st.down)
	for y := y0 + 1; y < y1; y++ {
		c.line(x0, y, armU|armD, st)
		if y > y0+1 {
			c.line(x1, y, armU|armD, st)
		}
	}
	c.line(x0, y1, armR|armU, st)
	for x := x0 + 1; x < x1; x++ {
		c.line(x, y1, armL|armR, st)
	}
	c.line(x1, y1, armL|armU, st)
}

// fitDiamond grows a diamond until every letter of its label sits inside
// its edges, keeping it about twice as wide as it is tall, so its sides
// slant evenly.
func (o *object) fitDiamond() {
	fits := func() bool {
		for k, line := range o.Text {
			x, y := o.labelStart(k)
			n := max(runeLen(line), 1)
			if !inDiamond(o.X0, o.Y0, o.X1, o.Y1, x-1, y) || !inDiamond(o.X0, o.Y0, o.X1, o.Y1, x+n, y) {
				return false
			}
		}
		return true
	}
	for i := 0; i < 400 && !fits(); i++ {
		if o.X1-o.X0+1 < 2*(o.Y1-o.Y0+1) {
			o.X1++
		} else {
			o.Y1++
		}
	}
}
