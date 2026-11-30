# Carve: design.md onto sdom — one parse, Gaps, Artifacts and Documentation as views

The sub-carve for [sdom.md](../sdom.md) Item 4.5: design.md is read twice and written by a regex.
`minispecsdom.ParseGaps` parses the whole file through the markdown base but reads only `## Gaps`;
`parser.ParseArtifacts`, a 117-line line scanner with five regexes, reads `## Artifacts` on its own;
and `update check` / `uncheck` rewrite a checkbox by first-match regex anywhere in any file. The
sdom carve decided the target (Bill, 2026-09-18): **one model per file, its sections typed views,
order-independent re-granulation passes over one base parse**, with a fire alarm for confluence.
4.1's standalone Gaps reader folds in here.

**Provenance.** Reached 2026-11-30 as the sdom carve's next open part, after 4.4 finished
([seq-diagrams.md](seq-diagrams.md)). Measured that day:

- **Readers.** `parser.ParseArtifacts` has three consumers: `query artifacts` (`Query.Artifacts`),
  `validate`'s coverage and code-file checks (through `Query.Artifacts`), and one CLI path
  (`cli.go`, the phase report). `ParseGaps` has its own callers in `update`, `pending`, `query` and
  `validate`, each parsing the file again.
- **The writer.** `update check` and `uncheck` take any file and change the first line two
  regexes match — inside a fence or another section included — and write with `os.WriteFile`, no
  temp file and no read-back. Every other design-document writer now goes through a reader.
- **A dropped state.** An entry with no `→` (a sequence or document with no code file) keeps no
  checkbox: the scanner records the mark only on code files. `seq-alarm-freshness.md` is `[ ]`
  here and `query artifacts` prints it with no state at all. 10 such entries here, none in ark.
- **Corpus.** 103 entries here and 331 in ark, every one inline (`- [x] crc-X.md → a.go, b.go`).
  The legacy nested form (`- crc-X.md` then `  - [x] a.go`) appears **0 times** in both. Every
  line of both Artifacts sections is an entry, a `###` heading or blank, so the scanner skips
  nothing today. `## Documentation` (`- [x] docs/user-manual.md`) has no reader at all; nothing
  reads `## Intent`.

## Status

- [x] ~~**Item 1 — `minispecsdom.ParseDesign`: one parse, Gaps, Artifacts and Documentation as views.**~~ **LANDED (2026-11-30 — `#136`.)**
- [x] ~~**Item 2 — the readers move onto it, one parse per run.**~~ **LANDED (2026-11-30 — `#137`.)**
- [x] ~~**Item 3 — `update check` and `uncheck` write through the views, design.md only.**~~ **LANDED (2026-11-30 — `#138`.)**

## Decisions

**Ordering (Daneel, 2026-11-30), worked in that order at Bill's word, item by item.** Reader, then its consumers, then the writer:
Item 2's parity measurement needs Item 1, and Item 3 addresses an entry the views define.

**DECIDED (Bill, 2026-11-30): the legacy nested form is dropped and named.** One grammar, inline
entries only; a nested line is reported as unread, never skipped, so a project still writing it
learns why. Measured 0 uses in either repository.

**DECIDED (Bill, 2026-11-30): `check` and `uncheck` reach design.md entries only.** The item is
addressed structurally, as an entry of the Artifacts or Documentation view; anything else is
refused by name. The general any-file form goes.

**DECIDED (Bill, 2026-11-30): Documentation is a view, Artifacts' sibling.** Same entry shape with
no code files, so `update check design.md docs/user-manual.md` keeps working through it.

**DECIDED (Bill, 2026-11-30): no Intent view until one is earned.** Nothing reads Intent; Gaps,
Artifacts and Documentation are the views with consumers.

## Item 1

`minispecsdom.ParseDesign(src)`: design.md parsed once by the markdown base, with `Gaps()`,
`Artifacts()` and `Documentation()` as lazy views over that one parse — each a pass over its own
`##` region, so they never contend for nodes. Held to the package's discipline: parse then render
reproduces both repositories' design.md byte for byte; whatever a view cannot place — a nested
legacy line, a stray line in a section — is reported as unread with its line, never dropped.

- **An Artifacts entry** carries its design file, its checkbox, its code files (backquoted or not,
  as written), its line, and the span of its mark, **with or without an arrow** — the dropped state
  above is read. A `###` heading inside the section is a group, not an entry.
- **A Documentation entry** is the same shape with no code files.
- **Gaps** keeps its reader and its writes; whether `ParseGaps(src)` becomes
  `ParseDesign(src).Gaps()` or the view wraps the existing type is this item's call (4.1's body
  left it to whoever lands 4.5).
- **Confluence is alarmed**, as the sdom carve requires of every multi-view model: the views
  applied in every order give the same DOM and the same entries.

## Item 2

`parser.ParseArtifacts` becomes a file-path wrapper over Item 1, as the other converted kinds'
parsers did, and the readers that parse design.md more than once in a run read it once. Measured
before and after on both repositories: `query artifacts` and `validate`'s report are identical,
except for what the dropped state hid — the 10 arrowless entries now carry their mark, and
whatever `validate` says about an unchecked one is listed and accounted for.

## Item 3

`update check design.md <item>` and `uncheck` find the item as an entry of the Artifacts or
Documentation view and set its mark through the model: temp file and rename, read back, an
unchanged mark not written (R586 stands). Any other file, or an item no entry names, is refused
naming it. `specs/updates.md`'s "check a checkbox in the specified file" is superseded at its
source. Fire alarms for the first-match hazard (an item named in a fence or in another section
must not be the one changed) and for the read-back.
