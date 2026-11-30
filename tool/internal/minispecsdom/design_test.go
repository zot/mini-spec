package minispecsdom

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// oldInlineArtifactRe is the line scanner's entry regex, copied as an independent oracle.
var oldInlineArtifactRe = regexp.MustCompile(`^- \[([ x])\] ([^\s→]+\.md)(?:\s*→\s*(.+))?$`)

// CRC: crc-DesignSdom.md | Test: test-DesignSdom.md | R641, R643, R644
// Every real design.md round-trips; its entries are the old regex's lines, and each entry's
// checkbox is its line's mark, arrow or no arrow.
func TestEveryRealDesignMdRoundTripsAndReadsAsWritten(t *testing.T) {
	for _, rf := range realFiles(t, "design.md") {
		d := ParseDesign(rf.src)
		if out, _ := d.Render(); out != rf.src {
			t.Errorf("%s does not round-trip", rf.path)
		}
		lines := strings.Split(rf.src, "\n")
		var want []string
		inSection := false
		for i, l := range lines {
			if strings.HasPrefix(l, "## ") {
				inSection = l == "## Artifacts"
				continue
			}
			if m := oldInlineArtifactRe.FindStringSubmatch(l); inSection && m != nil {
				var codes []string
				for _, cf := range strings.Split(m[3], ",") {
					if cf = strings.Trim(strings.TrimSpace(cf), "`"); cf != "" {
						codes = append(codes, cf)
					}
				}
				want = append(want, fmt.Sprintf("%d %s %v %v", i+1, m[2], m[1] == "x", codes))
			}
		}
		var got []string
		arrowless := 0
		for _, e := range d.Artifacts().Entries() {
			got = append(got, fmt.Sprintf("%d %s %v %v", e.Line(), e.File, e.Checked, e.CodeFiles))
			if len(e.CodeFiles) == 0 {
				arrowless++
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %d entries, want %d; first difference at %v", rf.path, len(got), len(want), firstDiff(got, want))
		}
		if u := slices.Concat(d.Artifacts().Unread(), d.Documentation().Unread()); len(u) > 0 {
			t.Errorf("%s: manifest unread %v", rf.path, u)
		}
		t.Logf("%s: %d entries, %d without an arrow", rf.path, len(got), arrowless)
	}
}

func firstDiff(a, b []string) string {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return a[i] + " vs " + b[i]
		}
	}
	return "the shorter list's end"
}

const manifestFixture = "# Design\n\n## Artifacts\n\n- [x] crc-A.md → `a.go`, `b.go`\n\n### Sequences\n- [ ] seq-a.md → c.go , d.go\n- [x] seq-b.md\n\n```\n- [x] fake.md → x.go\n```\n- crc-Old.md\n  - [x] old.go\nsome prose\n\n## Documentation\n\n- [x] docs/a.md\n"

// CRC: crc-DesignSdom.md | Test: test-DesignSdom.md | R643, R645
// The manifest grammar reads entries and groups, skips a fence, and names what it cannot read.
func TestTheManifestGrammarReadsEntriesGroupsAndUnread(t *testing.T) {
	d := ParseDesign(manifestFixture)
	var got []string
	for _, e := range d.Artifacts().Entries() {
		got = append(got, fmt.Sprintf("%s %v %v %q", e.File, e.Checked, e.CodeFiles, e.Group))
	}
	want := []string{`crc-A.md true [a.go b.go] ""`, `seq-a.md false [c.go d.go] "Sequences"`, `seq-b.md true [] "Sequences"`}
	if !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
	var unread []string
	for _, u := range d.Artifacts().Unread() {
		unread = append(unread, fmt.Sprintf("%d %s", u.Line, u.Text))
	}
	if want := []string{"14 - crc-Old.md", "15   - [x] old.go", "16 some prose"}; !slices.Equal(unread, want) {
		t.Errorf("unread %q, want %q", unread, want)
	}
	docs := d.Documentation().Entries()
	if len(docs) != 1 || docs[0].File != "docs/a.md" || !docs[0].Checked || docs[0].CodeFiles != nil {
		t.Errorf("documentation %+v", docs)
	}
}

const viewsFixture = "# Design\n\n## Gaps\n\n- [ ] O1: one\n- stray gap line\n\n## Artifacts\n\n- [x] crc-A.md → a.go\nstray artifact line\n\n## Documentation\n\n- [ ] docs/a.md\nstray doc line\n"

// snapshot is everything the views say, in a fixed order, after they were asked in any order.
func snapshot(d *Design) string {
	out, _ := d.Render()
	var b strings.Builder
	b.WriteString(out)
	for _, g := range d.Gaps().Items() {
		fmt.Fprintf(&b, "|gap %s %d", g.ID, g.Line())
	}
	for _, m := range []*Manifest{d.Artifacts(), d.Documentation()} {
		for _, e := range m.Entries() {
			fmt.Fprintf(&b, "|entry %s %d", e.File, e.Line())
		}
	}
	return b.String()
}

// CRC: crc-DesignSdom.md | Test: test-DesignSdom.md | R642, R645
// The views agree in every order and subset, and Unread gathers all of them whichever came first.
func TestTheViewsAgreeInEveryOrderAndSubset(t *testing.T) {
	views := map[string]func(*Design){
		"gaps":          func(d *Design) { d.Gaps() },
		"artifacts":     func(d *Design) { d.Artifacts() },
		"documentation": func(d *Design) { d.Documentation() },
	}
	orders := [][]string{
		{"gaps", "artifacts", "documentation"}, {"gaps", "documentation", "artifacts"},
		{"artifacts", "gaps", "documentation"}, {"artifacts", "documentation", "gaps"},
		{"documentation", "gaps", "artifacts"}, {"documentation", "artifacts", "gaps"},
		{"gaps"}, {"artifacts"}, {"documentation"}, {},
	}
	var wantUnread, wantSnap string
	for i, order := range orders {
		d := ParseDesign(viewsFixture)
		for _, v := range order {
			views[v](d)
		}
		unread := fmt.Sprint(d.Unread())
		snap := snapshot(d)
		if i == 0 {
			wantUnread, wantSnap = unread, snap
			for _, s := range []string{"stray gap line", "stray artifact line", "stray doc line"} {
				if !strings.Contains(unread, s) {
					t.Errorf("Unread %s lacks %q", unread, s)
				}
			}
			continue
		}
		if unread != wantUnread {
			t.Errorf("order %v: Unread %s, want %s", order, unread, wantUnread)
		}
		if snap != wantSnap {
			t.Errorf("order %v: the views disagree", order)
		}
	}
}

// CRC: crc-DesignSdom.md | Test: test-DesignSdom.md | R642, R646
// A write through the Gaps view is one every view reads, and ParseGaps is that view.
func TestAWriteThroughTheGapsViewIsOneEveryViewReads(t *testing.T) {
	src := "# Design\n\n## Gaps\n\n- [ ] O1: one\n\n## Artifacts\n\n- [x] crc-A.md → a.go\n- [ ] seq-a.md\n"
	d := ParseDesign(src)
	var before []int
	for _, e := range d.Artifacts().Entries() {
		before = append(before, e.Line())
	}
	if err := d.Gaps().Add("O9", "nine"); err != nil {
		t.Fatal(err)
	}
	for i, e := range d.Artifacts().Entries() {
		if e.Line() != before[i]+1 {
			t.Errorf("%s at line %d after the write, want %d", e.File, e.Line(), before[i]+1)
		}
	}
	if out, _ := d.Render(); !strings.Contains(out, "- [ ] O9: nine\n") {
		t.Errorf("render lacks the new gap:\n%s", out)
	}
	if a, b := gapIDs(ParseGaps(src)), gapIDs(ParseDesign(src).Gaps()); a != b || a == "" {
		t.Errorf("ParseGaps %s, ParseDesign().Gaps() %s", a, b)
	}
}

// CRC: crc-DesignSdom.md | Test: test-DesignSdom.md | R652
// Setting a mark changes the one byte between the entry's brackets and reads itself back; a
// fenced look-alike is never the one changed.
func TestSettingAMarkChangesOneByteAndReadsItselfBack(t *testing.T) {
	src := "# D\n\n## Intent\n\n```\n- [ ] crc-A.md → a.go\n```\n\n## Artifacts\n\n- [ ] crc-A.md → a.go\n- [x] seq-a.md\n\n## Documentation\n\n- [ ] docs/a.md\n"
	for _, file := range []string{"crc-A.md", "docs/a.md"} {
		d := ParseDesign(src)
		changed, err := d.SetMark(file, true)
		out, _ := d.Render()
		if err != nil || !changed || len(out) != len(src) {
			t.Fatalf("SetMark(%s) = %v, %v", file, changed, err)
		}
		var diffs []int
		for i := range src {
			if src[i] != out[i] {
				diffs = append(diffs, i)
			}
		}
		at := strings.LastIndex(src, "- [ ] "+file) + 3
		if len(diffs) != 1 || diffs[0] != at || out[at] != 'x' {
			t.Errorf("SetMark(%s) changed bytes %v, want only %d", file, diffs, at)
		}
	}
	d := ParseDesign(src)
	if changed, err := d.SetMark("seq-a.md", true); err != nil || changed {
		t.Errorf("an already-checked mark: %v, %v", changed, err)
	}
	if out, _ := d.Render(); out != src {
		t.Error("an unchanged mark changed the document")
	}
	if _, err := d.SetMark("nothing.md", true); !errors.Is(err, ErrNoManifestEntry) {
		t.Errorf("nothing.md: %v", err)
	}
	twice := ParseDesign("# D\n\n## Artifacts\n\n- [ ] crc-B.md\n- [ ] crc-B.md → b.go\n")
	if _, err := twice.SetMark("crc-B.md", true); !errors.Is(err, ErrAmbiguousManifestEntry) {
		t.Errorf("crc-B.md twice: %v", err)
	}
}
