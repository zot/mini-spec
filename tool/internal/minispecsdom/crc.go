package minispecsdom

import (
	"regexp"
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
	field    *CRCField
	sections *[]*CRCSection
	unread   *[]Unread
}

// CRC: crc-CRCSdom.md | R607
type CRCField struct {
	Text   string
	Refs   []int
	Others []string

	line int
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
