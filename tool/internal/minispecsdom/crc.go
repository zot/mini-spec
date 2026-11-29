package minispecsdom

import (
	"errors"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/zot/simple-dom/sdom"
)

// CRC: crc-CRCSdom.md | R607, R608, R610
var (
	crcFieldRe = regexp.MustCompile(`^\*\*Requirements:\*\*[ \t]*(.*)$`)
	crcSeqRe   = regexp.MustCompile(`^(.+\.md)`)
)

// CRC: crc-CRCSdom.md | R608
//
// CRCKind is a section's kind, from its exact title; any other title is CRCOther.
type CRCKind int

const (
	CRCOther CRCKind = iota
	CRCKnows
	CRCDoes
	CRCCollaborators
	CRCSequences
)

var crcKinds = map[string]CRCKind{
	"Knows": CRCKnows, "Does": CRCDoes, "Collaborators": CRCCollaborators, "Sequences": CRCSequences,
}

// CRC: crc-CRCSdom.md | R605, R611
//
// CRC is the CRC card schema: it embeds the markdown base and owns one card's document. The
// name, the field and the sections are views derived from the one base render when first asked
// for; none writes to the document, so the order they are read in changes nothing.
type CRC struct {
	markdownDoc
	src string

	name     *string
	nameEnd  int // the offset after the name heading's line, where a new field goes; 0 when none
	field    *CRCField
	sections *[]*CRCSection
	unread   *[]Unread
}

// CRC: crc-CRCSdom.md | R607
type CRCField struct {
	Text   string
	Refs   []int
	Others []string

	line       int
	start, end int // the field line's bytes at parse time, its newline excluded
}

// CRC: crc-CRCSdom.md | R607
func (f CRCField) Line() int { return f.line }

// CRC: crc-CRCSdom.md | R608
type CRCSection struct {
	Title string
	Kind  CRCKind
	Items []CRCItem

	line int
}

// CRC: crc-CRCSdom.md | R608
func (s *CRCSection) Line() int { return s.line }

// CRC: crc-CRCSdom.md | R609, R610
type CRCItem struct {
	Text string

	head string // the bullet's own line, which Sequences reads as the regex reader did
	line int
}

// CRC: crc-CRCSdom.md | R609
func (i CRCItem) Line() int { return i.line }

// CRC: crc-CRCSdom.md | R605
func ParseCRC(src string) *CRC {
	c := &CRC{src: src}
	c.parseBase(src)
	return c
}

// crcLine is one line of the card: its text without the newline and where it starts.
type crcLine struct {
	text  string
	start int
}

// lines splits the base render, the one source every view reads.
func (c *CRC) lines() []crcLine {
	var out []crcLine
	off := 0
	for _, l := range strings.SplitAfter(c.src, "\n") {
		if l != "" {
			out = append(out, crcLine{strings.TrimRight(l, "\n"), off})
		}
		off += len(l)
	}
	return out
}

// CRC: crc-CRCSdom.md | R606
func (c *CRC) Name() string {
	if c.name == nil {
		name := ""
		for _, l := range c.lines() {
			if m := headingRe.FindStringSubmatch(l.text); m != nil && len(m[1]) == 1 && !c.inCode(l.start) {
				name = strings.TrimSpace(m[2])
				c.nameEnd = min(l.start+len(l.text)+1, len(c.src))
				break
			}
		}
		c.name = &name
	}
	return *c.name
}

// CRC: crc-CRCSdom.md | R607
func (c *CRC) Requirements() CRCField {
	if c.field == nil {
		f := CRCField{}
		for _, l := range c.lines() {
			if m := crcFieldRe.FindStringSubmatch(l.text); m != nil && !c.inCode(l.start) {
				f.Text = strings.TrimSpace(m[1])
				f.Refs, f.Others = RequirementsField(f.Text)
				f.line = c.doc.Line(l.start)
				f.start, f.end = l.start, l.start+len(l.text)
				break
			}
		}
		c.field = &f
	}
	return *c.field
}

// CRC: crc-CRCSdom.md | R608
func (c *CRC) Sections() []*CRCSection {
	if c.sections == nil {
		s := c.scanSections()
		c.sections = &s
	}
	return *c.sections
}

// CRC: crc-CRCSdom.md | R608
func (c *CRC) Section(kind CRCKind) *CRCSection {
	for _, s := range c.Sections() {
		if s.Kind == kind {
			return s
		}
	}
	return nil
}

// CRC: crc-CRCSdom.md | R610
// Sequences is every Sequences section's items, each read from its bullet line through the last
// `.md` on it, as the regex reader read them.
func (c *CRC) Sequences() []string {
	var out []string
	for _, s := range c.Sections() {
		if s.Kind != CRCSequences {
			continue
		}
		for _, it := range s.Items {
			if m := crcSeqRe.FindStringSubmatch(it.head); m != nil {
				out = append(out, strings.TrimSpace(m[1]))
			}
		}
	}
	return out
}

// CRC: crc-CRCSdom.md | R608, R609
//
// scanSections walks the card from its first line: a `##` heading opens a section, a level-1
// heading closes it, deeper headings stay inside it; a column-0 bullet opens an item that
// folds its indented continuation lines, and a blank line, a heading or other prose ends it.
func (c *CRC) scanSections() []*CRCSection {
	var out []*CRCSection
	var sec *CRCSection
	item := -1
	for _, l := range c.lines() {
		if strings.TrimSpace(l.text) == "" || c.inCode(l.start) {
			item = -1
			continue
		}
		if m := headingRe.FindStringSubmatch(l.text); m != nil {
			item = -1
			switch len(m[1]) {
			case 1:
				sec = nil
			case 2:
				title := strings.TrimSpace(m[2])
				sec = &CRCSection{Title: title, Kind: crcKinds[title], line: c.doc.Line(l.start)}
				out = append(out, sec)
			}
			continue
		}
		if sec == nil {
			continue
		}
		switch {
		case strings.HasPrefix(l.text, "- "):
			text := strings.TrimSpace(l.text[2:])
			sec.Items = append(sec.Items, CRCItem{Text: text, head: text, line: c.doc.Line(l.start)})
			item = len(sec.Items) - 1
		case item >= 0 && (l.text[0] == ' ' || l.text[0] == '\t'):
			sec.Items[item].Text += " " + strings.TrimSpace(l.text)
		default:
			item = -1
		}
	}
	return out
}

// CRC: crc-CRCSdom.md | R612
// Unread is a second field line and any group the base parse left open, in line order. The
// preamble above the first section is content, bullets included.
func (c *CRC) Unread() []Unread {
	if c.unread == nil {
		var out []Unread
		fields := 0
		for _, l := range c.lines() {
			if c.inCode(l.start) || !crcFieldRe.MatchString(l.text) {
				continue
			}
			fields++
			if fields > 1 {
				out = append(out, Unread{c.doc.Line(l.start), l.text})
			}
		}
		out = append(out, unbalanced(c.ctx)...)
		byLine(out)
		c.unread = &out
	}
	return *c.unread
}

// CRC: crc-CRCSdom.md | R607
// RequirementsField reads a card's Requirements field through the grammar traceability
// comments use, so a range names every member. The list is read from the head; every comma
// token after it that is itself a whole requirement list joins the refs too, so a ref written
// after a stray word is still a ref. What remains is kept, as written and in order, for validate
// to report as unknown references and for a rewrite to carry through unchanged.
func RequirementsField(field string) (refs []int, others []string) {
	rest := field
	if list, after, ok := sdom.ParseRequirementList(field, sdom.Loc{}); ok {
		refs = list.Items()
		rest = after
	}
	for _, tok := range strings.Split(rest, ",") {
		if tok = strings.TrimSpace(tok); tok == "" {
			continue
		}
		if list, after, ok := sdom.ParseRequirementList(tok, sdom.Loc{}); ok && strings.TrimSpace(after) == "" {
			refs = append(refs, list.Items()...)
			continue
		}
		others = append(others, tok)
	}
	return refs, others
}

// ErrNoRef is RemoveRef of a ref the card's field does not carry.
var ErrNoRef = errors.New("minispecsdom: the card does not carry that ref")

// fieldLabel is how a write spells the field's label, whatever spacing it was read with.
const fieldLabel = "**Requirements:** "

// CRC: crc-CRCSdom.md | Seq: seq-update.md | R533, R534, R614
// AddRef writes the field with Rn added, in canonical form; a ref already there, inside a
// range or not, writes nothing.
func (c *CRC) AddRef(n int) error {
	return c.editRefs(func(refs map[int]bool) error {
		refs[n] = true
		return nil
	})
}

// CRC: crc-CRCSdom.md | R535, R537, R614
// RemoveRef writes the field with Rn removed, splitting a range that holds it; a ref the
// field lacks is ErrNoRef and nothing is written.
func (c *CRC) RemoveRef(n int) error {
	return c.editRefs(func(refs map[int]bool) error {
		if !refs[n] {
			return ErrNoRef
		}
		delete(refs, n)
		return nil
	})
}

// CRC: crc-CRCSdom.md | Seq: seq-update.md | R533, R536, R614
// editRefs lets edit change the field's ref set and writes the result in canonical form: the
// grammar's own text for the set, then the field's other tokens as written. A text equal to
// the one read writes nothing.
func (c *CRC) editRefs(edit func(refs map[int]bool) error) error {
	f := c.Requirements()
	refs := map[int]bool{}
	for _, n := range f.Refs {
		refs[n] = true
	}
	if err := edit(refs); err != nil {
		return err
	}
	fields := f.Others
	if canon := sdom.RequirementText(slices.Collect(maps.Keys(refs))); canon != "" {
		fields = append([]string{canon}, f.Others...)
	}
	text := strings.Join(fields, ", ")
	if text == f.Text {
		return nil
	}
	return c.setField(text)
}

// CRC: crc-CRCSdom.md | Seq: seq-update.md | R534, R535, R614, R615
// setField is the card's one write. It replaces the field line the reader reads, inserts one
// beneath the name heading when the card has none, or removes the line when text is empty;
// then it parses the render afresh and reads the field and the name back, or panics with a
// ReadBackError. On success the card is the fresh parse.
func (c *CRC) setField(text string) error {
	f, name := c.Requirements(), c.Name()
	line := fieldLabel + text
	err := c.doc.Mutate(func() error {
		switch {
		case f.line == 0:
			return c.insertLine(c.nameEnd, line+"\n")
		case text == "":
			return c.replaceSpan(f.start, min(f.end+1, len(c.src)), "")
		default:
			return c.replaceSpan(f.start, f.end, line)
		}
	})
	if err != nil {
		return err
	}
	out, err := c.Render()
	if err != nil {
		return err
	}
	fresh := ParseCRC(out)
	got := fresh.Requirements()
	ok := got.Text == text && (got.line == 0) == (text == "") && fresh.Name() == name
	mustReadBack("CRC", "setField", name, ok, line, fieldLabel+got.Text)
	*c = *fresh
	return nil
}
