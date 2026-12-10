package main

import "slices"

// A line or an arrow can bend at as many points as you like. Bends holds
// them in order from the start to the end; together with the two ends they
// are the line's control points. A line that bends runs each stretch
// between control points across and then up or down, or the other way
// round where an end attached to a shape's side needs it. A straight line
// runs each stretch at any angle.
//
// A selected line shows a handle in the middle of each stretch. Pulling it
// adds a bend there. Dragging a bend moves it, and a bend dragged back into
// line with its neighbors goes away.

// controlPoints are the start, the bends, and the end.
func (o object) controlPoints() [][2]int {
	pts := make([][2]int, 0, len(o.Bends)+2)
	pts = append(pts, [2]int{o.X0, o.Y0})
	pts = append(pts, o.Bends...)
	return append(pts, [2]int{o.X1, o.Y1})
}

// bendRoute is route for a line with bends: its legs end to end.
func (o object) bendRoute() [][2]int {
	pts := [][2]int{{o.X0, o.Y0}}
	for _, l := range o.legs() {
		pts = append(pts, l[1:]...)
	}
	return pts
}

// Which way a leg leaves or reaches a point.
const (
	anyWay = iota
	across
	upOrDown
)

// legs gives the corners from each control point to the next. Every bend
// is a corner: a leg leaves it the other way from how the leg before
// reached it. An end attached to a left or right side leaves or reaches it
// going across; one on a top or bottom, going up or down. One elbow does
// when it can; when the two ends of a leg both need the same way, it gets
// a Z with the middle run halfway between them.
func (o object) legs() [][][2]int {
	cps := o.controlPoints()
	last := len(cps) - 2
	way := func(an anchor) int {
		switch {
		case sideways(an):
			return across
		case upDown(an):
			return upOrDown
		}
		return anyWay
	}
	var out [][][2]int
	leave := way(o.From)
	for k := 0; k <= last; k++ {
		a, b := cps[k], cps[k+1]
		reach := anyWay
		if k == last {
			reach = way(o.To)
		}
		var l [][2]int
		switch {
		case a[0] == b[0] || a[1] == b[1]: // one straight run
			l = [][2]int{a, b}
		case leave == across && reach == across:
			mx := (a[0] + b[0]) / 2
			l = [][2]int{a, {mx, a[1]}, {mx, b[1]}, b}
		case leave == upOrDown && reach == upOrDown:
			my := (a[1] + b[1]) / 2
			l = [][2]int{a, {a[0], my}, {b[0], my}, b}
		case leave == upOrDown || reach == across:
			l = [][2]int{a, {a[0], b[1]}, b}
		default: // across first
			l = [][2]int{a, {b[0], a[1]}, b}
		}
		out = append(out, l)
		// The next leg turns from the way this one arrived.
		p, q := l[len(l)-2], l[len(l)-1]
		switch {
		case p[1] == q[1] && p[0] != q[0]:
			leave = upOrDown
		case p[0] == q[0] && p[1] != q[1]:
			leave = across
		default:
			leave = anyWay
		}
	}
	return out
}

func sideways(an anchor) bool { return an.ID != 0 && (an.Side == 'l' || an.Side == 'r') }
func upDown(an anchor) bool   { return an.ID != 0 && (an.Side == 't' || an.Side == 'b') }

// expand lists every cell along a path of straight runs across or down.
func expand(pts [][2]int) [][2]int {
	var cells [][2]int
	for k, q := range pts {
		if k == 0 {
			cells = append(cells, q)
			continue
		}
		p := cells[len(cells)-1]
		dx, dy := sign(q[0]-p[0]), sign(q[1]-p[1])
		for p != q {
			p = [2]int{p[0] + dx, p[1] + dy}
			cells = append(cells, p)
		}
	}
	return cells
}

// slantCells lists every cell along straight runs at any angle.
func slantCells(pts [][2]int) [][2]int {
	var cells [][2]int
	for k := 1; k < len(pts); k++ {
		eachCell(pts[k-1][0], pts[k-1][1], pts[k][0], pts[k][1], func(x, y int) {
			if n := len(cells); n == 0 || cells[n-1] != [2]int{x, y} {
				cells = append(cells, [2]int{x, y})
			}
		})
	}
	if len(cells) == 0 && len(pts) > 0 {
		cells = append(cells, pts[0])
	}
	return cells
}

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// stretch lists the cells from control point k to control point k+1.
func (o object) stretch(k int) [][2]int {
	switch {
	case o.straight():
		return slantCells(o.controlPoints()[k : k+2])
	case len(o.Bends) == 0:
		return expand(o.route()) // the whole line, Z or U and all
	}
	return expand(o.legs()[k])
}

// midHandle is the cell in the middle of stretch k, where pulling adds a
// bend. A stretch too short to have a middle has none.
// When the middle is under the line's label, the handle moves along the
// stretch to the nearest cell clear of it, so the label can still be
// clicked.
func (o object) midHandle(k int) ([2]int, bool) {
	cells := o.stretch(k)
	if len(cells) < 3 {
		return [2]int{}, false
	}
	m := len(cells) / 2
	for d := 0; d < len(cells); d++ {
		for _, i := range []int{m - d, m + d} {
			if i > 0 && i < len(cells)-1 && !o.onLineLabel(cells[i][0], cells[i][1]) {
				return cells[i], true
			}
		}
	}
	return [2]int{}, false
}

// bendHandleAt finds a bend, or the middle of a stretch, at (x, y).
func (o object) bendHandleAt(x, y int) handle {
	p := [2]int{x, y}
	for k, b := range o.Bends {
		if b == p {
			return handle{ok: true, bend: k + 1}
		}
	}
	for k := 0; k <= len(o.Bends); k++ {
		if m, ok := o.midHandle(k); ok && m == p {
			return handle{ok: true, bend: k + 1, insert: true}
		}
	}
	return handle{}
}

// dragBend moves a bend, or adds one, to (x, y).
func dragBend(o *object, h handle, x, y int) {
	i := h.bend - 1
	if h.insert {
		o.Bends = slices.Insert(o.Bends, i, [2]int{x, y})
	} else {
		o.Bends[i] = [2]int{x, y}
	}
}

// dropBends takes out bends that change nothing: one on top of a neighbor,
// or one between its neighbors on the run that joins them. For a line that
// bends, that run must go straight across or down; on a slant, a bend still
// makes two elbows.
func (o *object) dropBends() {
	for i := 0; i < len(o.Bends); {
		cps := o.controlPoints()
		a, b, c := cps[i], cps[i+1], cps[i+2]
		inLine := between(a, b, c)
		if !o.straight() { // a bent line only runs across and down
			inLine = inLine && (a[0] == c[0] || a[1] == c[1])
		}
		if b == a || b == c || inLine {
			o.Bends = slices.Delete(o.Bends, i, i+1)
			continue
		}
		i++
	}
	if len(o.Bends) == 0 {
		o.Bends = nil
	}
}

// between says whether b sits on the straight run from a to c.
func between(a, b, c [2]int) bool {
	cross := (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
	return cross == 0 &&
		min(a[0], c[0]) <= b[0] && b[0] <= max(a[0], c[0]) &&
		min(a[1], c[1]) <= b[1] && b[1] <= max(a[1], c[1])
}

// lineBounds is the rectangle around a line's control points.
func (o object) lineBounds() (x, y, w, h int) {
	x0, y0, x1, y1 := o.X0, o.Y0, o.X0, o.Y0
	for _, p := range o.controlPoints() {
		x0, y0 = min(x0, p[0]), min(y0, p[1])
		x1, y1 = max(x1, p[0]), max(y1, p[1])
	}
	return x0, y0, x1 - x0 + 1, y1 - y0 + 1
}
