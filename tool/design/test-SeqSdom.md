# Test Design: SeqSdom
**Source:** crc-SeqSdom.md

## Test: every real sequence file round-trips and reads its steps as the old reader did
**Purpose:** R616, R617, R622
**Input:** every `seq-*.md` in this repository's `tool/design/`, and ark's when `~/work/ark/design` exists
**Expected:** each renders byte for byte as read; its steps without a letter are exactly the lines an independent copy of the old regex matches, ID for ID and line for line, and every lettered step is a line the old regex could not read (17 in ark on 2026-11-29: `seq-reconcile.md` 2.3.2a and `seq-luhmann-supervisor.md`'s 16, a count first written as 18 and corrected when the reader found 17); nothing is unread beyond what the markdown base reports
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 1
**Fire alarm:** skip lines inside a code group, as the CRC reader does. Red: every fenced step is lost, 253 here and 979 in ark.
**Inject:** internal/minispecsdom/seq.go:Seq.readLine
@alarm-hash: 684ce577bc0b708e
**Pulled:** 2026-11-30 — rang, by hand at #139, re-sited from Seq.scan to Seq.readLine, where the line logic moved: with lines inside a code group skipped in sequence mode too, seq-alarm-freshness.md's fenced steps were lost against the old reader; restore byte-clean
*Pulled at `internal/minispecsdom/seq.go:Seq.scan` — 2026-11-29 — rang, by hand after simplification at #132: with lines inside a code group skipped, every fenced step was lost against the old reader, starting old 1.4 new nothing in seq-alarm-freshness.md; restore byte-clean — and the site has since moved, so this is history rather than a record.*

## Test: the step grammar reads what it says and names what it refuses
**Purpose:** R617, R618
**Input:** a fixture of lines: `1.`, `1.1`, `1.1.1.`, `2.3.2a`, `2.3a.2`, `2a.`, a lane-prefixed `│  1.4 step`, `1 prose`, `1.4: colon`, `2.3.2aa step`, and a prose step list outside any fence
**Expected:** steps `1`, `1.1`, `1.1.1`, `2.3.2a`, `2.3a.2`, `2a`, `1.4`, and the list's steps marked not in a fence; `1 prose` and `1.4: colon` are neither steps nor malformed, since a single segment needs its dot and an ID needs whitespace after it; `2.3.2aa` is malformed and not a step
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 2
**Fire alarm:** let a segment carry any number of letters. Red: `2.3.2aa` becomes a step and nothing is malformed.
**Inject:** internal/minispecsdom/seq.go:parseStepID
@alarm-hash: 82709ae43c0866a2
**Pulled:** 2026-11-29 — rang, by hand after simplification at #132: with any number of letters allowed on a segment, 2.3.2aa became a step and nothing was malformed; restore byte-clean

## Test: order and contiguity count letters, and a lettered run stands alone
**Purpose:** R619, R620
**Input:** pairs to order; files whose steps are `1, 1.1, 1.3`; `1, 1.1, 1.1a, 1.1c`; `1, 2a, 3`; and ark's alternatives shape `1, 1.1, 1.2a, 1.2b, 1.2b.1`
**Expected:** `2.3` < `2.3a` < `2.3b` < `2.4` and `2.3a` < `2.3a.1` < `2.3b`; gaps `1.2`; `1.1b`; `2`; and none, since `1.2a` stands for `1.2`
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 3
**Fire alarm:** count a number present only when its bare step is written. Red: the alternatives shape reports gap `1.2`, and ark's supervisor diagram would fail as written.
**Inject:** internal/minispecsdom/seq.go:Seq.NumberingGaps
@alarm-hash: c9902b85fe1a43c0
**Pulled:** 2026-11-29 — rang, by hand after simplification at #132: with a number counted present only when its bare step is written, steps 1, 2a, 3 reported gap 2; restore byte-clean

## Test: a duplicate is a duplicate, and a letter is not one
**Purpose:** R621
**Input:** a file with `2.3.2` twice, and `2.3.2a` once; and one with `2.3.2` and `2.3.2a` once each
**Expected:** duplicates `2.3.2` alone, every occurrence a step, `Has("2.3.2a")` true; and no duplicates in the second. The second file was added when the first stayed green under this alarm's injection: there the collision fired on the true duplicate, so the report could not tell the difference
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 4
**Fire alarm:** key steps by their numbers alone, dropping the letter. Red: `2.3.2` and `2.3.2a` collide and `2.3.2a` is reported a duplicate.
**Inject:** internal/minispecsdom/seq.go:Seq.Duplicates
@alarm-hash: 7c715529af1ac502
**Pulled:** 2026-11-29 — rang, by hand after simplification at #132, on the second pull: the first stayed green because the fixture collision fired on the true duplicate, so a file with 2.3.2 and 2.3.2a once each was added, and with steps keyed by their numbers alone it reported duplicates 2.3.2a where none were wanted; restore byte-clean

## Test: a step's span is its ID's own bytes
**Purpose:** R622
**Input:** the grammar fixture
**Expected:** for every step, the source bytes at its span equal its ID: `1.4` for `│  1.4 step`, `1.1.1` for `1.1.1.`, the trailing dot never inside
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 5
**Fire alarm:** end the span after the trailing dot. Red: `1.1.1.` where `1.1.1` was wanted, and Item 4's splice would eat the dot.
**Inject:** internal/minispecsdom/seq.go:Seq.readLine
@alarm-hash: 684ce577bc0b708e
**Pulled:** 2026-11-30 — rang, by hand at #139, re-sited from Seq.scan to Seq.readLine: with the span ended one byte late, 1. read where 1 was wanted, and 1.1 with its space; restore byte-clean
*Pulled at `internal/minispecsdom/seq.go:Seq.scan` — 2026-11-29 — rang, by hand after simplification at #132: with the span ending after the trailing dot, 1.1.1. was read where 1.1.1 was wanted, on every dotted step of the fixture; restore byte-clean — and the site has since moved, so this is history rather than a record.*

## Test: a step is within another by segment
**Purpose:** R626
**Input:** pairs: `2.3` in `2.3`; `2.3.3`, `2.3.2a.1` in `2.3`; `2.3.2a.1` in `2.3.2a`; `2.30`, `2.3a`, `2` in `2.3`; `2.3a.1` in `2.3a`; the malformed `2.3.2aa` in `2.3`; `2a.1` in `2`
**Expected:** within, within, within, within; not, not, not; within; not; not
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 6
**Fire alarm:** compare IDs as strings, `strings.HasPrefix(id, root)`. Red: `2.30` and `2.3a` are within `2.3`, so a renumber would move steps that are not beneath it.
**Inject:** internal/minispecsdom/seq.go:StepWithin
@alarm-hash: a3dee999d219fbfc
**Pulled:** 2026-11-30 — rang, by hand after simplification at #134: with StepWithin comparing IDs as strings, 2.30 and 2.3a were within 2.3 and 2a.1 within 2; restore byte-clean

## Test: a map root carries its subtree, by segment
**Purpose:** R630
**Input:** `ParseStepMap("2.3.3=2.3.4,2.3.2a=2.3.3")`, and `MapStepID` over `2.3.3`, `2.3.3.1`, `2.3.3a`, `2.3.2a.1`, `2.30`, `2.3.2`; and the malformed maps `2.3.3`, `2.3.3=`, `=2.3.4`, `2.3.3=2.3.4,`
**Expected:** two entries in order; `2.3.4`, `2.3.4.1`, `2.3.3a` unchanged, `2.3.3.1`, `2.30` unchanged, `2.3.2` unchanged; each malformed map refused naming its entry
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 7
**Fire alarm:** move only an ID equal to a source. Red: `2.3.3.1` stays where it was while its parent moves, the subtree rule the carve asks an alarm for.
**Inject:** internal/minispecsdom/seq.go:MapStepID
@alarm-hash: f6df52f33420b914
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: with only an ID equal to a source moved, 2.3.3.1 and 2.3.2a.1 stayed where they were; restore byte-clean

## Test: the map is checked against the file before anything moves
**Purpose:** R631
**Input:** a file with steps `2.3.1`, `2.3.2`, `2.3.2a`, `2.3.3`, `2.3.3.1`, `2.3.4`; maps: `2.3.3=2.3.4,2.3.4=2.3.5`; `2.3.9=2.3.10`; `2.3=2.4,2.3.3=2.3.5`; `2.3.3=2.3.4a.1`; `2.3.3=2.3.3aa`; `2.3.2=2.3.5,2.3.3=2.3.5`; `2.3.3=2.3.4`
**Expected:** the shift lists `2.3.3`→`2.3.4`, `2.3.3.1`→`2.3.4.1`, `2.3.4`→`2.3.5` in ID order; then refusals naming, in turn, a source nothing is within, a source within another, a target of another depth, a target the grammar refuses, two sources onto one target, and a target meeting `2.3.4`, which is not moving
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 8
**Fire alarm:** drop the check that no two distinct steps end on one ID. Red: `2.3.2=2.3.5,2.3.3=2.3.5` is accepted, the map check the carve asks an alarm for.
**Inject:** internal/minispecsdom/seq.go:Seq.Moves
@alarm-hash: b7e0064a35a932d6
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: with the collision check dropped, 2.3.2=2.3.5,2.3.3=2.3.5 and 2.3.3=2.3.4 onto a step not moving were both accepted; restore byte-clean

## Test: opening a gap moves the later siblings, by number or by letter
**Purpose:** R632
**Input:** a file with `2.3.2`, `2.3.3`, `2.3.3a`, `2.3.3a.1`, `2.3.4`, `2.4`; `OpenMap("2.3.3")`, `OpenMap("2.3.3a")`, `OpenMap("2.3.9")`; and a file with `1.1z`, `OpenMap("1.1z")`
**Expected:** `2.3.3=2.3.4`, `2.3.3a=2.3.4a`, `2.3.4=2.3.5`, nothing under `2.4` or `2.3.2`; `2.3.3a=2.3.3b`; a refusal naming `2.3.9`; a refusal for the letter past `z`
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 9
**Fire alarm:** shift by number whatever the step. Red: `--open 2.3.3a` moves `2.3.3a` to `2.3.4a` and collides nothing it should, renumbering past the step asked.
**Inject:** internal/minispecsdom/seq.go:Seq.OpenMap
@alarm-hash: bb193e9afdf8f113
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: with every step shifted by number, --open 2.3.3a moved 2.3.3, 2.3.3a and 2.3.4, and 1.1z was not refused; restore byte-clean

## Test: a splice trades padding by the width rules and nothing else moves
**Purpose:** R633
**Input:** a fixture with a fenced diagram and a prose step list: `│  2.9   text` (two spaces after), `│  2.9 text` (one, spaces before), `2.9. text` in prose with one space after its dot and indentation before, `   2.9.  text` in prose, `2.10   text` narrowed, `2.10` ending its line; renumbered `2.9=2.10` or `2.10=2.9` as each needs
**Expected:** the following spaces taken where two or more follow, the text's column kept; the leading space taken inside the fence; nothing taken in prose with one space, the line one longer and reported unabsorbed; a narrowed ID padded with a space after it, and not at a line's end; every other byte of the fixture as it was
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 10
**Fire alarm:** take a leading space outside a fence too. Red: the prose step's indentation shrinks, changing markdown's nesting, and the line is reported absorbed.
**Inject:** internal/minispecsdom/seq.go:splicePlan
@alarm-hash: fac612ad73042d00
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135, on the second pull: the first fixture had no indented prose line short of following spaces, so its prose line was indented; with a leading space taken outside a fence too, the splice failed with `sdom: Split is defined for *Text, got *sdom.Indent` — red by a crash on markdown's indentation node rather than by the shrunken indentation the record predicts; restore byte-clean

## Test: every real sequence file renumbers and reads itself back
**Purpose:** R633, R634
**Input:** every `seq-*.md` in this repository's `tool/design/`, and ark's when `~/work/ark/design` exists: each file's first top-level step opened with `OpenMap`, then the map reversed
**Expected:** each write reads back with every step at its new ID in line order; reversed, each file is byte for byte as it was, except where a width trade could not be undone, which the test names
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 11
**Fire alarm:** skip the last moved step's splice. Red: the read-back finds it at its old ID and the write panics with a `ReadBackError`, which the test reports instead of a silent half-renumbered file.
**Inject:** internal/minispecsdom/seq.go:Seq.Renumber
@alarm-hash: 922f7e6704a11f0a
**Pulled:** 2026-11-30 — rang, by hand at #139, re-pulled because #139 changed Seq.Renumber's read-back to parse in its own mode: with the last moved step's splice skipped, the read-back panicked naming the wanted and the found IDs; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #135: with the last moved step's splice skipped, the read-back panicked with a ReadBackError naming the wanted and the found IDs; restore byte-clean

## Test: a bare top-level step is named, and drawing is not
**Purpose:** R667
**Input:** a fixture after ark's report: a fence holding `3 |--POST /search/related----->|`, `4` alone above `|--POST--->|`, `| 200 OK [{...}] |`, `│ 1 rotated label`, and `250  // a comment`; and a prose line `3 people came`
**Expected:** bare steps at the `3 |--POST` and `4` lines, neither read as a step; nothing for the status code, the box label, the offset column or the prose line
**Refs:** crc-SeqSdom.md
**Code:** internal/minispecsdom/seq_test.go
**Alarm:** 12
**Fire alarm:** name any fenced line that opens with a bare integer. Red: `250  // a comment` is reported, the drawing the narrow rule exists to leave alone — 16 such lines measured across the projects on 2026-11-30.
**Inject:** internal/minispecsdom/seq.go:Seq.BareSteps
@alarm-hash: 5fb65d90767be951
**Pulled:** 2026-11-30 — rang, by hand after simplification at #143: with any fenced line opening with a bare integer named, the status code 200, the box label 1 and the offset 250 were reported beside 3 and 4; restore byte-clean
