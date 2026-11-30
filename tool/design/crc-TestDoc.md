# TestDoc
**Requirements:** R418-428, R445, R446, R542, R585, R597, R598, R666

The test-design file schema: embeds the markdown base, owns the document, and adds the
`## Test:` entry with its five alarm fields. The first reader over a design document rather
than a trajectory file.

## Knows
- its `Doc`, the markdown parser and its context
- its entries, in order, each with title, the five fields, its deviations and its line at parse time
- which level-2 headings did not read as tests

## Does
- a folding field ends at its last non-blank line, never at the blank lines before the next field or entry, so a write replacing it leaves the separator (R666)
- `ParseTestDoc`: parses with the base, finds each `## Test:` heading and its region, reads the
  field lines inside it — outside any code group — folding bodies to the next field line
- `Tests`, `Alarm(n)`, `Render`, `Doc`; `Unread`: non-test headings, deviant entries, and every
  group the context reports open or closing nothing, ordered by line
- `SetPulled(n, date, body, hash)`: replace with the old content folded as history, or insert after
  `Inject`, else after `Fire alarm`, on a line of its own, ending an unterminated field first;
  the `@alarm-hash:` line reconciled in the same window (R585)
- read the `@alarm-hash:` tag line into `AlarmHash`; any `@name:` line ends the field above it,
  so a tag under a folding `Pulled` is never folded in (R585)
- `AdoptHashes(hashes)`: an `@alarm-hash:` line directly above each named record's `Pulled`, all
  in one window, refusing a record that has none, already carries one, or deviates; nothing else
  is written (R597)
- `PulledLine()` on an entry: the 1-based line its `Pulled` field starts on, what the blame is read
  at (R598)
- `SetInject(n, sites, void)`: rewrite the sites; when `void`, demote the `Pulled` line to the
  history shape naming the old sites, in the same write
- `NumberAlarms`: `**Alarm:** <n>` above every unnumbered alarm's `Fire alarm`, from max+1
- after every write, re-reads the render and reads the write back on the numbered entry, or
  panics with `ReadBackError`

## Constraints
- **Bounded by the entry.** A write edits inside one entry's region and no byte outside it
- **A code group's lines are body**, read side and write side
- **Absence is data.** No `Pulled` is a prescription; no `Alarm` is unmigrated; neither is filled in
- **Refusal is decided before any marking**: `ErrNoAlarm`, `ErrNoInject`, `ErrEmptyInject`, and a
  `DeviationError` naming each doubled or malformed field
- **No judgment.** Sites are recorded, not resolved; freshness is the census's

## Collaborators
- schema.MarkdownParser, schema.Heading: the base
- BracketContext: `Enclosing` for the code-group test, and the unbalanced report
- Doc: `Split`, `Insert`, `Replace`, `Remove` inside `Mutate`; `Line`
- markdownDoc: `insertLine`, shared with Gaps and Requirements
- Deviation, DeviationError, Unread, mustReadBack: shared with the trajectory readers

## Sequences
- seq-testdoc.md
