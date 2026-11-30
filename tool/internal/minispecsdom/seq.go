package minispecsdom

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// CRC: crc-SeqSdom.md | R617, R618
var (
	// seqLeadRe is what may precede a step ID: whitespace and the lane and tree characters.
	seqLeadRe = regexp.MustCompile(`^[\s│├└─┌┐┘┤┬┴┼|+\-]*`)
	// seqTokenRe is a step ID read loosely — any letters on a segment — and the optional
	// trailing dot, followed by whitespace or the line's end; parseStepID then decides.
	seqTokenRe = regexp.MustCompile(`^(\d+[a-z]*(?:\.\d+[a-z]*)*)(\.?)(?:\s|$)`)
)

// CRC: crc-SeqSdom.md | R616
//
// Seq is the sequence diagram schema: it embeds the markdown base and owns one sequence
// file's document. Its steps are a view derived from the one base render when first asked for.
type Seq struct {
	markdownDoc
	src string

	steps     *[]Step
	malformed []Step
}

// CRC: crc-SeqSdom.md | R622
type Step struct {
	ID      string // as written, without a trailing dot
	InFence bool   // in a fenced diagram, not a prose step list

	line       int
	start, end int // the ID's bytes at parse time
}

// CRC: crc-SeqSdom.md | R622
func (st Step) Line() int { return st.line }

// CRC: crc-SeqSdom.md | R622
func (st Step) Span() (start, end int) { return st.start, st.end }

// stepSeg is one segment of a step ID: its number, and its letter or 0.
type stepSeg struct {
	n      int
	letter byte
}

// CRC: crc-SeqSdom.md | R616
func ParseSeq(src string) *Seq {
	s := &Seq{src: src}
	s.parseBase(src)
	return s
}

// CRC: crc-SeqSdom.md | R617, R622
func (s *Seq) Steps() []Step {
	s.scan()
	return *s.steps
}

// CRC: crc-SeqSdom.md | R618
func (s *Seq) Malformed() []Step {
	s.scan()
	return s.malformed
}

// CRC: crc-SeqSdom.md | R617, R618, R622
//
// scan reads every line of the render once, fenced or not: a line whose first content after
// the lane and tree characters is a step ID is a step; one whose ID has a doubled letter is
// malformed and kept apart.
func (s *Seq) scan() {
	if s.steps != nil {
		return
	}
	steps := []Step{}
	off := 0
	for _, l := range strings.SplitAfter(s.src, "\n") {
		text := strings.TrimRight(l, "\n")
		lead := len(seqLeadRe.FindString(text))
		if m := seqTokenRe.FindStringSubmatchIndex(text[lead:]); m != nil {
			id := text[lead+m[2] : lead+m[3]]
			dotted := m[5] > m[4]
			segs, ok := parseStepID(id)
			isStep := ok && (len(segs) > 1 || dotted)
			isMalformed := !ok && (strings.Contains(id, ".") || dotted)
			if isStep || isMalformed {
				start := off + lead + m[2]
				st := Step{ID: id, InFence: s.inCode(start), line: s.doc.Line(start), start: start, end: start + len(id)}
				if isStep {
					steps = append(steps, st)
				} else {
					s.malformed = append(s.malformed, st)
				}
			}
		}
		off += len(l)
	}
	s.steps = &steps
}

// CRC: crc-SeqSdom.md | R618
// parseStepID reads a loosely matched ID into its segments; ok is false when a segment carries
// two letters or more.
func parseStepID(id string) (segs []stepSeg, ok bool) {
	for _, part := range strings.Split(id, ".") {
		digits := strings.TrimRight(part, "abcdefghijklmnopqrstuvwxyz")
		letters := part[len(digits):]
		if len(letters) > 1 {
			return nil, false
		}
		n, _ := strconv.Atoi(digits)
		seg := stepSeg{n: n}
		if letters != "" {
			seg.letter = letters[0]
		}
		segs = append(segs, seg)
	}
	return segs, true
}

// CRC: crc-SeqSdom.md | R621
func (s *Seq) Has(id string) bool {
	for _, st := range s.Steps() {
		if st.ID == id {
			return true
		}
	}
	return false
}

// CRC: crc-SeqSdom.md | R621
// Duplicates is every ID on more than one line, once each, in ID order.
func (s *Seq) Duplicates() []string {
	seen := map[string]int{}
	var dupes []string
	for _, st := range s.Steps() {
		seen[st.ID]++
		if seen[st.ID] == 2 {
			dupes = append(dupes, st.ID)
		}
	}
	slices.SortFunc(dupes, CompareStepIDs)
	return dupes
}

// CRC: crc-SeqSdom.md | R620
//
// NumberingGaps is every ID contiguity requires that no step has, in ID order. Under each
// parent the numbers run from 1 and the letters after each number from `a`; a lettered step
// counts its bare number present, and a number never needs a letter.
func (s *Seq) NumberingGaps() []string {
	type kids struct {
		numbers map[int]bool
		letters map[int]map[byte]bool
	}
	byParent := map[string]*kids{}
	for _, st := range s.Steps() {
		segs, _ := parseStepID(st.ID)
		for i, seg := range segs {
			parent := stepIDText(segs[:i])
			k := byParent[parent]
			if k == nil {
				k = &kids{numbers: map[int]bool{}, letters: map[int]map[byte]bool{}}
				byParent[parent] = k
			}
			k.numbers[seg.n] = true
			if seg.letter != 0 {
				if k.letters[seg.n] == nil {
					k.letters[seg.n] = map[byte]bool{}
				}
				k.letters[seg.n][seg.letter] = true
			}
		}
	}
	var gaps []string
	for parent, k := range byParent {
		prefix := ""
		if parent != "" {
			prefix = parent + "."
		}
		for n := 1; n <= maxKey(k.numbers); n++ {
			if !k.numbers[n] {
				gaps = append(gaps, prefix+strconv.Itoa(n))
			}
		}
		for n, ls := range k.letters {
			for c := byte('a'); c <= maxKey(ls); c++ {
				if !ls[c] {
					gaps = append(gaps, prefix+strconv.Itoa(n)+string(c))
				}
			}
		}
	}
	slices.SortFunc(gaps, CompareStepIDs)
	return gaps
}

// maxKey is the largest key in m, or the zero value when m is empty.
func maxKey[K cmp.Ordered](m map[K]bool) K {
	var top K
	for k := range m {
		top = max(top, k)
	}
	return top
}

// stepIDText writes segments back as an ID.
func stepIDText(segs []stepSeg) string {
	parts := make([]string, len(segs))
	for i, seg := range segs {
		parts[i] = strconv.Itoa(seg.n)
		if seg.letter != 0 {
			parts[i] += string(seg.letter)
		}
	}
	return strings.Join(parts, ".")
}

// CRC: crc-SeqSdom.md | R619
// CompareStepIDs orders IDs segment by segment, each by its number and then its letter, a
// segment with no letter first; a shorter ID that is a prefix comes first.
func CompareStepIDs(a, b string) int {
	as, _ := parseStepID(a)
	bs, _ := parseStepID(b)
	for i := 0; i < min(len(as), len(bs)); i++ {
		if c := cmp.Compare(as[i].n, bs[i].n); c != 0 {
			return c
		}
		if c := cmp.Compare(as[i].letter, bs[i].letter); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(as), len(bs))
}

// CRC: crc-SeqSdom.md | R626
// StepWithin reports whether id is root or a step beneath it: root's segments begin id, segment
// for segment, letters included, so 2.3 holds 2.3.2a.1 and never 2.30 or 2.3a. An ID the
// grammar refuses is within nothing.
func StepWithin(id, root string) bool {
	ids, ok := parseStepID(id)
	roots, rok := parseStepID(root)
	if !ok || !rok || len(roots) > len(ids) {
		return false
	}
	return slices.Equal(ids[:len(roots)], roots)
}

// CRC: crc-SeqSdom.md | R623
// Unread is every group the base parse left open, in line order.
func (s *Seq) Unread() []Unread {
	u := unbalanced(s.ctx)
	byLine(u)
	return u
}
