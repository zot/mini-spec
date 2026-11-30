package minispecsdom

import (
	"regexp"
	"strings"
)

// CRC: crc-UISdom.md | R657
// calloutRe is a callout: an arrow, then the step ID it points at, ended by a space, punctuation
// or the line's end.
var calloutRe = regexp.MustCompile(`[←◁◀][ \t]*(\d+[a-z]?(?:\.\d+[a-z]?)*)(?:[\s.,;:)]|$)`)

// CRC: crc-UISdom.md | Seq: seq-ui.md | R653
//
// UI is the UI layout schema: the sequence reader in UI mode, whose views read the layouts from
// their headings and the elements from the prose, and the callouts that point from a drawing
// into the list.
type UI struct {
	*Seq
}

// CRC: crc-UISdom.md | R657
// Callout is a numbered pointer on a fenced line: the step it names, and its line.
type Callout struct {
	ID   string
	line int
}

// CRC: crc-UISdom.md | R657
func (c Callout) Line() int { return c.line }

// CRC: crc-UISdom.md | Seq: seq-ui.md#1 | R653
func ParseUI(src string) *UI { return &UI{parseSteps(src, true)} }

// CRC: crc-UISdom.md | Seq: seq-ui.md#3 | R656
// Unheaded is every element whose first segment no layout heading carries, in line order.
func (u *UI) Unheaded() []Step {
	layouts := map[string]bool{}
	for _, st := range u.Steps() {
		if !strings.Contains(st.ID, ".") {
			layouts[st.ID] = true
		}
	}
	var out []Step
	for _, st := range u.Steps() {
		if top, _, nested := strings.Cut(st.ID, "."); nested && !layouts[top] {
			out = append(out, st)
		}
	}
	return out
}

// CRC: crc-UISdom.md | Seq: seq-ui.md#4 | R657
// Callouts is every callout on a fenced line, in line order.
func (u *UI) Callouts() []Callout {
	var out []Callout
	off := 0
	for _, l := range strings.SplitAfter(u.src, "\n") {
		for _, m := range calloutRe.FindAllStringSubmatchIndex(l, -1) {
			if u.inCode(off + m[2]) {
				out = append(out, Callout{ID: l[m[2]:m[3]], line: u.doc.Line(off + m[2])})
			}
		}
		off += len(l)
	}
	return out
}

// CRC: crc-UISdom.md | Seq: seq-ui.md#4.1 | R657
// Dangling is every callout naming no step in the file.
func (u *UI) Dangling() []Callout {
	var out []Callout
	for _, c := range u.Callouts() {
		if !u.Has(c.ID) {
			out = append(out, c)
		}
	}
	return out
}
