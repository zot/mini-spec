package minispecsdom

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// CRC: crc-DesignSdom.md | R643, R644
// entryRe is a manifest entry: a column-0 checkbox bullet, its file, and the code files after an
// optional arrow.
var entryRe = regexp.MustCompile(`^- \[([ x])\] ([^\s→]+)(?:\s*→\s*(.*?))?\s*$`)

// CRC: crc-DesignSdom.md | Seq: seq-design.md | R641, R642
//
// Design is the design.md schema: it embeds the markdown base, owns the file's one parse, and
// gives its sections as views — Gaps, Artifacts and Documentation — each read from its own
// region when first asked for and again only after the document changed.
type Design struct {
	markdownDoc

	gaps          *Gaps
	artifacts     *Manifest
	documentation *Manifest
}

// CRC: crc-DesignSdom.md | R643
// Manifest is one checkbox-list section of design.md: its entries and the lines it could not read.
type Manifest struct {
	title   string
	has     bool
	entries []*ManifestEntry
	unread  []Unread
	seen    int // the base generation scanned
}

// CRC: crc-DesignSdom.md | R643, R644
type ManifestEntry struct {
	File      string
	Checked   bool
	CodeFiles []string
	Group     string

	line int
	span span // the entry's line, newline excluded
	mark span // the byte between the brackets
}

// CRC: crc-DesignSdom.md | R643
func (e *ManifestEntry) Line() int { return e.line }

// CRC: crc-DesignSdom.md | Seq: seq-design.md#1 | R641
func ParseDesign(src string) *Design {
	d := &Design{}
	d.parseBase(src)
	return d
}

// CRC: crc-DesignSdom.md | Seq: seq-design.md#2 | R642, R646
// Gaps is the Gaps view over the shared base, rescanned when the document changed.
func (d *Design) Gaps() *Gaps {
	if d.gaps == nil {
		d.gaps = &Gaps{markdownDoc: &d.markdownDoc}
	}
	if d.gaps.seen != d.gen {
		d.gaps.scan()
	}
	return d.gaps
}

// CRC: crc-DesignSdom.md | R642, R643
func (d *Design) Artifacts() *Manifest { return d.manifestView(&d.artifacts, "Artifacts") }

// CRC: crc-DesignSdom.md | R642, R643
func (d *Design) Documentation() *Manifest {
	return d.manifestView(&d.documentation, "Documentation")
}

// CRC: crc-DesignSdom.md | Seq: seq-design.md#2.1 | R642
// manifestView returns the slot's scan while it is current, and scans afresh otherwise.
func (d *Design) manifestView(slot **Manifest, title string) *Manifest {
	if *slot == nil || (*slot).seen != d.gen {
		m := &Manifest{title: title}
		m.scan(&d.markdownDoc)
		*slot = m
	}
	return *slot
}

// CRC: crc-DesignSdom.md | Seq: seq-design.md#4 | R645
// Unread is every view's unread, each view read if it was not yet, and the base's open groups
// (which the Gaps view carries), by line.
func (d *Design) Unread() []Unread {
	u := slices.Concat(d.Gaps().Unread(), d.Artifacts().Unread(), d.Documentation().Unread())
	byLine(u)
	return u
}

func (m *Manifest) HasSection() bool          { return m.has }
func (m *Manifest) Entries() []*ManifestEntry { return m.entries }
func (m *Manifest) Unread() []Unread          { return m.unread }

// CRC: crc-DesignSdom.md | R643
func (m *Manifest) Entry(file string) *ManifestEntry {
	for _, e := range m.entries {
		if e.File == file {
			return e
		}
	}
	return nil
}

// CRC: crc-DesignSdom.md | Seq: seq-design.md#2.2 | R643, R645
// scan finds the section's region and reads each of its lines: content inside a code group, a
// group heading, an entry, a blank line, or an unread line.
func (m *Manifest) scan(md *markdownDoc) {
	m.seen = md.gen
	nodes := md.doc.Nodes()
	start := md.section(m.title)
	if start < 0 {
		return
	}
	m.has = true
	stop := md.regionEnd(start)
	var b strings.Builder
	for _, n := range nodes[start:stop] {
		s, _ := n.Render()
		b.WriteString(s)
	}
	off := nodes[start].Location().Offset()
	group := ""
	for i, l := range strings.SplitAfter(b.String(), "\n") {
		lineStart := off
		off += len(l)
		line := strings.TrimRight(l, "\n")
		if i == 0 || strings.TrimSpace(line) == "" || md.inCode(lineStart) || isFence(line) {
			continue
		}
		if sub := subHeadRe.FindStringSubmatch(line); sub != nil {
			group = sub[1]
			continue
		}
		if e, ok := readEntry(line, lineStart); ok {
			e.Group, e.line = group, md.doc.Line(lineStart)
			m.entries = append(m.entries, e)
		} else {
			m.unread = append(m.unread, Unread{md.doc.Line(lineStart), line})
		}
	}
}

// isFence reports whether a line opens or closes a fenced code group, whose delimiter lines
// inCode does not count as inside it.
func isFence(line string) bool {
	t := strings.TrimLeft(line, " ")
	return strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")
}

// CRC: crc-DesignSdom.md | Seq: seq-design.md#2.3.3 | R643, R644
// readEntry reads one line as an entry; the checkbox is the entry's, arrow or no arrow.
func readEntry(line string, at int) (*ManifestEntry, bool) {
	mm := entryRe.FindStringSubmatch(line)
	if mm == nil {
		return nil, false
	}
	e := &ManifestEntry{
		File:    mm[2],
		Checked: mm[1] == "x",
		span:    span{at, at + len(line)},
		mark:    span{at + 3, at + 4},
	}
	for _, cf := range strings.Split(mm[3], ",") {
		if cf = strings.Trim(strings.TrimSpace(cf), "`"); cf != "" {
			e.CodeFiles = append(e.CodeFiles, cf)
		}
	}
	return e, true
}

// CRC: crc-DesignSdom.md | R652
var (
	ErrNoManifestEntry        = errors.New("minispecsdom: neither the Artifacts nor the Documentation manifest holds that entry")
	ErrAmbiguousManifestEntry = errors.New("minispecsdom: the manifests hold that entry more than once")
)

// manifestEntries is every Artifacts and Documentation entry, in document order.
func (d *Design) manifestEntries() []*ManifestEntry {
	return slices.Concat(d.Artifacts().Entries(), d.Documentation().Entries())
}

// markKey is how marks records one entry: its file and its mark.
func markKey(file string, checked bool) string {
	return fmt.Sprintf("%s %v", file, checked)
}

// marks is every manifest entry's file and mark, in document order: what a write must leave
// as it was but for the entry it set.
func (d *Design) marks() []string {
	var out []string
	for _, e := range d.manifestEntries() {
		out = append(out, markKey(e.File, e.Checked))
	}
	return out
}

// CRC: crc-DesignSdom.md | Seq: seq-update.md | R652
//
// SetMark is the manifests' one write: it finds file's entry in the Artifacts or Documentation
// view and replaces the byte between its brackets, through the Checkbox node that holds them. A
// mark already so changes nothing. The render is parsed afresh and every entry must read as
// before but this one, which must hold the mark, or the write panics with a ReadBackError.
func (d *Design) SetMark(file string, checked bool) (changed bool, err error) {
	var found []*ManifestEntry
	for _, e := range d.manifestEntries() {
		if e.File == file {
			found = append(found, e)
		}
	}
	switch {
	case len(found) == 0:
		return false, ErrNoManifestEntry
	case len(found) > 1:
		return false, ErrAmbiguousManifestEntry
	case found[0].Checked == checked:
		return false, nil
	}
	e := found[0]
	want := d.marks()
	for i, w := range want {
		if w == markKey(file, !checked) {
			want[i] = markKey(file, checked)
		}
	}
	box := "[ ]"
	if checked {
		box = "[x]"
	}
	// The base reads `[ ]` as one Checkbox node, so the write replaces the whole box, brackets
	// included: the bytes that change are still only the one between them.
	if err := d.doc.Mutate(func() error { return d.replaceSpan(e.mark.start-1, e.mark.end+1, box) }); err != nil {
		return false, err
	}
	out, err := d.Render()
	if err != nil {
		return false, err
	}
	d.parseBase(out)
	got := d.marks()
	mustReadBack("Design", "SetMark", file, slices.Equal(got, want), fmt.Sprint(want), fmt.Sprint(got))
	return true, nil
}
