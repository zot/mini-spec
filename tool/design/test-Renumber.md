# Test Design: Renumber
**Source:** crc-Renumber.md

## Test: the steps and every reference move, history and code outside comments stay
**Purpose:** R635, R636, R637
**Input:** a fixture git repository: `design/seq-x.md` with steps `1.`, `1.1`, `1.2`, `1.2.1`, `1.3`; a Go file whose comment cites `seq-x.md#1.2.1` and `seq-x.md#1.3` and whose string literal holds `"seq-x.md#1.2"`; `specs/a.md` citing `seq-x.md#1.2` and `seq-x.md#1.2.7`, a step the file lacks within a moving one; `DONE.md` and `carves/done/c.md` citing `seq-x.md#1.2`; renumbered `--open 1.2`
**Expected:** the file's steps read `1.1`, `1.3`, `1.3.1`, `1.4`; the comment cites `1.3.1` and `1.4`; the string literal is as it was; `specs/a.md` cites `1.3`; `seq-x.md#1.2.7` reported not found and left; a citation outside every moving step, such as `1.9`, is none of the renumber's business; `DONE.md` and the carve kept, listed as history
**Refs:** crc-Renumber.md
**Code:** internal/update/renumber_test.go
**Alarm:** 1
**Fire alarm:** treat no file as history. Red: `DONE.md` and the done carve are rewritten to `1.3`, rewriting what the step meant then.
**Inject:** internal/update/renumber.go:isHistory
@alarm-hash: 1784afd622efe327
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: with no file treated as history, DONE.md and the done carve were rewritten to seq-x.md#1.3; restore byte-clean

## Test: only what another branch added since its merge base refuses
**Purpose:** R638
**Input:** the fixture repository with a branch `carry` made from main and left alone, and a branch `adds` that commits a document citing `seq-x.md#1.2`; renumbered `--open 1.2`, then with `adds` deleted
**Expected:** refused naming `adds`, its file, line and citation, and not `carry`; nothing written; with `adds` gone, the renumber succeeds though `carry` cites `1.2` in every file main does
**Refs:** crc-Renumber.md, crc-Git.md
**Code:** internal/update/renumber_test.go
**Alarm:** 2
**Fire alarm:** read each branch whole instead of its lines added since the merge base. Red: `carry` refuses too, as it would have on five of this repository's six branches, the branch refusal the carve asks an alarm for.
**Inject:** internal/project/git.go:Git.AddedSince
@alarm-hash: 9103fe88d9bbde14
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: with each branch diffed from the empty tree instead of its merge base, the renumber refused on 15 citations, carry's included; restore byte-clean

## Test: a refusal anywhere writes nothing anywhere
**Purpose:** R639
**Input:** the fixture repository, with `specs/a.md` changed on disk between the plan and the write, through the test seam `renumberBeforeWrite`
**Expected:** refused naming that file; the sequence file and every other reference file byte for byte as they were
**Refs:** crc-Renumber.md
**Code:** internal/update/renumber_test.go
**Alarm:** 3
**Fire alarm:** write each file as soon as it renders instead of handing all to `EditFiles`. Red: the sequence file, first in order, is renumbered while its references are not, the all-or-nothing write the carve asks an alarm for.
**Inject:** internal/update/renumber.go:Update.Renumber
@alarm-hash: 9db917829fa60825
**Pulled:** 2026-11-30 — rang, by hand at #141, re-pulled because #141 changed Update.Renumber (it reads UI files and moves callouts): with each file written as soon as it rendered, design/seq-x.md was renumbered before the refusal, which then named it instead of specs/a.md; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #135: with each file written as soon as it rendered, design/seq-x.md was renumbered before the refusal, which then named it instead of specs/a.md; restore byte-clean

## Test: the report lists every width change, and a dry run writes nothing
**Purpose:** R640
**Input:** the fixture repository with a fenced diagram whose two `1.9` lines can (three spaces after) and cannot (one space after, none before) absorb a widening, renumbered `1.9=1.10` once with `--dry-run` and once without
**Expected:** both reports list the same moves, references, absorbed and unabsorbed lines with their old and new text and fence; the dry run leaves every file byte for byte as it was
**Refs:** crc-Renumber.md
**Code:** internal/update/renumber_test.go
**Alarm:** 4
**Fire alarm:** leave lines the trade could not absorb out of the report. Red: the unabsorbed list is empty while the line grew, the width report the carve asks an alarm for.
**Inject:** internal/update/renumber.go:widthLists
@alarm-hash: c47660b745de1fff
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: with unabsorbed lines left out of the report, the unabsorbed list was empty in the dry run and the real one while 1.10 tight grew; restore byte-clean

## Test: a UI layout renumbers its prose and leaves its drawing alone
**Purpose:** R664
**Input:** a fixture repository whose `design/ui-a.md` has `### 1. A`, a drawing holding the label `│ 1.2 total │`, then elements `1.1`, `1.2`, `1.3`, and a spec citing `ui-a.md#1.2`; renumbered `--open 1.2`
**Expected:** the elements read `1.1`, `1.3`, `1.4`; the drawing's label line is byte for byte as it was; the spec cites `ui-a.md#1.3`
**Refs:** crc-Renumber.md
**Code:** internal/update/renumber_test.go
**Alarm:** 5
**Fire alarm:** read a UI file with the sequence reader. Red: the drawing's `1.2` label is a step too, and the drawing is renumbered with the list.
**Inject:** internal/update/renumber.go:Update.Renumber
@alarm-hash: 9db917829fa60825
**Pulled:** 2026-11-30 — rang, by hand after simplification at #141: with the UI file read by the sequence reader, the drawing's 1.2 label was a step and was renumbered with the list; restore byte-clean

## Test: a callout moves with its element
**Purpose:** R665
**Input:** the same fixture with the callout `← 1.2` beside the drawing, renumbered `--open 1.2`
**Expected:** the callout reads `← 1.3` and `UI.Dangling()` is empty after the write; the report lists it with the references, form `callout`
**Refs:** crc-Renumber.md
**Code:** internal/update/renumber_test.go
**Alarm:** 6
**Fire alarm:** leave the callouts as they are. Red: the callout still names `1.2`, which no element holds after the shift, so it dangles.
**Inject:** internal/update/renumber.go:calloutMoves
@alarm-hash: 477c2a2f9fcaf24c
**Pulled:** 2026-11-30 — rang, by hand after simplification at #141: with callouts left as they were, the callout still named 1.2, dangling after the shift, and the report listed no callout; restore byte-clean
