package main

import (
	"slices"
	"testing"
)

// turnScene is two boxes joined by an arrow, a note and a paint stroke,
// all selected.
func turnScene(t *testing.T) *app {
	t.Helper()
	a := testAppSized(t, 70, 30)
	a.objs = []object{
		{Kind: "box", X0: 0, Y0: 0, X1: 9, Y1: 4, Style: 1, Text: []string{"A"}, HAlign: -1, VAlign: -1},
		{Kind: "box", X0: 20, Y0: 6, X1: 27, Y1: 10, Style: 1, Text: []string{"B"}},
		{Kind: "text", X0: 0, Y0: 8, Text: []string{"note"}},
		newStroke(penSlot{Char: '╱'}, 0, 12, 1),
	}
	a.objs[3].paintAt(13, 1)
	a.objs[3].paintAt(14, 2)
	a.tool = toolArrow
	drag2(a, 5, 2, 23, 7)
	a.selectAll()
	return a
}

func TestFlipAcross(t *testing.T) {
	a := turnScene(t)
	typeStr(a, "f")
	want := `                  ┌────────┐
              ╲╲  │      A │
             +----+        │
             |    │        │
             |    └────────┘
             |
┌──────┐     |
│      │     |
│  B   │<----+          note
│      │
└──────┘
`
	if got := a.ascii(); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if o := a.objs[0]; o.HAlign != 1 || o.VAlign != -1 {
		t.Fatalf("the label should move to the top right: %+v", o)
	}
	if ar := a.objs[4]; ar.From.ID != a.objs[0].ID || ar.To.ID != a.objs[1].ID {
		t.Fatalf("the arrow should stay attached: %+v", ar)
	}
}

// Every flip, and a turn and its opposite, put the drawing back.
func TestTurnsUndoEachOther(t *testing.T) {
	for _, keys := range []string{"ff", "FF", "fFfF", "rR", "Rr", "rrrr"} {
		a, b := turnScene(t), turnScene(t)
		a.objs = slices.DeleteFunc(a.objs, func(o object) bool { return o.Kind == "text" }) // letters don't turn
		b.objs = slices.DeleteFunc(b.objs, func(o object) bool { return o.Kind == "text" })
		a.selectAll()
		typeStr(a, keys)
		if a.ascii() != b.ascii() {
			t.Errorf("%s:\n%s\nwant\n%s", keys, a.ascii(), b.ascii())
		}
	}
}

func TestTurnRight(t *testing.T) {
	a := turnScene(t)
	typeStr(a, "r")
	if o := a.objs[0]; o.X1-o.X0 != 4 || o.Y1-o.Y0 != 9 || o.HAlign != 1 || o.VAlign != -1 {
		t.Fatalf("box A should stand up, label top right: %+v", o)
	}
	if o := a.objs[3]; o.Char != '╲' || o.cells() != 3 {
		t.Fatalf("the stroke should turn, and its character: %+v", o)
	}
	if ar := a.objs[4]; ar.From.ID == 0 || ar.To.ID == 0 {
		t.Fatalf("the arrow should stay attached: %+v", ar)
	}
	if a.msg != "Turned 5 shapes clockwise." {
		t.Fatalf("msg %q", a.msg)
	}
	a.undoOp()
	if b := turnScene(t); a.ascii() != b.ascii() {
		t.Fatal("^Z undoes a turn")
	}
}

func TestTurnRunes(t *testing.T) {
	for _, c := range []struct {
		r, want rune
		how     int
	}{
		{'╱', '╲', flipAcross}, {'▌', '▐', flipAcross}, {'a', 'a', flipAcross},
		{'▀', '▄', flipDown}, {'┌', '└', flipDown},
		{'─', '│', turnRight}, {'▀', '▐', turnRight}, {'┌', '┐', turnRight}, {'^', '>', turnRight},
		{'▀', '▌', turnLeft}, {'┌', '└', turnLeft}, {'>', '^', turnLeft},
	} {
		if got := turnRune(c.r, c.how); got != c.want {
			t.Errorf("%c way %d: %c, want %c", c.r, c.how, got, c.want)
		}
	}
}

func TestTurnNeedsSelection(t *testing.T) {
	a := testApp(t)
	typeStr(a, "r")
	if !a.msgErr {
		t.Fatal("r with nothing selected should say so")
	}
}
