# Test Design: CRCSdom
**Source:** crc-CRCSdom.md

## Test: every real card round-trips and reads whole
**Purpose:** R605, R606, R608, R612
**Input:** every `crc-*.md` in this repository's `tool/design/`, and ark's when `~/work/ark/design` exists
**Expected:** each renders byte for byte as read; each has a name, all four standard sections are found where the census found them, and no card reports an unread line beyond what the shared markdown base reports (ark's cards carry bare `*` the base reports as never closed, which is their content, not this reader's)
**Refs:** crc-CRCSdom.md
**Code:** internal/minispecsdom/crc_test.go
**Alarm:** 1
**Fire alarm:** end a section at the next heading of any level, as the requirements reader does, so ark's `###` sub-headings split sections. Red: a card's `Does` section loses items, or unread lines appear.
**Inject:** internal/minispecsdom/crc.go:CRC.scanSections
@alarm-hash: 6dd5c3d43db80bf9
**Pulled:** 2026-11-29 — rang, by hand after simplification at #129: with a level-3 heading closing the section, ark's crc-LuhmannCLI, crc-LuhmannEvents and crc-Monitor each read Does has no items; restore byte-clean

## Test: a card's parts read as written
**Purpose:** R606, R607, R608, R609, R610, R612
**Input:** a fixture card: a name, a field `R5-7, R9, see crc-X.md`, Knows with a folded two-line item, Does, Collaborators, Sequences listing `seq-a.md` and `seq-b.md: why`, a `## Constraints` section with a `### Detail` inside, a second field line, a bullet before the first section, and a fenced `## Knows` inside Does
**Expected:** the name; refs `5, 6, 7, 9` and others `see crc-X.md`; five sections with the fenced heading not among them; the folded item one text; Sequences `seq-a.md`, `seq-b.md`; Constraints an other section holding the `###`; unread exactly the second field line, the early bullet being preamble content
**Refs:** crc-CRCSdom.md
**Code:** internal/minispecsdom/crc_test.go
**Alarm:** 2
**Fire alarm:** read the field's refs with a comma split and `R\d+`, dropping range members. Red: refs `5, 9`, missing 6 and 7.
**Inject:** internal/minispecsdom/crc.go:RequirementsField
@alarm-hash: b8bde0257433ae85
**Pulled:** 2026-11-29 — rang, by hand after simplification at #129: with a comma split reading only R and digits, field refs [9] others [R5-7 see crc-X.md], and the parser's range test failed beside it; restore byte-clean. A first attempt failed to build and was not counted

## Test: the views are order-free
**Purpose:** R611
**Input:** the fixture card parsed afresh for each of the 24 orders of reading the name, the field, the sections and the unread lines
**Expected:** the same answers in every order, and the render equal to the source after each
**Refs:** crc-CRCSdom.md
**Code:** internal/minispecsdom/crc_test.go
**Alarm:** 3
**Fire alarm:** have the sections view begin its walk where the last view to walk stopped, sharing one cursor. Red: in orders that read the unread lines first, which walk to the end, the sections come back empty. (Sharing the field view's stop alone cannot ring: the field is on line 2, above every section.)
**Inject:** internal/minispecsdom/crc.go:CRC.scanSections
@alarm-hash: 6dd5c3d43db80bf9
**Pulled:** 2026-11-29 — rang, by hand after simplification at #129: with the sections view starting where the unread view stopped, every order reading unread before sections got sections []; restore byte-clean

## Test: Sequences reads the bullet's own line
**Purpose:** R610
**Input:** a card whose Sequences item `- seq-c.md` continues on an indented line mentioning `seq-d.md`
**Expected:** Sequences `seq-c.md` alone, as the regex reader read it, while the item's folded text carries both
**Refs:** crc-CRCSdom.md
**Code:** internal/minispecsdom/crc_test.go
**Alarm:** 4
**Fire alarm:** read Sequences from the folded text. Red: `seq-c.md see also seq-d.md` where `seq-c.md` was wanted. Found past the list: the suite stayed green under exactly this injection until this test existed.
**Inject:** internal/minispecsdom/crc.go:CRC.Sequences
@alarm-hash: 0ddd952b1e563a69
**Pulled:** 2026-11-29 — rang, by hand after simplification at #129: with Sequences read from the folded text, sequences [seq-c.md see also seq-d.md], want [seq-c.md]; found past the list, where the suite had stayed green under the same injection; restore byte-clean
