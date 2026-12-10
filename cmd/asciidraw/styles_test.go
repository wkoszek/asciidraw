package main

import (
	"strings"
	"testing"
)

// Heavy and dashed boxes export as vector lines, not font glyphs.
func TestHeavyAndDashedExport(t *testing.T) {
	objs := []object{
		{Kind: "box", X0: 0, Y0: 0, X1: 9, Y1: 3, Style: styleNamed(t, "heavy")},
		{Kind: "box", X0: 12, Y0: 0, X1: 20, Y1: 3, Style: styleNamed(t, "dashed")},
	}
	svg := string(renderSVG([][]object{objs}, 12, themes["light"]))
	if strings.ContainsAny(svg, "━┃┏╌╎") {
		t.Fatalf("line characters should be paths, not text:\n%s", svg)
	}
	if !strings.Contains(svg, "stroke-dasharray") || strings.Count(svg, "<path ") != 3 {
		t.Fatalf("want a light path for the dashed corners, a heavy path and a dashed path:\n%s", svg)
	}
	// In PNG, a heavy line is thicker than a light one.
	ink := func(style string) int {
		o := object{Kind: "line", X0: 0, Y0: 0, X1: 6, Y1: 0, Style: styleNamed(t, style)}
		img := renderPages([][]object{{o}}, 16, themes["light"])
		n := 0
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if r, _, _, _ := img.At(x, y).RGBA(); r < 0x8000 {
					n++
				}
			}
		}
		return n
	}
	if l, h, d := ink("line"), ink("heavy"), ink("dashed"); h <= l || d >= l {
		t.Fatalf("ink: line %d, heavy %d, dashed %d", l, h, d)
	}
}

func styleNamed(t *testing.T, name string) int {
	t.Helper()
	i, ok := styleIndex(name)
	if !ok || name == "" {
		t.Fatalf("no style %q", name)
	}
	return i
}
