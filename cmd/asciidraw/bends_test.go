package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestBendsDraw(t *testing.T) {
	for _, c := range []struct {
		o    object
		want string
	}{
		{object{Kind: "arrow", X1: 20, Y1: 6, Style: 1, Bends: [][2]int{{8, 3}, {14, 0}}},
			"────────┐     ┌─────┐\n        │     │     │\n        │     │     │\n        └─────┘     │\n                    │\n                    │\n                    v\n"},
		{object{Kind: "line", X1: 10, Y1: 4, Style: 1, Route: routeStraight, Bends: [][2]int{{10, 0}}},
			"──────────┐\n          │\n          │\n          │\n          │\n"},
		{object{Kind: "line", Y0: 3, X1: 6, Y1: 3, Style: 1, Route: routeStraight, Bends: [][2]int{{3, 0}}},
			"   ╱\n  ╱ ╲\n ╱   ╲\n╱     ╲\n"},
	} {
		if got := compose([]object{c.o}).String(); got != c.want {
			t.Errorf("%+v:\n%s\nwant\n%s", c.o, got, c.want)
		}
	}
}

func TestDropBends(t *testing.T) {
	o := object{Kind: "line", X1: 10, Y1: 0, Bends: [][2]int{{4, 0}, {6, 3}, {6, 3}, {10, 0}}}
	o.dropBends()
	if want := [][2]int{{4, 0}, {6, 3}}; !slices.Equal(o.Bends, want) { // the twin and the one on the end go
		t.Fatalf("bends %v, want %v", o.Bends, want)
	}
	// On a slant between its neighbors, a bend stays on a line that bends,
	// and goes on a straight one.
	o = object{Kind: "line", X1: 10, Y1: 10, Bends: [][2]int{{5, 5}}}
	if o.dropBends(); len(o.Bends) != 1 {
		t.Fatal("a bend on the slant of a bent line should stay")
	}
	o.Route = routeStraight
	if o.dropBends(); o.Bends != nil {
		t.Fatal("a bend on a straight line's slant should go")
	}
	o.Route, o.Bends = routeBend, [][2]int{{5, 0}}
	o.X1, o.Y1 = 10, 0
	o.normalize()
	if o.Bends != nil {
		t.Fatalf("a bend in line should go: %v", o.Bends)
	}
}

func TestPullABend(t *testing.T) {
	a := testAppSized(t, 60, 20)
	a.tool = toolArrow
	drag2(a, 2, 2, 30, 2) // selected once drawn
	o := a.objs[0]
	m, ok := o.midHandle(0)
	if !ok || m != [2]int{16, 2} {
		t.Fatalf("middle handle: %v %v", m, ok)
	}
	a.render()
	if r, _, _, _ := a.s.(tcell.SimulationScreen).GetContent(16, 2); r != '+' {
		t.Fatalf("the middle should show +, not %q", r)
	}
	drag2(a, 16, 2, 16, 8) // pull it down
	if o := a.objs[0]; !slices.Equal(o.Bends, [][2]int{{16, 8}}) || o.X0 != 2 || o.X1 != 30 {
		t.Fatalf("pulled: %+v", o)
	}
	if !strings.Contains(a.ascii(), "+-------------+") {
		t.Fatalf("the line should run under:\n%s", a.ascii())
	}
	// A second pull on the first stretch adds a bend before it.
	m, _ = a.objs[0].midHandle(0)
	drag2(a, m[0], m[1], m[0]-4, m[1])
	if o := a.objs[0]; len(o.Bends) != 2 || o.Bends[1] != [2]int{16, 8} {
		t.Fatalf("second bend: %+v", o.Bends)
	}
	ctrl(a, tcell.KeyCtrlZ)
	if len(a.objs[0].Bends) != 1 {
		t.Fatal("^Z takes back one bend")
	}
	// Dragged back into line, the bend goes.
	click(a, 2, 2)
	drag2(a, 16, 8, 16, 2)
	if a.objs[0].Bends != nil {
		t.Fatalf("a bend back in line should go: %v", a.objs[0].Bends)
	}
}

func TestBendsMoveAndStay(t *testing.T) {
	a := testAppSized(t, 70, 24) // too narrow for the panel, so nothing scrolls
	drag2(a, 1, 1, 9, 4)         // box A
	drag2(a, 40, 1, 50, 4)       // box B
	a.tool = toolArrow
	drag2(a, 5, 2, 45, 2) // A to B, both ends attach
	ar := a.objs[2]
	if ar.From.ID == 0 || ar.To.ID == 0 {
		t.Fatalf("attached: %+v", ar)
	}
	m, _ := ar.midHandle(0)
	drag2(a, m[0], m[1], m[0], 12) // pull it down under
	a.tool = toolSelect
	drag2(a, 50, 2, 50, 8) // move B down by its right edge
	ar = a.objs[2]
	if x, y := anchorPoint(a.objs[1], ar.To); ar.X1 != x || ar.Y1 != y {
		t.Fatalf("the end should follow B: %+v", ar)
	}
	if !slices.Equal(ar.Bends, [][2]int{{m[0], 12}}) {
		t.Fatalf("the bend should stay put: %v", ar.Bends)
	}
	// Moving the line itself carries its bends.
	ctrl(a, tcell.KeyEscape)
	click(a, 25, 12)
	ctrl(a, tcell.KeyDown)
	if b := a.objs[2].Bends; !slices.Equal(b, [][2]int{{m[0], 13}}) {
		t.Fatalf("nudged bends: %v", b)
	}
}

func TestBendsSaveAndLoad(t *testing.T) {
	objs := []object{{Kind: "line", X1: 20, Y1: 6, Bends: [][2]int{{8, 3}, {14, 0}}}}
	data, err := encodeYAML(objs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "bends: [[8, 3], [14, 0]]") {
		t.Fatalf("bends:\n%s", data)
	}
	back, err := decodeYAML(data)
	if err != nil || !slices.Equal(back[0].Bends, objs[0].Bends) {
		t.Fatalf("reloaded: %+v %v", back, err)
	}
	if x, y, w, h := back[0].bounds(); x != 0 || y != 0 || w != 21 || h != 7 {
		t.Fatalf("bounds %d,%d %dx%d", x, y, w, h)
	}
}

// Pulled down between two boxes, the arrow makes a U under them: every
// bend is a corner, and nothing runs back over itself.
func TestPulledBendBetweenBoxes(t *testing.T) {
	a := testAppSized(t, 70, 24)
	drag2(a, 1, 1, 9, 4)
	drag2(a, 40, 1, 50, 4)
	a.tool = toolArrow
	drag2(a, 5, 2, 45, 2)
	m, _ := a.objs[2].midHandle(0)
	drag2(a, m[0], m[1], m[0], 9)
	want := `
 +-------+                              +---------+
 |       |                              |         |
 |       +--------------+      +------->|         |
 +-------+              |      |        +---------+
                        |      |
                        |      |
                        |      |
                        |      |
                        +------+
`
	if got := a.ascii(); got != want { // row 0 is empty
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}
