package main

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func straightLine(kind string, x0, y0, x1, y1, heads int) object {
	return object{Kind: kind, X0: x0, Y0: y0, X1: x1, Y1: y1, Style: 1, Route: routeStraight, Heads: heads}
}

func TestStraightLines(t *testing.T) {
	for _, c := range []struct {
		o    object
		want string
	}{
		{straightLine("line", 0, 0, 3, 3, 0), "╲\n ╲\n  ╲\n   ╲\n"},
		{straightLine("line", 0, 3, 3, 0, 0), "   ╱\n  ╱\n ╱\n╱\n"},
		{straightLine("arrow", 0, 0, 12, 3, 0), "──\n  ╲───\n      ╲───\n          ╲─>\n"},
		{straightLine("arrow", 0, 0, 4, 4, 0), "╲\n ╲\n  ╲\n   ╲\n    v\n"},
		{straightLine("arrow", 12, 0, 0, 3, 1), "           ─>\n       ───╱\n   ───╱\n──╱\n"},
		{object{Kind: "line", X1: 4, Y1: 2, Route: routeStraight}, "\\\n \\-\n   \\-\n"}, // ascii
	} {
		if got := compose([]object{c.o}).String(); got != c.want {
			t.Errorf("%+v:\n%s\nwant\n%s", c.o, got, c.want)
		}
	}
}

// A straight line straight across is the same as a bent one.
func TestStraightAcross(t *testing.T) {
	for _, kind := range []string{"line", "arrow"} {
		s := straightLine(kind, 2, 1, 9, 1, 0)
		b := s
		b.Route = routeBend
		if got, want := compose([]object{s}).String(), compose([]object{b}).String(); got != want {
			t.Errorf("%s: %q, want %q", kind, got, want)
		}
	}
}

func TestSnapStraight(t *testing.T) {
	for _, c := range []struct{ ax, ay, x, y, wx, wy int }{
		{5, 5, 15, 7, 15, 5}, // nearly flat: across
		{5, 5, 6, 12, 5, 12}, // nearly upright: down
		{5, 5, 10, 8, 9, 9},
		{5, 5, 1, 2, 2, 2},
		{2, 1, 0, 9, 2, 9},
		{2, 1, -4, -4, 1, 0}, // stops at the top and left edges
	} {
		if x, y := snapStraight(c.ax, c.ay, c.x, c.y); x != c.wx || y != c.wy {
			t.Errorf("snap %v: %d,%d", c, x, y)
		}
	}
}

func TestMenuPicksStraight(t *testing.T) {
	a := testAppSized(t, 80, 24)
	drag2(a, 1, 1, 9, 4) // a box, which the route leaves alone
	a.tool = toolArrow   // an arrow, then select it
	drag2(a, 12, 1, 20, 5)
	ctrl(a, tcell.KeyCtrlT)
	a.menu.cur = itemOfRoute(routeStraight)
	a.render()
	if a.previewTool() != toolArrow || a.previewRoute() != routeStraight {
		t.Fatalf("preview tool=%d route=%d", a.previewTool(), a.previewRoute())
	}
	ctrl(a, tcell.KeyEnter)
	if a.route != routeStraight || a.tool != toolArrow {
		t.Fatalf("route=%d tool=%d", a.route, a.tool)
	}
	if a.objs[1].Route != routeStraight || a.objs[0].Route != 0 {
		t.Fatalf("the selected arrow should go straight: %+v", a.objs)
	}
	ctrl(a, tcell.KeyCtrlZ)
	if a.objs[1].Route != routeBend {
		t.Fatal("^Z should bend it again")
	}
	// From the Box tool, picking a route picks the Line tool.
	a.tool = toolBox
	ctrl(a, tcell.KeyCtrlT)
	a.menu.cur = itemOfRoute(routeStraight)
	ctrl(a, tcell.KeyEnter)
	if a.tool != toolLine {
		t.Fatalf("tool=%d, want Line", a.tool)
	}
	drag2(a, 2, 10, 6, 14)
	if o := a.objs[len(a.objs)-1]; !o.straight() || o.X1 != 6 || o.Y1 != 14 {
		t.Fatalf("new line: %+v", o)
	}
}

func TestMenuFits80x24WithLines(t *testing.T) {
	a := testAppSized(t, 80, 24)
	ctrl(a, tcell.KeyCtrlT)
	x0, y0, w, h, _ := a.menuBox()
	if x0 < 0 || y0 < 0 || x0+w > 80 || y0+h > 22 {
		t.Fatalf("menu %d,%d %dx%d runs past the canvas", x0, y0, w, h)
	}
}

func TestShiftSnapsStraight(t *testing.T) {
	a := testAppSized(t, 60, 20)
	a.tool, a.route = toolLine, routeStraight
	shifted := func(x, y int, b tcell.ButtonMask) { a.mouse(tcell.NewEventMouse(x, y, b, tcell.ModShift)) }
	shifted(2, 2, tcell.Button1)
	shifted(8, 7, tcell.Button1)
	if r := a.readout(); !strings.HasSuffix(r, "⇧") {
		t.Errorf("readout %q should note Shift", r)
	}
	shifted(8, 7, tcell.ButtonNone)
	if o := a.objs[0]; o.X1 != 7 || o.Y1 != 7 {
		t.Fatalf("Shift should snap to a clean slant: %+v", o)
	}
	// Dragging an end with Shift snaps it too, against the other end.
	shifted(7, 7, tcell.Button1)
	shifted(20, 8, tcell.Button1)
	shifted(20, 8, tcell.ButtonNone)
	if o := a.objs[0]; o.X1 != 20 || o.Y1 != 2 {
		t.Fatalf("end drag should snap across: %+v", o)
	}
}

func TestStraightAttaches(t *testing.T) {
	a := testAppSized(t, 60, 24)
	drag2(a, 1, 1, 9, 4)     // box 1
	drag2(a, 30, 12, 40, 16) // box 2
	a.tool, a.route = toolArrow, routeStraight
	drag2(a, 5, 3, 35, 14) // inside to inside: both ends go to the facing sides
	ln := a.objs[2]
	if ln.From.ID == 0 || ln.To.ID == 0 || !ln.straight() {
		t.Fatalf("both ends should attach: %+v", ln)
	}
	a.tool = toolSelect
	drag2(a, 30, 13, 30, 18) // move box 2 down by its left edge
	ln = a.objs[2]
	if x, y := anchorPoint(a.objs[1], ln.To); ln.X1 != x || ln.Y1 != y || !ln.straight() {
		t.Fatalf("the end should follow box 2: %+v", ln)
	}
	if a.objs[1].Y0 != 17 {
		t.Fatalf("box 2 should have moved down 5: %+v", a.objs[1])
	}
	if !strings.Contains(a.ascii(), `\`) { // new shapes are ascii
		t.Fatalf("the line should still run on a slant:\n%s", a.ascii())
	}
}

// A slant leaves box edges whole where it meets or crosses them.
func TestStraightKeepsEdges(t *testing.T) {
	box := object{Kind: "box", X0: 0, Y0: 0, X1: 6, Y1: 4, Style: 1}
	got := compose([]object{box, straightLine("line", 6, 2, 10, 6, 0)}).String()
	want := "┌─────┐\n│     │\n│     │\n│     │╲\n└─────┘ ╲\n         ╲\n          ╲\n"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestStraightSavesAndLoads(t *testing.T) {
	objs := []object{straightLine("arrow", 0, 0, 8, 3, 2), {Kind: "line", X0: 1, Y0: 5, X1: 6, Y1: 8}}
	data, err := encodeYAML(objs)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "route: straight") != 1 || strings.Contains(string(data), "route: bend") {
		t.Fatalf("only the straight arrow should say so:\n%s", data)
	}
	back, err := decodeYAML(data)
	if err != nil {
		t.Fatal(err)
	}
	if back[0].Route != routeStraight || back[1].Route != routeBend {
		t.Fatalf("routes: %d %d", back[0].Route, back[1].Route)
	}
	bad := "version: 2\npages:\n- objects:\n  - {kind: line, x0: 0, y0: 0, x1: 3, y1: 3, route: zigzag}\n"
	if _, err := decodeYAML([]byte(bad)); err == nil || !strings.Contains(err.Error(), "zigzag") {
		t.Fatalf("an unknown route should fail: %v", err)
	}
}
