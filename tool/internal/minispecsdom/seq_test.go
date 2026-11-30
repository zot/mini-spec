package minispecsdom

import (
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
