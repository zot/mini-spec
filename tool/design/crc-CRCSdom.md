# CRCSdom
**Requirements:** R605-612

The CRC card schema: embeds the markdown base, owns one card's document, and derives the
name, the Requirements field and the sections from that single parse when each is first asked
for. The fourth design-document reader, on the same base as TestDoc, Gaps and Requirements.

## Knows
- its `Doc`, the markdown parser and its context, through `markdownDoc`
- the source it was parsed from, once, which every view reads
- each view once derived: the name, the field with its line, the sections in order with
  their kind, title, items and line, and what could not be read

## Does
- `ParseCRC(src)`: parses with the markdown base and derives nothing yet (R605, R611)
- `Name()`: the first level-1 heading outside a code group (R606)
- `Requirements()`: the first field line outside a code group, through `RequirementsField`
  (R607)
- `RequirementsField(field)`: the requirement-list grammar's one home — the head list, then
  each comma token that is itself a whole list, the rest kept as written (R607)
- `Sections()` / `Section(kind)`: each `##` heading to the next heading of level 1 or 2, deeper
  headings inside it, kind by exact title, any other title an other section (R608)
- items: a column-0 bullet with its indented continuation lines folded on single spaces (R609)
- `Sequences()`: each Sequences item through its last `.md` (R610)
- `Unread()`: a second field line and groups never closed; the preamble is content (R612)

## Constraints
- **A view never mutates the document.** Each reads the one base render, so the order views are
  asked for cannot change an answer or a byte (R611)
- **An other section is content, not damage**: kept by its title, never reported unread (R608)

## Collaborators
- markdownDoc: the base parse, `inCode`, and the render every view reads
- sdom: `ParseRequirementList`, the grammar under the field
- Parser: `parser.RequirementsField` delegates to `RequirementsField`
