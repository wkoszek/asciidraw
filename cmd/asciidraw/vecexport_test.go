package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// vecScene has a shape of every kind, an attached arrow and a loose line.
func vecScene() [][]object {
	objs := []object{
		{Kind: "box", X0: 2, Y0: 1, X1: 14, Y1: 5, Style: 2, Text: []string{"Login"}, BG: "#dbeafe", ID: 1},
		{Kind: "diamond", X0: 24, Y0: 0, X1: 43, Y1: 7, Style: 1, Text: []string{"Valid?"}, ID: 2},
		{Kind: "cylinder", X0: 54, Y0: 1, X1: 65, Y1: 6, Style: 1, Text: []string{"Users"}, FG: "#2563eb", ID: 3},
		{Kind: "note", X0: 2, Y0: 12, X1: 16, Y1: 16, Style: 4, Text: []string{"50% & $5 #1"}},
		{Kind: "oval", X0: 24, Y0: 12, X1: 40, Y1: 16, Style: 5, Text: []string{"done"}},
		{Kind: "text", X0: 48, Y0: 12, Text: []string{`a "quote" \ back`}},
		{Kind: "table", X0: 48, Y0: 14, X1: 48, Y1: 14, Style: 1, Text: []string{"Name\tN", "x\t12"}, Align: "lr"},
		{Kind: "fill", X0: 2, Y0: 19, X1: 8, Y1: 20, Style: 1, Value: 1},
		{Kind: "button", X0: 12, Y0: 19, X1: 19, Y1: 19, Text: []string{"OK"}},
		{Kind: "arrow", X0: 15, Y0: 3, X1: 23, Y1: 3, Style: 1, Text: []string{"go"}, From: anchor{1, 'r', 2, 0}, To: anchor{2, 'l', 3, 1}},
		{Kind: "line", X0: 30, Y0: 9, X1: 40, Y1: 10, Bends: [][2]int{{35, 9}}},
	}
	for i := range objs {
		objs[i].normalize()
	}
	return [][]object{objs}
}

func TestExportTeX(t *testing.T) {
	out := string(renderTeX(vecScene()))
	for _, s := range []string{
		`\begin{tikzpicture}[x=0.525em,y=-1.05em`,
		`\draw[fill=ad2,rounded corners=0.3em] (2,1) rectangle (14,5);`, // the box, rounded, filled
		`ellipse [x radius=8, y radius=2]`,                              // the oval
		` -- cycle;`,                                                    // diamond and note
		`{50\%~\&~\$5~\#1}`,                                             // escaped, spaces kept
		`{a~"quote"~\textbackslash{}~back}`,
		`[anchor=west,inner sep=0pt,text=black,fill=white] at (17.5,3) {go}`, // the arrow's label hides its line
		`\draw[->] (15,3) -- (23,3);`,
		`\definecolor{ad1}{HTML}{2563EB}`,
	} {
		if !strings.Contains(out, s) {
			t.Errorf("missing %q in\n%s", s, out)
		}
	}
}

func TestExportPIC(t *testing.T) {
	out := string(renderPIC(vecScene()))
	for _, s := range []string{
		".PS\n", ".PE\n", "cellw = 0.083; cellh = 0.166",
		`box wid 12*cellw ht 4*cellh with .nw at (2*cellw, -1*cellh) rad 0.04 shaded "ad2"`,
		`line from (15*cellw, -3*cellh) to (23*cellw, -3*cellh) ->`,
		`"\f(CRa \(dqquote\(dq \e back\fP" ljust`,
		`.defcolor ad1 rgb #2563eb`,
	} {
		if !strings.Contains(out, s) {
			t.Errorf("missing %q in\n%s", s, out)
		}
	}
	if strings.Contains(out, "then to") && !strings.Contains(out, ") to (") {
		t.Error("every line needs its first to, or pic adds a leg")
	}
}

func TestExportDOT(t *testing.T) {
	scene := vecScene()
	ids := []int{scene[0][3].ID, scene[0][4].ID}
	out := string(renderDOT(scene))
	for _, s := range []string{
		`p0_1 [shape=box, label="Login", pos=`, `style="rounded,filled"`,
		`p0_2 [shape=diamond, label="Valid?"`,
		`p0_3 [shape=cylinder, label="Users"`,
		`shape=note`, `shape=ellipse`, `shape=plaintext`,
		`<td align="right">12</td>`,
		`p0_1 -> p0_2 [dir=forward, label="go"]`,
		`// left out: 2 lines with a loose end, fills and paint strokes`,
	} {
		if !strings.Contains(out, s) {
			t.Errorf("missing %q in\n%s", s, out)
		}
	}
	if scene[0][3].ID != ids[0] || scene[0][4].ID != ids[1] {
		t.Fatal("the export must not change the drawing")
	}
}

// When the tools are installed, they must take what we write.
func TestExportsRun(t *testing.T) {
	dir := t.TempDir()
	run := func(name string, args []string, data []byte, file string) {
		if _, err := exec.LookPath(name); err != nil {
			t.Logf("%s not installed; skipped", name)
			return
		}
		p := filepath.Join(dir, file)
		os.WriteFile(p, data, 0o644)
		var stderr bytes.Buffer
		cmd := exec.Command(name, append(args, p)...)
		cmd.Stderr, cmd.Stdout = &stderr, &bytes.Buffer{}
		if err := cmd.Run(); err != nil || stderr.Len() > 0 {
			t.Errorf("%s: %v\n%s", name, err, stderr.String())
		}
	}
	run("dot", []string{"-Tsvg"}, renderDOT(vecScene()), "d.dot")
	run("neato", []string{"-n", "-Tsvg"}, renderDOT(vecScene()), "d.dot")
	run("groff", []string{"-p", "-Tps"}, renderPIC(vecScene()), "d.pic")
}

func TestExportByExtension(t *testing.T) {
	for ext, want := range map[string]string{".pic": "pic", ".tex": "tex", ".dot": "dot", ".gv": "dot"} {
		if f, ok := formatOf("x" + ext); !ok || f != want {
			t.Errorf("%s: %q %v", ext, f, ok)
		}
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "d.adraw")
	if err := saveYAML(in, vecScene(), defaultMeta()); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	for _, ext := range []string{".pic", ".tex", ".dot"} {
		if ran, code := runCommand([]string{"export", in, filepath.Join(dir, "d"+ext)}, &out, &errb); !ran || code != 0 {
			t.Fatalf("export to %s: %d %s", ext, code, errb.String())
		}
	}
}
