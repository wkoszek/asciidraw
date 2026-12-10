package main

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestFind(t *testing.T) {
	a := testAppSized(t, 60, 20)
	a.objs = []object{
		{Kind: "box", X0: 0, Y0: 0, X1: 9, Y1: 3, Text: []string{"Login"}},
		{Kind: "text", X0: 0, Y0: 6, Text: []string{"forgot password?"}},
	}
	a.nextPage()
	a.objs = []object{
		{Kind: "table", X0: 100, Y0: 50, X1: 100, Y1: 50, Text: []string{"User\tPassword"}},
		{Kind: "arrow", X0: 0, Y0: 2, X1: 9, Y1: 2, Text: []string{"login ok"}},
	}
	a.objs[0].normalize()
	a.gotoPage(0)

	key(a, '/')
	typeStr(a, "PASSWORD")
	ctrl(a, tcell.KeyEnter)
	if a.page != 0 || a.sel != 1 {
		t.Fatalf("first match: the text on page 0: page %d sel %d", a.page, a.sel)
	}
	key(a, 'n')
	if a.page != 1 || a.sel != 0 {
		t.Fatalf("next: the table on page 1: page %d sel %d", a.page, a.sel)
	}
	if a.vx == 0 || a.vy == 0 {
		t.Fatalf("the table should be scrolled into view: %d,%d", a.vx, a.vy)
	}
	if !strings.Contains(a.msg, "2 of 2") {
		t.Fatalf("msg %q", a.msg)
	}
	key(a, 'n') // round to the first
	if a.page != 0 || a.sel != 1 {
		t.Fatalf("round: page %d sel %d", a.page, a.sel)
	}
	key(a, 'N') // and back
	if a.page != 1 || a.sel != 0 {
		t.Fatalf("back: page %d sel %d", a.page, a.sel)
	}
	// Line labels count, and so do box labels.
	a.findQ = "login"
	a.gotoPage(0)
	a.sel = -1
	key(a, 'n')
	key(a, 'n')
	if a.page != 1 || a.sel != 1 {
		t.Fatalf("the arrow's label: page %d sel %d", a.page, a.sel)
	}
	a.findQ = "nowhere"
	key(a, 'n')
	if !a.msgErr {
		t.Fatal("no match should say so")
	}
}
