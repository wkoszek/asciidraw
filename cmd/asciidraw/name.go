package main

import (
	"fmt"
	"strings"
)

// m names the selected shape, so the panel says "Box sidebar" rather
// than "Box 20×8 at 3,4". The name is only for finding your way around:
// it never shows on the canvas or in an export. / finds names too.

// maxName keeps a name short enough to read in the panel.
const maxName = 40

// cleanName makes a name one line: tabs and newlines become spaces, runs
// of spaces become one, and a long name is cut to maxName runes.
func cleanName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxName {
		s = strings.TrimSpace(string(r[:maxName]))
	}
	return s
}

// askShapeName asks for the selected shape's name, prefilled with the one
// it has. An empty answer takes the name away.
func (a *app) askShapeName() {
	a.stopTyping()
	sel := a.selected()
	if len(sel) != 1 {
		if len(sel) == 0 {
			a.sayErr("Select a shape first, then m to name it.")
		} else {
			a.sayErr("Select just one shape to name it.")
		}
		return
	}
	i := sel[0]
	a.ask("Name: ", a.objs[i].Name, func(s string) {
		if i >= len(a.objs) {
			return
		}
		before := cloneObjs(a.objs)
		old := a.objs[i].Name
		a.objs[i].Name = cleanName(s)
		if !a.commit(before) {
			return
		}
		if a.objs[i].Name == "" {
			a.say(fmt.Sprintf("%s %s has no name now.", kindNames[a.objs[i].Kind], old))
			return
		}
		a.say(fmt.Sprintf("Named it %s. / finds it by name.", a.objs[i].Name))
	})
}
