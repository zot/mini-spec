package minispecsdom

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// realUIFiles is every UI file under ~/work, one and two levels down.
func realUIFiles(t *testing.T) []realCard {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var out []realCard
	for _, pat := range []string{"work/*/design/ui-*.md", "work/*/*/design/ui-*.md", "work/*/design/manifest-ui*.md", "work/*/*/design/manifest-ui*.md"} {
		files, _ := filepath.Glob(filepath.Join(home, pat))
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

// CRC: crc-UISdom.md | Test: test-UISdom.md | R653, R655
// Every real UI file round-trips and reports nothing: no prose `1.` list is read as a step.
func TestEveryRealUIFileRoundTripsAndReportsNothing(t *testing.T) {
	files := realUIFiles(t)
	steps := 0
	for _, rf := range files {
		u := ParseUI(rf.src)
		if out, _ := u.Render(); out != rf.src {
			t.Errorf("%s does not round-trip", rf.path)
		}
		if len(u.Duplicates()) > 0 || len(u.NumberingGaps()) > 0 || len(u.Malformed()) > 0 || len(u.Unheaded()) > 0 || len(u.Dangling()) > 0 {
			t.Errorf("%s: duplicates %v, gaps %v, malformed %v, unheaded %v, dangling %v", rf.path,
				u.Duplicates(), u.NumberingGaps(), u.Malformed(), u.Unheaded(), u.Dangling())
		}
		for _, st := range u.Steps() {
			if st.InFence {
				t.Errorf("%s:%d: a fenced step %s", rf.path, st.Line(), st.ID)
			}
		}
		steps += len(u.Steps())
	}
	t.Logf("%d real UI files, %d steps", len(files), steps)
}

const uiFixture = "# UI: the register\n\n### 1. The register\n\n```\n┌──────────────┐\n│ 1.2 total    │ ← 1.2\n│ [Ring]       │ ← 1.9\n└──────────────┘\n```\n\n1.1 the drawer opens on Ring\n1.2 the total, in brass\n- 1.3 the tape hangs from it\n1.5 the bell\n\n### Notes\n\n1. an ordinary list\n2. stays prose\n\n### 2. The Ledger\n\n2.1 its pages\n\n3.1 an element under no numbered heading\n"

func stepIDsOf(steps []Step) []string {
	var out []string
	for _, st := range steps {
		out = append(out, st.ID)
	}
	return out
}

// CRC: crc-UISdom.md | Test: test-UISdom.md | R654, R655, R656
// Layouts come from their headings, elements from the prose; labels and ordinary lists are not steps.
func TestLayoutsElementsLabelsAndCalloutsReadAsTheFormatSays(t *testing.T) {
	u := ParseUI(uiFixture)
	if got, want := stepIDsOf(u.Steps()), []string{"1", "1.1", "1.2", "1.3", "1.5", "2", "2.1", "3.1"}; !slices.Equal(got, want) {
		t.Errorf("steps %v, want %v", got, want)
	}
	if d := u.Duplicates(); len(d) > 0 {
		t.Errorf("duplicates %v", d)
	}
	if g := u.NumberingGaps(); !slices.Equal(g, []string{"1.4"}) {
		t.Errorf("gaps %v, want [1.4]", g)
	}
	if got := stepIDsOf(u.Unheaded()); !slices.Equal(got, []string{"3.1"}) {
		t.Errorf("unheaded %v, want [3.1]", got)
	}
	if _, err := u.Renumber(mustMap(t, "1.5=1.4")); err != nil {
		t.Fatal(err)
	}
	if got := stepIDsOf(u.Steps()); !slices.Contains(got, "1.4") || slices.Contains(got, "1.5") {
		t.Errorf("after renumber %v", got)
	}
}

// CRC: crc-UISdom.md | Test: test-UISdom.md | R657
// A callout naming no step is dangling.
func TestACalloutNamingNoStepIsDangling(t *testing.T) {
	u := ParseUI(uiFixture)
	var got []string
	for _, c := range u.Callouts() {
		got = append(got, fmt.Sprintf("%s@%d", c.ID, c.Line()))
	}
	if want := []string{"1.2@7", "1.9@8"}; !slices.Equal(got, want) {
		t.Errorf("callouts %v, want %v", got, want)
	}
	var dangling []string
	for _, c := range u.Dangling() {
		dangling = append(dangling, c.ID)
	}
	if !slices.Equal(dangling, []string{"1.9"}) {
		t.Errorf("dangling %v, want [1.9]", dangling)
	}
}

const calloutListFixture = "# UI: chips\n\n### 2. Chip Bar\n\n```\n[+ save] | [a x] [...]      ← 2.1, 2.2, 2.3, 2.4\n```\n\n2.1 save\n2.2 load\n2.3 remove\n2.4 overflow\n"

// CRC: crc-UISdom.md | Test: test-UISdom.md | R669
// A callout list is read whole: every ID is a callout with its own span, and each is checked.
func TestACalloutListIsReadWhole(t *testing.T) {
	u := ParseUI(calloutListFixture)
	var got []string
	for _, c := range u.Callouts() {
		start, end := c.Span()
		got = append(got, c.ID)
		if calloutListFixture[start:end] != c.ID {
			t.Errorf("callout %s spans %q", c.ID, calloutListFixture[start:end])
		}
	}
	if want := []string{"2.1", "2.2", "2.3", "2.4"}; !slices.Equal(got, want) {
		t.Errorf("callouts %v, want %v", got, want)
	}
	var dangling []string
	for _, c := range ParseUI(strings.Replace(calloutListFixture, "2.3, 2.4", "2.3, 2.9", 1)).Dangling() {
		dangling = append(dangling, c.ID)
	}
	if !slices.Equal(dangling, []string{"2.9"}) {
		t.Errorf("dangling %v, want [2.9]", dangling)
	}
}
