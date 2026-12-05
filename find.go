package main

import (
	"fmt"
	"strings"
)

// / finds text anywhere in the drawing: loose text, labels on shapes and
// lines, widgets, table cells and shape names, on every page. n goes to
// the next match and N back, round from the end to the start. A match is
// selected and scrolled into view, on its own page. Case doesn't matter.
// Shapes on hidden or locked layers are left out, since they can't be
// selected.

// findText is the text a shape carries, and its name.
func findText(o object) string {
	var s string
	switch {
	case o.Kind == "paint":
		// its Text is a mask, not words
	case isTable(o.Kind):
		s = strings.ReplaceAll(strings.Join(o.Text, "\n"), "\t", " ")
	default:
		s = strings.Join(o.Text, "\n")
	}
	if o.Name != "" {
		s += "\n" + o.Name
	}
	return s
}

func (a *app) askFind() {
	a.stopTyping()
	a.ask("Find: ", a.findQ, func(s string) {
		a.findQ = s
		a.findNext(1)
	})
}

// findNext goes to the next match after the selection, or the one before
// it when dir is -1.
func (a *app) findNext(dir int) {
	q := strings.ToLower(strings.TrimSpace(a.findQ))
	if q == "" {
		a.sayErr("Nothing to find yet. / and type what to look for.")
		return
	}
	var hits [][2]int // page, shape
	for p, objs := range a.allPages() {
		lay := a.pages[p].lay
		if p == a.page {
			lay = a.lay
		}
		for i, o := range objs {
			if (lay.hidden|lay.locked)&layerBit(o.Layer) == 0 && strings.Contains(strings.ToLower(findText(o)), q) {
				hits = append(hits, [2]int{p, i})
			}
		}
	}
	if len(hits) == 0 {
		a.sayErr(fmt.Sprintf("No %q anywhere in the drawing.", a.findQ))
		return
	}
	at := [2]int{a.page, a.sel}
	after := func(h [2]int) bool { return h[0] > at[0] || h[0] == at[0] && h[1] > at[1] }
	k := 0
	if dir > 0 {
		k = 0 // round to the first
		for j, h := range hits {
			if after(h) {
				k = j
				break
			}
		}
	} else {
		k = len(hits) - 1 // round to the last
		for j := len(hits) - 1; j >= 0; j-- {
			if h := hits[j]; !after(h) && h != at {
				k = j
				break
			}
		}
	}
	h := hits[k]
	if h[0] != a.page {
		a.gotoPage(h[0])
	}
	a.stopTyping()
	a.setSelection([]int{h[1]}, h[1])
	a.reveal(h[1])
	a.say(fmt.Sprintf("Found %q: %d of %d, on page %s. n next, N back.", a.findQ, k+1, len(hits), pageChar(h[0])))
}

// reveal scrolls the view to put shape i in the middle, unless it is in
// view already.
func (a *app) reveal(i int) {
	cw, ch := a.canvasSize()
	x, y, w, h := a.objs[i].bounds()
	if x < a.vx || x+w > a.vx+cw {
		a.vx = max(x+w/2-cw/2, 0)
	}
	if y < a.vy || y+h > a.vy+ch {
		a.vy = max(y+h/2-ch/2, 0)
	}
}
