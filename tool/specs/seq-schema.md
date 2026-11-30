# The sequence diagram schema

The reader over a mini-spec sequence diagram, `design/seq-*.md`: it embeds the markdown base,
**owns the file's DOM**, and adds what a sequence file has that markdown does not — its numbered
steps. Nothing calls it yet; `validate`'s anchor and numbering checks move onto it next
(`carves/seq-diagrams.md`).

```go
type Seq struct { /* the document, its context, the views */ }

func ParseSeq(src string) *Seq
func (s *Seq) Doc() *sdom.Doc
func (s *Seq) Render() (string, error)

func (s *Seq) Steps() []Step          // every step, in line order, duplicates included
func (s *Seq) Has(id string) bool        // a step with that ID is in the file
func (s *Seq) Duplicates() []string      // IDs on more than one line, in ID order
func (s *Seq) NumberingGaps() []string   // IDs contiguity requires that are absent, in ID order
func (s *Seq) Malformed() []Step      // steps a segment of which carries two letters or more
func (s *Seq) Unread() []Unread

type Step struct {
    ID      string // as written, without a trailing dot: `2.3.2a`
    InFence bool   // in a fenced diagram, not a prose step list
}
func (st Step) Line() int
func (st Step) Span() (start, end int) // the ID's bytes at parse time, trailing dot excluded

func CompareStepIDs(a, b string) int
func StepWithin(id, root string) bool  // id is root or beneath it, by segment
```

## What it reads

**A step is a line whose first content is a step ID**, after any whitespace and the lane and tree
characters `│ ├ └ ─ ┌ ┐ ┘ ┤ ┬ ┴ ┼ | + -`, followed by whitespace or the end of the line. Inside a
fence and outside one alike: a fenced diagram puts its steps in the drawing, and a prose step
list — `1.` at the start of a line, `1.1.` indented beneath it — is the same sequence written as
text. Measured 2026-11-29, 193 of this repository's 446 steps and 91 of ark's 1070 sit outside a
fence. A reader that skipped code groups would lose every fenced step, and one that read only
fences would lose these.

**A step ID is dot-separated segments, each a number with at most one lowercase letter after it**:
`1.4`, `2.3.2a`, `2.3a.2`, `2a`. An ID of one segment needs its trailing dot (`1.`, `2a.`), so
prose that opens with a number is not a step; an ID of several may have one or not. A segment with
two letters or more is **malformed**: the line is not a step, and the reader names it in
`Malformed()` rather than passing over it, so `validate` can report it.

**IDs order segment by segment**, each segment its number and then its letter, no letter first:
`2.3` < `2.3a` < `2.3b` < `2.4`, with `2.3a.1` beneath `2.3a`.

**A step is beneath another when the other's segments begin it**, segment for segment: `2.3.2a.1` is beneath `2.3` and `2.3.2a`; `2.30` is beneath neither `2.3` nor anything but `2.30`'s own parents, and `2.3a`, inserted after `2.3`, is beside it, not beneath it. A step is within itself. `StepWithin(id, root)` is that test, the one the reference query uses.

**Contiguity is per parent.** Under any parent — the file for the first segment — the numbers run
`1, 2, 3` without a gap, and the letters after a number run `a, b, c` without one. A lettered run
stands without its bare number: `4.1a` counts as `4.1` present, which is how a diagram writes
alternative branches as well as inserted steps. A number never needs a letter after it. The gaps
are the IDs contiguity requires that no step has.

**A duplicate is an ID on more than one line**, lettered or not. Every occurrence stays in
`Steps()`; `Has` and the contiguity check read the ID once.

**The parse round-trips.** Rendering a parsed file reproduces it byte for byte, checked over the
real sequence files of this repository and ark as well as fixtures.

**Unread** is any group the base parse left open, with its line. Prose, headings and drawing are
content, never unread.
