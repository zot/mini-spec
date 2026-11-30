# DesignSdom
**Requirements:** R641-646, R652

The design.md schema: parses the file once with the markdown base and owns that parse; its
sections are typed views over it — Gaps, Artifacts and Documentation — each read lazily from its
own `##` region, so the views never contend for nodes and can be asked for in any order.

## Knows
- the base parse, through `markdownDoc`, and its generation: a counter every parse of the base
  advances, so a view knows whether the document changed since it scanned
- the views once asked for: the Gaps view, the Artifacts manifest, the Documentation manifest
- per manifest: the section heading or none, its entries in order, its unread lines, and the
  generation it scanned
- per entry: the file, the checkbox, the code files, the `###` group, the line, and the spans of
  its line and its mark

## Does
- `ParseDesign(src)`: parses with the base and reads no section (R641)
- `Gaps()`: the Gaps view over the shared base, rescanned only when the generation moved (R642,
  R646)
- `Artifacts()` / `Documentation()`: `manifest(title)` — the region from the level-2 heading to
  the next heading of level 2 or higher; each column-0 checkbox bullet outside a code group is an
  entry, its checkbox its own with or without an arrow, a `###` heading names the group, and any
  other non-blank line is unread (R642-R645)
- `Manifest.Entries`, `Entry(file)`, `HasSection`, `Unread`; `Entry.Line` (R643)
- `SetMark(file, checked)`: the manifests' one write — the entry in Artifacts or Documentation, none
  `ErrNoManifestEntry`, two `ErrAmbiguousManifestEntry`, an unchanged mark not written; the byte between the
  brackets replaced, the render parsed afresh, every entry as before but the one written, or a
  `ReadBackError` (R652)
- `Unread()`: every view's unread, each view read if it was not yet, and the base's open groups,
  by line (R645)

## Constraints
- **A view moves no node**: it reads its region's rendered text, so any order or subset of views
  leaves one document (R642)
- **One parse**: the views share the base; a write through one advances the generation and every
  other view rereads (R642, R646)

## Collaborators
- markdownDoc: the base parse, `section`, `regionEnd`, `inCode`, the generation
- Gaps: the Gaps view, given a pointer to the shared base
- Parser: `parser.ParseArtifacts` moves onto `Artifacts()` in `carves/design-md.md` Item 2

## Sequences
- seq-design.md
