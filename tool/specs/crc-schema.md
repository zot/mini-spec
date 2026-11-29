# The CRC card schema

The reader over a mini-spec CRC card, `design/crc-*.md`: it embeds the markdown base, **owns
the card's DOM**, and adds what a card has that markdown does not — the class name, the
`**Requirements:**` field, and the card's sections with their bullet items. **Every reader of
cards goes through it**: `parser.ParseCRCCard` is a file-path wrapper over it, and coverage, the
orphan list and `validate` read cards through that wrapper. **Its one write is the field**:
`update add-ref` and `remove-ref` go through `AddRef` and `RemoveRef`.

```go
type CRC struct { /* the document, its context, the views */ }

func ParseCRC(src string) *CRC
func (c *CRC) Doc() *sdom.Doc
func (c *CRC) Render() (string, error)

func (c *CRC) Name() string                    // the first level-1 heading's text
func (c *CRC) Requirements() CRCField          // the `**Requirements:**` field
func (c *CRC) Sections() []*CRCSection         // every `##` section, in order
func (c *CRC) Section(kind CRCKind) *CRCSection // the first of a kind; nil when the card has none
func (c *CRC) Sequences() []string             // the Sequences section's files
func (c *CRC) Unread() []Unread

func (c *CRC) AddRef(n int) error    // the field with Rn added, in canonical form
func (c *CRC) RemoveRef(n int) error // the field with Rn removed; ErrNoRef when it is absent

type CRCKind int // CRCOther, CRCKnows, CRCDoes, CRCCollaborators, CRCSequences

type CRCField struct {
    Text   string   // the field's text after the label, as written
    Refs   []int    // every requirement it names, range members included
    Others []string // what is not a ref, as written and in order
}
func (f CRCField) Line() int // 0 when the card has no field

type CRCSection struct {
    Title string
    Kind  CRCKind
    Items []CRCItem
}
func (s *CRCSection) Line() int

type CRCItem struct{ Text string } // the bullet's text, continuation lines folded
func (i CRCItem) Line() int

func RequirementsField(field string) (refs []int, others []string)
```

## What it reads

**The name is the card's first level-1 heading** outside a code group. Every card in this
repository and in ark has exactly one, on its first line (counted 2026-11-29: 36 and 94).

**The Requirements field is the first `**Requirements:**` line** outside a code group, read
through the requirement-list grammar traceability comments use (R532): each `Rn` and every
member of a range is a ref, and whatever is not a ref is kept as written, for `validate` to
report and a rewrite to carry through. That grammar's one home is this reader;
`parser.RequirementsField` delegates to it. A second field line is unread. Every card counted
carries exactly one.

**A section is a `##` heading and what follows it** to the next heading of level 1 or 2, or the
end of the card. Deeper headings belong to the section they sit in: ark nests 64 `###` headings
inside its cards' sections. A section's kind is its title: `Knows`, `Does`, `Collaborators` and
`Sequences` exactly; any other title is an `OtherSection` and is kept by its title, because
cards carry them on purpose — `Constraints` on 17 of this repository's cards, `Notes`,
`Out of scope`, design rationale. **An other section is not unread.**

**An item is a column-0 bullet inside a section**, its text folding following indented lines on
single spaces until a blank line, another bullet or a heading. Prose between items belongs to
the section and is not an item.

**The wrapper keeps the card shape callers read.** `ParseCRCCard(path)` reads the file and fills
the name, the field's refs as `Rn` strings followed by its other tokens as written, the field's
line, and the Sequences files. Moving the readers onto it was measured against the regex reader
over all 131 cards of this repository and ark: every card's shape, coverage, the uncovered list
and `validate` alike.

**The Sequences files are read as the regex reader read them** — each Sequences item from its
start through its last `.md` — so moving the readers onto this one changes nothing they report.

**The views are lazy and order-free.** The card is parsed once; the name, the field and the
sections are each derived from that one base parse when first asked for, and reading them in
any order yields the same answers and leaves the document rendering exactly as it was read.

**The parse round-trips.** Rendering a parsed card reproduces it byte for byte, checked over the
real cards of this repository and ark as well as fixtures.

**Unread** is a second `**Requirements:**` line and any group the base parse left open, each with
its line. **A card's preamble is content**, bullets included: ark opens four cards with a
deliberate list before `## Knows` (counted 2026-11-29), so a bullet above the first section is
not unread, any more than an other section is.

## What it writes

**The field, and nothing else.** `AddRef` and `RemoveRef` rewrite the Requirements field whole in
the canonical form `update add-ref` has always written (R533 to R537): the refs sorted, each
once, a run of three or more as a range, then the field's other tokens as written. The field
they rewrite is the one the reader reads — the first `**Requirements:**` line outside a code
group — and a card with no field gets one beneath its name heading, the heading the reader
reads, so neither ever edits or inserts inside a fenced example. An empty list removes the
line. Every other byte of the card stays where it was.

**Every write is read back.** After the edit the card is parsed afresh, and the field must read
as the text just written, with the name unchanged; a write that does not read back is refused
and nothing reaches the file, the guard every other writer in the package carries.
