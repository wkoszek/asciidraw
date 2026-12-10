package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Prefs are how you left asciidraw: the tool, the style, the arrowheads,
// bend or straight, the pen slot, and whether the panel shows. They are
// saved on quit to prefs.yaml in the config folder and read on start. The
// drawing's own things, such as its palette and pens, stay in the drawing.

type prefs struct {
	Tool  string `yaml:"tool,omitempty"`
	Style string `yaml:"style,omitempty"`
	Heads string `yaml:"heads,omitempty"`
	Route string `yaml:"route,omitempty"`
	Pen   int    `yaml:"pen,omitempty"` // slot 1 to 10
	Panel *bool  `yaml:"panel,omitempty"`
}

// configDir is $XDG_CONFIG_HOME/asciidraw, or ~/.config/asciidraw.
func configDir() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "asciidraw")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "asciidraw")
}

// prefsPath is a variable so tests can keep away from the real file.
var prefsPath = func() string { return filepath.Join(configDir(), "prefs.yaml") }

func (a *app) prefs() prefs {
	panel := a.showPanel
	return prefs{
		Tool:  strings.ToLower(tools[a.tool].name),
		Style: styles[a.style].name,
		Heads: heads[a.heads].name,
		Route: routes[a.route].name,
		Pen:   a.pen + 1,
		Panel: &panel,
	}
}

// savePrefs writes the prefs, through a temporary file so a crash can't
// leave half of one.
func (a *app) savePrefs() error {
	data, err := yaml.Marshal(a.prefs())
	if err != nil {
		return err
	}
	p := prefsPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data = append([]byte("# asciidraw remembers these between runs. It rewrites this file on quit.\n"), data...)
	if err := os.WriteFile(p+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

// loadPrefs reads the prefs, if there are any. A setting it doesn't know is
// left as it was, and the error names it; the rest still apply.
func (a *app) loadPrefs() error {
	data, err := os.ReadFile(prefsPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var p prefs
	if err := yaml.Unmarshal(data, &p); err != nil {
		return fmt.Errorf("%s: %w", prefsPath(), err)
	}
	var bad []string
	pick := func(what, v string, n int, name func(int) string, set func(int)) {
		if v == "" {
			return
		}
		for i := 0; i < n; i++ {
			if strings.EqualFold(name(i), v) {
				set(i)
				return
			}
		}
		bad = append(bad, fmt.Sprintf("%s %q", what, v))
	}
	pick("tool", p.Tool, len(tools), func(i int) string { return tools[i].name }, func(i int) { a.tool = i })
	pick("style", p.Style, len(styles), func(i int) string { return styles[i].name }, func(i int) { a.style = i })
	pick("heads", p.Heads, len(heads), func(i int) string { return heads[i].name }, func(i int) { a.heads = i })
	pick("route", p.Route, len(routes), func(i int) string { return routes[i].name }, func(i int) { a.route = i })
	switch {
	case p.Pen >= 1 && p.Pen <= penSlots:
		a.pen = p.Pen - 1
	case p.Pen != 0:
		bad = append(bad, fmt.Sprintf("pen %d", p.Pen))
	}
	if p.Panel != nil {
		a.showPanel = *p.Panel
	}
	if len(bad) > 0 {
		return fmt.Errorf("%s: ignored unknown %s", prefsPath(), strings.Join(bad, ", "))
	}
	return nil
}
