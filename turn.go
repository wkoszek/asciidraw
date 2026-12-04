package main

import (
	"fmt"
	"slices"
)

// f and F flip the selection left to right and top to bottom; r and R turn
// it a quarter turn clockwise and back. Everything turns inside the
// rectangle around the selection, which keeps its top left corner.
//
// A cell is about twice as tall as it is wide, and a quarter turn swaps
// rows and columns, so a turned drawing looks stretched or squashed. Text
// keeps reading left to right: only where it sits changes. A box too
// narrow for its label after a turn grows to fit it, as it always does. A
// paint
// stroke's character turns with it where there is a turned twin: ╱ and ╲,
// ▀ and ▐, ┌ and ┐.

const (
	flipAcross = iota // left to right
	flipDown          // top to bottom
	turnRight         // clockwise
	turnLeft          // counterclockwise
)

var turnNames = []string{"Flipped %s left to right.", "Flipped %s top to bottom.", "Turned %s clockwise.", "Turned %s counterclockwise."}

// Twins: what a character becomes when its picture flips or turns.
var (
	mirrorAcross = pairs("/\\", "╱╲", "()", "[]", "{}", "<>", "▌▐", "┌┐", "└┘", "├┤", "◀▶", "╭╮", "╰╯", "┏┓", "┗┛", "┣┫", "╔╗", "╚╝", "╠╣")
	mirrorDown   = pairs("/\\", "╱╲", "▀▄", "┌└", "┐┘", "┬┴", "^v", "▲▼", "╭╰", "╮╯", "┏┗", "┓┛", "┳┻", "╔╚", "╗╝", "╦╩")
	quarterTurn  = cycles("─│", "━┃", "═║", "╌╎", "-|", "/\\", "╱╲", "▀▐▄▌", "┌┐┘└", "├┬┤┴", "┏┓┛┗", "┣┳┫┻", "╔╗╝╚", "╠╦╣╩", "^>v<", "▲▶▼◀", "╭╮╯╰")
)

// pairs maps each character of a two-character string to the other.
func pairs(ps ...string) map[rune]rune {
	m := map[rune]rune{}
	for _, p := range ps {
		r := []rune(p)
		m[r[0]], m[r[1]] = r[1], r[0]
	}
	return m
}

// cycles maps each character to the next in its string, round to the first.
func cycles(cs ...string) map[rune]rune {
	m := map[rune]rune{}
	for _, c := range cs {
		r := []rune(c)
		for i := range r {
			m[r[i]] = r[(i+1)%len(r)]
		}
	}
	return m
}

func turnRune(r rune, how int) rune {
	var m map[rune]rune
	switch how {
	case flipAcross:
		m = mirrorAcross
	case flipDown:
		m = mirrorDown
	case turnRight:
		m = quarterTurn
	case turnLeft: // three quarter turns
		return turnRune(turnRune(turnRune(r, turnRight), turnRight), turnRight)
	}
	if t, ok := m[r]; ok {
		return t
	}
	return r
}

// turnPlace turns where a label sits in its shape.
func turnPlace(h, v, how int) (int, int) {
	switch how {
	case flipAcross:
		return -h, v
	case flipDown:
		return h, -v
	case turnRight:
		return -v, h
	default:
		return v, -h
	}
}

// turnSel flips or turns the selected shapes.
func (a *app) turnSel(how int) {
	sel := a.selected()
	if len(sel) == 0 {
		a.sayErr("Select a shape first: click it, or press Tab.")
		return
	}
	a.stopTyping()
	before := cloneObjs(a.objs)
	bx, by, bw, bh := selBounds(a.objs, sel)
	f := func(p [2]int) [2]int {
		u, v := p[0]-bx, p[1]-by
		switch how {
		case flipAcross:
			u = bw - 1 - u
		case flipDown:
			v = bh - 1 - v
		case turnRight:
			u, v = bh-1-v, u
		case turnLeft:
			u, v = v, bw-1-u
		}
		return [2]int{bx + u, by + v}
	}
	in := map[int]bool{}
	for _, i := range sel {
		in[a.objs[i].ID] = true
	}
	// Shapes first, so lines can attach again to where their shapes went.
	var lines []int
	for _, i := range sel {
		if isLine(a.objs[i].Kind) {
			lines = append(lines, i)
			continue
		}
		turnShape(&a.objs[i], f, how)
	}
	for _, i := range lines {
		o := &a.objs[i]
		if (how == turnRight || how == turnLeft) && !o.straight() {
			// The route's corners become bends, so they turn with it: a
			// leg that went across first would go down first now.
			r := o.route()
			o.Bends = slices.Clone(r[1 : len(r)-1])
		}
		p0, p1 := f([2]int{o.X0, o.Y0}), f([2]int{o.X1, o.Y1})
		o.X0, o.Y0, o.X1, o.Y1 = p0[0], p0[1], p1[0], p1[1]
		for k, b := range o.Bends {
			o.Bends[k] = f(b)
		}
		o.dropBends()
		// An end on a shape that turned too attaches to where it is now.
		// One on a shape left behind keeps its place on that shape.
		if o.From.ID != 0 && in[o.From.ID] {
			_, o.From, _ = anchorAt(a.objs, i, o.X0, o.Y0)
		}
		if o.To.ID != 0 && in[o.To.ID] {
			_, o.To, _ = anchorAt(a.objs, i, o.X1, o.Y1)
		}
	}
	if a.commit(before) {
		a.say(fmt.Sprintf(turnNames[how], a.describe(sel)))
	}
}

// turnShape moves a shape that isn't a line to where f takes it.
func turnShape(o *object, f func([2]int) [2]int, how int) {
	switch o.Kind {
	case "text":
		x, y, w, h := o.bounds()
		if how == flipAcross || how == flipDown {
			// A flip mirrors the block's rectangle, so it stays inside the
			// selection and a second flip puts it back.
			p, q := f([2]int{x, y}), f([2]int{x + w - 1, y + h - 1})
			o.X0, o.Y0 = min(p[0], q[0]), min(p[1], q[1])
			return
		}
		// The letters don't turn, so the block keeps its middle cell where
		// the turn takes that cell.
		c := f([2]int{x + (w-1)/2, y + (h-1)/2})
		o.X0, o.Y0 = max(c[0]-(w-1)/2, 0), max(c[1]-(h-1)/2, 0)
	case "paint":
		var cells [][2]int
		for r, row := range o.Text {
			for c := 0; c < len(row); c++ {
				if row[c] == maskOn {
					cells = append(cells, f([2]int{o.X0 + c, o.Y0 + r}))
				}
			}
		}
		o.Text = nil
		for _, p := range cells {
			o.paintAt(p[0], p[1])
		}
		o.Char = turnRune(o.Char, how)
	case "table":
		// Its text doesn't turn, so it keeps its size, and moves to the top
		// left of the rectangle it turns into.
		w := o.X1 - o.X0
		p, q := f([2]int{o.X0, o.Y0}), f([2]int{o.X1, o.Y1})
		o.X0, o.Y0 = min(p[0], q[0]), min(p[1], q[1])
		o.X1, o.Y1 = o.X0+w, o.Y0
		o.normalize()
	default:
		p, q := f([2]int{o.X0, o.Y0}), f([2]int{o.X1, o.Y1})
		o.X0, o.Y0, o.X1, o.Y1 = p[0], p[1], q[0], q[1]
		if hasLabel(o.Kind) {
			o.HAlign, o.VAlign = turnPlace(o.HAlign, o.VAlign, how)
		}
		o.normalize()
	}
}
