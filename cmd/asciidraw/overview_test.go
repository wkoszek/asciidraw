package main

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestOverview(t *testing.T) {
	a := testAppSized(t, 40, 12) // a 40×10 canvas
	key(a, 'z')
	if a.over != nil || a.msgErr {
		t.Fatal("an empty page fits: no overview")
	}
	a.objs = []object{
		{Kind: "box", X0: 0, Y0: 0, X1: 20, Y1: 8, Style: 1},
		{Kind: "box", X0: 100, Y0: 30, X1: 119, Y1: 39, Style: 1},
	}
	key(a, 'z')
	if a.over == nil || a.over.k != 4 {
		t.Fatalf("120×40 in a 40×10 canvas: one scale both ways, the bigger, 1:4: %+v", a.over)
	}
	a.render()
	sim := a.s.(tcell.SimulationScreen)
	if r, _, _, _ := sim.GetContent(0, 0); r != '┌' {
		t.Fatalf("the first box's corner, shrunk: %q", r)
	}
	ctrl(a, tcell.KeyRight)
	ctrl(a, tcell.KeyDown)
	ctrl(a, tcell.KeyEscape)
	if a.over != nil || a.vx != 0 || a.vy != 0 {
		t.Fatalf("Esc goes back: %d,%d", a.vx, a.vy)
	}
	key(a, 'z')
	click(a, 36, 9) // near the second box
	if a.over != nil || a.vx < 80 || a.vy < 20 {
		t.Fatalf("a click goes there: %d,%d", a.vx, a.vy)
	}
	key(a, 'z')
	ctrl(a, tcell.KeyLeft)
	ctrl(a, tcell.KeyEnter)
	if a.over != nil || a.vx < 70 {
		t.Fatalf("Enter keeps the moved view: %d", a.vx)
	}
}
