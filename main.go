// asciidraw: draw boxes, lines, arrows and text in the terminal with the
// mouse, move them around as objects, and save the result as plain text.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v2"
)

type prompt struct {
	label string
	buf   []rune
	cur   int // where typing goes, 0 to len(buf)
	done  func(string)
}

// What a mouse drag is doing.
const (
	dCreate = iota // drawing a new shape
	dMove          // moving an object
	dResize        // dragging a box corner or a line end
	dErase         // deleting what the rectangle touches
	dPanel         // holding a row in the object panel, or a Shift-click
	dSelect        // dragging a selection box with the Select tool
	dPaint         // painting a stroke with the Pen
	dRub           // rubbing out painted cells with the Pen's right button
)

type drag struct {
	mode           int
	x0, y0, x1, y1 int
	obj            int            // object being moved or resized
	orig           object         // that object when the drag began
	h              handle         // which point a resize moves
	wasSel         bool           // object was already selected at press
	before         []object       // all objects at press, for undo
	origs          map[int]object // every shape a move carries, as it was
}

func (d *drag) moved() bool { return d.x0 != d.x1 || d.y0 != d.y1 }

type app struct {
	s      tcell.Screen
	objs   []object
	pal    []string // the color panel's 16 palette slots, saved with the drawing
	pages  []page   // every page; the one on screen is in objs, undo and redo
	page   int      // the page on screen
	undo   [][]object
	redo   [][]object
	file   string
	dirty  bool
	style  int
	heads  int // index into heads, for new arrows
	route  int // index into routes, for new lines and arrows
	tool   int
	drag   *drag
	menu   *menu
	prompt *prompt

	sel      int          // primary selected object, or -1
	selset   map[int]bool // every selected object; see select.go
	selFor   int          // the a.sel that selset was built for
	lastTool int          // the tool v switches back to
	hover    int          // object under the mouse, on the canvas or in the panel
	pressed  int          // object under a held mouse button

	typing bool // text cursor is out
	edit   int  // text object being typed into; -1 until the first key
	cx, cy int  // where a new text object will start
	typed  bool // undo snapshot taken for this run of typing
	tl, tc int  // the typing cursor: line and column in the text
	tcol   int  // in a table, the column; tl is the row and tc the place in the cell
	vx, vy int  // scroll: the canvas cell shown at the window's top left

	msg       string
	msgErr    bool
	placer    *placer    // the T dialog, while it is open; see place.go
	aligning  bool       // a was pressed: the next key picks how to line up; see align.go
	layerCmd  rune       // l, H or K was pressed: the next key names a layer; see layers.go
	lay       layerState // this page's hidden and locked layers, and the one new shapes go on
	confirm   string     // action waiting for a second press: "new" or "quit"
	mx, my    int        // last mouse position, for the readout
	swallow   bool       // ignore mouse events until the button is released
	shift     bool       // Shift held during the last mouse event
	snap      int        // shape a dragged line end would attach to, or -1
	snapFrom  int        // shape a new line starts on, or -1
	clip      []object   // what ^C copied, moved to 0,0
	clipText  string     // its picture, as put on the system clipboard
	showPanel bool
	help      bool            // the ? screen is open
	colors    *picker         // the C color picker, when open
	dropAt    int             // panel row a dragged row would land on, or -1
	panelTop  int             // first object shown in the panel
	suggest   string          // name offered by the first save of an imported file
	exported  string          // where the last ^E export went, without an extension
	wrote     map[string]bool // files ^E wrote this session; it replaces them without asking
	exp       exportSettings
	settings  *settings  // the S dialog, while it is open; see export.go
	library   *library   // the L library, while it is open; see library.go
	pens      []penSlot  // the Pen's slots, saved with the drawing; see pen.go
	pen       int        // the slot the Pen paints with
	penMode   int        // what a click with the Pen does: paint, fill or pick up
	findQ     string     // what / looked for last; see find.go
	over      *overview  // the z overview, while it is open; see overview.go
	penEdit   *penEditor // the slot editor, while it is open
}

// meta is what the drawing keeps besides its pages.
func (a *app) meta() docMeta {
	return docMeta{Pal: a.pal, Export: a.exp, Layers: a.pageLayers(), Pens: a.pens}
}

func (a *app) setMeta(m docMeta) {
	if m.Pal != nil {
		a.pal = m.Pal
	}
	if m.Export.Font != 0 {
		a.exp = m.Export
	}
	if m.Layers != nil {
		a.setLayers(m.Layers)
	}
	if m.Pens != nil {
		a.pens = m.Pens
	}
}

func newApp(s tcell.Screen) *app {
	return &app{s: s, pal: slices.Clone(defaultPal), pages: []page{{}}, sel: -1, selFor: -1, selset: map[int]bool{}, hover: -1, pressed: -1, edit: -1, snap: -1, snapFrom: -1, dropAt: -1, showPanel: true, exp: defaultExport(), pens: slices.Clone(defaultPens)}
}

func (a *app) reset() {
	n := newApp(a.s)
	n.style, n.tool, n.heads, n.route, n.showPanel, n.pal = a.style, a.tool, a.heads, a.route, a.showPanel, a.pal // a new drawing keeps the palette
	n.pens, n.pen = a.pens, a.pen                                                                                 // and the pens
	*a = *n
}

func (a *app) canvasSize() (int, int) {
	sw, sh := a.s.Size()
	return max(sw-a.panelWidth(), 1), max(sh-2, 1)
}

func (a *app) say(m string)    { a.msg, a.msgErr = m, false }
func (a *app) sayErr(m string) { a.msg, a.msgErr = m, true }

func (a *app) ask(label, initial string, done func(string)) {
	a.prompt = &prompt{label: label, buf: []rune(initial), cur: runeLen(initial), done: done}
}

// askName is ask for a file name. The cursor starts before the extension,
// so fle1.adraw becomes fle2.adraw with a Backspace and a 2.
func (a *app) askName(label, initial string, done func(string)) {
	a.ask(label, initial, done)
	a.prompt.cur = runeLen(strings.TrimSuffix(initial, filepath.Ext(initial)))
}

// ---- undo ----

func (a *app) pushUndo(state []object) {
	a.undo = append(a.undo, state)
	if len(a.undo) > 500 {
		a.undo = a.undo[1:]
	}
	a.redo = nil
	a.dirty = true
}

// commit records an undo step if the objects changed since before.
func (a *app) commit(before []object) bool {
	a.sortLayers()  // a new or moved shape takes its place in layer order
	a.reattach(nil) // attached line ends follow whatever just changed
	if reflect.DeepEqual(before, a.objs) {
		return false
	}
	a.pushUndo(before)
	return true
}

func (a *app) forget() {
	a.stopTyping()
	a.sel, a.hover, a.pressed = -1, -1, -1
}

func (a *app) undoOp() {
	if len(a.undo) == 0 {
		return
	}
	a.forget()
	a.redo = append(a.redo, a.objs)
	a.objs = a.undo[len(a.undo)-1]
	a.undo = a.undo[:len(a.undo)-1]
	a.dirty = true
}

func (a *app) redoOp() {
	if len(a.redo) == 0 {
		return
	}
	a.forget()
	a.undo = append(a.undo, a.objs)
	a.objs = a.redo[len(a.redo)-1]
	a.redo = a.redo[:len(a.redo)-1]
	a.dirty = true
}

func (a *app) remove(i int) {
	a.objs = append(a.objs[:i], a.objs[i+1:]...)
}

func (a *app) ascii() string { return compose(a.objs).String() }

// pictures gives every page as text, for the export.
func (a *app) pictures() []string {
	var out []string
	for _, objs := range trimPages(a.allPages()) {
		out = append(out, compose(objs).String())
	}
	return out
}

// ---- saving ----

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

// save writes the drawing to its file, and asks for a name only if it has
// none yet.
func (a *app) save() {
	if a.file == "" {
		a.saveAs()
		return
	}
	a.write(a.file)
}

// saveAs, on ^S, asks for a name every time, starting with the current one.
// Enter saves in place; an edited name saves a copy there and carries on
// with that file.
func (a *app) saveAs() {
	name := a.file
	if name == "" {
		name = a.suggest
	}
	a.askPath("Save as: ", ".adraw", name, a.write)
}

// askPath asks for a file name, makes sure it ends in ext, and asks before
// replacing a file that exists, unless it is the drawing's own file.
func (a *app) askPath(label, ext, initial string, done func(string)) {
	a.askName(label, initial, func(name string) {
		name = expandHome(strings.TrimSpace(name))
		if name == "" {
			a.say("Cancelled.")
			return
		}
		if e := strings.ToLower(filepath.Ext(name)); e != ext && !(ext == ".adraw" && isYAML(name)) {
			name = withExt(name, ext)
		}
		a.unlessExists(name, done)
	})
}

// unlessExists calls done(path) right away if path doesn't exist, and
// otherwise asks first.
func (a *app) unlessExists(path string, done func(string)) {
	if _, err := os.Stat(path); err != nil || (a.file != "" && sameFile(path, a.file)) {
		done(path)
		return
	}
	a.ask(path+" exists. Overwrite? (y/n): ", "", func(ans string) {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(ans)), "y") {
			done(path)
		} else {
			a.say("Cancelled.")
		}
	})
}

func (a *app) write(path string) {
	a.stopTyping()
	if err := saveYAML(path, a.allPages(), a.meta()); err != nil {
		a.sayErr("Save failed: " + err.Error())
		return
	}
	if path != a.file {
		a.exported, a.wrote = "", nil // a new name exports next to the new file
	}
	clearRecovery(a.file) // saved: no recovery copy needed, old name or new
	clearRecovery(path)
	a.file, a.dirty, a.suggest = path, false, ""
	if n := len(trimPages(a.allPages())); n > 1 {
		a.say(fmt.Sprintf("Saved %s (%d pages)", path, n))
	} else {
		a.say(fmt.Sprintf("Saved %s (%d objects)", path, len(a.objs)))
	}
}

// ---- keyboard ----

// key handles a key press and reports whether the program should quit.
func (a *app) key(ev *tcell.EventKey) bool {
	if a.prompt != nil {
		a.promptKey(ev)
		return false
	}
	if a.menu != nil {
		a.menuKey(ev)
		return false
	}
	if a.help {
		a.help = false
		return false
	}
	if a.colors != nil {
		a.pickerKey(ev)
		return false
	}
	if a.penEdit != nil {
		a.penEditKey(ev)
		return false
	}
	if a.over != nil {
		a.overviewKey(ev)
		return false
	}
	if a.settings != nil {
		a.settingsKey(ev)
		return false
	}
	if a.library != nil {
		a.libraryKey(ev)
		return false
	}
	if a.placer != nil {
		a.placerKey(ev)
		return false
	}
	if a.aligning {
		a.alignKey(ev)
		return false
	}
	if a.layerCmd != 0 {
		r := rune(0)
		if ev.Key() == tcell.KeyRune {
			r = ev.Rune()
		}
		a.layerKey(r)
		return false
	}
	pending := a.confirm
	a.confirm = ""

	switch ev.Key() {
	case tcell.KeyCtrlQ:
		if a.dirty && pending != "quit" {
			a.confirm = "quit"
			a.sayErr("Unsaved changes. ^Q again to quit, ^S to save.")
			return false
		}
		clearRecovery(a.file) // quitting on purpose throws the changes away
		return true
	case tcell.KeyCtrlN:
		if a.dirty && pending != "new" {
			a.confirm = "new"
			a.sayErr("Unsaved changes. ^N again to discard, ^S to save.")
			return false
		}
		clearRecovery(a.file)
		a.reset()
		a.say("New file. Draw, then ^S to name it and save.")
	case tcell.KeyCtrlS:
		a.saveAs()
	case tcell.KeyCtrlZ:
		a.undoOp()
	case tcell.KeyCtrlY:
		a.redoOp()
	case tcell.KeyCtrlT:
		a.openMenu()
	case tcell.KeyCtrlE:
		a.export()
	case tcell.KeyCtrlG:
		a.stopTyping()
		a.toggleGroup()
	case tcell.KeyCtrlD:
		a.duplicate()
	case tcell.KeyCtrlA:
		a.stopTyping()
		a.selectAll()
	case tcell.KeyCtrlC:
		a.copySel(false)
	case tcell.KeyCtrlX:
		a.copySel(true)
	case tcell.KeyCtrlV:
		a.paste()
	case tcell.KeyCtrlO:
		a.showPanel = !a.showPanel
	default:
		if a.typing {
			a.typeKey(ev)
		} else {
			a.objectKey(ev)
		}
	}
	return false
}

func (a *app) typeKey(ev *tcell.EventKey) {
	if a.editingTable() {
		a.tableKey(ev)
		return
	}
	switch ev.Key() {
	case tcell.KeyEscape:
		a.stopTyping()
	case tcell.KeyEnter:
		a.newline()
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		a.backspace()
	case tcell.KeyDelete:
		a.deleteForward()
	case tcell.KeyLeft, tcell.KeyRight, tcell.KeyUp, tcell.KeyDown, tcell.KeyHome, tcell.KeyEnd:
		a.moveCursor(ev.Key())
	case tcell.KeyRune:
		a.typeRune(ev.Rune())
	}
}

func (a *app) newline() {
	if a.edit < 0 {
		a.cy++
		return
	}
	a.typeSnapshot()
	o := &a.objs[a.edit]
	if len(o.Text) == 0 {
		o.Text = []string{""}
	}
	// Split the line at the cursor.
	line := []rune(o.Text[a.tl])
	left, right := string(line[:a.tc]), string(line[a.tc:])
	o.Text = append(o.Text[:a.tl], append([]string{left, right}, o.Text[a.tl+1:]...)...)
	a.tl, a.tc = a.tl+1, 0
	a.refit()
}

// refit grows a box or oval to fit the label being typed, and moves the
// lines attached to it.
func (a *app) refit() {
	if a.edit >= 0 && hasLabel(a.objs[a.edit].Kind) {
		a.objs[a.edit].fitLabel()
		a.reattach(nil)
	}
}

func (a *app) typeSnapshot() {
	if !a.typed {
		a.pushUndo(cloneObjs(a.objs))
		a.typed = true
	}
	a.dirty = true
}

func (a *app) typeRune(r rune) {
	a.typeSnapshot()
	if a.edit < 0 {
		a.objs = append(a.objs, object{Kind: "text", X0: a.cx, Y0: a.cy, Text: []string{""}, Layer: a.lay.active})
		a.edit, a.tl, a.tc = len(a.objs)-1, 0, 0
		a.sortLayers()
	}
	a.sel = a.edit
	o := &a.objs[a.edit]
	if len(o.Text) == 0 { // a box's first letter
		o.Text = []string{""}
	}
	line := []rune(o.Text[a.tl])
	o.Text[a.tl] = string(line[:a.tc]) + string(r) + string(line[a.tc:])
	a.tc++
	a.refit()
}

func (a *app) backspace() {
	if a.edit < 0 {
		return
	}
	o := &a.objs[a.edit]
	if len(o.Text) == 0 || (a.tl == 0 && a.tc == 0) {
		return // nothing before the cursor
	}
	a.typeSnapshot()
	if a.tc > 0 {
		line := []rune(o.Text[a.tl])
		o.Text[a.tl] = string(line[:a.tc-1]) + string(line[a.tc:])
		a.tc--
	} else { // at the start of a line: join it to the one above
		a.tc = runeLen(o.Text[a.tl-1])
		o.Text[a.tl-1] += o.Text[a.tl]
		o.Text = append(o.Text[:a.tl], o.Text[a.tl+1:]...)
		a.tl--
	}
	a.dropIfEmpty()
}

// deleteForward is the Delete key while typing: it removes the letter
// under the cursor, or joins the next line on at the end of one.
func (a *app) deleteForward() {
	if a.edit < 0 {
		return
	}
	o := &a.objs[a.edit]
	if len(o.Text) == 0 {
		return
	}
	line := []rune(o.Text[a.tl])
	switch {
	case a.tc < len(line):
		a.typeSnapshot()
		o.Text[a.tl] = string(line[:a.tc]) + string(line[a.tc+1:])
	case a.tl+1 < len(o.Text):
		a.typeSnapshot()
		o.Text[a.tl] += o.Text[a.tl+1]
		o.Text = append(o.Text[:a.tl+1], o.Text[a.tl+2:]...)
	default:
		return
	}
	a.dropIfEmpty()
}

// dropIfEmpty handles text with nothing left in it: a label is cleared and
// its shape stays; loose text goes away, and the cursor stays where it was.
func (a *app) dropIfEmpty() {
	o := &a.objs[a.edit]
	if len(o.Text) != 1 || o.Text[0] != "" {
		return
	}
	if hasLabel(o.Kind) || isLine(o.Kind) {
		o.Text = nil
		a.tl, a.tc = 0, 0
		return
	}
	a.cx, a.cy = o.X0, o.Y0
	a.remove(a.edit)
	a.edit, a.sel = -1, -1
}

// moveCursor moves the typing cursor. Before the first letter it moves the
// spot where new text will start.
func (a *app) moveCursor(k tcell.Key) {
	if a.edit < 0 {
		switch k {
		case tcell.KeyLeft:
			a.cx = max(a.cx-1, 0)
		case tcell.KeyRight:
			a.cx++
		case tcell.KeyUp:
			a.cy = max(a.cy-1, 0)
		case tcell.KeyDown:
			a.cy++
		}
		return
	}
	t := a.objs[a.edit].Text
	if len(t) == 0 {
		return
	}
	n := func(l int) int { return runeLen(t[l]) }
	switch k {
	case tcell.KeyLeft:
		if a.tc > 0 {
			a.tc--
		} else if a.tl > 0 {
			a.tl, a.tc = a.tl-1, n(a.tl-1)
		}
	case tcell.KeyRight:
		if a.tc < n(a.tl) {
			a.tc++
		} else if a.tl+1 < len(t) {
			a.tl, a.tc = a.tl+1, 0
		}
	case tcell.KeyUp:
		if a.tl > 0 {
			a.tl--
			a.tc = min(a.tc, n(a.tl))
		}
	case tcell.KeyDown:
		if a.tl+1 < len(t) {
			a.tl++
			a.tc = min(a.tc, n(a.tl))
		}
	case tcell.KeyHome:
		a.tc = 0
	case tcell.KeyEnd:
		a.tc = n(a.tl)
	}
}

func (a *app) stopTyping() {
	if a.edit >= 0 && a.edit < len(a.objs) && !isTable(a.objs[a.edit].Kind) {
		o := &a.objs[a.edit]
		for len(o.Text) > 1 && o.Text[len(o.Text)-1] == "" {
			o.Text = o.Text[:len(o.Text)-1]
		}
		if (hasLabel(o.Kind) || isLine(o.Kind)) && len(o.Text) == 1 && o.Text[0] == "" {
			o.Text = nil
		}
	}
	a.typing, a.edit = false, -1
}

func (a *app) startEditing(i int) {
	a.typing, a.edit, a.typed = true, i, false
	a.setSelection([]int{i}, i)
	// The cursor starts at the end.
	t := a.objs[i].Text
	a.tl, a.tc = max(len(t)-1, 0), 0
	if len(t) > 0 {
		a.tc = runeLen(t[a.tl])
	}
}

// cursor is where the next typed character goes.
func (a *app) cursor() (int, int) {
	if a.editingTable() {
		return a.tableCursor()
	}
	if a.edit >= 0 && a.edit < len(a.objs) {
		o := a.objs[a.edit]
		if len(o.Text) == 0 {
			if isLine(o.Kind) {
				return o.lineLabelCursor()
			}
			return o.labelCursor()
		}
		if isLine(o.Kind) {
			x, y := o.lineLabelStart(a.tl)
			return x + a.tc, y
		}
		if hasLabel(o.Kind) {
			x, y := o.labelStart(a.tl)
			return x + a.tc, y
		}
		return o.X0 + a.tc, o.Y0 + a.tl
	}
	return a.cx, a.cy
}

// objectKey handles keys when not typing: picking and changing the selection.
func (a *app) objectKey(ev *tcell.EventKey) {
	n := len(a.objs)
	switch ev.Key() {
	case tcell.KeyTab, tcell.KeyBacktab:
		step := 1
		if ev.Key() == tcell.KeyBacktab {
			step = n - 1
		}
		for k := 0; k < n; k++ { // skip shapes on hidden and locked layers
			if a.sel = (max(a.sel, -1) + step + n) % n; a.pickable(a.sel) {
				return
			}
		}
		a.sel = -1
		return
	case tcell.KeyEscape:
		a.sel = -1
		a.penMode = penDraw // Esc also ends fill and pick
		return
	case tcell.KeyHome: // back to the top left of the drawing
		a.vx, a.vy = 0, 0
		return
	case tcell.KeyPgUp, tcell.KeyPgDn:
		_, h := a.canvasSize()
		step := max(h/2, 1)
		if ev.Key() == tcell.KeyPgUp {
			step = -step
		}
		a.vy = max(a.vy+step, 0)
		return
	case tcell.KeyRune: // vim-style, only when not typing
		switch ev.Rune() {
		case 'y':
			a.copySel(false)
		case 'p':
			a.paste()
		case 'd':
			a.copySel(true)
		case 'x':
			a.deleteSel()
		case ' ':
			a.toggleWidget()
		case 'g':
			a.toggleGroup()
		case 'v':
			a.toggleSelectTool()
		case 't':
			a.cycleStyle()
		case ']':
			a.restack(true)
		case '[':
			a.restack(false)
		case '?':
			a.help = true
		case 'C':
			a.openPicker()
		case 'a':
			a.startAlign()
		case 'T':
			a.openPlacer()
		case '>', '.':
			a.nextPage()
		case '<', ',':
			a.prevPage()
		case '+':
			a.clonePage()
		case 'S':
			a.openSettings()
		case 'L':
			a.openLibrary()
		case 'l', 'H', 'K':
			a.startLayerKey(ev.Rune())
		case 'e':
			a.openPenEdit(a.pen)
		case 'z':
			a.openOverview()
		case 'm':
			a.askShapeName()
		case '/':
			a.askFind()
		case 'n':
			a.findNext(1)
		case 'N':
			a.findNext(-1)
		case 'b':
			a.setPenMode(penBucket)
		case 'i':
			a.setPenMode(penPick)
		case 'f':
			a.turnSel(flipAcross)
		case 'F':
			a.turnSel(flipDown)
		case 'r':
			a.turnSel(turnRight)
		case 'R':
			a.turnSel(turnLeft)
		case '1', '2', '3', '4', '5', '6', '7', '8', '9', '0':
			a.pickPen((int(ev.Rune()-'0') + 9) % 10)
		}
		return
	}
	if a.sel < 0 || a.sel >= n {
		return
	}
	switch ev.Key() {
	case tcell.KeyDelete, tcell.KeyBackspace, tcell.KeyBackspace2:
		a.deleteSel()
	case tcell.KeyLeft:
		a.nudge(-1, 0)
	case tcell.KeyRight:
		a.nudge(1, 0)
	case tcell.KeyUp:
		a.nudge(0, -1)
	case tcell.KeyDown:
		a.nudge(0, 1)
	case tcell.KeyEnter:
		if len(a.selected()) != 1 {
			a.sayErr("Select just one shape to edit it.")
			return
		}
		switch k := a.objs[a.sel].Kind; {
		case isTable(k):
			a.editTable(a.sel, 0, 0)
		case k == "text" || hasLabel(k) || isLine(k):
			a.startEditing(a.sel)
		case isWidget(k):
			a.editWidget()
		}
	}
}

// deleteSel deletes the selected shapes and leaves the clipboard alone.
func (a *app) deleteSel() {
	sel := a.selected()
	if len(sel) == 0 {
		a.sayErr("Select a shape first: click it, or press Tab.")
		return
	}
	before := cloneObjs(a.objs)
	a.say("Deleted " + a.describe(sel) + ".")
	for k := len(sel) - 1; k >= 0; k-- {
		a.remove(sel[k])
	}
	a.sel, a.hover = -1, -1
	a.commit(before)
}

// describe names a selection for a status message: "Box" or "3 shapes".
func (a *app) describe(idx []int) string {
	if len(idx) == 1 {
		o := a.objs[idx[0]]
		if o.Name != "" {
			return kindNames[o.Kind] + " " + o.Name
		}
		return kindNames[o.Kind]
	}
	return fmt.Sprintf("%d shapes", len(idx))
}

func (a *app) nudge(dx, dy int) {
	sel := a.selected()
	before := cloneObjs(a.objs)
	x, y, _, _ := selBounds(a.objs, sel)
	dx, dy = max(dx, -x), max(dy, -y)
	for _, i := range sel {
		a.objs[i].move(dx, dy)
	}
	// Like a drag: a nudged line checks again what its ends touch.
	for _, i := range sel {
		if isLine(a.objs[i].Kind) {
			a.detect(i)
		}
	}
	a.commit(before)
}

func (a *app) promptKey(ev *tcell.EventKey) {
	p := a.prompt
	switch ev.Key() {
	case tcell.KeyEnter:
		a.prompt = nil
		p.done(string(p.buf))
	case tcell.KeyEscape, tcell.KeyCtrlC:
		a.prompt = nil
		a.say("Cancelled.")
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if p.cur > 0 {
			p.buf = slices.Delete(p.buf, p.cur-1, p.cur)
			p.cur--
		}
	case tcell.KeyDelete, tcell.KeyCtrlD:
		if p.cur < len(p.buf) {
			p.buf = slices.Delete(p.buf, p.cur, p.cur+1)
		}
	case tcell.KeyLeft, tcell.KeyCtrlB:
		p.cur = max(p.cur-1, 0)
	case tcell.KeyRight, tcell.KeyCtrlF:
		p.cur = min(p.cur+1, len(p.buf))
	case tcell.KeyHome, tcell.KeyCtrlA:
		p.cur = 0
	case tcell.KeyEnd, tcell.KeyCtrlE:
		p.cur = len(p.buf)
	case tcell.KeyCtrlU: // clear
		p.buf, p.cur = nil, 0
	case tcell.KeyRune:
		p.buf = slices.Insert(p.buf, p.cur, ev.Rune())
		p.cur++
	}
}

// ---- mouse ----

func (a *app) mouse(ev *tcell.EventMouse) {
	sx, sy := ev.Position()
	b := ev.Buttons()
	held := b&(tcell.Button1|tcell.Button2) != 0
	if a.prompt != nil {
		// The release of a click that opened the prompt lands here, so
		// track the button: the next click must not be swallowed.
		a.swallow = held
		return
	}
	if a.aligning && held { // a click picks a choice or cancels, and does nothing else
		a.swallow = true
		a.alignMouse(sx, sy)
		return
	}
	if a.layerCmd != 0 && held {
		a.layerCmd, a.swallow = 0, true
		a.say("Cancelled.")
		return
	}
	a.shift = ev.Modifiers()&tcell.ModShift != 0

	// A click that the menu used must not turn into a drag on the canvas.
	if a.swallow {
		a.swallow = held
		return
	}
	if a.menu != nil {
		a.menuMouse(sx, sy, b)
		a.swallow = held
		return
	}
	if a.help {
		if held {
			a.help, a.swallow = false, true
		}
		return
	}
	if a.colors != nil {
		a.pickerMouse(sx, sy, b)
		a.swallow = held
		return
	}
	if a.penEdit != nil {
		a.penEditMouse(sx, sy, b)
		a.swallow = held
		return
	}
	if a.over != nil {
		a.overviewMouse(sx, sy, b)
		a.swallow = held
		return
	}
	if a.settings != nil {
		a.settingsMouse(sx, sy, b)
		a.swallow = held
		return
	}
	if a.library != nil {
		a.libraryMouse(sx, sy, b)
		a.swallow = held
		return
	}
	if a.placer != nil {
		a.placerMouse(sx, sy, b)
		a.swallow = held
		return
	}
	cw, h := a.canvasSize()
	if a.drag != nil && a.drag.mode != dPanel {
		// Dragging against the window's edge scrolls the canvas along.
		switch {
		case sx >= cw-1:
			a.vx++
		case sx <= 0 && a.vx > 0:
			a.vx--
		}
		switch {
		case sy >= h-1:
			a.vy++
		case sy <= 0 && a.vy > 0:
			a.vy--
		}
	}
	// Screen to canvas: the canvas can be bigger than the window.
	x, y := min(max(sx, 0), cw-1)+a.vx, min(max(sy, 0), h-1)+a.vy

	if a.drag != nil {
		if a.drag.mode == dPanel && a.drag.obj >= 0 {
			a.dropAt = a.panelDropAt(sx, sy)
		}
		a.mx, a.my = x, y
		a.dragTo(x, y)
		if !held {
			a.release()
		}
		return
	}
	if !held { // hover, or the wheel
		a.hover = -1
		switch {
		case a.inPanel(sx, sy):
			a.hover = a.panelItemAt(sx, sy)
			if b&tcell.WheelUp != 0 {
				a.scrollPanel(-1)
			}
			if b&tcell.WheelDown != 0 {
				a.scrollPanel(1)
			}
		case sx < cw && sy < h:
			a.mx, a.my = x, y
			if a.tool != toolPen { // the Pen paints over shapes; it never grabs them
				a.hover = a.pickScene().owner(x, y)
			}
			a.wheel(b)
		}
		return
	}
	// A button just went down.
	switch {
	case a.inPenBar(sx, sy):
		a.penBarClick(sx, sy, b&tcell.Button2 != 0)
		a.swallow = true
	case a.inPanel(sx, sy):
		a.stopTyping()
		a.drag = &drag{mode: dPanel, obj: a.panelItemAt(sx, sy)}
		a.dropAt = -1
		if i := a.panelItemAt(sx, sy); i >= 0 && !a.pickable(i) {
			a.drag = nil
			a.swallow = true
			a.sayErr(fmt.Sprintf("That shape is on layer %s, which is hidden or locked. H or K and %s changes that.", pageChar(a.objs[i].Layer), pageChar(a.objs[i].Layer)))
		} else if i >= 0 {
			if a.shift {
				a.toggleSel(i)
			} else {
				a.setSelection(a.groupOf(i), i)
			}
			if a.isSel(i) {
				a.pressed = i
			}
		}
	case sy >= h: // status bar or legend
		if n := a.pagerAt(sx, sy); n >= 0 && b&tcell.Button1 != 0 {
			a.pickPage(n)
		}
		a.swallow = true
	default:
		a.mx, a.my = x, y
		a.press(x, y, b&tcell.Button2 != 0)
	}
}

// wheel scrolls the canvas: up and down, or sideways with Shift or a
// sideways wheel.
func (a *app) wheel(b tcell.ButtonMask) {
	const step = 3
	up, down := b&tcell.WheelUp != 0, b&tcell.WheelDown != 0
	left, right := b&tcell.WheelLeft != 0, b&tcell.WheelRight != 0
	if a.shift {
		left, right, up, down = left || up, right || down, false, false
	}
	switch {
	case up:
		a.vy = max(a.vy-step, 0)
	case down:
		a.vy += step
	case left:
		a.vx = max(a.vx-step, 0)
	case right:
		a.vx += step
	}
}

func (a *app) press(x, y int, right bool) {
	a.stopTyping()
	a.confirm = ""
	d := &drag{x0: x, y0: y, x1: x, y1: y, obj: -1, before: cloneObjs(a.objs)}
	a.drag = d
	if a.tool == toolPen {
		a.sel = -1 // a selected stroke would show in the selection color, not its own
		switch {
		case right:
			d.mode = dRub
			a.rub(x, y)
		case a.penMode == penBucket:
			a.drag, a.swallow = nil, true
			a.fill(x, y)
		case a.penMode == penPick:
			a.drag, a.swallow = nil, true
			a.pickUp(x, y)
		default:
			d.mode = dPaint
			a.startStroke(d, x, y)
		}
		return
	}
	if right || a.tool == toolErase {
		d.mode = dErase
		return
	}
	// A lone selected shape's handles come first. An oval's corners are
	// empty cells, so this is the only way to grab them.
	if sel := a.selected(); len(sel) == 1 {
		i := sel[0]
		if hd := a.objs[i].handleAt(x, y); hd.ok {
			d.mode, d.obj, d.orig, d.h, d.wasSel = dResize, i, a.objs[i].clone(), hd, true
			a.pressed = i
			return
		}
	}
	i := a.pickScene().owner(x, y)
	if i >= 0 && a.objs[i].Kind == "fill" && a.labelBoxAt(x, y) > i {
		i = -1 // the inside of a box drawn over a fill counts as empty
	}
	if i >= 0 && isLine(tools[a.tool].kind) && canTake(a.objs[i]) && !a.shift {
		// The line and arrow tools start a line on a shape rather than
		// move it. A click without a drag still picks the shape.
		d.mode, d.obj = dCreate, i
		a.sel = -1
		return
	}
	if i >= 0 {
		if a.shift { // Shift-click adds or removes; it never drags
			d.mode = dPanel
			a.toggleSel(i)
			return
		}
		d.wasSel = a.isSel(i)
		if !d.wasSel {
			a.sel = i // selects the shape, and its group
		}
		a.syncSel()
		a.sel, a.selFor = i, i // i is the primary; keep the rest selected
		d.mode, d.obj, d.orig = dMove, i, a.objs[i].clone()
		if sel := a.selected(); len(sel) == 1 {
			if hd := a.objs[i].handleAt(x, y); hd.ok {
				d.mode, d.h = dResize, hd
			}
		}
		d.origs = map[int]object{}
		for _, j := range a.selected() {
			d.origs[j] = a.objs[j].clone()
		}
		a.pressed = i
		return
	}
	if a.tool == toolSelect {
		d.mode = dSelect
		return
	}
	d.mode = dCreate
	a.sel = -1
}

func (a *app) dragTo(x, y int) {
	d := a.drag
	px, py := d.x1, d.y1
	d.x1, d.y1 = x, y
	switch d.mode {
	case dPaint:
		if a.shift { // a straight line from where the drag began
			o := newStroke(a.pens[a.pen], a.objs[d.obj].Layer, d.x0, d.y0)
			eachCell(d.x0, d.y0, x, y, o.paintAt)
			a.objs[d.obj] = o
			break
		}
		eachCell(px, py, x, y, a.objs[d.obj].paintAt)
	case dRub:
		eachCell(px, py, x, y, a.rub)
	case dMove:
		dx, dy := x-d.x0, y-d.y0
		for _, o := range d.origs { // nothing may cross the top or left edge
			bx, by, _, _ := o.bounds()
			dx, dy = max(dx, -bx), max(dy, -by)
		}
		for j, o := range d.origs {
			o = o.clone()
			o.move(dx, dy)
			a.objs[j] = o
		}
		// Lines being carried keep their shape; lines left behind follow
		// the shapes they are attached to.
		skip := map[int]bool{}
		for j := range d.origs {
			skip[j] = true
		}
		a.reattach(skip)
	case dResize:
		o := d.orig.clone()
		if d.h.bend > 0 {
			dragBend(&o, d.h, x, y)
			a.objs[d.obj] = o
			return
		}
		if isTable(o.Kind) {
			o.resizeTable(d.h, x, y)
			a.objs[d.obj] = o
			a.reattach(map[int]bool{d.obj: true}) // lines on its sides follow
			return
		}
		if a.shift && o.squarable() {
			ax, ay := o.X1, o.Y1 // the corner that stays put
			if d.h.x1 {
				ax = o.X0
			}
			if d.h.y1 {
				ay = o.Y0
			}
			x, y = symmetric(ax, ay, x, y)
		}
		if d.h.x1 {
			o.X1 = x
		} else {
			o.X0 = x
		}
		if o.straight() && a.shift { // the end that stays put anchors the snap
			if d.h.x1 {
				x, y = snapStraight(o.X0, o.Y0, x, y)
			} else {
				x, y = snapStraight(o.X1, o.Y1, x, y)
			}
		}
		if d.h.y1 {
			o.Y1 = y
		} else {
			o.Y0 = y
		}
		o.normalize() // widgets keep their shape while you drag
		a.objs[d.obj] = o
		a.snap = -1
		if isLine(o.Kind) { // the end being dragged attaches as it goes
			ln := a.objs[d.obj]
			from, to := a.connect(&ln, d.obj, [2]bool{!d.h.x1, d.h.x1})
			a.objs[d.obj] = ln
			a.snap = from
			if d.h.x1 {
				a.snap = to
			}
		}
		a.reattach(map[int]bool{d.obj: true})
	case dCreate:
		a.snap, a.snapFrom = -1, -1
		if isLine(tools[a.tool].kind) && d.moved() {
			o := a.newShape(d)
			a.snapFrom, a.snap = a.connect(&o, -1, [2]bool{true, true})
		}
	}
}

// newShape makes the object a drag (or, for a widget, a click) creates.
func (a *app) newShape(d *drag) object {
	o := object{Kind: tools[a.tool].kind, X0: d.x0, Y0: d.y0, X1: d.x1, Y1: d.y1, Style: a.style}
	if o.Kind == "arrow" {
		o.Heads = a.heads
	}
	if isLine(o.Kind) {
		o.Route = a.route
	}
	if a.shift && o.squarable() {
		o.X1, o.Y1 = symmetric(d.x0, d.y0, d.x1, d.y1)
	}
	if a.shift && o.straight() {
		o.X1, o.Y1 = snapStraight(d.x0, d.y0, d.x1, d.y1)
	}
	if isLine(o.Kind) {
		a.connect(&o, -1, [2]bool{true, true})
	}
	if isTable(o.Kind) {
		if !d.moved() {
			o.Text = newTable(2, 3) // stamped with a click
		} else {
			// A column for every ten cells of the drag, then just as wide
			// and just as tall as the drag, with empty rows to fill it.
			x0, x1 := order(d.x0, d.x1)
			y0, y1 := order(d.y0, d.y1)
			o.Text = newTable(min(max((x1-x0+1)/10, 1), 12), 1)
			o.X0, o.Y0, o.X1, o.Y1 = x0, y0, x1, y0
			o.stretchTable(min(y1-y0+1, 80))
		}
	}
	if def, ok := widgets[o.Kind]; ok {
		o.Text, o.Value = append([]string(nil), def.label...), def.value
		if !d.moved() && def.w > 0 { // stamped with a click: default size
			o.X1, o.Y1 = o.X0+def.w-1, o.Y0+def.h-1
		}
	}
	o.normalize()
	return o
}

// widgetTool says whether the tool stamps a shape with a click.
func (a *app) widgetTool() bool { k := tools[a.tool].kind; return isWidget(k) || isTable(k) }

func (a *app) release() {
	d := a.drag
	a.drag, a.pressed, a.snap, a.snapFrom = nil, -1, -1, -1
	drop := a.dropAt
	a.dropAt = -1
	switch d.mode {
	case dPanel:
		// A row dragged to another row moves its shapes there in the
		// stacking order: below that row going down, above it going up.
		if d.obj >= 0 && drop >= 0 && drop != d.obj {
			if drop > d.obj {
				drop++
			}
			a.moveSelTo(drop)
			a.say("Moved " + a.describe(a.selected()) + " in the stacking order.")
		}
	case dMove, dResize:
		a.objs[d.obj].normalize()
		// A line that was moved on its own may now touch other shapes, or
		// none. One carried along with its shapes stays attached.
		for j := range d.origs {
			if isLine(a.objs[j].Kind) {
				a.detect(j)
			}
		}
		if a.commit(d.before) || !d.wasSel {
			return
		}
		// A click, with no drag, on something already selected: out of a
		// group or a bigger selection it picks just that shape; on lone
		// text it goes back to typing.
		switch {
		case len(a.selected()) > 1:
			a.setSelection([]int{d.obj}, d.obj)
		case a.objs[d.obj].Kind == "text":
			a.startEditing(d.obj)
		case isTable(a.objs[d.obj].Kind):
			if r, c, ok := a.objs[d.obj].cellAt(d.x0, d.y0); ok {
				a.editTable(d.obj, r, c) // a second click on a cell
			}
		case isLine(a.objs[d.obj].Kind) && a.objs[d.obj].onLineLabel(d.x0, d.y0):
			a.startEditing(d.obj) // a second click on a line's label
		case hasLabel(a.objs[d.obj].Kind) && a.objs[d.obj].inside(d.x0, d.y0):
			a.startEditing(d.obj) // a second click on a box's label
		}
	case dSelect:
		if d.moved() {
			a.selectIn(d.x0, d.y0, d.x1, d.y1, a.shift)
		} else if !a.shift {
			a.sel = -1
		}
	case dCreate:
		if !d.moved() && !a.widgetTool() && !a.shift {
			// A click inside a box types its label. Shift-click there for
			// loose text instead.
			if i := a.labelBoxAt(d.x0, d.y0); i >= 0 {
				a.startEditing(i)
				return
			}
		}
		if !d.moved() && d.obj >= 0 { // a click on a shape's border picks it
			a.sel = d.obj
			a.syncSel()
			return
		}
		if !d.moved() && !a.widgetTool() {
			// A click on empty space puts out the text cursor.
			a.typing, a.edit, a.typed = true, -1, false
			a.cx, a.cy = d.x0, d.y0
			return
		}
		o := a.newShape(d)
		o.Layer = a.lay.active
		a.objs = append(a.objs, o)
		a.sel = len(a.objs) - 1
		if n := len(a.objs) - 1; a.objs[n].Kind == "fill" { // shading belongs behind things
			a.objs = append([]object{a.objs[n]}, a.objs[:n]...)
			a.sel = 0
		}
		a.commit(d.before)
	case dPaint:
		a.commit(d.before)
	case dRub:
		a.commit(d.before)
	case dErase:
		hits := objectsInScene(a.pickScene(), d.x0, d.y0, d.x1, d.y1)
		for _, i := range hits {
			a.remove(i)
		}
		if len(hits) > 0 {
			a.sel, a.hover = -1, -1
			a.commit(d.before)
			a.say(fmt.Sprintf("Deleted %d object(s).", len(hits)))
		}
	}
}

// ---- drawing the screen ----

func (a *app) text(x, y int, s string, st tcell.Style) int {
	w, _ := a.s.Size()
	for _, r := range s {
		if x >= w {
			break
		}
		a.s.SetContent(x, y, r, nil, st)
		x++
	}
	return x
}

// readout is the size readout at the right of the status bar.
func (a *app) readout() string {
	if d := a.drag; d != nil {
		switch d.mode {
		case dMove:
			x, y, w, h := selBounds(a.objs, a.selected())
			return fmt.Sprintf("x=%d y=%d w=%d h=%d", x, y, w, h)
		case dResize:
			x, y, w, h := a.objs[d.obj].bounds()
			return fmt.Sprintf("x=%d y=%d w=%d h=%d", x, y, w, h) + a.shiftMark(a.objs[d.obj])
		case dCreate:
			if d.moved() {
				o := a.newShape(d)
				x, y, w, h := o.bounds()
				return fmt.Sprintf("x=%d y=%d w=%d h=%d", x, y, w, h) + a.shiftMark(o)
			}
			fallthrough
		case dErase, dSelect:
			x0, x1 := order(d.x0, d.x1)
			y0, y1 := order(d.y0, d.y1)
			return fmt.Sprintf("x=%d y=%d w=%d h=%d", x0, y0, x1-x0+1, y1-y0+1)
		}
	}
	pos := fmt.Sprintf("x=%d y=%d", a.mx, a.my)
	if a.vx != 0 || a.vy != 0 {
		pos = fmt.Sprintf("view %d,%d  ", a.vx, a.vy) + pos
	}
	return pos
}

// shiftMark notes in the readout that Shift is keeping a shape symmetric.
func (a *app) shiftMark(o object) string {
	if a.shift && (o.squarable() || o.straight()) && a.drag != nil && a.drag.mode != dMove {
		return " ⇧"
	}
	return ""
}

// objStyle colors an object's cells: held, then selected, then hovered.
func (a *app) objStyle(i int, doomed map[int]bool) tcell.Style {
	st := tcell.StyleDefault
	if i >= 0 && i < len(a.objs) && a.objs[i].FG != "" {
		st = st.Foreground(colorOf(a.objs[i].FG))
	}
	switch {
	case i < 0, a.colors != nil: // the picker shows the real colors
	case doomed[i]:
		st = st.Foreground(tcell.ColorRed).Bold(true)
	case a.pressed >= 0 && a.isSel(i):
		st = st.Foreground(colPressed).Bold(true)
	case a.isSel(i):
		st = st.Foreground(colSel).Bold(true)
	case a.hovered(i) || i == a.snap || i == a.snapFrom:
		st = st.Foreground(colHover)
	}
	return st
}

func (a *app) render() {
	s := a.s
	cw, h := a.canvasSize()
	sw, sh := s.Size()
	s.Clear()

	objs := a.objs
	d := a.drag
	if d != nil && d.mode == dCreate && (d.moved() || a.widgetTool()) {
		objs = append(cloneObjs(a.objs), a.newShape(d))
	}
	scene := composeLayers(objs, a.lay.hidden)
	doomed := map[int]bool{}
	if d != nil && d.mode == dErase {
		for _, i := range objectsInScene(a.pickScene(), d.x0, d.y0, d.x1, d.y1) {
			doomed[i] = true
		}
	}
	if a.typing && a.menu == nil { // keep the typing cursor in view
		cx, cy := a.cursor()
		a.vx = min(a.vx, cx)
		a.vx = max(a.vx, cx-cw+1)
		a.vy = min(a.vy, cy)
		a.vy = max(a.vy, cy-h+1)
	}
	for sy := 0; sy < h; sy++ {
		for sx := 0; sx < cw; sx++ {
			x, y := sx+a.vx, sy+a.vy
			st := a.objStyle(scene.owner(x, y), doomed)
			if bg := scene.bgAt(x, y); bg != "" {
				st = st.Background(colorOf(bg))
			}
			if d != nil && d.mode == dRub && x == d.x1 && y == d.y1 {
				st = st.Background(tcell.ColorMaroon)
			}
			if d != nil && (d.mode == dErase || d.mode == dSelect) {
				x0, x1 := order(d.x0, d.x1)
				y0, y1 := order(d.y0, d.y1)
				if x >= x0 && x <= x1 && y >= y0 && y <= y1 {
					if d.mode == dErase {
						st = st.Background(tcell.ColorMaroon)
					} else {
						st = st.Background(tcell.PaletteColor(24)) // selection box: blue
					}
				}
			}
			s.SetContent(sx, sy, scene.get(x, y), nil, st)
		}
	}
	// A selected line shows its bends, and a + in the middle of each
	// stretch to pull a new bend from.
	if sel := a.selected(); len(sel) == 1 && isLine(a.objs[sel[0]].Kind) {
		o := a.objs[sel[0]]
		show := func(p [2]int, r rune, st tcell.Style) {
			if px, py := p[0]-a.vx, p[1]-a.vy; px >= 0 && py >= 0 && px < cw && py < h {
				if r == 0 {
					r = scene.get(p[0], p[1])
				}
				s.SetContent(px, py, r, nil, st)
			}
		}
		st := a.objStyle(sel[0], doomed)
		for k := 0; k <= len(o.Bends); k++ {
			if m, ok := o.midHandle(k); ok {
				show(m, '+', st)
			}
		}
		for _, b := range o.Bends {
			show(b, 0, st.Reverse(true))
		}
	}
	// A selected oval shows its corners, since that is where it resizes.
	if sel := a.selected(); len(sel) == 1 && a.objs[sel[0]].Kind == "oval" {
		i := sel[0]
		o := a.objs[i]
		for _, p := range [][2]int{{o.X0, o.Y0}, {o.X1, o.Y0}, {o.X0, o.Y1}, {o.X1, o.Y1}} {
			px, py := p[0]-a.vx, p[1]-a.vy
			if px >= 0 && py >= 0 && px < cw && py < h && scene.get(p[0], p[1]) == ' ' {
				s.SetContent(px, py, '+', nil, a.objStyle(i, doomed))
			}
		}
	}
	if a.over != nil {
		a.renderOverview()
	}
	a.renderPanel()
	a.renderPenBar()

	// Status line.
	bar := tcell.StyleDefault.Background(tcell.ColorDarkSlateGray).Foreground(tcell.ColorWhite)
	for x := 0; x < sw; x++ {
		s.SetContent(x, sh-2, ' ', nil, bar)
	}
	s.HideCursor()
	if a.prompt != nil {
		a.text(1, sh-2, a.prompt.label+string(a.prompt.buf), bar.Bold(true))
		s.ShowCursor(min(1+runeLen(a.prompt.label)+a.prompt.cur, sw-1), sh-2)
	} else if a.aligning {
		a.text(1, sh-2, alignHelp, bar.Bold(true).Foreground(tcell.ColorYellow))
	} else if a.layerCmd != 0 {
		a.text(1, sh-2, layerHelp[a.layerCmd], bar.Bold(true).Foreground(tcell.ColorYellow))
	} else {
		name := a.file
		if name == "" {
			name = "[untitled]"
		}
		if a.dirty {
			name += " *"
		}
		x := a.text(1, sh-2, name, bar.Bold(true))
		if ls := a.layerStatus(); ls != "" {
			x = a.text(x+2, sh-2, ls, bar.Foreground(tcell.ColorYellow).Bold(true))
		}
		// Tool and a sample of the style. While the menu is open this
		// follows the menu cursor, so a style shows before you pick it.
		ps := bar.Foreground(tcell.ColorWhite)
		if a.menu != nil {
			ps = bar.Foreground(tcell.ColorYellow).Bold(true)
		}
		drag := "drag: " + tools[a.previewTool()].name + "  " + styles[a.previewStyle()].sample()
		switch a.previewTool() {
		case toolLine:
			drag += a.routeNote(toolLine)
		case toolArrow:
			drag += "  heads " + heads[a.previewHeads()].sample + a.routeNote(toolArrow)
		case toolPen:
			drag = "drag: Pen " + slotKey(a.pen) + "  " + charName(a.pens[a.pen].Char)
		}
		x = a.text(x+2, sh-2, drag, ps)
		// Position readout, right-aligned. The message gets the room between.
		pos := a.readout()
		posX := max(sw-runeLen(pos)-1, 0)
		if room := posX - (x + 3) - 2; a.msg != "" && room > 1 {
			ms := bar.Foreground(tcell.ColorLightGreen).Bold(true)
			if a.msgErr {
				ms = bar.Foreground(tcell.ColorYellow).Bold(true)
			}
			msg := a.msg
			if runeLen(msg) > room {
				msg = string([]rune(msg)[:room-1]) + "…"
			}
			a.text(x+3, sh-2, msg, ms)
		}
		a.text(posX, sh-2, pos, bar.Foreground(tcell.ColorAqua).Bold(true))
		if a.typing && a.menu == nil {
			cx, cy := a.cursor()
			s.ShowCursor(cx-a.vx, cy-a.vy)
		}
	}
	if a.menu != nil {
		a.renderMenu()
	}
	if a.help {
		a.renderHelp()
	}
	if a.colors != nil {
		a.renderPicker()
	}
	if a.penEdit != nil {
		a.renderPenEdit()
	}
	if a.placer != nil {
		a.renderPlacer()
	}
	if a.settings != nil {
		a.renderSettings()
	}
	if a.aligning {
		a.renderAlign()
	}
	if a.library != nil {
		a.renderLibrary()
	}

	// Legend: as many items as fit.
	leg := tcell.StyleDefault.Reverse(true)
	for x := 0; x < sw; x++ {
		s.SetContent(x, sh-1, ' ', nil, leg)
	}
	items := [][2]string{
		{"click", "type"}, {"r-drag", "erase"}, {"^T", "tools"}, {"^S", "save"},
		{"^E", "export"}, {"^C/^V", "copy/paste"}, {"^N", "new"}, {"^Q", "quit"},
		{"^Z/^Y", "undo/redo"}, {"^O", "objects"},
	}
	right := sw - a.pagerWidth()
	a.renderPager(sh-1, leg)
	x := 1
	for _, it := range items {
		if x+len([]rune(it[0]+it[1]))+1 > right {
			break
		}
		x = a.text(x, sh-1, it[0], leg.Bold(true))
		x = a.text(x+1, sh-1, it[1], leg)
		x += 2
	}
	s.Show()
}

func main() {
	var objs [][]object
	var meta docMeta
	file, suggest, note := "", "", ""
	if ran, code := runCommand(os.Args[1:], os.Stdout, os.Stderr); ran {
		os.Exit(code)
	}
	if len(os.Args) > 1 {
		arg := os.Args[1]
		switch arg {
		case "-v", "--version":
			fmt.Println("asciidraw", getVersion())
			return
		case "-h", "--help":
			fmt.Print(usage)
			return
		}
		arg = drawingPath(arg)
		var err error
		objs, meta, file, note, err = loadDrawing(arg)
		switch {
		case os.IsNotExist(err): // a new drawing under that name
			file = arg
			if !isYAML(arg) {
				file = withExt(arg, ".adraw")
			}
		case err != nil:
			fmt.Fprintln(os.Stderr, "asciidraw:", err)
			os.Exit(1)
		case file == "": // imported .txt or .md: offer a drawing name on first save
			suggest = withExt(arg, ".adraw")
		}
	}

	s, err := tcell.NewScreen()
	if err == nil {
		err = s.Init()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "asciidraw:", err)
		os.Exit(1)
	}
	s.EnableMouse(tcell.MouseMotionEvents) // motion without a button feeds hover and the readout
	// Ghostty and xterm keep Shift+drag for selecting text unless the program
	// asks for it (XTSHIFTESCAPE). Ask, and hand it back on exit.
	tty, hasTTY := s.Tty()
	if hasTTY {
		tty.Write([]byte("\x1b[>1s"))
		osc52Out = tty // the clipboard of last resort; see sysclip.go
	}
	defer func() {
		if hasTTY {
			tty.Write([]byte("\x1b[>0s"))
		}
		s.Fini()
	}()

	a := newApp(s)
	prefsErr := a.loadPrefs()
	defer a.savePrefs() // how you left things, for next time
	a.setPages(objs)
	a.file, a.suggest = file, suggest
	a.setMeta(meta)
	a.say("Drag to draw. Click to type. Press ? for every key.")
	if note != "" {
		a.say(note)
	}
	if prefsErr != nil {
		a.sayErr(prefsErr.Error())
	}
	a.recover()

	// Autosave on a timer, and right away if the window closes.
	go func() {
		for range time.Tick(autosaveEvery) {
			s.PostEvent(tcell.NewEventInterrupt("autosave"))
		}
	}()
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGHUP, syscall.SIGTERM)
	go func() {
		<-sigs
		s.PostEvent(tcell.NewEventInterrupt("quit"))
	}()

	for {
		a.render()
		switch ev := s.PollEvent().(type) {
		case *tcell.EventInterrupt:
			a.autosave()
			if ev.Data() == "quit" {
				return
			}
		case *tcell.EventResize:
			s.Sync()
		case *tcell.EventKey:
			if a.key(ev) {
				return
			}
		case *tcell.EventMouse:
			a.mouse(ev)
		}
	}
}
