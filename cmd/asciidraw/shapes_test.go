package main

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func drawn(o object) string {
	o.normalize()
	return compose([]object{o}).String()
}

func TestNewShapes(t *testing.T) {
	for _, c := range []struct {
		o    object
		want string
	}{
		{object{Kind: "diamond", X1: 13, Y1: 5, Style: 1, Text: []string{"Yes?"}},
			"      ╱╲\n   ╱      ╲\n╱    Yes?    ╲\n╲            ╱\n   ╲      ╱\n      ╲╱\n"},
		{object{Kind: "cylinder", X1: 11, Y1: 5, Style: 1, Text: []string{"Users"}},
			"╭──────────╮\n│╰────────╯│\n│          │\n│  Users   │\n│          │\n╰──────────╯\n"},
		{object{Kind: "cylinder", X1: 9, Y1: 4, Text: []string{"DB"}},
			".--------.\n|'------'|\n|   DB   |\n|        |\n'--------'\n"},
		{object{Kind: "note", X1: 11, Y1: 4, Style: 1, Text: []string{"todo"}},
			"┌─────────╲\n│          ╲\n│   todo   │\n│          │\n└──────────┘\n"},
	} {
		if got := drawn(c.o); got != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", c.o.Kind, got, c.want)
		}
	}
}

// A diamond grows until its label fits inside its slanted sides, and
// keeps an even width so its tips sit in the middle.
func TestDiamondFitsLabel(t *testing.T) {
	o := object{Kind: "diamond", X1: 3, Y1: 1, Style: 1, Text: []string{"Ready to ship?"}}
	o.normalize()
	if (o.X1-o.X0+1)%2 != 0 {
		t.Fatalf("odd width: %+v", o)
	}
	x, y := o.labelStart(0)
	if !inDiamond(o.X0, o.Y0, o.X1, o.Y1, x-1, y) || !inDiamond(o.X0, o.Y0, o.X1, o.Y1, x+14, y) {
		t.Fatalf("the label should sit inside:\n%s", drawn(o))
	}
	if !strings.Contains(drawn(o), "< Ready to ship? >") {
		t.Fatalf("got\n%s", drawn(o))
	}
}

func TestDrawShapesWithTools(t *testing.T) {
	a := testAppSized(t, 70, 24)
	for i, tool := range []int{toolDiamond, toolCylinder, toolNote} {
		a.tool = tool
		drag2(a, 2+i*20, 2, 15+i*20, 8)
		click(a, 8+i*20, 5) // a click inside types the label
		typeStr(a, "hi")
		ctrl(a, tcell.KeyEscape)
	}
	for i, k := range []string{"diamond", "cylinder", "note"} {
		if o := a.objs[i]; o.Kind != k || strings.Join(o.Text, "") != "hi" {
			t.Fatalf("shape %d: %+v", i, o)
		}
	}
	// Lines attach to them like to a box.
	a.tool = toolArrow
	drag2(a, 8, 5, 28, 5)
	if ar := a.objs[3]; ar.From.ID != a.objs[0].ID || ar.To.ID != a.objs[1].ID {
		t.Fatalf("the arrow should join diamond and cylinder: %+v", ar)
	}
}

func TestLineLabel(t *testing.T) {
	a := testAppSized(t, 70, 24)
	a.tool = toolArrow
	drag2(a, 2, 1, 30, 1)
	ctrl(a, tcell.KeyEnter) // a selected line: Enter types its label
	typeStr(a, "yes")
	ctrl(a, tcell.KeyEscape)
	if got, want := a.ascii(), "\n  ------------ yes ----------->\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	// The bend handle steps off the label; a click on the label types it.
	if m, ok := a.objs[0].midHandle(0); !ok || a.objs[0].onLineLabel(m[0], m[1]) {
		t.Fatalf("handle %v should be clear of the label", m)
	}
	click(a, 16, 1)
	if !a.typing || a.edit != 0 {
		t.Fatal("a click on a selected line's label should type it")
	}
	typeStr(a, "!")
	ctrl(a, tcell.KeyEscape)
	// It moves with the line and saves with it.
	ctrl(a, tcell.KeyDown)
	data, _ := encodeYAML(a.objs)
	back, err := decodeYAML(data)
	if err != nil || strings.Join(back[0].Text, "") != "yes!" || back[0].Y0 != 2 {
		t.Fatalf("reloaded: %+v %v", back, err)
	}
	// Emptied, the label goes and the line stays.
	click(a, 16, 2)
	for range 4 {
		ctrl(a, tcell.KeyBackspace2)
	}
	ctrl(a, tcell.KeyEscape)
	if len(a.objs) != 1 || a.objs[0].Text != nil {
		t.Fatalf("an empty label goes, the line stays: %+v", a.objs)
	}
}

func TestMenuRowsOfChoices(t *testing.T) {
	a := testAppSized(t, 80, 24)
	ctrl(a, tcell.KeyCtrlT)
	for _, it := range []int{itemOfStyle(4), itemOfHead(2), itemOfTool(toolNote), itemOfRoute(routeStraight)} {
		if x, y := a.menuItemPos(it); a.menuItemAt(x, y) != it {
			t.Fatalf("item %d at %d,%d finds %d", it, x, y, a.menuItemAt(x, y))
		}
	}
	x, y := a.menuItemPos(itemOfStyle(4)) // heavy
	click(a, x, y)
	if a.style != 4 {
		t.Fatalf("a click on heavy picks it: style %d", a.style)
	}
	if _, _, _, h, _ := a.menuBox(); h > 22 {
		t.Fatalf("the menu is %d rows; it must leave the status bar", h)
	}
}
