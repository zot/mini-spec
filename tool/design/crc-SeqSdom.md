# SeqSdom
**Requirements:** R616-623, R626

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
- `Unread()`: groups the base parse left open (R623)

## Constraints
- **A view never mutates the document**: the steps read the one base render (R622)
- **Prose and drawing are content**: nothing outside a step is reported but an unclosed group
  (R623)

## Collaborators
- markdownDoc: the base parse, `inCode`, and the render every view reads
- Parser: `parser.ParseSeqDoc` moves onto it in `carves/seq-diagrams.md` Item 2
