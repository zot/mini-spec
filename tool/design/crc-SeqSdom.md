# SeqSdom
**Requirements:** R616-623, R626, R630-634, R654, R655, R667

The sequence diagram schema: embeds the markdown base, owns one sequence file's document, and
derives its numbered steps from that single parse when first asked for — fenced and prose lines
alike. The step grammar's one home, insertion letters included.

## Knows
- its `Doc`, the markdown parser and its context, through `markdownDoc`
- the source it was parsed from, once
- the steps once derived, in line order: each ID, its line, the span of its ID text, whether it
  sits in a fence; and the malformed lines, kept apart

## Does
- `ParseSeq(src)`: parses with the markdown base and derives nothing yet (R616)
- `Steps()`: each line whose first content after whitespace and the lane and tree characters is a
  step ID followed by whitespace or the line's end, in a fence or not (R617, R622)
- `parseStepID(tok)`: the grammar — dot-separated segments, each a number with at most one
  lowercase letter; one segment needs its trailing dot; two letters in a segment is malformed
  (R618)
- `Malformed()`: the lines a doubled letter keeps from being steps (R618)
- `CompareStepIDs(a, b)`: segment by segment, number then letter, no letter first (R619)
- `NumberingGaps()`: under each parent the numbers from 1 and the letters after each number from
  `a`, with no gap; a lettered step stands for its bare number (R620)
- `Duplicates()` / `Has(id)`: an ID on two lines is a duplicate; every occurrence stays a step
  (R621)
- `StepWithin(id, root)`: root's segments begin id, letters included, so `2.3` holds `2.3.2a.1` and never `2.30` or `2.3a` (R626)
- `BareSteps()`: fenced lines that are a bare integer alone or before an arrow — a top-level step without its dot, named and not read; any other bare integer in a drawing is drawing (R667)
- `Unread()`: groups the base parse left open (R623)
- `ParseStepMap(text)` / `MapStepID(id, roots)`: the map's entries, and the one place an ID moves
  — by the root holding it, its segments replaced and the rest kept (R630)
- `Moves(roots)`: the map checked against the file — a source nothing is within, a source within
  another, a target the grammar refuses or of another depth, two steps on one ID — and every step
  it moves, in ID order (R631)
- `OpenMap(step)`: that step and its later siblings, up one by number or by letter (R632)
- `Renumber(roots)`: the one write — each moved ID spliced into its span, the padding traded by
  the width rules, the render read back; returns the width changes (R633, R634)

- the `ui` switch: in UI mode the scan reads layout headings and multi-segment prose IDs, never a
  fenced line, and the renumber read-back parses in the same mode (R654, R655)

## Constraints
- **A view never mutates the document**: the steps read the one base render (R622)
- **The one write reads itself back**: every step at its new ID, in line order, or a
  `ReadBackError` and nothing written (R634)
- **Prose and drawing are content**: nothing outside a step is reported but an unclosed group
  (R623)

## Collaborators
- markdownDoc: the base parse, `inCode`, and the render every view reads
- Parser: `parser.ParseSeqDoc` is a file-path wrapper over it
- Renumber: the `update renumber` verb writes through `Renumber`

## Sequences
- seq-renumber.md
