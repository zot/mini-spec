# Carve: UI layouts as numbered design documents that code can cite

The sub-carve for [sdom.md](../sdom.md) Item 4.6: a UI layout (`design/ui-*.md`, `manifest-ui.md`) is
an ASCII drawing and prose, and the tool reads it for one thing only — that design.md's Artifacts
lists it (R40). Nothing can point at an element of a layout: when ark's chip bar changes, nothing
says which TypeScript or HTML implements its `[...]` overflow. Bill (2026-11-30): with the layouts
in `design/ui-*` files, "they could be numbered items that HTML and TypeScript files could refer to
with traceability comments" — the consumer that earned sequence diagrams their reader.

**Provenance.** Reached 2026-11-30 as the sdom carve's next open part, after 4.5 finished
([design-md.md](design-md.md)). First measured as unearned: no reader misread these files and
nothing consumed one. Bill's message about ark's `specs/ark-search.md` — two layouts, `OR Group
Model` and `Chip Bar`, each a drawing and a bullet list of what its elements do — named the consumer.
Measured that day:

- **The files.** 44 UI files (`ui-*.md` and `manifest-ui*.md`) in 13 design directories under
  `~/work`, copies included (`bench-old`, `claude-crc/expected-result.old`). *Corrected the same
  day:* the first census looked one level deep, found 15 in 8 projects, and missed
  `HollowStuff/hollow-table` (6), `HollowStuff/HollowWorld` (13), `claude-crc` (8) and this
  repository's `example/` (2) — it was in the draft until Bill named hollow-table. The figures
  below are over the first 15 and are a sample, not a census; Item 1 measures all 44.
- **Element lists.** In that sample, 5 of 24 drawings have a list right after them (11 bullets);
  **none is numbered**. Numbering is mostly new writing, not a conversion.
- **What the step grammar reads there today.** In the sample, 20 lines: 14 outside any fence —
  ui-engine's `manifest-ui.md` render steps (9) and two short prose lists — and **6 inside
  drawings**, where they are content: `ui-elicitor.md`'s mock-up questions (`│ 1. Which audience is this for?`) and
  `ui-onboarding.md`'s storyboard captions. In a sequence diagram a fenced number is a step; in a
  UI drawing it is a label.
- **References today.** UI files cite 11 CRC cards between them, all resolving. Code cites no
  layout; ark's search element cites `crc-ArkSearchElement.md`, `seq-tag-click.md` and
  requirement numbers.
- **The reference example: `HollowStuff/hollow-table`** (Bill, 2026-11-30: "a very recent web app
  mini-spec project"). Six UI files, 305 lines, ten drawings. Its element bullets already carry
  requirements inline — 14 of 37 bullets, 8 of 12 in `ui-card.md` ("A slot's boxes sit in front
  of its Level word (R213)") — so numbering them gives each requirement-bearing element an address.
  Its drawings carry **callouts**, arrows outside the box naming an element (`← head`,
  `← res, tap glyphs`, `← flip corner`; 5 lines). And its code already cites the layouts in prose
  the tool cannot read: `src/ui/theme.css` names `(ui-card.md)` and `(ui-pool.md)` in two comments,
  while its TypeScript writes `Seq: seq-take.md#1.2` fields freely. The citations exist; they have
  no field and no anchor.
- **Layouts still in specs.** Box drawings appear in specs across the projects too, but a census
  cannot tell a UI layout from an architecture diagram (`db-write-actor.md` and
  `parallel-indexing.md` are the latter) without reading each; ark's two in `ark-search.md` are the
  ones named.

## Status

- [x] ~~**Item 1 — the numbered UI layout: format, skill text and reader.**~~ **LANDED (2026-11-30 — `#139`.)**
- [x] ~~**Item 2 — the `UI:` traceability field, and `validate` checks it resolves.**~~ **LANDED (2026-11-30 — `#140`.)**
- [x] ~~**Item 3 — `query seq-refs` and `update renumber` reach UI layouts.**~~ **LANDED (2026-11-30 — `#141`.)**
- [x] ~~**Item 4 — ark's request: its search layouts move into a numbered `design/ui-*` file.**~~ **LANDED (2026-11-30 — ark's answer, and `#144` for what it found.)**
- [x] ~~**Item 5 — a callout list is read whole: every ID after the arrow is checked, counted and moved.**~~ **LANDED (2026-11-30 — `#144`.)**

## Decisions

**DECIDED (Bill, 2026-11-30): UI layouts become numbered items code can cite.** Quoted above;
4.6 is a capability, not a conversion, which is why it is a carve of its own.

**DECIDED (Bill, 2026-11-30), on Daneel's proposals, all six accepted:**

- **The numbers go in the prose, never in the drawing.** Each layout's element list beneath its
  drawing is a numbered list in the sequence step grammar — the layout `2.`, its elements `2.1`,
  `2.2` — and the drawing stays unnumbered. Numbering inside a drawing would fight the art for
  columns (the width problem `update renumber` already has to absorb) and has no natural place in
  a box diagram; and the measurement says a number inside a drawing is already a label.
- **One step grammar, a fence switch.** The UI reader is the sequence reader's grammar with fenced
  lines left out: `ParseSeq` already records whether each step sits in a fence. Contiguity,
  duplicates, insertion letters, the step-within test and the renumber splice come with it, and
  the grammar keeps its one home.
- **A field of its own: `UI: ui-ark-search.md#2.4`**, beside `CRC:`, `Seq:` and `Test:`, rather
  than `Seq:` stretched to cover layouts: a reader of a comment should know what kind of thing it
  points at.
- **Granularity: the layout, then its elements**, matching how ark's spec already groups them.
- **A callout may carry its element's number** (`← 2.3 res`): a pointer from the drawing to the
  list, as hollow-table's callouts already point by name. It is a reference, never an anchor, so a
  callout's number is checked against the list and never read as a step.
- **Ordering:** the format and reader first, since the field, the references and ark's request
  all need a numbered file to point at.

**DECIDED (Bill, 2026-11-30): the layout's number is in its heading, its elements are `n.m`.**
Measured while starting Item 1 over all 44 files: every one of their 117 numbered prose lines is a
single segment, and HollowWorld's ordinary markdown lists restart at `1.` under each heading — read
as steps, 16 false duplicates in 5 files. So a layout is a heading whose text begins with its number
and dot (`### 2. Chip Bar`), an element is a line outside fences whose ID has two segments or more
(`2.1`, `- 2.4`), and a single-segment list stays prose. That rule reports nothing in today's 44
files; the reader found the one file it reads steps in — HollowWorld's `manifest-ui.md` already
numbers its three global components in their headings, cleanly.

**DECIDED (Bill, 2026-11-30): a callout list is read whole.** Found by Item 4's check, in ark's
answer (`ark/requests/RESP-ui-layouts-numbered.md`): ark's drawings hold several elements on one line,
so it wrote `← 1.2, 1.3` and `← 2.1, 2.2, 2.3, 2.4`, and the reader took the first ID and dropped the
rest without a word — four of ark's seven callout IDs unchecked, and `← 2.1, 2.2, 2.3, 2.9` passed.
Reproduced the same day on ark's file. A callout is an arrow followed by one or more comma-separated
IDs; each is checked for dangling, counted by `query seq-refs`, and moved by `update renumber`.

## Item 1

The format, in the skill and in a spec beside `specs/seq-schema.md`: a UI layout file holds one or
more layouts, each a heading, a drawing, and a numbered element list; the numbers are steps in the
sequence grammar, read outside fences only. `minispecsdom.ParseUI` (or the name that fits): the
file as one document, its steps a view, held to the package's discipline — round-trip over all 44
real files, and whatever it cannot place reported as unread. hollow-table is the working example:
its element bullets, callouts and requirement-bearing lists are the shapes the format must fit, and
one of its layouts numbered by hand is the first fixture. Measured against today: the prose steps it
reads, the fenced labels it does not, and `validate`'s numbering checks over UI files
added without a report on the existing files, or with each report accounted for.

## Item 2

The comment grammar learns a `UI:` field, the harvest carries it, and `validate` checks every
`UI: ui-x.md#n.m` anchor resolves, as it does `Seq:` anchors today — one parse per file per run.
`query comment-patterns` and the skill's traceability section show it. Fire alarms for the field
being read and for a dangling anchor being reported.

## Item 3

The citation grammar widens from `seq-<name>.md#<id>` to UI files as well, so `query seq-refs` (or
the name that fits once it is not only sequences) finds every reference to a layout element, and
`update renumber` renumbers a UI file — splicing only the steps outside fences, so a drawing is
never touched.

## Item 4

A request to ark, written once Items 1 and 2 have landed: its search element's two layouts move from
`specs/ark-search.md` into a numbered `design/ui-*` file, the spec keeping the intent, and the code
that implements each element cites it with `UI:`. The move is ark's work; this part is the request
and the check that the tool reads ark's result cleanly.

*Sent 2026-11-30* as `requests/ui-layouts-numbered.md` (Bill's word), after `make install` put the
`493258c` build in `~/.claude/bin/minispec` (checksums matched). The part stays open until ark
answers and the tool reads its numbered file cleanly.

*Answered 2026-11-30* (`ark/requests/RESP-ui-layouts-numbered.md`): both layouts moved into
`design/ui-ark-search.md`, seven `UI:` citations in `ark-search-element.ts`, and a missing requirement
found by numbering (R4050, the overflow `[...]`). `validate` reported nothing, and ark's injections
showed the reader looking — except at callout lists, which is Item 5. The file round-trips here and
reads its nine steps cleanly; it closes this part once Item 5 lands.

*Closed 2026-11-30*, once `#144` landed: with a build of that tree, ark's `minispec validate` names
nothing in `design/ui-ark-search.md` — no `ui layout numbering`, no `missing ui anchors`, no dangling
callout — and its report is byte-identical to the installed build's, whose failures are ark's own
(markdown delimiters in `crc-BibleChunker.md` and `crc-CLI.md`). The reader finds all seven callout IDs,
and `2.9` written into the chip bar's list is reported. Ark's answer, that callout lists are read
whole, waits on an install and Bill's go.

## Item 5

The callout grammar reads a comma-separated list after the arrow (`← 2.1, 2.2, 2.3, 2.4`): every ID
is a callout with its own span, so `Dangling()` checks each, `query seq-refs` lists each as a
`callout` reference, and `update renumber` rewrites each through the map. Measured against ark's
`design/ui-ark-search.md`: the reader finds all seven callout IDs, and `← 2.1, 2.2, 2.3, 2.9` reports
`2.9` dangling. Item 4 closes when this lands and ark's file reads clean; the answer to ark says so.

