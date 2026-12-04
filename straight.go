package main

import "fmt"

// A line or an arrow either bends once, at right angles, or runs straight
// from end to end at any angle. A straight line walks its cells with
// Bresenham's algorithm, and each cell shows the step that led into it:
// ─ across, │ up or down, ╱ or ╲ on a slant. A shallow line comes out as
// runs of ─ joined by ╲, a steep one as runs of │.

const (
	routeBend = iota
	routeStraight
)

// routes are the ways a line can run. The first is the default, so
// drawings saved before there was a choice keep their lines as they were.
var routes = []struct{ name, sample, help string }{
	{"bend", "──┐", "one turn"},
	{"straight", "╲", "any angle"},
}

func routeIndex(name string) (int, bool) {
	if name == "" {
		return routeBend, true
	}
	for i, r := range routes {
		if r.name == name {
			return i, true
		}
	}
	return 0, false
}

// straight says whether a line runs straight rather than bending.
func (o object) straight() bool { return isLine(o.Kind) && o.Route == routeStraight }

// drawStraight draws a straight line from (x0, y0) to (x1, y1). A line
// straight across or down is drawn as a bent line would be, so it joins
// other lines the same way.
func drawStraight(c *canvas, x0, y0, x1, y1 int, st boxStyle, start, end bool) {
	if x0 == x1 || y0 == y1 {
		drawPath(c, [][2]int{{x0, y0}, {x1, y1}}, st, start, end)
		return
	}
	var cells [][2]int
	eachCell(x0, y0, x1, y1, func(x, y int) { cells = append(cells, [2]int{x, y}) })
	n := len(cells)
	// step is the move into cell k; the first cell takes the move out of it.
	step := func(k int) (int, int) {
		if k == 0 {
			k = 1
		}
		return cells[k][0] - cells[k-1][0], cells[k][1] - cells[k-1][1]
	}
	for k, p := range cells {
		dx, dy := step(k)
		switch {
		case dy == 0 || dx == 0:
			// Arms toward the neighbors in line with it, so an end on a box
			// edge joins it as a tee.
			var arms uint8
			for _, j := range []int{k - 1, k + 1} {
				if j < 0 || j >= n {
					continue
				}
				q := cells[j]
				switch {
				case q[1] == p[1] && q[0] > p[0]:
					arms |= armR
				case q[1] == p[1] && q[0] < p[0]:
					arms |= armL
				case q[0] == p[0] && q[1] > p[1]:
					arms |= armD
				case q[0] == p[0] && q[1] < p[1]:
					arms |= armU
				}
			}
			if arms == 0 {
				arms = armL | armR
				if dx == 0 {
					arms = armU | armD
				}
			}
			c.line(p[0], p[1], arms, st)
		case c.othersLine(p[0], p[1]):
			// A slant can't join a box edge or another line, so the edge
			// stays whole where the line meets or crosses it.
		case dx*dy > 0:
			c.set(p[0], p[1], st.down) // falls to the right: ╲
		default:
			c.set(p[0], p[1], st.up) // rises to the right: ╱
		}
	}
	// A head points the way the line mostly runs. A cell is about twice as
	// tall as it is wide, so a line counts as running across until it climbs
	// one row for every two columns.
	head := func(p [2]int, dx, dy int) {
		var r rune
		switch {
		case abs(dx) >= 2*abs(dy) && dx < 0:
			r = '<'
		case abs(dx) >= 2*abs(dy):
			r = '>'
		case dy < 0:
			r = '^'
		default:
			r = 'v'
		}
		c.set(p[0], p[1], r)
	}
	if end {
		head(cells[n-1], x1-x0, y1-y0)
	}
	if start {
		head(cells[0], x0-x1, y0-y1)
	}
}

// snapStraight moves (x, y) so the line from the anchor runs straight
// across, straight down, or on a clean slant of one row per column,
// whichever is nearest.
func snapStraight(ax, ay, x, y int) (int, int) {
	dx, dy := x-ax, y-ay
	adx, ady := abs(dx), abs(dy)
	switch {
	case 2*ady < adx:
		return x, ay
	case 2*adx < ady:
		return ax, y
	}
	n := (adx + ady) / 2
	sx, sy := 1, 1
	if dx < 0 {
		sx = -1
	}
	if dy < 0 {
		sy = -1
	}
	if sx < 0 { // never past the left or top edge
		n = min(n, ax)
	}
	if sy < 0 {
		n = min(n, ay)
	}
	return ax + sx*n, ay + sy*n
}

// restyleRoute gives the selected lines and arrows the route picked for
// new ones.
func (a *app) restyleRoute() {
	before := cloneObjs(a.objs)
	changed := false
	for _, i := range a.selected() {
		if isLine(a.objs[i].Kind) && a.objs[i].Route != a.route {
			a.objs[i].Route = a.route
			changed = true
		}
	}
	if changed {
		a.commit(before)
	}
}

// routeNote is the status bar's word on how new lines run.
func (a *app) routeNote(tool int) string {
	if tool != toolLine && tool != toolArrow {
		return ""
	}
	return fmt.Sprintf("  %s %s", routes[a.previewRoute()].sample, routes[a.previewRoute()].name)
}
