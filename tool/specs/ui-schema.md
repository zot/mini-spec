# The UI layout schema

The reader over a mini-spec UI layout, `design/ui-*.md` and `design/manifest-ui*.md`: a drawing and
the prose that says what its elements do, with the layouts and their elements **numbered**, so code
can point at an element the way it points at a sequence step (`carves/ui-layouts.md`). It is the
sequence reader's step grammar ([seq-schema.md](seq-schema.md)) read with two differences a UI file
needs: a drawing is never numbered, and a layout's number sits in its heading.

```go
type UI struct { /* the sequence reader, in UI mode, and the callouts */ }

func ParseUI(src string) *UI
// every Seq view: Steps, Has, Duplicates, NumberingGaps, Malformed, Unread, Doc, Render
func (u *UI) Unheaded() []Step     // elements whose layout number no heading carries
func (u *UI) Callouts() []Callout  // numbered pointers in the drawings
func (u *UI) Dangling() []Callout  // callouts naming no step in the file

type Callout struct { ID string }
func (c Callout) Line() int
```

## What it reads

**A layout is a heading whose text begins with its number and a dot**: `### 2. Chip Bar`, `## 2a.
Overflow`. The heading's level is the author's; the number is a single segment, a letter allowed.

**An element is a line outside any fence whose first content is a step ID of two segments or more**,
after whitespace and the lane and bullet characters the sequence grammar allows: `2.1 [+ save]
prompts for a name`, `- 2.4 [...] is a dropdown`. Its first segment is its layout's number.

**A single-segment numbered line is prose.** Ordinary markdown lists restart at `1.` under each
heading; read as steps they would be duplicates. Measured 2026-11-30 over the 44 UI files under
`~/work`: every one of their 117 numbered prose lines is a single segment, so none of them is a
step, and this grammar reports nothing in any of the 44 (Bill, 2026-11-30). The one file it reads
steps in, HollowWorld's `manifest-ui.md`, already numbers its three global components in their
headings (`### 1. GlobalAudioControl`), cleanly.

**A drawing is never numbered.** A number inside a fence is a label — a mock-up's question, a
storyboard's caption (6 such lines measured) — not a step. **A callout may point into the list**: in
a fenced line, `←`, `◁` or `◀` followed by a step ID (`← 2.3 res`) is a callout naming that element,
a reference and never a step. **The arrow may carry a comma-separated list** (`← 2.1, 2.2, 2.3, 2.4`),
since a drawing line often holds several elements; each ID in it is a callout of its own (Bill,
2026-11-30, after ark's chip bar wrote one and the reader checked only its first ID).

**The checks are the sequence reader's, and two of the UI's own.** Duplicates, per-parent contiguity
(the layouts from `1.`, the elements under each from `.1`), insertion letters and malformed IDs read
as they do for a sequence diagram. An element whose layout number no heading carries is
**unheaded**; a callout naming no step in the file is **dangling**. `validate` reports all of them
for every UI file, one line per file. The parse round-trips, and whatever the base cannot place is
unread.

## Who cites it

Code cites a layout or an element with the traceability comment's `UI:` field —
`// CRC: crc-ChipBar.md | UI: ui-ark-search.md#2.4 | R42` ([traceability-comment.md](traceability-comment.md)).
`validate` checks that every cited file exists in `design/` and that every fragment is a step this
reader holds, reading each UI file once per run, the same parse its numbering check reads
([validate.md](validate.md)). `query seq-refs` finds every reference to a layout or element, and
`update renumber` renumbers a UI file, rewriting its callouts with it ([queries.md](queries.md),
[updates.md](updates.md)).

