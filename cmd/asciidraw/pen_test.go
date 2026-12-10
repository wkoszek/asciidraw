package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func key(a *app, r rune) { a.key(tcell.NewEventKey(tcell.KeyRune, r, 0)) }

func TestStrokeMask(t *testing.T) {
	o := newStroke(penSlot{Char: '*'}, 0, 5, 5)
	o.paintAt(3, 4) // up and to the left: the mask grows that way
	o.paintAt(7, 6)
	if o.X0 != 3 || o.Y0 != 4 || o.X1 != 7 || o.Y1 != 6 {
		t.Fatalf("bounds: %+v", o)
	}
	if want := []string{"#", "  #", "    #"}; !slices.Equal(o.Text, want) {
		t.Fatalf("mask %q, want %q", o.Text, want)
	}
	if !o.rubAt(3, 4) || o.rubAt(3, 4) {
		t.Fatal("rubAt should take the cell once")
	}
	if want := []string{"#", "  #"}; o.X0 != 5 || o.Y0 != 5 || !slices.Equal(o.Text, want) {
		t.Fatalf("after rubbing: %+v", o)
	}
	o.rubAt(5, 5)
	o.rubAt(7, 6)
	if o.cells() != 0 || o.Text != nil {
		t.Fatalf("empty stroke: %+v", o)
	}
}

func TestPenPaints(t *testing.T) {
	a := testAppSized(t, 60, 20)
	key(a, '3') // slot 3 picks the Pen too
	if a.tool != toolPen || a.pen != 2 {
		t.Fatalf("tool=%d pen=%d", a.tool, a.pen)
	}
	// A fast diagonal drag still paints every cell between.
	press(a, 2, 2, tcell.Button1)
	press(a, 6, 4, tcell.Button1)
	press(a, 6, 4, tcell.ButtonNone)
	if len(a.objs) != 1 || a.objs[0].Kind != "paint" || a.objs[0].cells() != 5 {
		t.Fatalf("stroke: %+v", a.objs)
	}
	want := "\n\n  ▒\n   ▒▒\n     ▒▒\n"
	if got := a.ascii(); got != want {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
	if a.sel != -1 {
		t.Fatal("a new stroke should not be selected")
	}
	ctrl(a, tcell.KeyCtrlZ)
	if len(a.objs) != 0 {
		t.Fatal("^Z should take the stroke back")
	}
}

func TestPenPaintsOverShapes(t *testing.T) {
	a := testAppSized(t, 60, 20)
	drag2(a, 1, 1, 8, 5) // a box
	box := a.objs[0]
	key(a, '1')
	drag2(a, 3, 3, 5, 3)
	if len(a.objs) != 2 || a.objs[0].X0 != box.X0 || a.objs[0].Y0 != box.Y0 {
		t.Fatalf("the Pen should paint, not move the box: %+v", a.objs)
	}
	if a.typing {
		t.Fatal("a click with the Pen should not start typing")
	}
}

func TestPenRubsOut(t *testing.T) {
	a := testAppSized(t, 60, 20)
	drag2(a, 1, 1, 8, 5) // a box, which rubbing leaves alone
	key(a, '1')
	drag2(a, 2, 7, 9, 7)
	press(a, 2, 7, tcell.Button2)
	press(a, 4, 7, tcell.Button2)
	press(a, 4, 7, tcell.ButtonNone)
	if n := a.objs[1].cells(); n != 5 || a.objs[1].X0 != 5 {
		t.Fatalf("rubbed: %d cells, %+v", n, a.objs[1])
	}
	press(a, 0, 7, tcell.Button2)
	press(a, 12, 7, tcell.Button2)
	press(a, 12, 7, tcell.ButtonNone)
	if len(a.objs) != 1 || a.objs[0].Kind != "box" {
		t.Fatalf("a stroke rubbed away should go, and the box stay: %+v", a.objs)
	}
	ctrl(a, tcell.KeyCtrlZ)
	if len(a.objs) != 2 || a.objs[1].cells() != 5 {
		t.Fatalf("^Z should bring the stroke back: %+v", a.objs)
	}
}

func TestPenBarAndEditor(t *testing.T) {
	a := testAppSized(t, 80, 24)
	key(a, '1')
	a.render()
	x0, y0, _, _ := a.penBarBox()
	sx, sy := x0+1+4*penSlotW+2, y0+1 // slot 5's character
	click(a, sx, sy)
	if a.pen != 4 || a.penEdit != nil {
		t.Fatalf("a click should pick slot 5: pen=%d", a.pen)
	}
	if len(a.objs) != 0 {
		t.Fatal("a click on the bar should not paint")
	}
	click(a, sx, sy)
	if a.penEdit == nil {
		t.Fatal("a second click should open the editor")
	}
	a.render()
	key(a, 'x')
	if a.pens[4].Char != 'x' {
		t.Fatalf("typing should set the character: %q", a.pens[4].Char)
	}
	ctrl(a, tcell.KeyEscape)
	if a.penEdit != nil || a.pens[4] != defaultPens[4] || a.dirty {
		t.Fatalf("Esc should put the slot back: %+v", a.pens[4])
	}

	// A code point, a color, and Enter.
	key(a, 'e')
	ctrl(a, tcell.KeyCtrlU)
	typeStr(a, "2588")
	ctrl(a, tcell.KeyEnter)
	ctrl(a, tcell.KeyDown) // the text color row
	ctrl(a, tcell.KeyRight)
	ctrl(a, tcell.KeyEnter)
	if p := a.pens[4]; p.Char != '█' || p.FG != a.pal[0] || !a.dirty {
		t.Fatalf("slot 5: %+v", p)
	}

	// A wide character is turned away.
	key(a, 'e')
	ctrl(a, tcell.KeyCtrlU)
	typeStr(a, "4E2D")
	ctrl(a, tcell.KeyEnter)
	if a.pens[4].Char != '█' || !a.msgErr {
		t.Fatalf("a wide character should be refused: %q %q", a.pens[4].Char, a.msg)
	}
	ctrl(a, tcell.KeyEnter)
}

func TestPenEditorMouse(t *testing.T) {
	a := testAppSized(t, 80, 24)
	key(a, 'e')
	a.render()
	x0, y0, _, _ := a.penEditBox()
	click(a, x0+penEditLeft+2*2, y0+1)        // the third character offered
	click(a, x0+penEditLeft+3*penOther, y0+3) // the background's hex slot asks
	if a.prompt == nil {
		t.Fatal("the empty hex slot should ask for a color")
	}
	ctrl(a, tcell.KeyCtrlU)
	typeStr(a, "#123456")
	ctrl(a, tcell.KeyEnter)
	click(a, 0, 0) // outside keeps it
	if p := a.pens[0]; a.penEdit != nil || p.Char != penChars[2] || p.BG != "#123456" {
		t.Fatalf("slot 1: %+v", p)
	}
}

func TestPaintSavesAndLoads(t *testing.T) {
	a := testAppSized(t, 60, 20)
	key(a, '8') // a space on red: paint a background
	drag2(a, 1, 1, 3, 1)
	key(a, '2')
	drag2(a, 2, 2, 2, 3)
	a.pens[9] = penSlot{'♥', "#ff0000", "#000000"}
	data, err := encodeDoc(a.allPages(), a.meta())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"kind: paint", "mask:", "pens:", "char: ♥"} {
		if !strings.Contains(string(data), s) {
			t.Fatalf("missing %q in\n%s", s, data)
		}
	}
	pages, m, err := decodeDoc(data)
	if err != nil {
		t.Fatal(err)
	}
	if !equalObjs(pages[0], a.objs) {
		t.Fatalf("reloaded:\n%+v\nwant\n%+v", pages[0], a.objs)
	}
	if !slices.Equal(m.Pens, a.pens) {
		t.Fatalf("pens: %+v", m.Pens)
	}
	if c := compose(pages[0]); c.bgAt(2, 1) != "#ef4444" || c.get(2, 3) != '▓' {
		t.Fatalf("drawn: bg %q, %q", c.bgAt(2, 1), c.get(2, 3))
	}
	// Default pens are left out of the file.
	data, _ = encodeDoc(a.allPages(), docMeta{Export: defaultExport(), Pens: defaultPens})
	if strings.Contains(string(data), "pens:") {
		t.Fatal("default pens should not be saved")
	}
}

func TestPaintFileErrors(t *testing.T) {
	for _, doc := range []string{
		"version: 2\npages:\n- objects:\n  - {kind: paint, x0: 0, y0: 0, char: ab, mask: ['#']}\n",
		"version: 2\npages:\n- objects:\n  - {kind: paint, x0: 0, y0: 0, char: x, mask: ['#x']}\n",
		"version: 2\npens:\n- {char: 中}\n",
	} {
		if _, _, err := decodeDoc([]byte(doc)); err == nil {
			t.Errorf("no error for\n%s", doc)
		}
	}
}

func equalObjs(x, y []object) bool {
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i].Kind != y[i].Kind || x[i].Char != y[i].Char || x[i].X0 != y[i].X0 || x[i].Y0 != y[i].Y0 ||
			x[i].X1 != y[i].X1 || x[i].Y1 != y[i].Y1 || x[i].FG != y[i].FG || x[i].BG != y[i].BG ||
			!slices.Equal(x[i].Text, y[i].Text) {
			return false
		}
	}
	return true
}

func TestPenFill(t *testing.T) {
	a := testAppSized(t, 60, 20)
	drag2(a, 2, 2, 12, 6) // a box to fill
	key(a, '1')
	key(a, 'b')
	if a.penMode != penBucket {
		t.Fatal("b turns on the bucket")
	}
	click(a, 5, 4)
	if n := len(a.objs); n != 2 || a.objs[1].cells() != 9*3 {
		t.Fatalf("the inside of the box is 9×3: %+v", a.objs)
	}
	if strings.Contains(a.msg, "edge") {
		t.Fatalf("a closed box shouldn't reach the edge: %q", a.msg)
	}
	ctrl(a, tcell.KeyCtrlZ)
	if len(a.objs) != 1 {
		t.Fatal("^Z takes the fill back")
	}
	// Outside, on open canvas, it stops at the edge of the view.
	click(a, 5, 10) // below the box, clear of the Pen bar at the bottom right
	if !strings.Contains(a.msg, "edge") || a.objs[1].cells() >= 60*18 {
		t.Fatalf("open canvas: %q, %d cells", a.msg, a.objs[1].cells())
	}
	key(a, 'b') // b again: back to painting
	if a.penMode != penDraw {
		t.Fatal("b again turns the bucket off")
	}
}

func TestPenPickUp(t *testing.T) {
	a := testAppSized(t, 60, 20)
	a.objs = []object{{Kind: "text", X0: 3, Y0: 3, Text: []string{"Q"}, FG: "#ff0000"}}
	key(a, '2')
	key(a, 'i')
	click(a, 3, 3)
	if p := a.pens[1]; p.Char != 'Q' || p.FG != "#ff0000" || a.penMode != penDraw || !a.dirty {
		t.Fatalf("picked: %+v mode %d", p, a.penMode)
	}
	key(a, 'i')
	click(a, 20, 10)
	if !a.msgErr || a.pens[1].Char != 'Q' {
		t.Fatal("picking empty canvas changes nothing")
	}
}

func TestPenShiftLine(t *testing.T) {
	a := testAppSized(t, 60, 20)
	key(a, '1')
	shifted := func(x, y int, b tcell.ButtonMask) { a.mouse(tcell.NewEventMouse(x, y, b, tcell.ModShift)) }
	shifted(2, 2, tcell.Button1)
	shifted(9, 9, tcell.Button1) // a wiggle on the way is forgotten
	shifted(12, 2, tcell.Button1)
	shifted(12, 2, tcell.ButtonNone)
	if o := a.objs[0]; o.cells() != 11 || o.Y0 != 2 || o.Y1 != 2 {
		t.Fatalf("Shift paints a straight line: %+v", o)
	}
}
