# The sequence diagram schema

The reader over a mini-spec sequence diagram, `design/seq-*.md`: it embeds the markdown base,
**owns the file's DOM**, and adds what a sequence file has that markdown does not — its numbered
steps. `validate`'s anchor and numbering checks read it, `query seq-refs` matches through its
grammar, and `update renumber` writes through it (`carves/seq-diagrams.md`).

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
func (s *Seq) BareSteps() []Step      // fenced lines that are a top-level step written without its dot
func (s *Seq) Unread() []Unread

type Step struct {
    ID      string // as written, without a trailing dot: `2.3.2a`
    InFence bool   // in a fenced diagram, not a prose step list
}
func (st Step) Line() int
func (st Step) Span() (start, end int) // the ID's bytes at parse time, trailing dot excluded

func CompareStepIDs(a, b string) int
func StepWithin(id, root string) bool  // id is root or beneath it, by segment

type StepRename struct{ From, To string }
func ParseStepMap(text string) ([]StepRename, error)            // `2.3.3=2.3.4,2.3.4=2.3.5`
func MapStepID(id string, roots []StepRename) (string, bool)     // id moved by the root holding it
func (s *Seq) OpenMap(step string) ([]StepRename, error)         // step and its later siblings, up one
func (s *Seq) Moves(roots []StepRename) ([]StepRename, error)    // checked; every step moved, in ID order
func (s *Seq) Renumber(roots []StepRename) ([]WidthChange, error) // the one write

type WidthChange struct {
    Line             int
    Old, New         string // the whole line before and after
    InFence, Absorbed bool
}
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

**A bare top-level step is reported where it stands** (Bill, 2026-11-30, ark's request
`minispec-seq-top-level-step-dot`). A fenced line whose first content, after the lane and tree
characters, is a bare integer — alone on the line (`3`), or followed by whitespace and an arrow
character `-`, `─`, `<`, `>`, `=` or `|` (`3 |--POST…`) — is a step written without its dot. It is not
read as a step, since the dot rule keeps prose and drawing from being misread, but it is named in
`BareSteps()` with its line, so `validate` reports it at the diagram with the fix (`3.`) instead of
leaving it to a code anchor's missing target. A bare integer anywhere else in a drawing — a status code
(`200 OK`), a table's offset column — is drawing: measured 2026-11-30 over every project's sequence
files, a wider rule flagged 16 such lines, this one none.

**Contiguity is per parent.** Under any parent — the file for the first segment, **across every
fenced block in it**, so a second block continues the first's numbering — the numbers run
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

## The one write: renumbering

**`Renumber` splices each moved step's new ID into the span the reader recorded for it**, and
changes no other byte but the padding a width change trades — the rules, the map's checks and the
verb around it are `update renumber`'s, in [updates.md](updates.md). A map entry names a subtree
root and carries every step within it by segment, so `MapStepID` is the one place a step ID is
moved, for steps and references alike: the root holding the ID — at most one does, since no source
is within another — has its segments replaced, the rest kept.

**`Moves` checks the map against the file before anything is spliced** and lists every step that
moves, descendants included, in ID order: what the verb reports as the map applied. **The write
reads itself back**: the render is parsed afresh and must hold every step at its new ID in the same
line order and no malformed line the source did not have, or the write panics with a read-back
error and nothing reaches the file. It returns each line whose width the splice changed or traded,
with whether the trade absorbed it and whether it sits in a fence.

