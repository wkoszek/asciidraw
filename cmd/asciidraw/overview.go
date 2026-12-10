package main

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
)

// z shows the whole page shrunk to fit the window. Each cell on screen
// stands for a square block of the drawing and shows the block's most
// telling character: a piece of line if it has one, so outlines stay
// readable, or else its first letter. The window you were looking at is a
// blue rectangle. The arrow keys move it, Enter or z goes there, Esc goes
// back to where you were. A click goes straight to that spot.

type overview struct {
	k      int // drawing cells per screen cell, across and down
	vx, vy int // the view when z was pressed, for Esc
}

// overviewScale is how many drawing cells each screen cell must stand for
// so the page and the view both fit.
func (a *app) overviewScale() int {
	cw, ch := a.canvasSize()
	scene := composeLayers(a.objs, a.lay.hidden)
	w, h := a.vx+cw, a.vy+ch
	for y, row := range scene.rows {
		if len(row) > 0 {
			w, h = max(w, len(row)), max(h, y+1)
		}
	}
	return max((w+cw-1)/cw, (h+ch-1)/ch, 1)
}

func (a *app) openOverview() {
	a.stopTyping()
	k := a.overviewScale()
	if k == 1 {
		a.say("The whole page fits in the window already.")
		return
	}
	a.over = &overview{k: k, vx: a.vx, vy: a.vy}
	a.say(fmt.Sprintf("Overview, 1:%d. ←→↑↓ or a click picks where to look; Enter goes there, Esc back.", k))
}

func (a *app) closeOverview(keep bool) {
	o := a.over
	a.over = nil
	if !keep {
		a.vx, a.vy = o.vx, o.vy
		a.say("Back where you were.")
		return
	}
	a.say(fmt.Sprintf("View at %d,%d.", a.vx, a.vy))
}

func (a *app) overviewKey(ev *tcell.EventKey) {
	k := a.over.k
	switch ev.Key() {
	case tcell.KeyLeft:
		a.vx = max(a.vx-k, 0)
	case tcell.KeyRight:
		a.vx += k
	case tcell.KeyUp:
		a.vy = max(a.vy-k, 0)
	case tcell.KeyDown:
		a.vy += k
	case tcell.KeyEnter:
		a.closeOverview(true)
	case tcell.KeyEscape:
		a.closeOverview(false)
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'z':
			a.closeOverview(true)
		case 'q':
			a.closeOverview(false)
		}
	}
}

// overviewMouse: a click centers the view on the spot and goes there.
func (a *app) overviewMouse(sx, sy int, b tcell.ButtonMask) {
	if b&tcell.Button1 == 0 {
		return
	}
	cw, ch := a.canvasSize()
	if sx >= cw || sy >= ch {
		return
	}
	k := a.over.k
	a.vx, a.vy = max(sx*k+k/2-cw/2, 0), max(sy*k+k/2-ch/2, 0)
	a.closeOverview(true)
}

// overviewCell is what a screen cell shows: the block's most telling
// character, and the shape that drew it.
func overviewCell(scene *canvas, x0, y0, k int) (rune, int, string) {
	r, owner, bg := ' ', -1, ""
	for y := y0; y < y0+k; y++ {
		for x := x0; x < x0+k; x++ {
			c := scene.get(x, y)
			if bg == "" {
				bg = scene.bgAt(x, y)
			}
			if c == ' ' {
				continue
			}
			if y < len(scene.arm) && x < len(scene.arm[y]) && scene.arm[y][x] != 0 {
				return c, scene.owner(x, y), bg // a piece of line wins
			}
			if r == ' ' {
				r, owner = c, scene.owner(x, y)
			}
		}
	}
	return r, owner, bg
}

func (a *app) renderOverview() {
	cw, ch := a.canvasSize()
	k := a.over.k
	scene := composeLayers(a.objs, a.lay.hidden)
	// The window, in screen cells, and rounded out.
	wx0, wy0 := a.vx/k, a.vy/k
	wx1, wy1 := (a.vx+cw-1)/k, (a.vy+ch-1)/k
	for sy := 0; sy < ch; sy++ {
		for sx := 0; sx < cw; sx++ {
			r, owner, bg := overviewCell(scene, sx*k, sy*k, k)
			st := tcell.StyleDefault
			if owner >= 0 && owner < len(a.objs) && a.objs[owner].FG != "" {
				st = st.Foreground(colorOf(a.objs[owner].FG))
			}
			if bg != "" {
				st = st.Background(colorOf(bg))
			}
			if sx >= wx0 && sx <= wx1 && sy >= wy0 && sy <= wy1 {
				st = st.Background(tcell.PaletteColor(24)) // the window: blue
			}
			a.s.SetContent(sx, sy, r, nil, st)
		}
	}
}
