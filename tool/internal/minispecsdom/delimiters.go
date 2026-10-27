package minispecsdom

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zot/simple-dom/sdom"
)

// Refusal kinds, one reason sentence each (R569).
const (
	KindIntraword = "intraword"
	KindNeighbour = "neighbour"
	KindLong      = "long"
	KindMixed     = "mixed"
	KindUnpaired  = "unpaired"
	KindBackslash = "backslash"
)

// CRC: crc-Delimiters.md | R561, R562
// openBefore and closeAfter are the characters allowed on a run's outer side, beside the line
// edges. closePunct is the punctuation a closer may be followed by, which must itself be
// followed by whitespace or the line end, so `**Title**.` closes and `**x**.md` does not.
const (
	openBefore = " \t([~-—–"
	closeAfter = " \t~-—–"
	closePunct = ".,;:!?)]"
)

// CRC: crc-Delimiters.md | R563, R567
//
// Refusal is one refused run or backslash: where it is, what it is, why, and the line it sits
// on. Column is 1-based and counted in runes, so a caret can be placed under it.
type Refusal struct {
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Run    string `json:"run"`
	Kind   string `json:"kind"`
	Before string `json:"before"`
	After  string `json:"after"`
	Text   string `json:"text"`
	Fix    string `json:"fix"`
	start  int    // the run's byte offset in Text
}

// CRC: crc-Delimiters.md | Seq: seq-validate.md | R557, R559, R560, R563, R565
//
// CheckDelimiters holds one markdown document to the delimiter rule and returns every refusal
// in line and column order. Code groups come from the base parse the readers use, so the two
// cannot disagree about what is code; HTML comments are not a base group and are removed here.
func CheckDelimiters(src string) []Refusal {
	var m markdownDoc
	m.parseBase(src)
	mask := exempt(&m, src)
	var out []Refusal
	var para []candidate
	flush := func() {
		out = append(out, pair(para)...)
		para = nil
	}
	off := 0
	for i, line := range strings.SplitAfter(src, "\n") {
		text := strings.TrimSuffix(line, "\n")
		view := masked(text, mask[off:off+len(text)])
		off += len(line)
		if strings.TrimSpace(view) == "" { // a blank line, or one wholly code, ends a paragraph
			flush()
			continue
		}
		if thematicBreak(view) {
			continue
		}
		runs, refused := scanLine(i+1, text, view)
		out = append(out, refused...)
		para = append(para, runs...)
	}
	flush()
	for i := range out {
		out[i].Fix = fix(out[i])
	}
	slices.SortStableFunc(out, func(a, b Refusal) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column))
	})
	return out
}

// CRC: crc-Delimiters.md | R557
//
// exempt marks every byte a reader treats as raw: each code group the base parse paired, from
// its opener through its closer, and each HTML comment in what remains. A code opener never
// closed is text to the readers, so it is not exempt here either.
func exempt(m *markdownDoc, src string) []bool {
	mask := make([]bool, len(src))
	lang := m.ctx.Language()
	for _, n := range m.doc.Nodes() {
		o, ok := n.(*sdom.Opener)
		if !ok {
			continue
		}
		s, _ := o.Render()
		if g := lang.GroupFor(s); g == nil || g.Kind != "code" {
			continue
		}
		c := m.ctx.Closer(o)
		if c == nil {
			continue
		}
		from, to := o.Location().Offset(), c.Location().Offset()+c.Location().Length()
		if from >= 0 && to <= len(src) {
			fill(mask, from, to)
		}
	}
	for at := 0; ; {
		i := strings.Index(src[at:], "<!--")
		if i < 0 {
			break
		}
		start := at + i
		if mask[start] {
			at = start + 4
			continue
		}
		end := strings.Index(src[start+4:], "-->")
		if end < 0 {
			break // an unclosed comment is the readers' finding, not a delimiter one
		}
		at = start + 4 + end + 3
		fill(mask, start, at)
	}
	return mask
}

func fill(mask []bool, from, to int) {
	for i := from; i < to; i++ {
		mask[i] = true
	}
}

// masked is the line with every exempt byte replaced by `x`: a code span beside a run then
// reads as a word, which is what it is to the reader, and no marker inside it is seen.
func masked(text string, mask []bool) string {
	b := []byte(text)
	for i := range b {
		if mask[i] {
			b[i] = 'x'
		}
	}
	return string(b)
}

// CRC: crc-Delimiters.md | R559
// thematicBreak reports a line of three or more of one marker, spaces allowed between.
func thematicBreak(view string) bool {
	s := strings.TrimLeft(view, " ")
	if len(view)-len(s) > 3 || s == "" {
		return false
	}
	marker, n := s[0], 0
	if marker != '*' && marker != '_' && marker != '-' {
		return false
	}
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case marker:
			n++
		case ' ', '\t':
		default:
			return false
		}
	}
	return n >= 3
}

// candidate is a run the shape rule allowed, waiting to be paired within its paragraph.
type candidate struct {
	r              Refusal
	opener, closer bool
}

// CRC: crc-Delimiters.md | R559, R560, R561, R562, R563, R565
//
// scanLine classifies every run and backslash on one line: what the shape rule refuses comes
// back as refusals, what it allows as candidates for pairing. A list bullet and an intraword
// `_` are not runs.
func scanLine(line int, text, view string) ([]candidate, []Refusal) {
	var runs []candidate
	var refused []Refusal
	for i := 0; i < len(view); {
		c := view[i]
		if c == '\\' {
			refused = append(refused, refusal(line, text, view, i, i+1, KindBackslash))
			i++
			continue
		}
		if c != '*' && c != '_' {
			i++
			continue
		}
		j := i
		for j < len(view) && (view[j] == '*' || view[j] == '_') {
			j++
		}
		switch kind, opener, closer := classify(view, i, j); {
		case bullet(view, i, j), intrawordUnderscore(view, i, j): // not runs
		case kind != "":
			refused = append(refused, refusal(line, text, view, i, j, kind))
		default:
			runs = append(runs, candidate{refusal(line, text, view, i, j, ""), opener, closer})
		}
		i = j
	}
	return runs, refused
}

// bullet reports a `*` that begins its line after indentation and is followed by a space.
func bullet(view string, i, j int) bool {
	return view[i:j] == "*" && strings.TrimLeft(view[:i], " \t") == "" && j < len(view) && view[j] == ' '
}

// intrawordUnderscore reports a run of `_` alone with a letter or digit on both sides, as in
// `search_exclude`: the readers take it for part of the word.
func intrawordUnderscore(view string, i, j int) bool {
	return strings.Trim(view[i:j], "_") == "" && wordRune(runeBefore(view, i)) && wordRune(runeAfter(view, j))
}

// CRC: crc-Delimiters.md | R560, R561, R562, R563
//
// classify decides a run's shape from the runes on its outer sides. A refused run comes back
// with its kind; an allowed one says whether it may open, close, or both.
func classify(view string, i, j int) (kind string, opener, closer bool) {
	run := view[i:j]
	if strings.Trim(run, "*") != "" && strings.Trim(run, "_") != "" {
		return KindMixed, false, false
	}
	if len(run) > 2 {
		return KindLong, false, false
	}
	before, after := runeBefore(view, i), runeAfter(view, j)
	opener = (before == 0 || strings.ContainsRune(openBefore, before)) && after != 0 && !unicode.IsSpace(after)
	closer = before != 0 && !unicode.IsSpace(before) && closesHere(view, j)
	if opener || closer {
		return "", opener, closer
	}
	if wordRune(before) && wordRune(after) {
		return KindIntraword, false, false
	}
	return KindNeighbour, false, false
}

// CRC: crc-Delimiters.md | R562
//
// closesHere reports whether the text from j may follow a closer: whitespace, the line end,
// `~` or a dash; or punctuation followed in turn by whitespace, the line end, or the closer of
// an enclosing group, as in `**a *b*.**`. A `(` directly after a `]` is a link's destination,
// so `[**text**](url)` closes.
func closesHere(view string, j int) bool {
	k := j
	for k < len(view) && strings.IndexByte(closePunct, view[k]) >= 0 {
		k++
	}
	next := runeAfter(view, k)
	if next == 0 || unicode.IsSpace(next) {
		return true
	}
	if k == j || next == '~' {
		return strings.ContainsRune(closeAfter, next)
	}
	return next == '*' || next == '_' || (next == '(' && view[k-1] == ']')
}

// CRC: crc-Delimiters.md | R564
//
// pair matches the allowed runs of one paragraph by marker and length. An opener pushes; a
// closer pops the matching key and is unpaired when nothing is open; a run of both shapes
// closes when it can and opens when it cannot. What is still open at the end is unpaired.
func pair(para []candidate) []Refusal {
	open := map[string][]candidate{}
	var out []Refusal
	for _, c := range para {
		key := c.r.Run
		if stack := open[key]; c.closer && len(stack) > 0 {
			open[key] = stack[:len(stack)-1]
			continue
		}
		if c.opener {
			open[key] = append(open[key], c)
			continue
		}
		c.r.Kind = KindUnpaired
		out = append(out, c.r)
	}
	for _, stack := range open {
		for _, c := range stack {
			c.r.Kind = KindUnpaired
			out = append(out, c.r)
		}
	}
	return out
}

func refusal(line int, text, view string, i, j int, kind string) Refusal {
	return Refusal{
		Line:   line,
		Column: utf8.RuneCountInString(text[:i]) + 1,
		Run:    view[i:j],
		Kind:   kind,
		Before: edge(runeBefore(view, i)),
		After:  edge(runeAfter(view, j)),
		Text:   text,
		start:  i,
	}
}

func runeBefore(s string, i int) rune {
	if i == 0 {
		return 0
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return r
}

func runeAfter(s string, j int) rune {
	if j >= len(s) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(s[j:])
	return r
}

func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// edge names a neighbouring rune for a report, the line's edges included.
func edge(r rune) string {
	switch {
	case r == 0:
		return ""
	case unicode.IsSpace(r):
		return " "
	}
	return string(r)
}

// CRC: crc-Delimiters.md | R568
//
// tokenSpan is the byte span of the smallest whitespace-delimited token holding the run, less
// trailing sentence punctuation, any closing bracket the token does not open, and an opening
// bracket left dangling at its end: in `crc-*.md,` the comma is prose, and in
// `{ID string, Children []*T}` the brace is not the literal's. A token that opens a quote it does
// not close runs on to the closing quote, so `"**Requirements:** R1, R3"` is one literal.
func tokenSpan(text string, start, end int) (from, to int) {
	from, to = start, end
	for from > 0 && !unicode.IsSpace(runeBefore(text, from)) {
		_, n := utf8.DecodeLastRuneInString(text[:from])
		from -= n
	}
	for to < len(text) && !unicode.IsSpace(runeAfter(text, to)) {
		_, n := utf8.DecodeRuneInString(text[to:])
		to += n
	}
	if text[from] == '"' && strings.Count(text[from:to], `"`)%2 == 1 {
		if quote := strings.IndexByte(text[to:], '"'); quote >= 0 {
			to += quote + 1
		}
	}
	for to > end {
		c := text[to-1]
		open := bracketOpener[c]
		trailing := strings.IndexByte(".,;:!?([{", c) >= 0
		if !trailing && (open == 0 || strings.Count(text[from:to], string(open)) >= strings.Count(text[from:to], string(c))) {
			break
		}
		to--
	}
	return from, to
}

// bracketOpener is the opening bracket for each closing one tokenSpan may trim.
var bracketOpener = map[byte]byte{')': '(', ']': '[', '}': '{'}

// escaped is a markdown backslash escape: inside backticks nothing is escaped, so wrapping a
// token drops the backslash and keeps the character.
var escaped = regexp.MustCompile("\\\\([!-/:-@\\[-`{-~])")

// CRC: crc-Delimiters.md | R568
//
// wrapSpan is the repair for one run: the span it replaces and the code span that replaces it.
// A quoted literal loses its quotes to the backticks, and an escape its backslash. Where
// wrapping is not the repair, code is empty and note says why.
func wrapSpan(r Refusal) (from, to int, code, note string) {
	from, to = tokenSpan(r.Text, r.start, r.start+len(r.Run))
	token := r.Text[from:to]
	if note = unwrappable(r, token); note != "" {
		return from, to, "", note
	}
	literal := token
	if len(literal) >= 2 && literal[0] == '"' && literal[len(literal)-1] == '"' {
		literal = literal[1 : len(literal)-1]
	}
	literal = escaped.ReplaceAllString(literal, "$1")
	return from, to, "`" + literal + "`", ""
}

// CRC: crc-Delimiters.md | R568
//
// fix is one refusal's repair as a reader can apply it: the line with the run's token wrapped
// in backticks. A token holding a backtick, and a run too long or mixed, say what to do instead;
// an unpaired run may be prose that only needs removing, and says so.
func fix(r Refusal) string {
	from, to, code, note := wrapSpan(r)
	if note != "" {
		return note
	}
	wrapped := r.Text[:from] + code + r.Text[to:]
	if r.Kind == KindUnpaired {
		return "remove the marker if it is prose, or put the literal it belongs to in backticks:  " + wrapped
	}
	return "put the literal in backticks:  " + wrapped
}

// quotedEmphasis is emphasis glued to a quotation mark from inside a word or sentence — the
// closer of `**word**"` or the opener of `"**word` — as opposed to a quoted literal such as
// `"*.md"`, whose other side is not a letter.
var quotedEmphasis = regexp.MustCompile(`[\p{L}\p{N}.,;:!?](\*\*|\*|__|_)["“”']|["“”'](\*\*|\*|__|_)\p{L}`)

// unwrappable says why wrapping is not the repair, or nothing when it is: a token already
// holding a backtick; a run too long or mixed, which is emphasis chosen wrongly rather than a
// literal; and emphasis touching a quote, which backticks would turn from prose into code.
func unwrappable(r Refusal, token string) string {
	switch {
	case r.Kind == KindLong || r.Kind == KindMixed:
		return fmt.Sprintf("`%s` is emphasis, not a literal: use `**` for bold or `*` for italics, not both.", r.Run)
	case !strings.HasPrefix(token, `"`) && quotedEmphasis.MatchString(token):
		return fmt.Sprintf("%s is emphasis touching a quotation mark, not a literal: drop the emphasis, or move the quote so a space or punctuation separates them.", token)
	case strings.Contains(token, "`"):
		return fmt.Sprintf("the token %s holds a backtick, so it cannot simply be wrapped: rephrase it, or put it in a longer backtick run such as `` %s ``", token, token)
	}
	return ""
}

// Report lines longer than maxShown runes are shown as a window reaching windowRunes either
// side of the refused runs, so a 300-character gap line does not bury its caret.
const (
	maxShown    = 100
	windowRunes = 40
)

// CRC: crc-Delimiters.md | R567, R568, R569
//
// lineBlock is the report one line makes, however many runs it refuses: the header, the line
// (or a window of it), a caret under every refused run counted in runes, one reason per run,
// and a single fix line rewriting every token that can be wrapped. One line, one block, so a
// heading with six escapes costs one of the report's twenty slots rather than six.
func lineBlock(file string, rs []Refusal) string {
	text := rs[0].Text
	var b strings.Builder
	fmt.Fprintf(&b, "%s:%d: %s\n", file, rs[0].Line, header(rs))
	last := rs[len(rs)-1]
	from, to := window(text, rs[0].start, last.start+len(last.Run))
	fmt.Fprintf(&b, "    %s\n", excerpt(text, from, to))
	fmt.Fprintf(&b, "    %s\n", carets(text, from, rs))
	// One line per run, and one line for a stretch of runs with the same reason: six escapes
	// in a heading are one sentence numbered `1–6.`, not six copies of it.
	for i := 0; i < len(rs); {
		j, why := i+1, rs[i].reason()
		for j < len(rs) && rs[j].reason() == why {
			j++
		}
		switch {
		case len(rs) == 1:
			fmt.Fprintf(&b, "  %s\n", why)
		case j-i == 1:
			fmt.Fprintf(&b, "  %d. %s\n", i+1, why)
		default:
			fmt.Fprintf(&b, "  %d–%d. %s\n", i+1, j, why)
		}
		i = j
	}
	rewritten, shift, notes := rewrite(rs, from)
	if rewritten != text {
		fmt.Fprintf(&b, "  Fix: put the literals in backticks:  %s\n", excerpt(rewritten, from+shift, to+(len(rewritten)-len(text))))
	}
	for _, n := range notes {
		fmt.Fprintf(&b, "  Note: %s\n", n)
	}
	return b.String()
}

func header(rs []Refusal) string {
	slashes := 0
	for _, r := range rs {
		if r.Kind == KindBackslash {
			slashes++
		}
	}
	switch {
	case slashes == len(rs) && len(rs) == 1:
		return "a backslash outside backticks"
	case slashes == len(rs):
		return fmt.Sprintf("%d backslashes outside backticks", len(rs))
	case len(rs) == 1:
		return "a markdown delimiter that is not bold or italics"
	}
	return fmt.Sprintf("%d markdown delimiters or backslashes that are not bold, italics or code", len(rs))
}

// window is the byte span of text to show: all of it when short, otherwise windowRunes either
// side of [start, end), widened to rune boundaries.
func window(text string, start, end int) (int, int) {
	if utf8.RuneCountInString(text) <= maxShown {
		return 0, len(text)
	}
	from, to := start, end
	for n := 0; n < windowRunes && from > 0; n++ {
		_, w := utf8.DecodeLastRuneInString(text[:from])
		from -= w
	}
	for n := 0; n < windowRunes && to < len(text); n++ {
		_, w := utf8.DecodeRuneInString(text[to:])
		to += w
	}
	return from, to
}

// excerpt is text[from:to], marked with an ellipsis at each end that was cut.
func excerpt(text string, from, to int) string {
	s := text[from:to]
	if from > 0 {
		s = "…" + s
	}
	if to < len(text) {
		s += "…"
	}
	return s
}

// carets is the line under the excerpt: a `^` under every rune of every refused run, a tab
// kept where the excerpt has one so the caret stays under its run.
func carets(text string, from int, rs []Refusal) string {
	var line []rune
	if from > 0 {
		line = append(line, ' ') // under the ellipsis
	}
	at := from
	for _, r := range rs {
		for _, c := range text[at:r.start] {
			if c != '\t' {
				c = ' '
			}
			line = append(line, c)
		}
		line = append(line, []rune(strings.Repeat("^", utf8.RuneCountInString(r.Run)))...)
		at = r.start + len(r.Run)
	}
	return string(line)
}

// rewrite wraps every distinct wrappable token on the line in backticks, right to left so the
// earlier offsets hold, and returns the line, how many bytes were inserted before from, and
// the notes for what could not be wrapped or may only need removing.
func rewrite(rs []Refusal, from int) (string, int, []string) {
	text := rs[0].Text
	type span struct {
		from, to int
		code     string
	}
	var spans []span
	var notes []string
	for _, r := range rs {
		f, t, code, note := wrapSpan(r)
		if note != "" {
			notes = append(notes, note)
			continue
		}
		if r.Kind == KindUnpaired {
			notes = append(notes, fmt.Sprintf("if `%s` is prose rather than part of a literal, remove it instead.", r.Run))
		}
		if len(spans) == 0 || spans[len(spans)-1].from != f {
			spans = append(spans, span{f, t, code})
		}
	}
	shift := 0
	for i := len(spans) - 1; i >= 0; i-- {
		sp := spans[i]
		text = text[:sp.from] + sp.code + text[sp.to:]
		if sp.to <= from {
			shift += len(sp.code) - (sp.to - sp.from)
		}
	}
	return text, shift, slices.Compact(notes)
}

// CRC: crc-Delimiters.md | R569
func (r Refusal) reason() string {
	run := "`" + r.Run + "`"
	switch r.Kind {
	case KindIntraword:
		return fmt.Sprintf("%s sits inside a word, between %s and %s: the readers can pair it into emphasis.", run, show(r.Before), show(r.After))
	case KindLong:
		return fmt.Sprintf("%s is longer than two: only `*`, `**`, `_` and `__` are bold or italics.", run)
	case KindMixed:
		return fmt.Sprintf("%s mixes `*` and `_`: bold and italics use one marker.", run)
	case KindUnpaired:
		return fmt.Sprintf("%s pairs with nothing in its paragraph: a lone marker pairs with a later one and misreads the text between.", run)
	case KindBackslash:
		return "a backslash outside backticks: the design-document readers take it for an escape."
	}
	return fmt.Sprintf("%s has %s before it and %s after it: bold and italics need a space, a line edge or punctuation on their outer side.", run, show(r.Before), show(r.After))
}

// show names a neighbour for a sentence.
func show(s string) string {
	switch s {
	case "":
		return "the line edge"
	case " ":
		return "a space"
	case "`":
		return "a backtick"
	}
	return "`" + s + "`"
}

// CRC: crc-Delimiters.md | R570, R571
// FileRefusal is one refusal and the file it was found in.
type FileRefusal struct {
	File string `json:"file"`
	Refusal
}

// DelimiterReport is the refusals of one command run.
type DelimiterReport []FileRefusal

// Add appends a file's refusals.
func (d *DelimiterReport) Add(file string, refusals []Refusal) {
	for _, r := range refusals {
		*d = append(*d, FileRefusal{file, r})
	}
}

// CRC: crc-Delimiters.md | R570
//
// Text prints the first limit lines' blocks in file, line and column order, then one line saying
// how many more refusals there are, on how many lines, in how many files, and to fix these and
// run again. Twenty, fix, rerun is a loop a weak agent can follow; seven hundred blocks is not.
func (d DelimiterReport) Text(limit int) string {
	sorted := slices.Clone(d)
	slices.SortStableFunc(sorted, func(a, b FileRefusal) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column))
	})
	var b strings.Builder
	shown := 0
	for i := 0; i < len(sorted); {
		if shown == limit {
			rest := sorted[i:]
			files, lines := map[string]bool{}, map[string]bool{}
			for _, r := range rest {
				files[r.File] = true
				lines[fmt.Sprintf("%s:%d", r.File, r.Line)] = true
			}
			fmt.Fprintf(&b, "… %d more %s on %d %s in %d %s; fix these and run again.\n",
				len(rest), plural(len(rest), "refusal"), len(lines), plural(len(lines), "line"), len(files), plural(len(files), "file"))
			break
		}
		j := i
		for j < len(sorted) && sorted[j].File == sorted[i].File && sorted[j].Line == sorted[i].Line {
			j++
		}
		group := make([]Refusal, j-i)
		for k := range group {
			group[k] = sorted[i+k].Refusal
		}
		b.WriteString(lineBlock(sorted[i].File, group))
		shown++
		i = j
	}
	return b.String()
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}
