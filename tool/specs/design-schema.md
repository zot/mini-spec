# The design.md schema

The reader over a mini-spec `design/design.md`: one parse with the markdown base, **owning the
file's DOM**, and the file's sections as **typed views** over that one parse — Gaps, Artifacts
and Documentation. The user thinks of design.md as one file, so the tool reads it as one
(`carves/sdom.md` Decisions, Bill 2026-09-18). The Gaps reader ([gaps-schema.md](gaps-schema.md))
is one of its views; the Artifacts and Documentation manifests are the other two
(`carves/design-md.md`).

```go
type Design struct { /* the document, its context, the views */ }

func ParseDesign(src string) *Design
func (d *Design) Doc() *sdom.Doc
func (d *Design) Render() (string, error)

func (d *Design) Gaps() *Gaps                // the `## Gaps` view, its writes included
func (d *Design) Artifacts() *Manifest       // the `## Artifacts` view
func (d *Design) Documentation() *Manifest   // the `## Documentation` view
func (d *Design) Unread() []Unread           // every view's unread and every group never closed, by line
func (d *Design) SetMark(file string, checked bool) (changed bool, err error)

type Manifest struct { /* one section's entries */ }
func (m *Manifest) HasSection() bool
func (m *Manifest) Entries() []*ManifestEntry
func (m *Manifest) Entry(file string) *ManifestEntry // by its design file or document, nil when none
func (m *Manifest) Unread() []Unread

type ManifestEntry struct {
    File      string   // `crc-Store.md`, `docs/user-manual.md`
    Checked   bool
    CodeFiles []string // after the arrow, as written without backticks; none for a document
    Group     string   // the `###` heading above it, "" in the section's head
}
func (e *ManifestEntry) Line() int
```

## What it reads

**One parse, views on demand.** `ParseDesign` parses the file with the markdown base and reads
no section; each view reads its own `##` region the first time it is asked for, and again after
any write has changed the document, never otherwise. A view reads the rendered text of its
region and moves no node, so the views can be asked for in any order, or any subset of them, and
the document and every view's answer are the same — the confluence the sdom carve requires.

**A section is a region**: from the level-2 heading with that text to the next heading of level 2
or higher, or the file's end. Without the heading the view's `HasSection` is false and it has no
entries.

**An entry is a checkbox bullet at column 0**: `- [x] crc-Store.md → a.go, b.go` or
`- [ ] seq-x.md`. The file is the first token after the checkbox; after an optional `→` come the
code files, comma-separated, each trimmed of spaces and backticks. **The checkbox belongs to the
entry**, arrow or no arrow: a sequence or document with no code file keeps its mark. A `###`
heading inside the section names the group of the entries beneath it. A line inside a code group
is content, and so are the fence lines that open and close it.

**Anything else is unread.** Inside the region, a non-blank line outside a code group that is
neither an entry nor a `###` heading is listed with its line: the legacy nested form
(`- crc-X.md` with indented `  - [x] a.go` beneath it) included, which the tool no longer reads
(Bill, 2026-11-30, measured unused in this repository and ark). `Design.Unread()` gathers every
view's unread and the base parse's open groups, ordered by line, whichever views were asked for
before.

**Entries report their line**, 1-based, at parse time.

## What it writes

The Gaps view keeps the writes [gaps-schema.md](gaps-schema.md) describes. A write through any
view changes the one document, and every view asked for afterwards reads the changed document.
**`SetMark(file, checked)`** is the manifests' write: it finds the entry in the Artifacts or
Documentation view and changes only the byte between its brackets. A file neither view holds is
`ErrNoManifestEntry`, one they hold twice is `ErrAmbiguousManifestEntry`; a mark already so writes nothing and
reports no change. The render is parsed afresh and every entry must read as before but the one
written, which must hold the mark asked for, or the write panics with a `ReadBackError`.

## Who reads it

**The tool reads design.md through this one parse.** `parser.ReadDesign(path)` reads and parses the
file once and gives the Artifacts and Documentation entries, the gaps, and every view's unread
lines; the Artifacts list, the gaps list and the gaps report are readings of it. An artifact carries
its entry's mark and line beside its code files, so an entry with no code file keeps its state.

**One read per run.** A query reads design.md the first time it is asked for anything in it and
keeps that reading for the rest of the run, so `validate` — its gap checks, its artifact checks and
its reader-agreement check — parses the file once, where it parsed it three times before
(`carves/design-md.md` Item 2). A run that writes design.md and then reads it again starts a new
query.

**`validate` names every unread line**, the manifests' as well as the gaps section's, under
design.md: a nested legacy line is reported where it stands, never skipped.

