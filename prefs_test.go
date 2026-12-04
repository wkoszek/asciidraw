package main

import (
	"os"
	"strings"
	"testing"
)

func TestPrefsRoundTrip(t *testing.T) {
	t.Cleanup(func() { os.Remove(prefsPath()) })
	a := testAppSized(t, 80, 24)
	if err := a.loadPrefs(); err != nil {
		t.Fatalf("no file is no error: %v", err)
	}
	a.tool, a.style, a.heads, a.route, a.pen, a.showPanel = toolArrow, 4, 2, routeStraight, 9, false
	if err := a.savePrefs(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(prefsPath())
	for _, s := range []string{"tool: arrow", "style: heavy", "heads: both", "route: straight", "pen: 10", "panel: false"} {
		if !strings.Contains(string(data), s) {
			t.Fatalf("missing %q in\n%s", s, data)
		}
	}
	b := testAppSized(t, 80, 24)
	if err := b.loadPrefs(); err != nil {
		t.Fatal(err)
	}
	if b.tool != toolArrow || b.style != 4 || b.heads != 2 || b.route != routeStraight || b.pen != 9 || b.showPanel {
		t.Fatalf("loaded: tool=%d style=%d heads=%d route=%d pen=%d panel=%v", b.tool, b.style, b.heads, b.route, b.pen, b.showPanel)
	}
}

func TestPrefsKeepGoodSettings(t *testing.T) {
	t.Cleanup(func() { os.Remove(prefsPath()) })
	os.WriteFile(prefsPath(), []byte("tool: Pen\nstyle: wavy\npen: 42\n"), 0o644)
	a := testAppSized(t, 80, 24)
	err := a.loadPrefs()
	if err == nil || !strings.Contains(err.Error(), `style "wavy"`) || !strings.Contains(err.Error(), "pen 42") {
		t.Fatalf("want the bad settings named: %v", err)
	}
	if a.tool != toolPen || a.style != 0 || a.pen != 0 {
		t.Fatalf("good settings apply, bad ones don't: tool=%d style=%d pen=%d", a.tool, a.style, a.pen)
	}
}
