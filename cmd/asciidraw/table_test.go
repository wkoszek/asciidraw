package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func backspaces(a *app, n int) {
	for range n {
		ctrl(a, tcell.KeyBackspace2)
	}
}

// cityTable stamps a table and types three rows into it.
func cityTable(t *testing.T) *app {
	t.Helper()
	a := testAppSized(t, 70, 24)
	a.tool = toolTable
	click(a, 2, 1)
	ctrl(a, tcell.KeyEnter) // edits the first cell
	backspaces(a, 4)
	typeStr(a, "City")
	ctrl(a, tcell.KeyTab)
	backspaces(a, 5)
	typeStr(a, "People")
	for _, s := range []string{"Paris", "2.1M", "Rome", "2.8M", "Oslo", "0.7M"} {
		ctrl(a, tcell.KeyTab) // past the last cell, a new row
		typeStr(a, s)
	}
	ctrl(a, tcell.KeyEscape)
	return a
}

func TestTableStamp(t *testing.T) {
	a := testAppSized(t, 70, 24)
	a.tool = toolTable
	click(a, 2, 1)
	want := "\n  +------+-------+\n  | Name | Value |\n  +------+-------+\n  |      |       |\n  |      |       |\n  +------+-------+\n"
	if got := a.ascii(); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if a.typing || a.sel != 0 {
		t.Fatal("a stamped table is selected, not typed into")
	}
}

func TestTableTyping(t *testing.T) {
	a := cityTable(t)
	want := `
  +-------+--------+
  | City  | People |
  +-------+--------+
  | Paris | 2.1M   |
  | Rome  | 2.8M   |
  | Oslo  | 0.7M   |
  +-------+--------+
`
	if got := a.ascii(); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	ctrl(a, tcell.KeyCtrlZ)
	if strings.Contains(a.ascii(), "Oslo") {
		t.Fatal("^Z should take back the typing")
	}
}

func TestTableRowsAndColumns(t *testing.T) {
	a := cityTable(t)
	click(a, 5, 4) // the selected table's Paris cell
	if !a.editingTable() || a.tl != 1 || a.tcol != 0 {
		t.Fatalf("a click on a cell edits it: typing=%v row=%d col=%d", a.typing, a.tl, a.tcol)
	}
	ctrl(a, tcell.KeyCtrlL) // a column to the right of City
	typeStr(a, "FR")
	ctrl(a, tcell.KeyCtrlR) // a row under Paris
	typeStr(a, "x")
	cells := a.objs[0].tableCells()
	if want := []string{"Paris", "FR", "2.1M"}; !slices.Equal(cells[1], want) {
		t.Fatalf("row 1: %q", cells[1])
	}
	if want := []string{"", "x", ""}; !slices.Equal(cells[2], want) {
		t.Fatalf("new row: %q", cells[2])
	}
	ctrl(a, tcell.KeyCtrlK) // delete that row
	ctrl(a, tcell.KeyCtrlW) // and the FR column
	cells = a.objs[0].tableCells()
	if len(cells) != 4 || len(cells[0]) != 2 || cells[2][0] != "Rome" {
		t.Fatalf("after deleting: %q", cells)
	}
}

func TestTableSpaceAndFiles(t *testing.T) {
	a := cityTable(t)
	a.sel = 0
	a.syncSel()
	typeStr(a, " ")
	if a.objs[0].Value != rulesAll || strings.Count(a.ascii(), "+-------+--------+") != 5 {
		t.Fatalf("Space should put a line between every row:\n%s", a.ascii())
	}
	data, err := encodeYAML(a.objs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "- [City, People]") || strings.Contains(string(data), "x1:") {
		t.Fatalf("cells, and no size:\n%s", data)
	}
	back, err := decodeYAML(data)
	if err != nil {
		t.Fatal(err)
	}
	if compose(back).String() != a.ascii() {
		t.Fatalf("reloaded:\n%s", compose(back).String())
	}
}

func TestTablePaste(t *testing.T) {
	a := testAppSized(t, 70, 24)
	a.tool = toolTable
	click(a, 2, 1)
	ctrl(a, tcell.KeyEnter)
	backspaces(a, 4)
	a.pasteText("A\tB\n1\t2\n3\t4")
	cells := a.objs[0].tableCells()
	if want := [][]string{{"A", "B"}, {"1", "2"}, {"3", "4"}}; len(cells) != 3 || !slices.Equal(cells[0], want[0]) || !slices.Equal(cells[2], want[2]) {
		t.Fatalf("pasted: %q", cells)
	}
}

// A line attached to a table follows it as it grows.
func TestTableTakesLines(t *testing.T) {
	a := testAppSized(t, 70, 24)
	a.tool = toolTable
	click(a, 2, 1)
	a.tool = toolBox
	drag2(a, 40, 2, 50, 5)
	a.tool = toolArrow
	drag2(a, 45, 3, 10, 3) // from the box into the table
	ar := a.objs[2]
	if ar.To.ID != a.objs[0].ID {
		t.Fatalf("the arrow should attach to the table: %+v", ar)
	}
	a.sel = 0
	a.syncSel()
	ctrl(a, tcell.KeyEnter)
	typeStr(a, " is a long name")
	ctrl(a, tcell.KeyEscape)
	ar = a.objs[2]
	if x, y := anchorPoint(a.objs[0], ar.To); ar.X1 != x || ar.Y1 != y {
		t.Fatalf("the end should follow the wider table: %+v", ar)
	}
}

func TestTableCornerDrags(t *testing.T) {
	a := testAppSized(t, 70, 24)
	a.tool = toolTable
	click(a, 20, 8)
	a.tool = toolSelect
	o := a.objs[0]
	right, bottom := o.X1, o.Y1

	// Top right, out and up: wider, with more rows; the bottom left stays.
	drag2(a, o.X1, o.Y0, o.X1+14, o.Y0-3)
	o = a.objs[0]
	if o.X0 != 20 || o.X1 != right+14 || o.Y1 != bottom || o.Y0 != 5 || len(o.Text) != 6 {
		t.Fatalf("after the top right drag: %+v", o)
	}
	g := o.grid()
	if w0, w1 := g.colX[1]-g.colX[0], g.colX[2]-g.colX[1]; w0 < 13 || w1 < 13 || abs(w0-w1) > 1 {
		t.Fatalf("the room should be shared: columns %d and %d wide", w0, w1)
	}
	if r, c, ok := o.cellAt(o.X1-2, g.rowY[0]); !ok || r != 0 || c != 1 {
		t.Fatal("a click in the widened column should find its cell")
	}

	// Typing keeps the width it was given.
	a.sel = 0
	a.syncSel()
	ctrl(a, tcell.KeyEnter)
	typeStr(a, "!")
	ctrl(a, tcell.KeyEscape)
	if a.objs[0].X1 != right+14 {
		t.Fatalf("typing should keep the width: %+v", a.objs[0])
	}

	// Bottom right, far past the top left: as small as the text, in place.
	o = a.objs[0]
	drag2(a, o.X1, o.Y1, 0, 0)
	o = a.objs[0]
	if o.X0 != 20 || o.Y0 != 5 || o.X1-o.X0+1 != naturalWidth(o.colWidths()) || len(o.Text) != 1 {
		t.Fatalf("should shrink to its text and stay put: %+v", o)
	}
}

// A row with text never goes, however small the drag.
func TestTableKeepsTextRows(t *testing.T) {
	o := object{Kind: "table", X0: 2, Y0: 2, Text: []string{"a\tb", "\t", "c\td", "\t"}}
	o.normalize()
	o.resizeTable(handle{ok: true, x1: true, y1: true}, 2, 2)
	if want := []string{"a\tb", "\t", "c\td"}; !slices.Equal(o.Text, want) {
		t.Fatalf("rows %q, want %q", o.Text, want)
	}
}

func TestTableWidthSaves(t *testing.T) {
	o := object{Kind: "table", X0: 2, Y0: 1, X1: 40, Text: []string{"a\tb"}}
	o.normalize()
	data, _ := encodeYAML([]object{o})
	if !strings.Contains(string(data), "x1: 40") || strings.Contains(string(data), "y1:") {
		t.Fatalf("a widened table saves its width, not its height:\n%s", data)
	}
	back, err := decodeYAML(data)
	if err != nil || back[0].X0 != 2 || back[0].X1 != 40 {
		t.Fatalf("reloaded: %+v %v", back, err)
	}
	o.X1 = 0
	o.normalize() // to its text
	if data, _ = encodeYAML([]object{o}); strings.Contains(string(data), "x1:") {
		t.Fatalf("a table at its text's width saves no x1:\n%s", data)
	}
}

func TestTableDragMakesThatSize(t *testing.T) {
	a := testAppSized(t, 70, 24)
	a.tool = toolTable
	drag2(a, 30, 10, 60, 16)
	o := a.objs[0]
	if o.X0 != 30 || o.X1 != 60 || o.Y0 != 10 || o.Y1 != 16 || len(o.tableCells()[0]) != 3 {
		t.Fatalf("the drag's size, three columns: %+v", o)
	}
}

func TestTableAlign(t *testing.T) {
	a := cityTable(t)
	click(a, 14, 4) // the selected table's 2.1M cell
	ctrl(a, tcell.KeyCtrlF)
	ctrl(a, tcell.KeyCtrlF) // left, centered, right
	if a.objs[0].Align != "lr" {
		t.Fatalf("align %q", a.objs[0].Align)
	}
	want := `
  +-------+--------+
  | City  | People |
  +-------+--------+
  | Paris |   2.1M |
  | Rome  |   2.8M |
  | Oslo  |   0.7M |
  +-------+--------+
`
	if got := a.ascii(); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if x, _ := a.cursor(); x != 18 { // just after 2.1M, which ends at 17
		t.Fatalf("the cursor follows the text to the right: x=%d", x)
	}
	// A column added before it keeps the letters with their columns.
	ctrl(a, tcell.KeyBacktab)
	ctrl(a, tcell.KeyCtrlL)
	if a.objs[0].Align != "llr" {
		t.Fatalf("after a new column: %q", a.objs[0].Align)
	}
	ctrl(a, tcell.KeyCtrlW)
	ctrl(a, tcell.KeyEscape)
	data, _ := encodeYAML(a.objs)
	if !strings.Contains(string(data), "align: lr") {
		t.Fatalf("saved:\n%s", data)
	}
	back, err := decodeYAML(data)
	if err != nil || compose(back).String() != a.ascii() {
		t.Fatalf("reloaded: %v\n%s", err, compose(back).String())
	}
	bad := "version: 2\npages:\n- objects:\n  - {kind: table, cells: [[a]], align: x}\n"
	if _, err := decodeYAML([]byte(bad)); err == nil {
		t.Fatal("align x should fail")
	}
	ctrl(a, tcell.KeyCtrlZ)
}
