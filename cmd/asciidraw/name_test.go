package main

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestNameShape(t *testing.T) {
	a := testAppSized(t, 100, 30)
	a.objs = []object{
		{Kind: "box", X0: 0, Y0: 0, X1: 19, Y1: 7},
		{Kind: "text", X0: 30, Y0: 2, Text: []string{"hi"}},
	}
	if got := a.objs[0].label(); !strings.Contains(got, "20×8 at 0,0") {
		t.Fatalf("unnamed box: %q", got)
	}

	key(a, 'm')
	if !a.msgErr || a.prompt != nil {
		t.Fatal("m with nothing selected should say so")
	}

	a.setSelection([]int{0}, 0)
	key(a, 'm')
	typeStr(a, "  side   bar  ")
	ctrl(a, tcell.KeyEnter)
	if a.objs[0].Name != "side bar" {
		t.Fatalf("name %q", a.objs[0].Name)
	}
	if got := a.objs[0].label(); got != "Box    side bar" {
		t.Fatalf("panel row: %q", got)
	}
	if a.describe([]int{0}) != "Box side bar" {
		t.Fatalf("describe: %q", a.describe([]int{0}))
	}

	// The prompt starts with the name it has; ^U and Enter take it away.
	key(a, 'm')
	if string(a.prompt.buf) != "side bar" {
		t.Fatalf("prefill %q", string(a.prompt.buf))
	}
	ctrl(a, tcell.KeyCtrlU)
	ctrl(a, tcell.KeyEnter)
	if a.objs[0].Name != "" {
		t.Fatalf("cleared: %q", a.objs[0].Name)
	}
	ctrl(a, tcell.KeyCtrlZ)
	if a.objs[0].Name != "side bar" {
		t.Fatalf("undo: %q", a.objs[0].Name)
	}

	a.setSelection([]int{0, 1}, 1)
	key(a, 'm')
	if !a.msgErr || a.prompt != nil {
		t.Fatal("m with two shapes selected should say so")
	}
}

func TestNameNeverDrawn(t *testing.T) {
	plain := []object{{Kind: "box", X0: 0, Y0: 0, X1: 9, Y1: 3}}
	named := []object{{Kind: "box", Name: "sidebar", X0: 0, Y0: 0, X1: 9, Y1: 3}}
	if compose(plain).String() != compose(named).String() {
		t.Fatal("a name must not change the picture")
	}
}

func TestNameSavesAndFinds(t *testing.T) {
	objs := []object{
		{Kind: "box", Name: "sidebar", X0: 0, Y0: 0, X1: 9, Y1: 3},
		{Kind: "paint", Name: "smudge", Char: '#', X0: 20, Y0: 0, Text: []string{"#"}},
	}
	data := must(encodeYAML(objs))
	if !strings.Contains(string(data), "name: sidebar") {
		t.Fatalf("no name in the file:\n%s", data)
	}
	back, err := decodeYAML(data)
	if err != nil {
		t.Fatal(err)
	}
	if back[0].Name != "sidebar" || back[1].Name != "smudge" {
		t.Fatalf("names back: %q %q", back[0].Name, back[1].Name)
	}
	if strings.Contains(string(must(encodeYAML([]object{{Kind: "box", X1: 3, Y1: 3}}))), "name") {
		t.Fatal("an unnamed shape should not write a name")
	}
	// A hand-edited name comes back as one tidy line.
	back, err = decodeYAML([]byte("objects:\n  - kind: box\n    name: \"left\\n  menu\"\n    x1: 3\n    y1: 3\n"))
	if err != nil || back[0].Name != "left menu" {
		t.Fatalf("cleaned name %q, %v", back[0].Name, err)
	}

	a := testAppSized(t, 60, 20)
	a.objs = back[:0]
	a.objs = append(a.objs, objs...)
	a.findQ = "SMUDGE"
	a.findNext(1)
	if a.sel != 1 {
		t.Fatalf("find by name: sel %d, msg %q", a.sel, a.msg)
	}
}
