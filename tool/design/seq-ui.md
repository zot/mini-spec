# Sequence: reading a UI layout's numbers
**Requirements:** R653, R654, R655, R656, R657, R658, R662, R663, R664, R665

1. `ParseUI(src)`: the sequence reader in UI mode
   1.1. Parse with the markdown base
2. `Steps()`: scan every line once
   2.1. A line inside a fence → never a step
   2.2. A heading line: strip its `#` marks; text beginning with a single-segment ID and its dot →
        a layout step
   2.3. Any other line: after whitespace and the lane and bullet characters, an ID of two segments
        or more followed by whitespace or the line's end → an element step; a single segment → prose
   2.4. A doubled letter → malformed, as in a sequence diagram
3. `Unheaded()`: each element whose first segment is no layout step's ID
4. `Callouts()`: each fenced line's `←`, `◁` or `◀` followed by an ID
   4.1. `Dangling()`: a callout whose ID `Has` not
5. `validate`, every `ui-*.md` and `manifest-ui*.md` once: gaps, duplicates, malformed, unheaded and
   dangling, one line per file
6. `validate`, every harvested comment's `UI:` item
   6.1. The file is not in `design/` → a missing design ref
   6.2. A fragment the file's UI reader (5's parse) does not hold → a missing UI anchor
7. `query seq-refs ui-x.md#2`: as for a sequence file, by segment
   7.1. Code: each harvested comment's `UI:` items
   7.2. Markdown: each bare `ui-<name>.md#<id>` or `manifest-ui<name>.md#<id>` token
   7.3. The UI file's own callouts → references of the form `callout`
8. `update renumber ui-x.md --open 2.3`: as for a sequence file, through `ParseUI`
   8.1. Citations spliced first, then each callout naming a moving element (`calloutMoves`)
   8.2. Then the headings and prose elements, read back in UI mode
