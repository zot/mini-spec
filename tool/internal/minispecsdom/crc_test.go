package minispecsdom

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zot/simple-dom/sdom"
)

// CRC: crc-CRCSdom.md | Test: test-CRCSdom.md | R605, R606, R608, R612
// Every real card round-trips, has a name and the three sections every counted card carries,
// finds Sequences exactly where a line `## Sequences` sits, and reads whole.
func TestEveryRealCardRoundTripsAndReadsWhole(t *testing.T) {
	cards := 0
	for _, rc := range realCards(t) {
		f, src := rc.path, rc.src
		c := ParseCRC(src)
		cards++
		if r, _ := c.Render(); r != src {
			t.Errorf("%s: does not render byte for byte", f)
		}
		if c.Name() == "" {
			t.Errorf("%s: no name", f)
		}
		for _, k := range []CRCKind{CRCKnows, CRCDoes, CRCCollaborators} {
			if c.Section(k) == nil {
				t.Errorf("%s: no section of kind %d", f, k)
			}
		}
		want := strings.Contains("\n"+src, "\n## Sequences\n")
		if got := c.Section(CRCSequences) != nil; got != want {
			t.Errorf("%s: a Sequences section %v, the text says %v", f, got, want)
		}
		if d := c.Section(CRCDoes); d != nil && len(d.Items) == 0 {
			t.Errorf("%s: Does has no items", f)
		}
		// The base's own reports — ark's bare `*`, counted as never closed — are the card's
		// content; what this reader adds beyond them must be nothing.
		if extra := len(c.Unread()) - len(unbalanced(c.ctx)); extra != 0 {
			t.Errorf("%s: %d unread beyond the base's: %v", f, extra, c.Unread())
		}
	}
	if cards < 36 {
		t.Fatalf("read %d cards; this repository alone has 36", cards)
	}
}

// realCard is one card file of the real corpus, as read.
type realCard struct{ path, src string }

// realCards is every crc-*.md in this repository's design/, and ark's when it exists.
func realCards(t *testing.T) []realCard {
	t.Helper()
	return realFiles(t, "crc-*.md")
}

// realFiles is every design file matching glob in this repository's design/, and ark's when it
// exists.
func realFiles(t *testing.T, glob string) []realCard {
	t.Helper()
	dirs := []string{filepath.Join("..", "..", "design")}
	if home, err := os.UserHomeDir(); err == nil {
		if ark := filepath.Join(home, "work", "ark", "design"); dirExists(ark) {
			dirs = append(dirs, ark)
		}
	}
	var out []realCard
	for _, dir := range dirs {
		files, _ := filepath.Glob(filepath.Join(dir, glob))
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, realCard{f, string(b)})
		}
	}
	return out
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

const crcFixture = "# Widget\n" +
	"**Requirements:** R5-7, R9, see crc-X.md\n" +
	"\n" +
	"Intro prose.\n" +
	"- stray bullet\n" +
	"\n" +
	"## Knows\n" +
	"- name: the widget's\n" +
	"  name, folded\n" +
	"- size: an int\n" +
	"\n" +
	"## Does\n" +
	"- run: does it\n" +
	"\n" +
	"```\n" +
	"## Knows\n" +
	"- not an item\n" +
	"```\n" +
	"\n" +
	"## Collaborators\n" +
	"- Store: holds it\n" +
	"\n" +
	"**Requirements:** R1\n" +
	"\n" +
	"## Sequences\n" +
	"- seq-a.md\n" +
	"- seq-b.md: why\n" +
	"\n" +
	"## Constraints\n" +
	"- a rule\n" +
	"### Detail\n" +
	"- inside detail\n"

// CRC: crc-CRCSdom.md | Test: test-CRCSdom.md | R606, R607, R608, R609, R610, R612
func TestACardsPartsReadAsWritten(t *testing.T) {
	c := ParseCRC(crcFixture)
	if c.Name() != "Widget" {
		t.Errorf("name %q", c.Name())
	}
	f := c.Requirements()
	if !slices.Equal(f.Refs, []int{5, 6, 7, 9}) || !slices.Equal(f.Others, []string{"see crc-X.md"}) || f.Line() != 2 {
		t.Errorf("field refs %v others %v line %d", f.Refs, f.Others, f.Line())
	}
	var titles []string
	for _, s := range c.Sections() {
		titles = append(titles, s.Title)
	}
	if !slices.Equal(titles, []string{"Knows", "Does", "Collaborators", "Sequences", "Constraints"}) {
		t.Errorf("sections %v; a fenced heading is not one", titles)
	}
	if k := c.Section(CRCKnows); k == nil || len(k.Items) != 2 || k.Items[0].Text != "name: the widget's name, folded" {
		t.Errorf("Knows %+v", k)
	}
	if d := c.Section(CRCDoes); d == nil || len(d.Items) != 1 {
		t.Errorf("Does %+v; a fenced bullet is not an item", d)
	}
	if got := c.Sequences(); !slices.Equal(got, []string{"seq-a.md", "seq-b.md"}) {
		t.Errorf("sequences %v", got)
	}
	if o := c.Section(CRCOther); o == nil || o.Title != "Constraints" || len(o.Items) != 2 {
		t.Errorf("Constraints %+v; a ### stays inside its section", o)
	}
	var lines []int
	for _, u := range c.Unread() {
		lines = append(lines, u.Line)
	}
	if !slices.Equal(lines, []int{23}) {
		t.Errorf("unread lines %v, want the second field alone; the early bullet is preamble: %v", lines, c.Unread())
	}
}

// CRC: crc-CRCSdom.md | Test: test-CRCSdom.md | R611
// Every order of reading the four views gives the same answers and leaves the render unchanged.
func TestTheViewsAreOrderFree(t *testing.T) {
	type answers struct {
		name     string
		field    CRCField
		sections []*CRCSection
		unread   []Unread
	}
	read := func(order []int) answers {
		c := ParseCRC(crcFixture)
		var a answers
		for _, v := range order {
			switch v {
			case 0:
				a.name = c.Name()
			case 1:
				a.field = c.Requirements()
			case 2:
				a.sections = c.Sections()
			case 3:
				a.unread = c.Unread()
			}
		}
		if r, _ := c.Render(); r != crcFixture {
			t.Errorf("order %v changed the render", order)
		}
		return a
	}
	want := read([]int{0, 1, 2, 3})
	if len(want.sections) == 0 {
		t.Fatal("the fixture must have sections for the order to matter")
	}
	for _, order := range permutations([]int{0, 1, 2, 3}) {
		if got := read(order); !reflect.DeepEqual(got, want) {
			t.Errorf("order %v: %+v, want %+v", order, got, want)
		}
	}
}

func permutations(xs []int) [][]int {
	if len(xs) <= 1 {
		return [][]int{slices.Clone(xs)}
	}
	var out [][]int
	for i := range xs {
		rest := append(slices.Clone(xs[:i]), xs[i+1:]...)
		for _, p := range permutations(rest) {
			out = append(out, append([]int{xs[i]}, p...))
		}
	}
	return out
}

// CRC: crc-CRCSdom.md | Test: test-CRCSdom.md | R610
// Sequences reads each bullet's own line, so a continuation naming another file changes nothing
// the regex reader reported.
func TestSequencesReadsTheBulletsOwnLine(t *testing.T) {
	c := ParseCRC("# W\n**Requirements:** R1\n\n## Sequences\n- seq-c.md\n  see also seq-d.md\n")
	if got := c.Sequences(); !slices.Equal(got, []string{"seq-c.md"}) {
		t.Errorf("sequences %q, want [seq-c.md]", got)
	}
	if s := c.Section(CRCSequences); s == nil || s.Items[0].Text != "seq-c.md see also seq-d.md" {
		t.Errorf("the folded text must still carry both lines: %+v", s)
	}
}

// CRC: crc-CRCSdom.md | Test: test-CRCSdom.md | R614
// A fenced example of a field is content: the add writes the card's own field beneath its
// name, and the remove gives back the card as it was.
func TestAFencedExampleOfAFieldIsNeverTheFieldWritten(t *testing.T) {
	src := "# Store\n\nA store.\n\n## Knows\n- items\n\n```markdown\n# Example\n**Requirements:** R1\n```\n"
	c := ParseCRC(src)
	if err := c.AddRef(5); err != nil {
		t.Fatal(err)
	}
	got, _ := c.Render()
	want := strings.Replace(src, "# Store\n", "# Store\n**Requirements:** R5\n", 1)
	if got != want {
		t.Fatalf("after add:\n%s\nwant:\n%s", got, want)
	}
	if err := c.RemoveRef(5); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.Render(); got != src {
		t.Fatalf("after remove:\n%s\nwant the card as it was:\n%s", got, src)
	}
}

// CRC: crc-CRCSdom.md | Test: test-CRCSdom.md | R614
// On every real card, adding a ref past the highest equals the same edit made directly on the
// text: the field line, found by a line scan of its own, replaced by its canonical text.
func TestARefWrittenOnEveryRealCardCommutesWithTheTextEdit(t *testing.T) {
	written := 0
	for _, rc := range realCards(t) {
		c := ParseCRC(rc.src)
		f := c.Requirements()
		if f.Line() == 0 {
			continue
		}
		written++
		n := slices.Max(append([]int{0}, f.Refs...)) + 1
		if err := c.AddRef(n); err != nil {
			t.Fatalf("%s: %v", rc.path, err)
		}
		got, _ := c.Render()
		lines := strings.SplitAfter(rc.src, "\n")
		i := f.Line() - 1
		nl := ""
		if strings.HasSuffix(lines[i], "\n") {
			nl = "\n"
		}
		fields := append([]string{sdom.RequirementText(append(slices.Clone(f.Refs), n))}, f.Others...)
		lines[i] = "**Requirements:** " + strings.Join(fields, ", ") + nl
		if want := strings.Join(lines, ""); got != want {
			t.Errorf("%s: the add differs from the text edit at line %d: got %q", rc.path, f.Line(), strings.SplitAfter(got, "\n")[i])
		}
		if !slices.Contains(c.Requirements().Refs, n) {
			t.Errorf("%s: R%d does not read back", rc.path, n)
		}
	}
	if written < 36 {
		t.Fatalf("wrote %d cards; this repository alone has 36 with a field", written)
	}
}

// CRC: crc-CRCSdom.md | Test: test-CRCSdom.md | R615
// A field text the reader would read as something else is refused by a panic naming the card.
func TestAWriteTheReaderCannotReadBackPanics(t *testing.T) {
	c := ParseCRC(crcFixture)
	defer func() {
		r := recover()
		rb, ok := r.(*ReadBackError)
		if !ok {
			t.Fatalf("want a ReadBackError, got %v", r)
		}
		if rb.Key != "Widget" || rb.Want != "**Requirements:** R1\n**Requirements:** R2" || rb.Got != "**Requirements:** R1" {
			t.Fatalf("read-back names %q, want %q, got %q", rb.Key, rb.Want, rb.Got)
		}
	}()
	_ = c.setField("R1\n**Requirements:** R2")
	t.Fatal("setField returned; want a panic")
}
