package minispecsdom

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// oldSeqItemRe is the regex parser.ParseSeqDoc reads steps with, copied as an independent
// oracle: the new reader must agree with it on every line it can read.
var oldSeqItemRe = regexp.MustCompile(`^[\s│├└─┌┐┘┤┬┴┼|+\-]*(\d+(?:\.\d+)+\.?|\d+\.)(?:\s|$)`)

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R616, R617, R622
// Every real sequence file round-trips, and its unlettered steps are exactly the old regex's,
// line for line; a lettered step is always a line the old regex could not read.
func TestEveryRealSequenceFileRoundTripsAndReadsAsTheOldReader(t *testing.T) {
	files, lettered, fenced := 0, 0, 0
	for _, rf := range realFiles(t, "seq-*.md") {
		files++
		s := ParseSeq(rf.src)
		if r, _ := s.Render(); r != rf.src {
			t.Errorf("%s: does not render byte for byte", rf.path)
		}
		old := map[int]string{}
		for i, l := range strings.Split(rf.src, "\n") {
			if m := oldSeqItemRe.FindStringSubmatch(l); m != nil {
				old[i+1] = strings.TrimSuffix(m[1], ".")
			}
		}
		got := map[int]string{}
		for _, st := range s.Steps() {
			if st.InFence {
				fenced++
			}
			if strings.ContainsAny(st.ID, "abcdefghijklmnopqrstuvwxyz") {
				lettered++
				if id, ok := old[st.Line()]; ok {
					t.Errorf("%s:%d: lettered %s, but the old reader read %s there", rf.path, st.Line(), st.ID, id)
				}
				continue
			}
			got[st.Line()] = st.ID
		}
		for line, id := range old {
			if got[line] != id {
				t.Errorf("%s:%d: old reader %q, new %q", rf.path, line, id, got[line])
			}
		}
		for line, id := range got {
			if _, ok := old[line]; !ok {
				t.Errorf("%s:%d: new reader %q, old none", rf.path, line, id)
			}
		}
	}
	if files < 25 {
		t.Fatalf("read %d sequence files; this repository alone has 25", files)
	}
	t.Logf("%d files, %d fenced steps, %d lettered", files, fenced, lettered)
}

const seqGrammarFixture = "# Sequence: grammar\n" +
	"\n" +
	"```\n" +
	"1. first\n" +
	"   1.1 child\n" +
	"      1.1.1. grandchild\n" +
	"   2.3.2a inserted\n" +
	"   2.3a.2 beneath an inserted step\n" +
	"2a. a lettered diagram\n" +
	"│  1.4 step\n" +
	"1 prose\n" +
	"1.4: colon\n" +
	"   2.3.2aa doubled\n" +
	"```\n" +
	"\n" +
	"3. a prose step\n" +
	"   3.1. beneath it\n"

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R617, R618
func TestTheStepGrammarReadsWhatItSaysAndNamesWhatItRefuses(t *testing.T) {
	s := ParseSeq(seqGrammarFixture)
	var ids, prose []string
	for _, st := range s.Steps() {
		ids = append(ids, st.ID)
		if !st.InFence {
			prose = append(prose, st.ID)
		}
	}
	want := []string{"1", "1.1", "1.1.1", "2.3.2a", "2.3a.2", "2a", "1.4", "3", "3.1"}
	if !slices.Equal(ids, want) {
		t.Fatalf("steps %v, want %v", ids, want)
	}
	if !slices.Equal(prose, []string{"3", "3.1"}) {
		t.Errorf("steps outside a fence %v, want [3 3.1]", prose)
	}
	var bad []string
	for _, st := range s.Malformed() {
		bad = append(bad, st.ID)
	}
	if !slices.Equal(bad, []string{"2.3.2aa"}) {
		t.Errorf("malformed %v, want [2.3.2aa]", bad)
	}
}

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R619, R620
func TestOrderAndContiguityCountLettersAndALetteredRunStandsAlone(t *testing.T) {
	order := []string{"2.3", "2.3a", "2.3a.1", "2.3b", "2.4"}
	shuffled := []string{"2.4", "2.3a.1", "2.3b", "2.3", "2.3a"}
	slices.SortFunc(shuffled, CompareStepIDs)
	if !slices.Equal(shuffled, order) {
		t.Errorf("sorted %v, want %v", shuffled, order)
	}
	for _, c := range []struct {
		steps []string
		gaps  []string
	}{
		{[]string{"1.", "1.1", "1.3"}, []string{"1.2"}},
		{[]string{"1.", "1.1", "1.1a", "1.1c"}, []string{"1.1b"}},
		{[]string{"1.", "2a.", "3."}, nil},
		{[]string{"1.", "3."}, []string{"2"}},
		{[]string{"1.", "1.1", "1.2a", "1.2b", "1.2b.1"}, nil},
	} {
		src := strings.Join(c.steps, " step\n") + " step\n"
		if got := ParseSeq(src).NumberingGaps(); !slices.Equal(got, c.gaps) {
			t.Errorf("%v: gaps %v, want %v", c.steps, got, c.gaps)
		}
	}
}

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R621
func TestADuplicateIsADuplicateAndALetterIsNotOne(t *testing.T) {
	s := ParseSeq("1. a\n   1.1 b\n   2.3.2 c\n   2.3.2 d\n   2.3.2a e\n")
	if got := s.Duplicates(); !slices.Equal(got, []string{"2.3.2"}) {
		t.Errorf("duplicates %v, want [2.3.2]", got)
	}
	if n := len(s.Steps()); n != 5 {
		t.Errorf("%d steps, want 5: every occurrence stays a step", n)
	}
	if !s.Has("2.3.2a") || s.Has("2.3.2b") {
		t.Errorf("Has(2.3.2a) = %v, Has(2.3.2b) = %v", s.Has("2.3.2a"), s.Has("2.3.2b"))
	}
	if got := ParseSeq("1. a\n   1.1 b\n   2.3.2 c\n   2.3.2a e\n").Duplicates(); len(got) != 0 {
		t.Errorf("a step and its lettered sibling: duplicates %v, want none", got)
	}
}

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R622
func TestAStepsSpanIsItsIDsOwnBytes(t *testing.T) {
	s := ParseSeq(seqGrammarFixture)
	for _, st := range s.Steps() {
		a, b := st.Span()
		if got := seqGrammarFixture[a:b]; got != st.ID {
			t.Errorf("line %d: span reads %q, want %q", st.Line(), got, st.ID)
		}
	}
}

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R626
// A step is within another by segment: 2.3 holds itself, 2.3.3 and 2.3.2a.1, never 2.30 or
// 2.3a; a malformed ID is within nothing.
func TestStepWithinGoesBySegment(t *testing.T) {
	for _, c := range []struct {
		id, root string
		want     bool
	}{
		{"2.3", "2.3", true}, {"2.3.3", "2.3", true}, {"2.3.2a.1", "2.3", true}, {"2.3.2a.1", "2.3.2a", true},
		{"2.30", "2.3", false}, {"2.3a", "2.3", false}, {"2.3a.1", "2.3a", true}, {"2", "2.3", false},
		{"2.3.2aa", "2.3", false}, {"2a.1", "2", false},
	} {
		if got := StepWithin(c.id, c.root); got != c.want {
			t.Errorf("StepWithin(%q, %q) = %v, want %v", c.id, c.root, got, c.want)
		}
	}
}

func mustMap(t *testing.T, text string) []StepRename {
	t.Helper()
	m, err := ParseStepMap(text)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R630
// A map root carries its subtree, by segment, and a malformed map is refused.
func TestAMapRootCarriesItsSubtreeBySegment(t *testing.T) {
	roots := mustMap(t, "2.3.3=2.3.4,2.3.2a=2.3.3")
	if len(roots) != 2 || roots[1] != (StepRename{"2.3.2a", "2.3.3"}) {
		t.Fatalf("ParseStepMap = %v", roots)
	}
	for id, want := range map[string]string{
		"2.3.3": "2.3.4", "2.3.3.1": "2.3.4.1", "2.3.3a": "2.3.3a", "2.3.2a.1": "2.3.3.1", "2.30": "2.30", "2.3.2": "2.3.2",
	} {
		if got, _ := MapStepID(id, roots); got != want {
			t.Errorf("MapStepID(%q) = %q, want %q", id, got, want)
		}
	}
	for _, bad := range []string{"2.3.3", "2.3.3=", "=2.3.4", "2.3.3=2.3.4,"} {
		if _, err := ParseStepMap(bad); err == nil {
			t.Errorf("ParseStepMap(%q) accepted", bad)
		}
	}
}

const movesFixture = "2.3.1 a\n2.3.2 b\n2.3.2a c\n2.3.3 d\n2.3.3.1 e\n2.3.4 f\n"

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R631
// The map is checked against the file before anything moves, each refusal naming its entry.
func TestTheMapIsCheckedAgainstTheFileBeforeAnythingMoves(t *testing.T) {
	s := ParseSeq(movesFixture)
	moves, err := s.Moves(mustMap(t, "2.3.3=2.3.4,2.3.4=2.3.5"))
	want := []StepRename{{"2.3.3", "2.3.4"}, {"2.3.3.1", "2.3.4.1"}, {"2.3.4", "2.3.5"}}
	if err != nil || !slices.Equal(moves, want) {
		t.Fatalf("Moves = %v, %v; want %v", moves, err, want)
	}
	for m, says := range map[string]string{
		"2.3.9=2.3.10":            "no step in the file is within 2.3.9",
		"2.3=2.4,2.3.3=2.3.5":     "2.3.3 is within 2.3",
		"2.3.3=2.3.4a.1":          "not nesting",
		"2.3.3=2.3.3aa":           "not a step ID",
		"2.3.2=2.3.5,2.3.3=2.3.5": "both onto 2.3.5",
		"2.3.3=2.3.4":             "2.3.3 onto 2.3.4, a step that is not moving",
	} {
		if _, err := s.Moves(mustMap(t, m)); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("Moves(%s) = %v, want a refusal saying %q", m, err, says)
		}
	}
}

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R632
// Opening a gap moves the later siblings, by number or by letter.
func TestOpeningAGapMovesTheLaterSiblings(t *testing.T) {
	s := ParseSeq("2.3.2 a\n2.3.3 b\n2.3.3a c\n2.3.3a.1 d\n2.3.4 e\n2.4 f\n")
	for step, want := range map[string][]StepRename{
		"2.3.3":  {{"2.3.3", "2.3.4"}, {"2.3.3a", "2.3.4a"}, {"2.3.4", "2.3.5"}},
		"2.3.3a": {{"2.3.3a", "2.3.3b"}},
	} {
		got, err := s.OpenMap(step)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("OpenMap(%s) = %v, %v; want %v", step, got, err, want)
		}
		if _, err := s.Moves(got); err != nil {
			t.Errorf("OpenMap(%s) does not pass Moves: %v", step, err)
		}
	}
	if _, err := s.OpenMap("2.3.9"); err == nil {
		t.Error("OpenMap(2.3.9) accepted a step the file lacks")
	}
	if _, err := ParseSeq("1.1z x\n").OpenMap("1.1z"); err == nil || !strings.Contains(err.Error(), "past z") {
		t.Errorf("OpenMap(1.1z) = %v, want a refusal past z", err)
	}
}

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R633
// A splice trades padding by the width rules and nothing else moves.
func TestASpliceTradesPaddingByTheWidthRules(t *testing.T) {
	src := "# T\n\n```\n│  2.9   text\n│  2.9 text\n```\n\n  2.9. text\n   2.9.  text\n"
	want := "# T\n\n```\n│  2.10  text\n│ 2.10 text\n```\n\n  2.10. text\n   2.10. text\n"
	s := ParseSeq(src)
	changes, err := s.Renumber(mustMap(t, "2.9=2.10"))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Render(); got != want {
		t.Errorf("render:\n%s\nwant:\n%s", got, want)
	}
	absorbed := []bool{true, true, false, true}
	fenced := []bool{true, true, false, false}
	if len(changes) != 4 {
		t.Fatalf("changes = %+v", changes)
	}
	for i, c := range changes {
		if c.Absorbed != absorbed[i] || c.InFence != fenced[i] {
			t.Errorf("change %d = %+v, want absorbed %v in fence %v", i, c, absorbed[i], fenced[i])
		}
	}
	s = ParseSeq("2.10   text\n2.10\n")
	if _, err := s.Renumber(mustMap(t, "2.10=2.9")); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Render(); got != "2.9    text\n2.9\n" {
		t.Errorf("narrowed render = %q", got)
	}
}

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R633, R634
// Every real sequence file renumbers and reads itself back; reversed, it is as it was but for
// the width trades that cannot be undone.
func TestEveryRealSequenceFileRenumbersAndReadsItselfBack(t *testing.T) {
	files := 0
	for _, rf := range realFiles(t, "seq-*.md") {
		s := ParseSeq(rf.src)
		steps := s.Steps()
		if len(steps) == 0 {
			continue
		}
		segs, _ := parseStepID(steps[0].ID)
		roots, err := s.OpenMap(stepIDText(segs[:1]))
		if err != nil {
			t.Errorf("%s: %v", rf.path, err)
			continue
		}
		forward, err := s.Renumber(roots)
		if err != nil {
			t.Errorf("%s: %v", rf.path, err)
			continue
		}
		var back []StepRename
		for _, r := range roots {
			back = append(back, StepRename{From: r.To, To: r.From})
		}
		if _, err := s.Renumber(back); err != nil {
			t.Errorf("%s reversed: %v", rf.path, err)
			continue
		}
		out, _ := s.Render()
		traded := map[int]bool{}
		for _, c := range forward {
			traded[c.Line] = !c.Absorbed || c.InFence
		}
		oldLines, newLines := strings.Split(rf.src, "\n"), strings.Split(out, "\n")
		for i := range oldLines {
			if oldLines[i] != newLines[i] && !traded[i+1] {
				t.Errorf("%s:%d not restored: %q became %q", rf.path, i+1, oldLines[i], newLines[i])
			}
		}
		files++
	}
	t.Logf("%d real sequence files renumbered and reversed", files)
}

// CRC: crc-SeqSdom.md | Test: test-SeqSdom.md | R667
// A bare top-level step is named, and drawing that opens with a number is not.
func TestABareTopLevelStepIsNamedAndDrawingIsNot(t *testing.T) {
	src := "# S\n\n```\n3 |--POST /search/related----->|\n4\n|--POST--->|\n| 200 OK [{...}] |\n│ 1 rotated label\n250  // a comment\n```\n\n3 people came\n"
	s := ParseSeq(src)
	var got []string
	for _, st := range s.BareSteps() {
		got = append(got, fmt.Sprintf("%s@%d", st.ID, st.Line()))
	}
	if want := []string{"3@4", "4@5"}; !slices.Equal(got, want) {
		t.Errorf("bare steps %v, want %v", got, want)
	}
	if len(s.Steps()) > 0 {
		t.Errorf("a bare integer read as a step: %v", s.Steps())
	}
}
