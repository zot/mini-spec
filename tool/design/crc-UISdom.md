# UISdom
**Requirements:** R653-657, R665, R669

The UI layout schema: the sequence reader's step grammar in UI mode, so a layout's number is read
from its heading, an element is a prose ID of two segments or more, and nothing inside a drawing is
a step; plus the callouts that point from a drawing into the list.

## Knows
- the sequence reader over the file, in UI mode (`Seq` with its `ui` switch)
- the callouts: each one's ID, line, and the span of its ID, so a renumber can rewrite it (R665)

## Does
- `ParseUI(src)`: the sequence reader in UI mode over the one base parse (R653)
- the Seq scan in UI mode: a heading line whose text begins with a single-segment ID and its dot is
  a layout step; any other line outside a fence is a step only when its ID has two segments or
  more; a fenced line is never a step (R654, R655)
- `Steps`, `Has`, `Duplicates`, `NumberingGaps`, `Malformed`, `Unread`: the sequence views, over
  the layouts and elements (R656)
- `Unheaded()`: elements whose first segment no layout heading carries (R656)
- `Callouts()` / `Dangling()`: on fenced lines, `←`, `◁` or `◀` followed by a step ID or a
  comma-separated list of them, each ID a callout with its own span; dangling when the file has no
  such step (R657, R669)

## Constraints
- **One grammar**: the step ID, its order and its contiguity are the sequence reader's; UI mode
  changes only which lines are steps
- **A view never mutates the document**

## Collaborators
- SeqSdom: the scan, the step grammar and every view, with its UI switch
- markdownDoc: the base parse and `inCode`
- Validate: reports every UI file's findings

## Sequences
- seq-ui.md
