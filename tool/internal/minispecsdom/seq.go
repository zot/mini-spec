package minispecsdom

import (
	"cmp"
	"fmt"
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
	// uiHeadingRe is a UI layout's heading: its `#` marks, then a single-segment ID read loosely
	// and its dot. R654
	uiHeadingRe = regexp.MustCompile(`^#{1,6}[ \t]+(\d+[a-z]*)\.(?:\s|$)`)
	// bareStepRe is a top-level step written without its dot: a bare integer alone, or followed
	// by whitespace and an arrow character. R667
	bareStepRe = regexp.MustCompile(`^(\d+)(?:\s*$|\s+[-─<>=|])`)
	// stepIDRe is a step ID read strictly, as a map entry must be written: no dot after it.
	stepIDRe = regexp.MustCompile(`^\d+[a-z]?(?:\.\d+[a-z]?)*$`)
)

// CRC: crc-SeqSdom.md | R616
//
// Seq is the sequence diagram schema: it embeds the markdown base and owns one sequence
// file's document. Its steps are a view derived from the one base render when first asked for.
type Seq struct {
	markdownDoc
	src string
	ui  bool // UI mode: layout headings and multi-segment prose only, never a fenced line (R654, R655)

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
func ParseSeq(src string) *Seq { return parseSteps(src, false) }

// parseSteps parses src with the markdown base, in sequence or UI mode.
func parseSteps(src string, ui bool) *Seq {
	s := &Seq{src: src, ui: ui}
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

// CRC: crc-SeqSdom.md | R617, R618, R622, R654, R655
//
// scan reads every line of the render once: a line whose first content after the lane and tree
// characters is a step ID is a step; one whose ID has a doubled letter is malformed and kept
// apart. In a sequence diagram a fenced line and a prose line alike are read. In UI mode a fenced
// line is never a step, a layout's number is read from its heading, and a prose ID must have two
// segments or more, so an ordinary `1.` list stays prose.
func (s *Seq) scan() {
	if s.steps != nil {
		return
	}
	steps := []Step{}
	off := 0
	for _, l := range strings.SplitAfter(s.src, "\n") {
		text := strings.TrimRight(l, "\n")
		if st, malformed, ok := s.readLine(text, off); ok {
			if malformed {
				s.malformed = append(s.malformed, st)
			} else {
				steps = append(steps, st)
			}
		}
		off += len(l)
	}
	s.steps = &steps
}

// readLine reads one line at offset off as a step, a malformed ID, or neither.
func (s *Seq) readLine(text string, off int) (st Step, malformed, ok bool) {
	at := func(rel int, id string) Step {
		start := off + rel
		return Step{ID: id, InFence: s.inCode(start), line: s.doc.Line(start), start: start, end: start + len(id)}
	}
	if s.ui {
		if m := uiHeadingRe.FindStringSubmatchIndex(text); m != nil {
			id := text[m[2]:m[3]]
			if s.inCode(off + m[2]) {
				return Step{}, false, false
			}
			_, good := parseStepID(id)
			return at(m[2], id), !good, true
		}
	}
	lead := len(seqLeadRe.FindString(text))
	m := seqTokenRe.FindStringSubmatchIndex(text[lead:])
	if m == nil {
		return Step{}, false, false
	}
	rel := lead + m[2]
	id := text[rel : lead+m[3]]
	// A trailing dot makes a single-segment ID count only in a sequence diagram.
	dotCounts := m[5] > m[4] && !s.ui
	segs, good := parseStepID(id)
	isStep := good && (len(segs) > 1 || dotCounts)
	isMalformed := !good && (strings.Contains(id, ".") || dotCounts)
	if !isStep && !isMalformed {
		return Step{}, false, false
	}
	if s.ui && s.inCode(off+rel) {
		return Step{}, false, false
	}
	return at(rel, id), isMalformed, true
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

// CRC: crc-SeqSdom.md | R630
// StepRename is one map entry: the subtree rooted at From moves to To.
type StepRename struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// CRC: crc-SeqSdom.md | R630
// ParseStepMap reads comma-separated `from=to` entries; the IDs themselves are Moves' to check.
func ParseStepMap(text string) ([]StepRename, error) {
	var out []StepRename
	for _, e := range strings.Split(text, ",") {
		from, to, ok := strings.Cut(e, "=")
		from, to = strings.TrimSpace(from), strings.TrimSpace(to)
		if !ok || from == "" || to == "" {
			return nil, fmt.Errorf("map entry %q: want from=to, each a step ID", e)
		}
		out = append(out, StepRename{From: from, To: to})
	}
	return out, nil
}

// CRC: crc-SeqSdom.md | R630
// MapStepID moves id by the root holding it, by segment: the root's segments are replaced with
// its target's and the rest kept. An ID within no root, or one the grammar refuses, is unchanged.
func MapStepID(id string, roots []StepRename) (string, bool) {
	ids, ok := parseStepID(id)
	if !ok {
		return id, false
	}
	for _, r := range roots {
		if StepWithin(id, r.From) {
			from, _ := parseStepID(r.From)
			to, _ := parseStepID(r.To)
			return stepIDText(append(to, ids[len(from):]...)), true
		}
	}
	return id, false
}

// hasWithin reports whether any step in the file is root or beneath it.
func (s *Seq) hasWithin(root string) bool {
	for _, st := range s.Steps() {
		if StepWithin(st.ID, root) {
			return true
		}
	}
	return false
}

// CRC: crc-SeqSdom.md | R631
// Moves checks the map against the file and lists every step it moves, descendants included,
// old and new, in ID order. Every refusal names the entry.
func (s *Seq) Moves(roots []StepRename) ([]StepRename, error) {
	for i, r := range roots {
		entry := r.From + "=" + r.To
		if !stepIDRe.MatchString(r.To) {
			return nil, fmt.Errorf("map entry %s: %s is not a step ID the grammar reads", entry, r.To)
		}
		if !stepIDRe.MatchString(r.From) || !s.hasWithin(r.From) {
			return nil, fmt.Errorf("map entry %s: no step in the file is within %s", entry, r.From)
		}
		if strings.Count(r.From, ".") != strings.Count(r.To, ".") {
			return nil, fmt.Errorf("map entry %s: a renumber changes numbers, not nesting; %s and %s differ in depth", entry, r.From, r.To)
		}
		for j, o := range roots {
			if i != j && StepWithin(r.From, o.From) {
				return nil, fmt.Errorf("map entry %s: %s is within %s; name only subtree roots", entry, r.From, o.From)
			}
		}
	}
	holder := map[string]string{} // each new ID and the old ID that ends there
	moved := map[string]bool{}
	var moves []StepRename
	for _, st := range s.Steps() {
		if _, done := moved[st.ID]; done {
			continue // a duplicate line: its ID is already placed
		}
		n, moving := MapStepID(st.ID, roots)
		moved[st.ID] = moving
		if old, taken := holder[n]; taken {
			switch {
			case moving && moved[old]:
				return nil, fmt.Errorf("the map moves %s and %s both onto %s", old, st.ID, n)
			case moving:
				return nil, fmt.Errorf("the map moves %s onto %s, a step that is not moving", st.ID, n)
			default:
				return nil, fmt.Errorf("the map moves %s onto %s, a step that is not moving", old, n)
			}
		}
		holder[n] = st.ID
		if moving {
			moves = append(moves, StepRename{From: st.ID, To: n})
		}
	}
	slices.SortFunc(moves, func(a, b StepRename) int { return CompareStepIDs(a.From, b.From) })
	return moves, nil
}

// CRC: crc-SeqSdom.md | R632
// OpenMap is the map that opens a gap at step: it and every later sibling under its parent move
// up by one — by number when step has no letter, by letter when it has one.
func (s *Seq) OpenMap(step string) ([]StepRename, error) {
	segs, ok := parseStepID(step)
	if !stepIDRe.MatchString(step) || !ok || !s.hasWithin(step) {
		return nil, fmt.Errorf("--open %s: no step in the file is within %s", step, step)
	}
	depth := len(segs)
	parent, at := segs[:depth-1], segs[depth-1]
	seen := map[string]bool{}
	var out []StepRename
	for _, st := range s.Steps() {
		ss, _ := parseStepID(st.ID)
		if len(ss) < depth || !slices.Equal(ss[:depth-1], parent) {
			continue
		}
		seg, to := ss[depth-1], ss[depth-1]
		switch {
		case at.letter == 0 && seg.n >= at.n:
			to.n++
		case at.letter != 0 && seg.n == at.n && seg.letter >= at.letter:
			if seg.letter == 'z' {
				return nil, fmt.Errorf("--open %s: %s cannot move past z; make the step a child, or renumber by number", step, stepIDText(ss[:depth]))
			}
			to.letter++
		default:
			continue
		}
		from := stepIDText(ss[:depth])
		if !seen[from] {
			seen[from] = true
			out = append(out, StepRename{From: from, To: stepIDText(append(slices.Clone(parent), to))})
		}
	}
	slices.SortFunc(out, func(a, b StepRename) int { return CompareStepIDs(a.From, b.From) })
	return out, nil
}

// CRC: crc-SeqSdom.md | R633, R634
// WidthChange is one line whose step ID changed width: the whole line before and after, and
// whether the padding absorbed it, leaving the line its old width.
type WidthChange struct {
	Line     int    `json:"line"`
	Old      string `json:"old"`
	New      string `json:"new"`
	InFence  bool   `json:"inFence"`
	Absorbed bool   `json:"absorbed"`
}

// CRC: crc-SeqSdom.md | R633
// splicePlan is the bytes one step's new ID replaces, and what replaces them. A widened ID takes
// its extra columns from the spaces after it and its trailing dot while one would remain, else,
// in a fence only, from the spaces before it; a narrowed ID pads after itself unless it ends
// its line; anything else replaces the ID alone.
func splicePlan(src string, st Step, id string) (start, end int, text string) {
	delta := len(id) - (st.end - st.start)
	tok, dot := st.end, ""
	if tok < len(src) && src[tok] == '.' {
		tok, dot = tok+1, "."
	}
	follow := 0
	for tok+follow < len(src) && src[tok+follow] == ' ' {
		follow++
	}
	lead := 0
	for st.start-lead > 0 && src[st.start-lead-1] == ' ' {
		lead++
	}
	atEOL := tok+follow == len(src) || src[tok+follow] == '\n' || src[tok+follow] == '\r'
	switch {
	case delta > 0 && follow > delta:
		return st.start, tok + delta, id + dot
	case delta > 0 && st.InFence && lead >= delta:
		return st.start - delta, st.end, id
	case delta < 0 && !atEOL:
		return st.start, tok, id + dot + strings.Repeat(" ", -delta)
	}
	return st.start, st.end, id
}

// CRC: crc-SeqSdom.md | R633, R634
// Renumber is the sequence file's one write: each step the map moves has its new ID spliced
// into the span the reader recorded, by splicePlan. The render is parsed afresh and must hold
// every step at its new ID, in line order, and no malformed line the source lacked, or the write
// panics with a ReadBackError. On success the Seq is the fresh parse; it returns every line whose
// ID changed width.
func (s *Seq) Renumber(roots []StepRename) ([]WidthChange, error) {
	if _, err := s.Moves(roots); err != nil {
		return nil, err
	}
	type cut struct {
		start, end int
		text       string
		st         Step
		resized    bool
	}
	var cuts []cut
	var want []string
	for _, st := range s.Steps() {
		id, moved := MapStepID(st.ID, roots)
		want = append(want, id)
		if moved {
			start, end, text := splicePlan(s.src, st, id)
			cuts = append(cuts, cut{start, end, text, st, len(id) != len(st.ID)})
		}
	}
	err := s.doc.Mutate(func() error {
		for _, c := range cuts {
			if err := s.replaceSpan(c.start, c.end, c.text); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out, err := s.Render()
	if err != nil {
		return nil, err
	}
	fresh := parseSteps(out, s.ui)
	var got []string
	for _, st := range fresh.Steps() {
		got = append(got, st.ID)
	}
	ok := slices.Equal(got, want) && len(fresh.Malformed()) == len(s.Malformed())
	mustReadBack("Seq", "Renumber", fmt.Sprint(roots), ok, strings.Join(want, " "), strings.Join(got, " "))
	oldLines, newLines := strings.Split(s.src, "\n"), strings.Split(out, "\n")
	var changes []WidthChange
	for _, c := range cuts {
		if c.resized {
			i := c.st.line - 1
			changes = append(changes, WidthChange{Line: c.st.line, Old: oldLines[i], New: newLines[i],
				InFence: c.st.InFence, Absorbed: len(oldLines[i]) == len(newLines[i])})
		}
	}
	*s = *fresh
	return changes, nil
}

// CRC: crc-SeqSdom.md | R667
// BareSteps is every fenced line of a sequence diagram that is a top-level step written without
// its dot — a bare integer alone on the line, or before an arrow — in line order. It is never a
// step; it is named so validate can report it where it stands. A bare integer anywhere else in a
// drawing is drawing, and a UI file has no such report.
func (s *Seq) BareSteps() []Step {
	if s.ui {
		return nil
	}
	var out []Step
	off := 0
	for _, l := range strings.SplitAfter(s.src, "\n") {
		text := strings.TrimRight(l, "\n")
		lead := len(seqLeadRe.FindString(text))
		if m := bareStepRe.FindStringSubmatchIndex(text[lead:]); m != nil {
			start, end := off+lead+m[2], off+lead+m[3]
			if s.inCode(start) {
				out = append(out, Step{ID: s.src[start:end], InFence: true, line: s.doc.Line(start), start: start, end: end})
			}
		}
		off += len(l)
	}
	return out
}
