package main

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
)

// The ^T menu has two columns: shape tools and styles on the left, widgets
// and arrowheads on the right. The cursor walks one list holding all of
// them, in that order. The status bar previews whatever the cursor is on.

type menu struct{ cur int } // index into menuItems()

// What a menu row picks.
const (
	itemTool = iota
	itemStyle
	itemHead
	itemRoute
)

type menuItem struct {
	kind int // itemTool, itemStyle, itemHead or itemRoute
	idx  int // into tools, styles, heads or routes
}

func menuItems() []menuItem {
	var items []menuItem
	for i := 0; i < shapeTools; i++ {
		items = append(items, menuItem{itemTool, i})
	}
	for i := range styles {
		items = append(items, menuItem{itemStyle, i})
	}
	for i := shapeTools; i < len(tools); i++ {
		items = append(items, menuItem{itemTool, i})
	}
	for i := range routes {
		items = append(items, menuItem{itemRoute, i})
	}
	for i := range heads {
		items = append(items, menuItem{itemHead, i})
	}
	return items
}

func itemOfTool(t int) int  { return indexOf(menuItem{itemTool, t}) }
func itemOfStyle(s int) int { return indexOf(menuItem{itemStyle, s}) }
func itemOfHead(h int) int  { return indexOf(menuItem{itemHead, h}) }
func itemOfRoute(r int) int { return indexOf(menuItem{itemRoute, r}) }

func indexOf(it menuItem) int {
	for i, m := range menuItems() {
		if m == it {
			return i
		}
	}
	return 0
}

// menuLine is one row of a column. Most rows hold one choice; the style
// and arrow head rows hold several side by side, so the menu fits in 24
// rows.
type menuLine struct {
	text string
	segs []menuSeg // the choices on the row; none for headers and blank lines
}

// menuSeg is one choice on a row: its item, and where it sits in the row.
// A w of 0 runs to the end of the column.
type menuSeg struct{ off, w, item int }

func row(text string, item int) menuLine { return menuLine{text, []menuSeg{{0, 0, item}}} }

// cells puts choices side by side, each w wide.
func cells(w int, texts []string, items []int) menuLine {
	var l menuLine
	for k, t := range texts {
		l.text += padRight(t, w)
		l.segs = append(l.segs, menuSeg{k * w, w, items[k]})
	}
	return l
}

func (a *app) menuColumns() (left, right []menuLine) {
	mark := func(on bool) string {
		if on {
			return "●"
		}
		return " "
	}
	tool := func(i int) menuLine {
		return row(fmt.Sprintf(" %s %-8s %s", mark(i == a.tool), tools[i].name, tools[i].help), itemOfTool(i))
	}
	left = []menuLine{{text: " Tool"}}
	for i := 0; i < shapeTools; i++ {
		left = append(left, tool(i))
	}
	left = append(left, menuLine{}, menuLine{text: " Style"})
	const perRow = 3
	for i := 0; i < len(styles); i += perRow {
		var texts []string
		var items []int
		for j := i; j < min(i+perRow, len(styles)); j++ {
			st := styles[j]
			texts = append(texts, fmt.Sprintf(" %s %c%c%c %s", mark(j == a.style), st.tl, st.h, st.tr, st.name))
			items = append(items, itemOfStyle(j))
		}
		left = append(left, cells(13, texts, items))
	}
	right = []menuLine{{text: " Widgets"}}
	for i := shapeTools; i < len(tools); i++ {
		right = append(right, tool(i))
	}
	right = append(right, menuLine{}, menuLine{text: " Lines and arrows"})
	for i, r := range routes {
		right = append(right, row(fmt.Sprintf(" %s %-6s  %s, %s", mark(i == a.route), r.sample, r.name, r.help), itemOfRoute(i)))
	}
	var texts []string
	var items []int
	for i, h := range heads {
		s := []rune(h.sample)
		texts = append(texts, fmt.Sprintf(" %s %c%c%c", mark(i == a.heads), s[0], s[1], s[len(s)-1]))
		items = append(items, itemOfHead(i))
	}
	right = append(right, cells(7, texts, items))
	return left, right
}

// segAt finds the choice at column x of a row, or -1.
func (l menuLine) segAt(x int) int {
	for _, s := range l.segs {
		if x >= s.off && (s.w == 0 || x < s.off+s.w) {
			return s.item
		}
	}
	return -1
}

const menuFooter = " ↑↓ move  ←→ column  Space pick  Enter pick+close  Esc close"

func colWidth(lines []menuLine) int {
	w := 0
	for _, l := range lines {
		w = max(w, runeLen(l.text))
	}
	return w
}

// menuBox gives the menu's top-left corner and size, border included, and
// the x where the right column starts.
func (a *app) menuBox() (x0, y0, w, h, rightX int) {
	left, right := a.menuColumns()
	lw := colWidth(left)
	inner := max(lw+2+colWidth(right), runeLen(menuFooter))
	w, h = inner+3, max(len(left), len(right))+4
	sw, sh := a.s.Size()
	x0, y0 = max((sw-w)/2, 0), max((sh-2-h)/2, 0)
	return x0, y0, w, h, x0 + 1 + lw + 2
}

// menuItemAt gives the item at screen position (x, y), or -1.
func (a *app) menuItemAt(x, y int) int {
	x0, y0, w, _, rightX := a.menuBox()
	left, right := a.menuColumns()
	col := left
	if x >= rightX {
		col = right
	}
	r := y - y0 - 1
	if x <= x0 || x >= x0+w-1 || r < 0 || r >= len(col) {
		return -1
	}
	colX := x0 + 1
	if x >= rightX {
		colX = rightX
	}
	return col[r].segAt(x - colX)
}

// menuItemPos gives the screen position of an item's row.
func (a *app) menuItemPos(item int) (int, int) {
	x0, y0, _, _, rightX := a.menuBox()
	left, right := a.menuColumns()
	for i, l := range left {
		for _, s := range l.segs {
			if s.item == item {
				return x0 + 2 + s.off, y0 + 1 + i
			}
		}
	}
	for i, l := range right {
		for _, s := range l.segs {
			if s.item == item {
				return rightX + 1 + s.off, y0 + 1 + i
			}
		}
	}
	return x0, y0
}

func (a *app) openMenu() {
	a.menu = &menu{cur: itemOfTool(a.tool)}
	a.drag, a.pressed = nil, -1
}

// previewTool and previewStyle are what the status bar shows: the item under
// the menu cursor while the menu is open, the picked ones otherwise.
func (a *app) previewTool() int {
	if a.menu != nil {
		if it := menuItems()[a.menu.cur]; it.kind == itemTool {
			return it.idx
		}
		if menuItems()[a.menu.cur].kind == itemHead {
			return toolArrow
		}
		if menuItems()[a.menu.cur].kind == itemRoute && a.tool != toolArrow {
			return toolLine
		}
	}
	return a.tool
}

func (a *app) previewStyle() int {
	if a.menu != nil {
		if it := menuItems()[a.menu.cur]; it.kind == itemStyle {
			return it.idx
		}
	}
	return a.style
}

func (a *app) previewRoute() int {
	if a.menu != nil {
		if it := menuItems()[a.menu.cur]; it.kind == itemRoute {
			return it.idx
		}
	}
	return a.route
}

func (a *app) previewHeads() int {
	if a.menu != nil {
		if it := menuItems()[a.menu.cur]; it.kind == itemHead {
			return it.idx
		}
	}
	return a.heads
}

// pick takes the item on a menu row. Picking arrowheads picks the Arrow
// tool too, and changes any arrows that are selected.
func (a *app) pick(item int) {
	it := menuItems()[item]
	switch it.kind {
	case itemStyle:
		a.style = it.idx
	case itemHead:
		a.heads, a.tool = it.idx, toolArrow
		a.restyleHeads()
	case itemRoute:
		a.route = it.idx
		if a.tool != toolArrow {
			a.tool = toolLine
		}
		a.restyleRoute()
	default:
		a.tool = it.idx
	}
	msg := fmt.Sprintf("Tool: %s, style: %s", tools[a.tool].name, styles[a.style].name)
	if a.tool == toolArrow {
		msg += ", heads: " + heads[a.heads].name
	}
	if a.tool == toolLine || a.tool == toolArrow {
		msg += ", " + routes[a.route].name
	}
	if a.tool == toolPen {
		msg = fmt.Sprintf("Tool: Pen %s. 1-9 and 0 pick a slot, e edits it, right-drag rubs out.", slotKey(a.pen))
	}
	a.say(msg)
}

// restyleHeads gives the selected arrows the heads picked for new ones.
func (a *app) restyleHeads() {
	before := cloneObjs(a.objs)
	changed := false
	for _, i := range a.selected() {
		if a.objs[i].Kind == "arrow" && a.objs[i].Heads != a.heads {
			a.objs[i].Heads = a.heads
			changed = true
		}
	}
	if changed {
		a.commit(before)
	}
}

func (a *app) menuKey(ev *tcell.EventKey) {
	m := a.menu
	n := len(menuItems())
	inWidgets := func() bool { // in the right column
		it := menuItems()[m.cur]
		return it.kind == itemHead || it.kind == itemRoute || it.kind == itemTool && it.idx >= shapeTools
	}
	switch ev.Key() {
	case tcell.KeyUp:
		m.cur = (m.cur + n - 1) % n
	case tcell.KeyDown, tcell.KeyTab:
		m.cur = (m.cur + 1) % n
	case tcell.KeyRight:
		if !inWidgets() {
			m.cur = itemOfTool(shapeTools)
		}
	case tcell.KeyLeft:
		if inWidgets() {
			m.cur = itemOfTool(0)
		}
	case tcell.KeyEnter:
		a.pick(m.cur)
		a.menu = nil
	case tcell.KeyEscape, tcell.KeyCtrlT, tcell.KeyCtrlC:
		a.menu = nil
	case tcell.KeyRune:
		switch ev.Rune() {
		case ' ':
			a.pick(m.cur)
		case 'k':
			m.cur = (m.cur + n - 1) % n
		case 'j':
			m.cur = (m.cur + 1) % n
		case 'q':
			a.menu = nil
		}
	}
}

// menuMouse: hovering moves the cursor, clicking picks, clicking outside closes.
func (a *app) menuMouse(x, y int, b tcell.ButtonMask) {
	x0, y0, w, h, _ := a.menuBox()
	inside := x > x0 && x < x0+w-1 && y > y0 && y < y0+h-1
	item := a.menuItemAt(x, y)
	if item >= 0 {
		a.menu.cur = item
	}
	if b&tcell.Button1 != 0 {
		switch {
		case item >= 0:
			a.pick(item)
		case !inside:
			a.menu = nil
		}
	}
}

func (a *app) renderMenu() {
	x0, y0, w, h, rightX := a.menuBox()
	left, right := a.menuColumns()
	frame := tcell.StyleDefault.Foreground(tcell.ColorAqua)
	body := tcell.StyleDefault
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			a.s.SetContent(x, y, ' ', nil, body)
		}
	}
	c := &canvas{}
	drawBox(c, x0, y0, x0+w-1, y0+h-1, styles[2]) // round border for the menu itself
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			if r := c.get(x, y); r != ' ' {
				a.s.SetContent(x, y, r, nil, frame)
			}
		}
	}
	a.text(x0+2, y0, " ^T Tools ", frame.Bold(true))
	column := func(lines []menuLine, x, end int) {
		for i, l := range lines {
			y := y0 + 1 + i
			if len(l.segs) == 0 { // a header
				a.text(x, y, l.text, body.Bold(true).Foreground(tcell.ColorAqua))
				continue
			}
			a.text(x, y, l.text, body)
			for _, s := range l.segs {
				if s.item != a.menu.cur {
					continue
				}
				e := end
				if s.w > 0 {
					e = min(x+s.off+s.w, end)
				}
				r := []rune(l.text)
				for xx := x + s.off; xx < e; xx++ {
					ch := ' '
					if k := xx - x; k < len(r) {
						ch = r[k]
					}
					a.s.SetContent(xx, y, ch, nil, body.Reverse(true))
				}
			}
		}
	}
	column(left, x0+1, rightX-1)
	column(right, rightX, x0+w-1)
	a.text(x0+1, y0+h-2, menuFooter, body.Dim(true))
}
