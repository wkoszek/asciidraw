package main

import (
	"fmt"
	"sort"
	"strings"
)

// object is one shape on the canvas. Boxes, ovals, lines, arrows and
// widgets use both points; text sits at (X0, Y0).
type object struct {
	Kind  string // "box", "line", "arrow", "text"
	Name  string // what the panel calls it, like "sidebar"; see name.go
	X0    int
	Y0    int
	X1    int
	Y1    int
	Style int // index into styles
	Text  []string
	Value int    // widget state: checked, active tab, or percent
	Group int    // shapes with the same nonzero Group move and select together
	ID    int    // stable name, for lines to attach to; see connect.go
	From  anchor // what a line's start is attached to
	To    anchor // what a line's end is attached to
	FG    string // text color by name, "" for the default; see color.go
	BG    string // background color by name

	HAlign, VAlign int      // where a box's or oval's label sits: -1 left/top, 0 center, 1 right/bottom
	Layer          int      // 0 to 61, named 0-9, a-z, A-Z; see layers.go
	Heads          int      // which ends of an arrow get a head; index into heads
	Char           rune     // a paint stroke's character; see pen.go
	Route          int      // how a line or arrow runs: bends once, or straight; see straight.go
	Bends          [][2]int // a line's bend points, start to end; see bends.go
	Align          string   // a table's columns: l, c or r each; see table.go
}

// heads are the ways an arrow can end. The first is the default, so a
// drawing saved before there was a choice keeps its arrows as they were.
var heads = []struct{ name, sample string }{
	{"end", "─────>"},
	{"start", "<─────"},
	{"both", "<────>"},
	{"none", "──────"},
}

// headAt says whether the arrow has a head on its start or its end.
func (o object) headAt(end bool) bool {
	if o.Kind != "arrow" {
		return false
	}
	switch heads[min(max(o.Heads, 0), len(heads)-1)].name {
	case "both":
		return true
	case "start":
		return !end
	case "end":
		return end
	}
	return false
}

var kindNames = map[string]string{"box": "Box", "oval": "Oval", "line": "Line", "arrow": "Arrow", "text": "Text", "fill": "Fill", "paint": "Paint", "table": "Table", "diamond": "Diamond", "cylinder": "Cylinder", "note": "Note"}

func init() {
	for k, d := range widgets {
		kindNames[k] = d.name
	}
}

// boxy kinds are sized by a rectangle and have four corner handles.
func (o object) boxy() bool {
	return hasLabel(o.Kind) || o.Kind == "fill" || isWidget(o.Kind) || isTable(o.Kind)
}

// fillPatterns are the shades a fill cycles through with Space.
var fillPatterns = [][]rune{
	{'.', ':', '%', '#'}, // ascii
	{'░', '▒', '▓', '█'}, // the other styles
}

// nextShade steps a fill through all eight shades: ░ ▒ ▓ █, then . : % #.
// The style picks the set: ascii for the dots, line for the blocks.
func (o *object) nextShade() {
	n := len(fillPatterns[0])
	i := min(max(o.Value, 0), n-1)
	if o.Style == 0 {
		i += n
	}
	i = (i + 1) % (2 * n)
	o.Value, o.Style = i%n, 1
	if i >= n {
		o.Style = 0
	}
}

func (o object) fillRune() rune {
	set := fillPatterns[1]
	if o.Style == 0 {
		set = fillPatterns[0]
	}
	return set[min(max(o.Value, 0), len(set)-1)]
}

// squarable kinds turn square or round with Shift.
func (o object) squarable() bool { return o.Kind == "box" || o.Kind == "oval" || o.Kind == "diamond" }

func (o object) clone() object {
	if o.Text != nil {
		o.Text = append([]string(nil), o.Text...)
	}
	if o.Bends != nil {
		o.Bends = append([][2]int(nil), o.Bends...)
	}
	return o
}

func cloneObjs(objs []object) []object {
	if objs == nil {
		return nil
	}
	out := make([]object, len(objs))
	for i, o := range objs {
		out[i] = o.clone()
	}
	return out
}

func (o object) draw(c *canvas) {
	st := styles[min(max(o.Style, 0), len(styles)-1)]
	if o.BG != "" && takesBG(o.Kind) { // paint the inside first
		x0, x1 := order(o.X0, o.X1)
		y0, y1 := order(o.Y0, o.Y1)
		cx, cy := float64(x0+x1)/2, float64(y0+y1)/2
		rx, ry := float64(x1-x0)/2, float64(y1-y0)/2
		for y := y0 + 1; y < y1; y++ {
			for x := x0 + 1; x < x1; x++ {
				if o.Kind == "oval" { // only inside the curve, not its corners
					dx, dy := (float64(x)-cx)/rx, (float64(y)-cy)/ry
					if dx*dx+dy*dy >= 1 {
						continue
					}
				}
				if o.Kind == "diamond" && !inDiamond(x0, y0, x1, y1, x, y) {
					continue
				}
				c.paint(x, y)
			}
		}
	}
	switch o.Kind {
	case "box":
		drawBox(c, o.X0, o.Y0, o.X1, o.Y1, st)
		drawLabel(c, o)
	case "oval":
		drawOval(c, o.X0, o.Y0, o.X1, o.Y1, st)
		drawLabel(c, o)
	case "diamond":
		drawDiamond(c, o.X0, o.Y0, o.X1, o.Y1, st)
		drawLabel(c, o)
	case "cylinder":
		drawCylinder(c, o.X0, o.Y0, o.X1, o.Y1, st)
		drawLabel(c, o)
	case "note":
		drawNote(c, o.X0, o.Y0, o.X1, o.Y1, st)
		drawLabel(c, o)
	case "fill":
		x0, x1 := order(o.X0, o.X1)
		y0, y1 := order(o.Y0, o.Y1)
		r := o.fillRune()
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				c.set(x, y, r)
			}
		}
	default:
		if isWidget(o.Kind) {
			drawWidget(c, o, st)
		}
	case "line", "arrow":
		if o.straight() {
			drawStraight(c, o.controlPoints(), st, o.headAt(false), o.headAt(true))
		} else {
			drawPath(c, o.route(), st, o.headAt(false), o.headAt(true))
		}
		drawLineLabel(c, o)
	case "paint":
		o.drawStroke(c)
	case "table":
		drawTable(c, o, st)
	case "text":
		// Spaces are see-through, so text can sit on top of other shapes.
		for i, line := range o.Text {
			for j, r := range []rune(line) {
				if r != ' ' {
					c.set(o.X0+j, o.Y0+i, r)
				}
			}
		}
	}
}

// compose draws objects in order, later ones on top.
func compose(objs []object) *canvas {
	c := &canvas{}
	for i, o := range objs {
		c.pen, c.bg = i+1, o.BG
		o.draw(c)
	}
	return c
}

func (o *object) move(dx, dy int) {
	o.X0, o.Y0, o.X1, o.Y1 = o.X0+dx, o.Y0+dy, o.X1+dx, o.Y1+dy
	for i := range o.Bends {
		o.Bends[i][0] += dx
		o.Bends[i][1] += dy
	}
}

// normalize keeps a box's, oval's or widget's first point at its top-left,
// and a widget to a shape it can have.
func (o *object) normalize() {
	if o.boxy() {
		o.X0, o.X1 = order(o.X0, o.X1)
		o.Y0, o.Y1 = order(o.Y0, o.Y1)
	}
	if o.Kind == "diamond" && (o.X1-o.X0)%2 == 0 {
		o.X1++ // an even width keeps the tips in the middle
	}
	o.fitLabel() // a box or oval is never smaller than its label
	if isWidget(o.Kind) {
		o.fixSize()
	}
	if isLine(o.Kind) {
		o.dropBends()
	}
	if isTable(o.Kind) {
		o.fitTable()
	}
}

func (o object) bounds() (x, y, w, h int) {
	if o.Kind == "text" {
		for _, l := range o.Text {
			w = max(w, len([]rune(l)))
		}
		return o.X0, o.Y0, max(w, 1), len(o.Text)
	}
	if isLine(o.Kind) && len(o.Bends) > 0 {
		return o.lineBounds()
	}
	x0, x1 := order(o.X0, o.X1)
	y0, y1 := order(o.Y0, o.Y1)
	return x0, y0, x1 - x0 + 1, y1 - y0 + 1
}

// handle names a point that a drag moves: x1 picks X1 over X0, y1 Y1 over Y0.
type handle struct {
	ok, x1, y1 bool
	bend       int  // 1 + the bend a drag moves, or 0
	insert     bool // the drag adds a bend at that place instead
}

// handleAt finds a resize handle at (x, y): a box or oval corner, or a
// line end.
func (o object) handleAt(x, y int) handle {
	switch o.Kind {
	case "box", "oval", "diamond", "cylinder", "note", "fill", "table", "button", "checkbox", "radio", "input", "dropdown", "tabs", "scrollbar", "progress", "window":
		for _, hx := range []bool{false, true} {
			for _, hy := range []bool{false, true} {
				px, py := o.X0, o.Y0
				if hx {
					px = o.X1
				}
				if hy {
					py = o.Y1
				}
				if px == x && py == y {
					return handle{ok: true, x1: hx, y1: hy}
				}
			}
		}
	case "line", "arrow":
		if x == o.X1 && y == o.Y1 {
			return handle{ok: true, x1: true, y1: true}
		}
		if x == o.X0 && y == o.Y0 {
			return handle{ok: true}
		}
		return o.bendHandleAt(x, y)
	}
	return handle{}
}

func (o object) label() string {
	if o.Name != "" {
		return fmt.Sprintf("%-6s %s", kindNames[o.Kind], o.Name)
	}
	switch o.Kind {
	case "fill":
		x, y, w, h := o.bounds()
		return fmt.Sprintf("%-6s %c %d×%d at %d,%d", "Fill", o.fillRune(), w, h, x, y)
	case "box", "oval", "diamond", "cylinder", "note":
		x, y, w, h := o.bounds()
		if len(o.Text) > 0 {
			return fmt.Sprintf("%-6s \"%s\" %d×%d", kindNames[o.Kind], strings.Join(o.Text, " "), w, h)
		}
		return fmt.Sprintf("%-6s %d×%d at %d,%d", kindNames[o.Kind], w, h, x, y)
	case "line", "arrow":
		s := fmt.Sprintf("%-6s %d,%d→%d,%d", kindNames[o.Kind], o.X0, o.Y0, o.X1, o.Y1)
		if len(o.Text) > 0 {
			s = fmt.Sprintf("%-6s %q", kindNames[o.Kind], strings.Join(o.Text, " "))
		}
		switch n := len(o.Bends); n {
		case 0:
		case 1:
			s += " 1 bend"
		default:
			s += fmt.Sprintf(" %d bends", n)
		}
		return s
	case "table":
		return o.tableLabel()
	case "paint":
		ch := string(o.Char)
		if o.Char == ' ' {
			ch = "␠"
		}
		return fmt.Sprintf("%-6s %s %d cells at %d,%d", "Paint", ch, o.cells(), o.X0, o.Y0)
	case "progress", "scrollbar":
		return fmt.Sprintf("%-6s %d%%", kindNames[o.Kind], o.Value)
	case "text":
		first := ""
		if len(o.Text) > 0 {
			first = strings.TrimSpace(o.Text[0])
		}
		if len(o.Text) > 1 {
			first += "…"
		}
		return "Text   \"" + first + "\""
	}
	if isWidget(o.Kind) {
		return fmt.Sprintf("%-6s \"%s\"", kindNames[o.Kind], strings.Join(o.Text, ", "))
	}
	return o.Kind
}

// objectsIn lists objects with a cell inside the rectangle, highest index first.
func objectsIn(objs []object, x0, y0, x1, y1 int) []int {
	return objectsInScene(compose(objs), x0, y0, x1, y1)
}

// objectsInScene is objectsIn on a scene already drawn, such as one that
// leaves out hidden and locked layers.
func objectsInScene(c *canvas, x0, y0, x1, y1 int) []int {
	x0, x1 = order(x0, x1)
	y0, y1 = order(y0, y1)
	seen := map[int]bool{}
	var out []int
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if i := c.owner(x, y); i >= 0 && !seen[i] {
				seen[i] = true
				out = append(out, i)
			}
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(out)))
	return out
}
