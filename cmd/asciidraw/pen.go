package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

// The Pen paints free-form strokes with any character. Ten slots, each a
// character with a text and a background color, sit in a bar at the bottom
// right of the canvas while the Pen is picked. 1-9 and 0 pick a slot; e, a
// click on the slot already picked, or a right-click opens it for editing.
//
// A stroke, from press to release, is one "paint" object. Char is its
// character. Text is its mask: one string per row from X0, Y0, with maskOn
// where the stroke covers a cell. X1, Y1 is the bottom right of the mask.

type penSlot struct {
	Char   rune
	FG, BG string
}

const (
	penSlots = 10
	maskOn   = '#'
)

var defaultPens = []penSlot{
	{'█', "", ""},
	{'▓', "", ""},
	{'▒', "", ""},
	{'░', "", ""},
	{'#', "", ""},
	{'*', "#f59e0b", ""},
	{'.', "#737373", ""},
	{' ', "", "#ef4444"},
	{'█', "#22c55e", ""},
	{'█', "#3b82f6", ""},
}

// penChars are the characters the editor offers to click.
var penChars = []rune("█▓▒░▀▄▌▐■●○◆★♥♦♣♠•·╳#*+ox@")

// slotKey is the key that picks a slot: 1 to 9, then 0.
func slotKey(i int) string { return string("1234567890"[i]) }

// penCharOK says why a character can't be a pen, or nil if it can.
func penCharOK(r rune) error {
	if !unicode.IsPrint(r) {
		return fmt.Errorf("U+%04X can't be drawn; pick a printable character", r)
	}
	if w := uniseg.StringWidth(string(r)); w != 1 {
		return fmt.Errorf("%c takes %d cells; a pen needs a character one cell wide", r, w)
	}
	return nil
}

// parseCode reads a code point typed as 2588, U+2588, 0x2588 or █.
func parseCode(s string) (rune, error) {
	s = strings.TrimSpace(s)
	for _, p := range []string{"U+", "u+", "0x", "0X", `\u`, `\U`} {
		s = strings.TrimPrefix(s, p)
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil || !utf8.ValidRune(rune(v)) {
		return 0, fmt.Errorf("that isn't a code point; try 2588 or U+2588")
	}
	r := rune(v)
	return r, penCharOK(r)
}

// charName shows a pen's character, with a space spelled out.
func charName(r rune) string {
	if r == ' ' {
		return "space"
	}
	return fmt.Sprintf("%c U+%04X", r, r)
}

func (p penSlot) describe() string {
	return fmt.Sprintf("%s, text %s, background %s", charName(p.Char), colorName(p.FG), colorName(p.BG))
}

// ---- strokes ----

func newStroke(p penSlot, layer, x, y int) object {
	o := object{Kind: "paint", Char: p.Char, FG: p.FG, BG: p.BG, Layer: layer, X0: x, Y0: y}
	o.paintAt(x, y)
	return o
}

// painted says whether a stroke covers (x, y).
func (o object) painted(x, y int) bool {
	r, c := y-o.Y0, x-o.X0
	return r >= 0 && r < len(o.Text) && c >= 0 && c < len(o.Text[r]) && o.Text[r][c] == maskOn
}

func (o object) cells() int {
	n := 0
	for _, row := range o.Text {
		n += strings.Count(row, string(maskOn))
	}
	return n
}

// paintAt adds a cell to a stroke, growing the mask to take it.
func (o *object) paintAt(x, y int) {
	if x < 0 || y < 0 || o.painted(x, y) {
		return
	}
	if len(o.Text) == 0 {
		o.X0, o.Y0 = x, y
	}
	if y < o.Y0 {
		o.Text = append(make([]string, o.Y0-y), o.Text...)
		o.Y0 = y
	}
	if x < o.X0 {
		pad := strings.Repeat(" ", o.X0-x)
		for i, row := range o.Text {
			if row != "" {
				o.Text[i] = pad + row
			}
		}
		o.X0 = x
	}
	for len(o.Text) <= y-o.Y0 {
		o.Text = append(o.Text, "")
	}
	r, c := y-o.Y0, x-o.X0
	row := []byte(o.Text[r])
	for len(row) <= c {
		row = append(row, ' ')
	}
	row[c] = maskOn
	o.Text[r] = string(row)
	o.fitStroke()
}

// rubAt takes a cell out of a stroke, and says whether it had one there.
func (o *object) rubAt(x, y int) bool {
	if !o.painted(x, y) {
		return false
	}
	r := []byte(o.Text[y-o.Y0])
	r[x-o.X0] = ' '
	o.Text[y-o.Y0] = string(r)
	o.fitStroke()
	return true
}

// fitStroke trims empty rows and columns off the mask and sets X1, Y1 to
// its bottom right. It fails on a mask with anything but maskOn and spaces.
func (o *object) fitStroke() error {
	for i, row := range o.Text {
		if strings.Trim(row, string(maskOn)+" ") != "" {
			return fmt.Errorf("a paint mask holds only %q and spaces, not %q", maskOn, row)
		}
		o.Text[i] = strings.TrimRight(row, " ")
	}
	for len(o.Text) > 0 && o.Text[0] == "" {
		o.Text, o.Y0 = o.Text[1:], o.Y0+1
	}
	for len(o.Text) > 0 && o.Text[len(o.Text)-1] == "" {
		o.Text = o.Text[:len(o.Text)-1]
	}
	if len(o.Text) == 0 {
		o.Text = nil
		o.X1, o.Y1 = o.X0, o.Y0
		return nil
	}
	lead, w := -1, 0
	for _, row := range o.Text {
		if row == "" {
			continue
		}
		n := len(row) - len(strings.TrimLeft(row, " "))
		if lead < 0 || n < lead {
			lead = n
		}
	}
	for i, row := range o.Text {
		if row != "" {
			o.Text[i] = row[lead:]
		}
		w = max(w, len(o.Text[i]))
	}
	o.X0 += lead
	o.X1, o.Y1 = o.X0+w-1, o.Y0+len(o.Text)-1
	return nil
}

func (o object) drawStroke(c *canvas) {
	for i, row := range o.Text {
		for j := 0; j < len(row); j++ {
			if row[j] == maskOn {
				c.set(o.X0+j, o.Y0+i, o.Char)
			}
		}
	}
}

// startStroke begins a stroke with the current slot where the mouse went down.
func (a *app) startStroke(d *drag, x, y int) {
	a.objs = append(a.objs, newStroke(a.pens[a.pen], a.lay.active, x, y))
	d.obj = len(a.objs) - 1
}

// rub takes (x, y) out of every paint stroke that can be picked there, and
// drops strokes left with nothing.
func (a *app) rub(x, y int) {
	for i := len(a.objs) - 1; i >= 0; i-- {
		if a.objs[i].Kind == "paint" && a.pickable(i) && a.objs[i].rubAt(x, y) && a.objs[i].cells() == 0 {
			a.remove(i)
		}
	}
}

// eachCell calls f on every cell from (x0, y0) to (x1, y1), so a fast drag
// leaves no gaps.
func eachCell(x0, y0, x1, y1 int, f func(x, y int)) {
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		f(x0, y0)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// pickPen picks a slot, and the Pen with it.
func (a *app) pickPen(i int) {
	if a.tool != toolPen {
		a.lastTool = a.tool
		a.penMode = penDraw
	}
	a.pen, a.tool = i, toolPen
	a.say(fmt.Sprintf("Pen %s: %s. e or a second click changes it.", slotKey(i), a.pens[i].describe()))
}

// ---- the pen bar ----

const penSlotW = 4 // "[1▒]"

// penBarBox is the bar's frame, at the bottom right of the canvas.
func (a *app) penBarBox() (x0, y0, w, h int) {
	w, h = 2+penSlots*penSlotW, 3
	cw, ch := a.canvasSize()
	return max(cw-w, 0), max(ch-h, 0), w, h
}

func (a *app) inPenBar(sx, sy int) bool {
	if a.tool != toolPen {
		return false
	}
	x0, y0, w, h := a.penBarBox()
	cw, _ := a.canvasSize()
	return sx >= x0 && sx < min(x0+w, cw) && sy >= y0 && sy < y0+h
}

// penSlotAt gives the slot under (sx, sy) in the bar.
func (a *app) penSlotAt(sx, sy int) (int, bool) {
	x0, y0, _, _ := a.penBarBox()
	k := sx - (x0 + 1)
	if sy != y0+1 || k < 0 || k/penSlotW >= penSlots {
		return 0, false
	}
	return k / penSlotW, true
}

func (a *app) penBarClick(sx, sy int, right bool) {
	i, ok := a.penSlotAt(sx, sy)
	switch {
	case !ok:
	case right || i == a.pen:
		a.openPenEdit(i)
	default:
		a.pickPen(i)
	}
}

// penStyle is how a slot's character looks on screen.
func penStyle(p penSlot) tcell.Style {
	st := tcell.StyleDefault
	if p.FG != "" {
		st = st.Foreground(colorOf(p.FG))
	}
	if p.BG != "" {
		st = st.Background(colorOf(p.BG))
	}
	return st
}

func (a *app) renderPenBar() {
	if a.tool != toolPen {
		return
	}
	x0, y0, w, h := a.penBarBox()
	a.frame(x0, y0, w, h, penModeNames[a.penMode])
	a.text(x0+w-26, y0+h-1, " e edit  b fill  i pick ", tcell.StyleDefault.Foreground(tcell.ColorAqua))
	mark := tcell.StyleDefault.Bold(true).Foreground(tcell.ColorAqua)
	for i, p := range a.pens {
		x := x0 + 1 + i*penSlotW
		key := tcell.StyleDefault.Dim(true)
		if i == a.pen {
			a.s.SetContent(x, y0+1, '[', nil, mark)
			a.s.SetContent(x+3, y0+1, ']', nil, mark)
			key = mark
		}
		a.text(x+1, y0+1, slotKey(i), key)
		a.s.SetContent(x+2, y0+1, p.Char, nil, penStyle(p))
	}
}

// ---- the slot editor ----

const (
	penRowChar = iota
	penRowText
	penRowBack
)

// The color rows hold the default, the 16 palette colors, then one more
// for a color that is neither: a hex color typed with ^X, or one from a file.
const penOther = 1 + palSlots

type penEditor struct {
	slot int
	was  penSlot
	row  int
	cur  [3]int    // the cursor in each row; -1 in the character row: not one offered
	hex  [3]string // the other color in each color row, if any
}

func (a *app) openPenEdit(i int) {
	if a.tool != toolPen {
		a.lastTool = a.tool
	}
	a.pen, a.tool = i, toolPen
	p := a.pens[i]
	e := &penEditor{slot: i, was: p, row: penRowChar}
	e.cur[penRowChar] = slices.Index(penChars, p.Char)
	a.penEdit = e
	a.loadPenColor(penRowText, p.FG)
	a.loadPenColor(penRowBack, p.BG)
	a.say("Type a character, or ^U for a code. Enter keeps it, Esc puts it back.")
}

func (a *app) loadPenColor(row int, c string) {
	e := a.penEdit
	switch i := slices.Index(a.pal, c); {
	case c == "":
		e.cur[row] = 0
	case i >= 0:
		e.cur[row] = 1 + i
	default:
		e.cur[row], e.hex[row] = penOther, c
	}
}

func (a *app) penColorAt(row, k int) string {
	switch {
	case k == 0:
		return ""
	case k == penOther:
		return a.penEdit.hex[row]
	}
	return a.pal[k-1]
}

// setPenColor puts the color under the row's cursor on the slot.
func (a *app) setPenColor(row int) {
	e := a.penEdit
	c := a.penColorAt(row, e.cur[row])
	if row == penRowText {
		a.pens[e.slot].FG = c
	} else {
		a.pens[e.slot].BG = c
	}
}

func (a *app) setPenChar(r rune) {
	if err := penCharOK(r); err != nil {
		a.sayErr(err.Error())
		return
	}
	e := a.penEdit
	a.pens[e.slot].Char = r
	e.cur[penRowChar] = slices.Index(penChars, r)
	a.say("Character: " + charName(r) + ". Enter keeps it.")
}

func (a *app) penStep(d int) {
	e := a.penEdit
	if e.row == penRowChar {
		n := len(penChars)
		k := e.cur[penRowChar]
		if k < 0 && d < 0 { // not one offered: ← goes to the last
			k = 0
		}
		a.setPenChar(penChars[((k+d)%n+n)%n])
		return
	}
	n := penOther
	if e.hex[e.row] != "" {
		n++
	}
	e.cur[e.row] = ((e.cur[e.row]+d)%n + n) % n
	a.setPenColor(e.row)
}

func (a *app) askPenCode() {
	e := a.penEdit
	a.ask("Unicode code, like 2588 or U+2588: ", "U+", func(s string) {
		if a.penEdit != e {
			return
		}
		r, err := parseCode(s)
		if err != nil {
			a.sayErr(err.Error())
			return
		}
		e.row = penRowChar
		a.setPenChar(r)
	})
}

// askPenHex asks for a hex color for the text, or for the background when
// the cursor is on that row.
func (a *app) askPenHex() {
	e := a.penEdit
	row := e.row
	if row == penRowChar {
		row = penRowText
	}
	initial := "#"
	if e.hex[row] != "" {
		initial = e.hex[row]
	}
	a.ask(fmt.Sprintf("Hex color for the %s, like #ff8800: ", rowName(row-1)), initial, func(s string) {
		if a.penEdit != e {
			return
		}
		h, ok := parseHex(s)
		if !ok {
			a.sayErr("That isn't a hex color. Try #ff8800, or #f80 for short.")
			return
		}
		e.row, e.hex[row], e.cur[row] = row, h, penOther
		a.setPenColor(row)
		a.say("Picked " + h + ". Enter keeps it.")
	})
}

func (a *app) closePenEdit(keep bool) {
	e := a.penEdit
	a.penEdit = nil
	if !keep {
		a.pens[e.slot] = e.was
		a.say("Pen unchanged.")
		return
	}
	if a.pens[e.slot] != e.was {
		a.dirty = true // the slots are saved with the drawing
	}
	a.say(fmt.Sprintf("Pen %s: %s.", slotKey(e.slot), a.pens[e.slot].describe()))
}

func (a *app) penEditKey(ev *tcell.EventKey) {
	e := a.penEdit
	switch ev.Key() {
	case tcell.KeyLeft:
		a.penStep(-1)
	case tcell.KeyRight:
		a.penStep(1)
	case tcell.KeyUp, tcell.KeyBacktab:
		e.row = (e.row + 2) % 3
	case tcell.KeyDown, tcell.KeyTab:
		e.row = (e.row + 1) % 3
	case tcell.KeyEnter:
		a.closePenEdit(true)
	case tcell.KeyEscape:
		a.closePenEdit(false)
	case tcell.KeyCtrlU:
		a.askPenCode()
	case tcell.KeyCtrlX:
		a.askPenHex()
	case tcell.KeyRune:
		a.setPenChar(ev.Rune())
	}
}

const (
	penEditH    = 7
	penEditLeft = 8 // where the swatches start, past the row names
	penCodeBtn  = "[ ^U code ]"
	penEditHelp = "type: character  ←→↑↓ pick  ^X hex  Enter keep  Esc undo"
)

// penEditBox sits low in the window, like the C picker.
func (a *app) penEditBox() (x0, y0, w, h int) {
	w = max(penEditLeft+len(penChars)*2, penEditLeft+(penOther+1)*3, runeLen(penEditHelp)+3) + 1
	h = penEditH
	sw, sh := a.s.Size()
	return max((sw-w)/2, 0), max(sh-2-h-1, 0), w, h
}

func (a *app) onPenCodeBtn(x, y int) bool {
	x0, y0, w, _ := a.penEditBox()
	bx := x0 + w - 2 - runeLen(penCodeBtn)
	return y == y0+4 && x >= bx && x < bx+runeLen(penCodeBtn)
}

func (a *app) penEditMouse(x, y int, b tcell.ButtonMask) {
	if b&tcell.Button1 == 0 {
		return
	}
	e := a.penEdit
	x0, y0, w, h := a.penEditBox()
	row, k := y-y0-1, x-(x0+penEditLeft)
	switch {
	case a.onPenCodeBtn(x, y):
		a.askPenCode()
	case x < x0 || x >= x0+w || y < y0 || y >= y0+h:
		a.closePenEdit(true) // a click outside keeps it, like the C picker
	case row < 0 || row > penRowBack:
	case k < 0:
		e.row = row // a click on the row's name
	case row == penRowChar:
		if k%2 == 0 && k/2 < len(penChars) {
			e.row = row
			a.setPenChar(penChars[k/2])
		}
	case k%3 != 2 && k/3 <= penOther:
		e.row = row
		if k/3 == penOther && e.hex[row] == "" {
			a.askPenHex()
			return
		}
		e.cur[row] = k / 3
		a.setPenColor(row)
	}
}

func (a *app) renderPenEdit() {
	e := a.penEdit
	p := a.pens[e.slot]
	x0, y0, w, _ := a.penEditBox()
	a.frame(x0, y0, w, penEditH, fmt.Sprintf(" Pen %s ", slotKey(e.slot)))
	mark := func(x, y, wide, row int) {
		st := tcell.StyleDefault.Bold(true)
		if row == e.row {
			st = st.Foreground(tcell.ColorAqua)
		}
		a.s.SetContent(x-1, y, '[', nil, st)
		a.s.SetContent(x+wide, y, ']', nil, st)
	}
	for row, label := range []string{" Char", " Text", " Back"} {
		y := y0 + 1 + row
		ls := tcell.StyleDefault
		if row == e.row {
			ls = ls.Bold(true).Foreground(tcell.ColorAqua)
		}
		a.text(x0+1, y, label, ls)
		if row == penRowChar {
			for k, r := range penChars {
				x := x0 + penEditLeft + k*2
				if k == e.cur[row] {
					mark(x, y, 1, row)
				}
				a.s.SetContent(x, y, r, nil, tcell.StyleDefault)
			}
			continue
		}
		for k := 0; k <= penOther; k++ {
			x := x0 + penEditLeft + k*3
			c := a.penColorAt(row, k)
			cells, st := "██", tcell.StyleDefault.Foreground(colorOf(c))
			switch {
			case k == 0:
				cells, st = "··", tcell.StyleDefault.Dim(true)
			case k == penOther && c == "":
				cells, st = " #", tcell.StyleDefault.Dim(true)
			}
			if k == e.cur[row] {
				mark(x, y, 2, row)
			}
			a.text(x, y, cells, st)
		}
	}
	y := y0 + 4
	for i := 0; i < 6; i++ {
		a.s.SetContent(x0+2+i, y, p.Char, nil, penStyle(p))
	}
	a.text(x0+10, y, charName(p.Char), tcell.StyleDefault.Bold(true))
	a.text(x0+w-2-runeLen(penCodeBtn), y, penCodeBtn, tcell.StyleDefault.Reverse(true))
	a.text(x0+2, y0+5, penEditHelp, tcell.StyleDefault.Dim(true))
}

// ---- saving the slots ----

type filePen struct {
	Char string `yaml:"char"`
	FG   string `yaml:"fg,omitempty"`
	BG   string `yaml:"bg,omitempty"`
}

// toFilePens gives the slots to save, or nil while they are the defaults.
func toFilePens(pens []penSlot) []filePen {
	if pens == nil || slices.Equal(pens, defaultPens) {
		return nil
	}
	var out []filePen
	for _, p := range pens {
		out = append(out, filePen{string(p.Char), p.FG, p.BG})
	}
	return out
}

// fromFilePens reads the slots. Missing ones keep their defaults.
func fromFilePens(fs []filePen) ([]penSlot, error) {
	if len(fs) > penSlots {
		return nil, fmt.Errorf("the file has %d pens; there are %d slots", len(fs), penSlots)
	}
	pens := slices.Clone(defaultPens)
	for i, f := range fs {
		r := []rune(f.Char)
		if len(r) != 1 {
			return nil, fmt.Errorf("pen %d: %q is not one character", i+1, f.Char)
		}
		if err := penCharOK(r[0]); err != nil {
			return nil, fmt.Errorf("pen %d: %w", i+1, err)
		}
		fg, ok1 := cleanColor(f.FG)
		bg, ok2 := cleanColor(f.BG)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("pen %d: unknown color", i+1)
		}
		pens[i] = penSlot{r[0], fg, bg}
	}
	return pens, nil
}

// ---- the bucket and the eyedropper ----

// What a click with the Pen does: paint, fill an area, or pick up a cell.
const (
	penDraw = iota
	penBucket
	penPick
)

var penModeNames = []string{" Pen ", " Pen: fill ", " Pen: pick "}

// maxFill is the most cells one fill takes, so a click on open canvas
// can't run away.
const maxFill = 50000

// setPenMode is b and i: the bucket stays on until b again; the
// eyedropper picks one cell and goes back to painting.
func (a *app) setPenMode(m int) {
	if a.tool != toolPen {
		a.lastTool = a.tool
	}
	a.tool = toolPen
	if a.penMode == m && m == penBucket {
		m = penDraw
	}
	a.penMode = m
	switch m {
	case penBucket:
		a.say(fmt.Sprintf("Fill: a click fills the area under it with pen %s. b again to paint.", slotKey(a.pen)))
	case penPick:
		a.say(fmt.Sprintf("Pick: click a cell to copy its character and colors into pen %s.", slotKey(a.pen)))
	default:
		a.say("Pen: drag to paint.")
	}
}

// fill paints every cell joined to (x, y), side by side, that shows the
// same character on the same background, as one new stroke. On open
// canvas it stops at the edge of the drawing or of the window, whichever
// is further.
func (a *app) fill(x, y int) {
	scene := composeLayers(a.objs, a.lay.hidden)
	r0, bg0 := scene.get(x, y), scene.bgAt(x, y)
	p := a.pens[a.pen]
	if r0 == p.Char && bg0 == p.BG && (r0 != ' ' || bg0 != "") {
		a.say("That area is painted with this pen already.")
		return
	}
	cw, ch := a.canvasSize()
	maxX, maxY := a.vx+cw, a.vy+ch
	for y, row := range scene.rows {
		maxX, maxY = max(maxX, len(row)), max(maxY, y+1)
	}
	seen := map[[2]int]bool{{x, y}: true}
	queue := [][2]int{{x, y}}
	var cells [][2]int
	edge := false
	for len(queue) > 0 && len(cells) < maxFill {
		q := queue[0]
		queue = queue[1:]
		cells = append(cells, q)
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{q[0] + d[0], q[1] + d[1]}
			if n[0] < 0 || n[1] < 0 || n[0] >= maxX || n[1] >= maxY {
				edge = true
				continue
			}
			if !seen[n] && scene.get(n[0], n[1]) == r0 && scene.bgAt(n[0], n[1]) == bg0 {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	before := cloneObjs(a.objs)
	o := newStroke(p, a.lay.active, x, y)
	for _, c := range cells {
		o.paintAt(c[0], c[1])
	}
	a.objs = append(a.objs, o)
	a.commit(before)
	msg := fmt.Sprintf("Filled %d cells.", len(cells))
	if edge {
		msg = fmt.Sprintf("Filled %d cells, out to the edge: the area isn't closed.", len(cells))
	}
	a.say(msg)
}

// pickUp copies the character and colors at (x, y) into the current pen.
func (a *app) pickUp(x, y int) {
	a.penMode = penDraw
	scene := composeLayers(a.objs, a.lay.hidden)
	r, bg, fg := scene.get(x, y), scene.bgAt(x, y), ""
	if i := scene.owner(x, y); i >= 0 && i < len(a.objs) {
		fg = a.objs[i].FG
	}
	if r == ' ' && bg == "" {
		a.sayErr("Nothing there to pick up. i and a click on something drawn.")
		return
	}
	if err := penCharOK(r); err != nil {
		a.sayErr(err.Error())
		return
	}
	if p := (penSlot{r, fg, bg}); p != a.pens[a.pen] {
		a.pens[a.pen] = p
		a.dirty = true // the pens are saved with the drawing
	}
	a.say(fmt.Sprintf("Pen %s: %s.", slotKey(a.pen), a.pens[a.pen].describe()))
}
