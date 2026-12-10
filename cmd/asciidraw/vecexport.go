package main

import (
	"fmt"
	"sort"
	"strings"
)

// PIC, LaTeX and Graphviz exports draw from the shapes, not from their
// characters. PIC and LaTeX get every shape as lines, rectangles, ellipses
// and text, placed cell by cell, so a label still sits where it did. A
// cell is the unit: x across, y down, at the middle of the cell. Widgets,
// whose looks are made of characters, go out as those characters.
// Graphviz gets the drawing as a graph instead: shapes are nodes, and a
// line or arrow joined to a shape at both ends is an edge.

// prim is one thing to draw.
type prim struct {
	kind     string // "rect", "ellipse", "path", "text", "cell"
	pts      [][2]float64
	closed   bool
	rounded  bool
	dash     bool
	heavy    bool
	double   bool
	head0    bool // arrowheads at the first and last point
	head1    bool
	text     string
	fg, bg   string // colors by name or hex, "" for the default
	shade    float64
	opaqueBG bool // text that hides what is under it, such as a line's label
}

func stylePrim(p prim, st int) prim {
	switch styles[min(max(st, 0), len(styles)-1)].name {
	case "round":
		p.rounded = true
	case "dashed":
		p.dash = true
	case "heavy":
		p.heavy = true
	case "double":
		p.double = true
	}
	return p
}

func pt(x, y int) [2]float64 { return [2]float64{float64(x), float64(y)} }

// texts gives a shape's text lines, each a run starting at its first cell.
func texts(o object, start func(k int) (int, int), fg string, opaque bool) []prim {
	var out []prim
	for k, line := range o.Text {
		if strings.TrimSpace(line) == "" {
			continue
		}
		x, y := start(k)
		out = append(out, prim{kind: "text", pts: [][2]float64{pt(x, y)}, text: line, fg: fg, opaqueBG: opaque})
	}
	return out
}

// charsOf gives a shape's own characters as runs of text, row by row, for
// what has no simpler picture.
func charsOf(o object) []prim {
	c := compose([]object{o})
	var out []prim
	for y, row := range c.rows {
		start := -1
		flush := func(end int) {
			if start >= 0 {
				out = append(out, prim{kind: "text", pts: [][2]float64{pt(start, y)}, text: string(row[start:end]), fg: o.FG})
				start = -1
			}
		}
		for x, r := range row {
			if r == ' ' {
				flush(x)
			} else if start < 0 {
				start = x
			}
		}
		flush(len(row))
	}
	return out
}

// corners drops points that repeat the one before, or sit on the straight
// run between their neighbors, so a path has only its real corners.
func corners(pts [][2]int) [][2]int {
	var out [][2]int
	for _, p := range pts {
		if n := len(out); n > 0 && out[n-1] == p {
			continue
		}
		if n := len(out); n >= 2 && between(out[n-2], out[n-1], p) {
			out[n-1] = p
			continue
		}
		out = append(out, p)
	}
	return out
}

// shades are how dark each fill and block character is.
var shades = map[rune]float64{'░': 0.25, '▒': 0.5, '▓': 0.75, '█': 1, '.': 0.15, ':': 0.3, '%': 0.55, '#': 0.8}

// prims turns a page's shapes into things to draw, bottom first.
func prims(objs []object) []prim {
	var out []prim
	for _, o := range objs {
		x0, x1 := order(o.X0, o.X1)
		y0, y1 := order(o.Y0, o.Y1)
		cx, cy := float64(x0+x1)/2, float64(y0+y1)/2
		label := texts(o, o.labelStart, o.FG, false)
		base := stylePrim(prim{fg: o.FG, bg: o.BG}, o.Style)
		switch {
		case o.Kind == "box":
			p := base
			p.kind, p.pts = "rect", [][2]float64{pt(x0, y0), pt(x1, y1)}
			out = append(append(out, p), label...)
		case o.Kind == "oval":
			p := base
			p.kind, p.pts = "ellipse", [][2]float64{{cx, cy}, {float64(x1-x0) / 2, float64(y1-y0) / 2}}
			out = append(append(out, p), label...)
		case o.Kind == "diamond":
			p := base
			p.kind, p.closed = "path", true
			p.pts = [][2]float64{{cx, float64(y0)}, {float64(x1), cy}, {cx, float64(y1)}, {float64(x0), cy}}
			out = append(append(out, p), label...)
		case o.Kind == "note":
			p := base
			p.kind, p.closed = "path", true
			p.pts = [][2]float64{pt(x0, y0), pt(x1-1, y0), pt(x1, y0+1), pt(x1, y1), pt(x0, y1)}
			out = append(append(out, p), label...)
		case o.Kind == "cylinder":
			p := base
			p.kind, p.rounded, p.pts = "rect", true, [][2]float64{pt(x0, y0), pt(x1, y1)}
			rim := base
			rim.kind, rim.bg, rim.pts = "path", "", [][2]float64{pt(x0, y0+1), pt(x1, y0+1)}
			out = append(append(out, p, rim), label...)
		case isLine(o.Kind):
			p := base
			p.kind, p.bg = "path", ""
			pts := o.route()
			if o.straight() {
				pts = o.controlPoints()
			}
			for _, q := range corners(pts) {
				p.pts = append(p.pts, pt(q[0], q[1]))
			}
			p.head0, p.head1 = o.headAt(false), o.headAt(true)
			out = append(out, p)
			out = append(out, texts(o, o.lineLabelStart, o.FG, true)...)
		case o.Kind == "text":
			out = append(out, texts(o, func(k int) (int, int) { return o.X0, o.Y0 + k }, o.FG, false)...)
		case isTable(o.Kind):
			g := o.grid()
			last := len(g.ruleY) - 1
			for _, y := range g.ruleY {
				p := base
				p.kind, p.bg, p.pts = "path", "", [][2]float64{pt(g.colX[0], y), pt(g.colX[len(g.colX)-1], y)}
				out = append(out, p)
			}
			for _, x := range g.colX {
				p := base
				p.kind, p.bg, p.pts = "path", "", [][2]float64{pt(x, g.ruleY[0]), pt(x, g.ruleY[last])}
				out = append(out, p)
			}
			for r, row := range o.tableCells() {
				for c, s := range row {
					if s != "" {
						out = append(out, prim{kind: "text", pts: [][2]float64{pt(g.cellX(o, c, s), g.rowY[r])}, text: s, fg: o.FG})
					}
				}
			}
		case o.Kind == "fill":
			out = append(out, prim{kind: "cell", pts: [][2]float64{pt(x0, y0), pt(x1, y1)}, fg: o.FG, shade: shades[o.fillRune()]})
		case o.Kind == "paint":
			for r, row := range o.Text {
				for c := 0; c < len(row); c++ {
					if row[c] != maskOn {
						continue
					}
					x, y := o.X0+c, o.Y0+r
					if o.BG != "" {
						out = append(out, prim{kind: "cell", pts: [][2]float64{pt(x, y), pt(x, y)}, fg: o.BG, shade: 1})
					}
					if blockRune(o.Char) { // a block or a shade: a filled cell
						out = append(out, prim{kind: "cell", pts: [][2]float64{pt(x, y), pt(x, y)}, fg: o.FG, shade: shades[o.Char]})
					} else if o.Char != ' ' {
						out = append(out, prim{kind: "text", pts: [][2]float64{pt(x, y)}, text: string(o.Char), fg: o.FG})
					}
				}
			}
		default: // widgets: their characters
			out = append(out, charsOf(o)...)
		}
	}
	return out
}

// colorNames gives every color the prims use a short name, in a fixed
// order, for formats that define colors up front.
func colorNames(ps []prim) map[string]string {
	seen := map[string]bool{}
	for _, p := range ps {
		for _, c := range []string{p.fg, p.bg} {
			if c != "" {
				seen[c] = true
			}
		}
	}
	var cs []string
	for c := range seen {
		cs = append(cs, c)
	}
	sort.Strings(cs)
	out := map[string]string{}
	for i, c := range cs {
		out[c] = fmt.Sprintf("ad%d", i+1)
	}
	return out
}

// hexColor gives a color as six hex digits, from the export's light theme.
func hexColor(name string) string {
	c := rgbOf(name, rgb(0x000000))
	return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B)
}

func num(v float64) string { return f1(v) }

// ---- LaTeX ----

// texEscape makes text safe in TeX, with spaces kept one cell wide.
func texEscape(s string) string {
	r := strings.NewReplacer(`\`, `\textbackslash{}`, "{", `\{`, "}", `\}`, "$", `\$`, "&", `\&`,
		"#", `\#`, "^", `\^{}`, "_", `\_`, "%", `\%`, "~", `\textasciitilde{}`, " ", "~")
	return r.Replace(s)
}

func renderTeX(pages [][]object) []byte {
	var b strings.Builder
	b.WriteString("% asciidraw drawing as TikZ. In your preamble: \\usepackage{tikz}.\n")
	b.WriteString("% Text outside ASCII needs xelatex or lualatex and a font that has it.\n")
	for n, objs := range pages {
		if n > 0 {
			b.WriteString("\n\\bigskip\n\n")
		}
		ps := prims(objs)
		names := colorNames(ps)
		keys := make([]string, 0, len(names))
		for c := range names {
			keys = append(keys, c)
		}
		sort.Strings(keys)
		for _, c := range keys {
			fmt.Fprintf(&b, "\\definecolor{%s}{HTML}{%s}\n", names[c], hexColor(c))
		}
		// One unit is one cell: a typewriter letter wide, twice that tall.
		b.WriteString("\\begin{tikzpicture}[x=0.525em,y=-1.05em,font=\\ttfamily,line cap=round,line join=round]\n")
		for _, p := range ps {
			opts := texOpts(p, names)
			switch p.kind {
			case "rect":
				fmt.Fprintf(&b, "\\draw%s (%s,%s) rectangle (%s,%s);\n", opts, num(p.pts[0][0]), num(p.pts[0][1]), num(p.pts[1][0]), num(p.pts[1][1]))
			case "ellipse":
				fmt.Fprintf(&b, "\\draw%s (%s,%s) ellipse [x radius=%s, y radius=%s];\n", opts, num(p.pts[0][0]), num(p.pts[0][1]), num(p.pts[1][0]), num(p.pts[1][1]))
			case "path":
				var ps []string
				for _, q := range p.pts {
					ps = append(ps, fmt.Sprintf("(%s,%s)", num(q[0]), num(q[1])))
				}
				end := ";"
				if p.closed {
					end = " -- cycle;"
				}
				fmt.Fprintf(&b, "\\draw%s %s%s\n", opts, strings.Join(ps, " -- "), end)
			case "cell":
				fmt.Fprintf(&b, "\\fill[%s,opacity=%s] (%s,%s) rectangle (%s,%s);\n", texColor(p.fg, names), num(p.shade),
					num(p.pts[0][0]-0.5), num(p.pts[0][1]-0.5), num(p.pts[1][0]+0.5), num(p.pts[1][1]+0.5))
			case "text":
				fill := ""
				if p.opaqueBG {
					fill = ",fill=white"
				}
				fmt.Fprintf(&b, "\\node[anchor=west,inner sep=0pt,text=%s%s] at (%s,%s) {%s};\n", texColor(p.fg, names), fill,
					num(p.pts[0][0]-0.5), num(p.pts[0][1]), texEscape(p.text))
			}
		}
		b.WriteString("\\end{tikzpicture}\n")
	}
	return []byte(b.String())
}

func texColor(c string, names map[string]string) string {
	if c == "" {
		return "black"
	}
	return names[c]
}

func texOpts(p prim, names map[string]string) string {
	var o []string
	if p.fg != "" {
		o = append(o, "draw="+names[p.fg])
	}
	if p.bg != "" {
		o = append(o, "fill="+names[p.bg])
	}
	switch {
	case p.head0 && p.head1:
		o = append(o, "<->")
	case p.head0:
		o = append(o, "<-")
	case p.head1:
		o = append(o, "->")
	}
	if p.rounded {
		o = append(o, "rounded corners=0.3em")
	}
	if p.dash {
		o = append(o, "dashed")
	}
	if p.heavy {
		o = append(o, "line width=1.2pt")
	}
	if p.double {
		o = append(o, "double")
	}
	if len(o) == 0 {
		return ""
	}
	return "[" + strings.Join(o, ",") + "]"
}

// ---- PIC ----

// picEscape makes text safe in a pic string.
func picEscape(s string) string {
	return strings.NewReplacer(`\`, `\e`, `"`, `\(dq`).Replace(s)
}

func renderPIC(pages [][]object) []byte {
	var b strings.Builder
	b.WriteString(".\\\" asciidraw drawing as pic. Run it through pic: groff -p -Tpdf drawing.pic > drawing.pdf\n")
	for n, objs := range pages {
		if n > 0 {
			b.WriteString(".sp\n")
		}
		ps := prims(objs)
		names := colorNames(ps)
		keys := make([]string, 0, len(names))
		for c := range names {
			keys = append(keys, c)
		}
		sort.Strings(keys)
		for _, c := range keys {
			fmt.Fprintf(&b, ".defcolor %s rgb #%s\n", names[c], strings.ToLower(hexColor(c)))
		}
		b.WriteString(".PS\n")
		// One cell is a typewriter letter at 10 points: 0.083 inches wide,
		// twice that tall. y grows up in pic, so rows count down.
		// cw would be the keyword clockwise, so the names are longer.
		b.WriteString("cellw = 0.083; cellh = 0.166\n")
		at := func(x, y float64) string { return fmt.Sprintf("(%s*cellw, -%s*cellh)", num(x), num(y)) }
		for _, p := range ps {
			attrs := picAttrs(p, names)
			switch p.kind {
			case "rect":
				w, h := p.pts[1][0]-p.pts[0][0], p.pts[1][1]-p.pts[0][1]
				fmt.Fprintf(&b, "box wid %s*cellw ht %s*cellh with .nw at %s%s\n", num(w), num(h), at(p.pts[0][0], p.pts[0][1]), attrs)
			case "ellipse":
				fmt.Fprintf(&b, "ellipse wid %s*cellw ht %s*cellh at %s%s\n", num(2*p.pts[1][0]), num(2*p.pts[1][1]), at(p.pts[0][0], p.pts[0][1]), attrs)
			case "path":
				var ps []string
				for _, q := range p.pts {
					ps = append(ps, at(q[0], q[1]))
				}
				if p.closed {
					ps = append(ps, ps[0])
				}
				// from A to B then to C: the first leg needs its to, or pic
				// starts with a leg of its own.
				fmt.Fprintf(&b, "line from %s to %s%s\n", ps[0], strings.Join(ps[1:], " then to "), attrs)
			case "cell":
				w, h := p.pts[1][0]-p.pts[0][0]+1, p.pts[1][1]-p.pts[0][1]+1
				fmt.Fprintf(&b, "box invis wid %s*cellw ht %s*cellh with .nw at %s %s\n", num(w), num(h), at(p.pts[0][0]-0.5, p.pts[0][1]-0.5), picFill(p, names))
			case "text":
				fmt.Fprintf(&b, "\"\\f(CR%s\\fP\" ljust at %s%s\n", picEscape(p.text), at(p.pts[0][0]-0.5, p.pts[0][1]), picText(p, names))
			}
		}
		b.WriteString(".PE\n")
	}
	return []byte(b.String())
}

func picAttrs(p prim, names map[string]string) string {
	var o []string
	switch {
	case p.head0 && p.head1:
		o = append(o, "<->")
	case p.head0:
		o = append(o, "<-")
	case p.head1:
		o = append(o, "->")
	}
	if p.rounded && p.kind == "rect" {
		o = append(o, "rad 0.04")
	}
	if p.dash {
		o = append(o, "dashed")
	}
	if p.heavy {
		o = append(o, "thickness 2")
	}
	if p.fg != "" {
		o = append(o, fmt.Sprintf("outlined %q", names[p.fg]))
	}
	if p.bg != "" {
		o = append(o, fmt.Sprintf("shaded %q", names[p.bg]))
	}
	if len(o) == 0 {
		return ""
	}
	return " " + strings.Join(o, " ")
}

func picFill(p prim, names map[string]string) string {
	if p.fg != "" {
		return fmt.Sprintf("shaded %q", names[p.fg])
	}
	return "fill " + num(p.shade)
}

func picText(p prim, names map[string]string) string {
	if p.fg == "" {
		return ""
	}
	return fmt.Sprintf(" colored %q", names[p.fg])
}

// ---- Graphviz ----

var dotShapes = map[string]string{"box": "box", "oval": "ellipse", "diamond": "diamond", "cylinder": "cylinder", "note": "note", "text": "plaintext"}

func dotQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(s) + `"`
}

func dotHTML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

func renderDOT(pages [][]object) []byte {
	var b strings.Builder
	b.WriteString("// asciidraw drawing as a graph: shapes are nodes, joined lines are edges.\n")
	b.WriteString("// dot lays it out anew; neato -n keeps the drawing's own places.\n")
	b.WriteString("digraph drawing {\n  node [fontname=\"monospace\"];\n  edge [fontname=\"monospace\"];\n")
	for n, objs := range pages {
		indent := "  "
		if len(pages) > 1 {
			fmt.Fprintf(&b, "  subgraph cluster_%s {\n    label=%s;\n", pageChar(n), dotQuote("page "+pageChar(n)))
			indent = "    "
		}
		id := func(o object) string { return fmt.Sprintf("p%s_%d", pageChar(n), o.ID) }
		objs = cloneObjs(objs) // names below go on copies, never on the drawing
		byID := map[int]object{}
		for i, o := range objs {
			if o.ID == 0 {
				o.ID = 1000 + i // not attached to anything: any unique name will do
				objs[i] = o
			}
			byID[o.ID] = o
		}
		skipped := 0
		for _, o := range objs {
			x, y, w, h := o.bounds()
			pos := fmt.Sprintf("pos=\"%s,%s!\"", num(float64(x)*7+float64(w)*3.5), num(-float64(y)*14-float64(h)*7))
			var attrs []string
			switch {
			case dotShapes[o.Kind] != "":
				attrs = append(attrs, "shape="+dotShapes[o.Kind], "label="+dotQuote(strings.Join(o.Text, "\n")))
			case isTable(o.Kind):
				var rows strings.Builder
				for _, r := range o.tableCells() {
					rows.WriteString("<tr>")
					for c, s := range r {
						fmt.Fprintf(&rows, "<td align=%q>%s</td>", map[byte]string{'l': "left", 'c': "center", 'r': "right"}[o.colAlign(c)], dotHTML(s))
					}
					rows.WriteString("</tr>")
				}
				attrs = append(attrs, "shape=plain", "label=<<table border=\"0\" cellborder=\"1\" cellspacing=\"0\">"+rows.String()+"</table>>")
			case isWidget(o.Kind):
				attrs = append(attrs, "shape=box", "label="+dotQuote(strings.Join(o.Text, " ")))
			case isLine(o.Kind):
				continue // edges come after
			default:
				skipped++ // fills and paint have no place in a graph
				continue
			}
			attrs = append(attrs, pos)
			attrs = append(attrs, dotStyle(o)...)
			fmt.Fprintf(&b, "%s%s [%s];\n", indent, id(o), strings.Join(attrs, ", "))
		}
		for _, o := range objs {
			if !isLine(o.Kind) {
				continue
			}
			from, okF := byID[o.From.ID]
			to, okT := byID[o.To.ID]
			if o.From.ID == 0 || o.To.ID == 0 || !okF || !okT {
				skipped++ // a line with a loose end joins nothing
				continue
			}
			dir := "none"
			switch {
			case o.headAt(false) && o.headAt(true):
				dir = "both"
			case o.headAt(true):
				dir = "forward"
			case o.headAt(false):
				dir = "back"
			}
			attrs := []string{"dir=" + dir}
			if len(o.Text) > 0 {
				attrs = append(attrs, "label="+dotQuote(strings.Join(o.Text, "\n")))
			}
			attrs = append(attrs, dotStyle(o)...)
			fmt.Fprintf(&b, "%s%s -> %s [%s];\n", indent, id(from), id(to), strings.Join(attrs, ", "))
		}
		if skipped > 0 {
			fmt.Fprintf(&b, "%s// left out: %d lines with a loose end, fills and paint strokes\n", indent, skipped)
		}
		if len(pages) > 1 {
			b.WriteString("  }\n")
		}
	}
	b.WriteString("}\n")
	return []byte(b.String())
}

func dotStyle(o object) []string {
	var out, st []string
	switch styles[min(max(o.Style, 0), len(styles)-1)].name {
	case "round":
		st = append(st, "rounded")
	case "dashed":
		st = append(st, "dashed")
	case "heavy":
		out = append(out, "penwidth=2")
	case "double":
		out = append(out, "peripheries=2")
	}
	if o.FG != "" {
		out = append(out, fmt.Sprintf("color=\"#%s\"", hexColor(o.FG)), fmt.Sprintf("fontcolor=\"#%s\"", hexColor(o.FG)))
	}
	if o.BG != "" {
		st = append(st, "filled")
		out = append(out, fmt.Sprintf("fillcolor=\"#%s\"", hexColor(o.BG)))
	}
	if len(st) > 0 {
		out = append(out, "style="+dotQuote(strings.Join(st, ",")))
	}
	return out
}
