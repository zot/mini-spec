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
**Inject:** internal/minispecsdom/seq.go:Seq.scan
@alarm-hash: 7491d08af2c99f24
**Pulled:** 2026-11-29 — rang, by hand after simplification at #132: with lines inside a code group skipped, every fenced step was lost against the old reader, starting old 1.4 new nothing in seq-alarm-freshness.md; restore byte-clean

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
**Inject:** internal/minispecsdom/seq.go:Seq.scan
@alarm-hash: 7491d08af2c99f24
**Pulled:** 2026-11-29 — rang, by hand after simplification at #132: with the span ending after the trailing dot, 1.1.1. was read where 1.1.1 was wanted, on every dotted step of the fixture; restore byte-clean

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
