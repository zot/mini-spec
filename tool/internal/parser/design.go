// CRC: crc-Parser.md | Seq: seq-parse.md | R71, R73, R74, R75
package parser

import (
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/zot/minispec/internal/minispecsdom"
)

// CRC: crc-Parser.md | R647, R648
// DesignDoc is one reading of design.md: its manifests' entries, its gaps, and every view's
// unread lines.
type DesignDoc struct {
	Artifacts     []Artifact
	Documentation []Artifact
	Gaps          []Gap
	Unread        []minispecsdom.Unread
}

// CRC: crc-Parser.md | Seq: seq-design.md | R647, R648
// ReadDesign reads and parses design.md once through minispecsdom.ParseDesign. An artifact
// carries its entry's own mark and line, and every code file the entry's mark, so an entry with
// no code file keeps its state.
func ReadDesign(path string) (*DesignDoc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d := minispecsdom.ParseDesign(string(data))
	return &DesignDoc{
		Artifacts:     artifactsOf(d.Artifacts()),
		Documentation: artifactsOf(d.Documentation()),
		Gaps:          gapsOf(d.Gaps()),
		Unread:        d.Unread(),
	}, nil
}

// artifactsOf is a manifest's entries as artifacts.
func artifactsOf(m *minispecsdom.Manifest) []Artifact {
	var out []Artifact
	for _, e := range m.Entries() {
		line := e.Line()
		a := Artifact{DesignFile: e.File, Checked: e.Checked, Line: line}
		for _, cf := range e.CodeFiles {
			a.CodeFiles = append(a.CodeFiles, CodeFile{Path: cf, Checked: e.Checked, Line: line})
		}
		out = append(out, a)
	}
	return out
}

// gapsOf is the gaps section's items as gaps.
func gapsOf(g *minispecsdom.Gaps) []Gap {
	var out []Gap
	for _, item := range g.Items() {
		out = append(out, Gap{
			ID:          item.ID,
			Type:        item.Type,
			Description: item.Text,
			Resolved:    item.Checked,
			HasCheckbox: item.Checkbox,
			Line:        item.Line(),
		})
	}
	return out
}

// CRC: crc-Parser.md | R647
// ParseArtifacts is the Artifacts manifest of ReadDesign.
func ParseArtifacts(path string) ([]Artifact, error) {
	doc, err := ReadDesign(path)
	if err != nil {
		return nil, err
	}
	return doc.Artifacts, nil
}

// CRC: crc-Parser.md | R326, R647
// ParseGaps is the gaps of ReadDesign: a gap is a bullet at any depth whose head is `X<n>:`,
// nested ones included, its text folded across continuation lines; a fenced example is body;
// a permanent gap with a checkbox or a tracked one without is a deviation the reader lists.
func ParseGaps(path string) ([]Gap, error) {
	doc, err := ReadDesign(path)
	if err != nil {
		return nil, err
	}
	return doc.Gaps, nil
}

// GapTypes are the gap classes in the order they are reported. R192
var GapTypes = []string{"S", "R", "D", "C", "I", "O", "A", "T"}

// IsGapType reports whether s names one of the gap classes.
//
// The membership test lives with the list so a caller validating a type and a caller
// reporting the set cannot disagree about which classes exist. The gap regexes above
// still spell the same set a third time; they are the remaining copy.
func IsGapType(s string) bool {
	return slices.Contains(GapTypes, s)
}

// CRC: crc-Parser.md | R192
// NextGapNum returns the next free number for one gap type.
//
// Factored out of update's nextGapID so a read-only caller can ask the same question
// without importing a package that writes. The formatting stays with the writer, which
// is the only place an ID string is minted.
func NextGapNum(gaps []Gap, gapType string) int {
	maxNum := 0
	for _, g := range gaps {
		if g.Type != gapType {
			continue
		}
		if num, err := strconv.Atoi(strings.TrimPrefix(g.ID, gapType)); err == nil {
			maxNum = max(maxNum, num)
		}
	}
	return maxNum + 1
}

// CRC: crc-Update.md | R549
// NextTNum is the next free `Tn`: one past the highest `T` number in the gaps or in any
// retired requirement's `(Retired Tn …)` marker. A marker whose gap was never written still
// holds its number, so the gaps alone would hand it out again (ark, ui-engine, 2026-10-07).
func NextTNum(gaps []Gap, reqs []Requirement) int {
	next := NextGapNum(gaps, "T")
	for _, r := range reqs {
		if num, err := strconv.Atoi(strings.TrimPrefix(r.RetiredBy, "T")); err == nil {
			next = max(next, num+1)
		}
	}
	return next
}
