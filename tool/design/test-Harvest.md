# Test Design: Harvest
**Source:** crc-Harvest.md

Temporary trees and in-memory sources; no fixtures beyond what each test writes. Traceability
comments in fixtures are built from the language's comment style rather than written as
literals, so no test string reads as a traceability comment to a harvester scanning this file.

## Test: a comment is found with its line and fields
**Purpose:** the happy path, replacing the regex harvester's "found" test
**Input:** a Go file whose third line is a comment `CRC: crc-Store.md | Seq: seq-crud.md#1.4 | R4, R5-7`
**Expected:** one comment at line 3 with CRC `crc-Store.md`, Seq `seq-crud.md` step `1.4`, refs
R4, R5, R6, R7 in the `Rn` spelling, and its text the comment as written; a `/* … */` comment
spanning two lines has text on one line, its newline collapsed to a space
**Refs:** seq-harvest.md#2.4 — R513, R502

## Test: a file with no traceability comment yields none, and is not unread
**Purpose:** absence of comments is a finding for validate, not a failure to read
**Input:** a Go file with ordinary comments only
**Expected:** zero comments, and the file is not in the unread list
**Refs:** seq-harvest.md#2.3 — R513

## Test: every comment shape the grammar reads supplies its refs, and nothing else does
**Purpose:** the three measured classes of 2026-09-25, pinned
**Input:** one Go file holding a Seq-only comment with R11, a bare `R12: note`, an `R13. Prose`
comment, `see R14`, `(R15)`, and prose quoting a comment leader followed by R16
**Expected:** refs R11, R12, R13 and nothing else
**Code:** internal/parser/harvest_test.go
**Alarm:** 1
**Fire alarm:** drop the full-stop candidate from `descSep`, so `R13. Prose` is prose again, and
confirm the refs come back as R11 and R12 only
**Inject:** internal/minispecsdom/comment.go:descSep
@alarm-hash: e3c95bab2ed1b994
**Pulled:** 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed descSep (UI joins the field-key colons): with the full-stop candidate dropped, R13. Prose was prose again and the refs were R11 and R12 alone; restore byte-clean *Earlier —* 2026-09-29 — rang: refs [R11 R12]; restore byte-clean
**Refs:** seq-harvest.md#2.4 — R508, R514

## Test: an extension with no table is unread, with its reason
**Purpose:** a file the harvest cannot read must never read as clean
**Input:** a manifest listing `x.zig`
**Expected:** `x.zig` unread, line 0, reason naming `.zig`; no comments
**Refs:** seq-harvest.md#2.1 — R515

## Test: an unclosed string keeps what was read and reports where
**Purpose:** a swallowing group is visible, and what came before it still counts
**Input:** a Go file with a traceability comment on line 1 and a string opened on line 3 and
never closed, with a traceability comment after it
**Expected:** the line-1 comment is harvested, the later one is not, and the file is unread at
line 3
**Code:** internal/parser/harvest_test.go
**Alarm:** 2
**Fire alarm:** skip step 2.5, so a file whose string runs to end of input returns no unread
entry, and confirm the test sees nil where line 3 was expected
**Inject:** internal/parser/harvest.go:HarvestFile
@alarm-hash: d4bea4d62860dac5
**Pulled:** 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed HarvestFile (it copies UI items): with step 2.5 skipped, a string running to end of input returned no unread; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #135: re-pulled because HarvestFile now records each raw comment's interior offset; with step 2.5 skipped, a string running to end of input returned no unread; restore byte-clean *Earlier —* 2026-11-30 — re-pulled after #134 added the Raw loop to HarvestFile: with step 2.5 skipped, a file whose string runs to end of input returned unread nil where line 3 was wanted; restore byte-clean *Earlier —* 2026-10-08 — rang, by hand at `#104`'s commit after `HarvestFile` reads the file before choosing its table: skipping step 2.5 gives `unread <nil>, want line 3` in `TestHarvestOfAnUnclosedStringKeepsWhatWasRead`; parser and minispecsdom run unfiltered with `-count=1`; restore byte-clean *Earlier —* 2026-09-29 — rang: "unread <nil>, want line 3"; restore byte-clean
**Refs:** seq-harvest.md#2.5 — R515

## Test: stray closers and open code brackets are not reported
**Purpose:** they hide no comment, and HTML page text is full of them
**Input:** an HTML page whose text holds `(see note)` and a stray `}`, and a Go file ending
inside an unclosed `{` with a traceability comment inside it
**Expected:** neither file is unread, and the Go comment is harvested
**Code:** internal/parser/harvest_test.go
**Alarm:** 3
**Fire alarm:** report the first unclosed group whatever its kind, dropping the restricted test,
and confirm the Go file ending inside `{` is reported unread
**Inject:** internal/parser/harvest.go:HarvestFile
@alarm-hash: d4bea4d62860dac5
**Pulled:** 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed HarvestFile: with the restricted test dropped, an open code bracket was reported unread; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #135: re-pulled because HarvestFile now records each raw comment's interior offset; with the restricted test dropped, an open code bracket was reported unread; restore byte-clean *Earlier —* 2026-11-30 — re-pulled after #134 added the Raw loop to HarvestFile: with the restricted test dropped, an open code bracket was reported unread; restore byte-clean *Earlier —* 2026-10-08 — rang, by hand at `#104`'s commit: reporting every unclosed group gives `an open code bracket reported unread` in `TestHarvestIgnoresStrayClosersAndOpenCodeBrackets`; restore byte-clean *Earlier —* 2026-09-29 — rang: the open `{` reported unread at line 2; restore byte-clean
**Refs:** seq-harvest.md#2.5 — R515

## Test: a configured language overrides the built-in table
**Purpose:** a project's definition wins for the extensions it names
**Input:** a definition for `.go` whose only comment form is `##`, and a `.go` file holding a
`##` traceability comment and a `//` one
**Expected:** the `##` comment is harvested and the `//` one is not
**Code:** internal/parser/harvest_test.go
**Alarm:** 4
**Fire alarm:** consult the built-in map before the configured one in `LanguageFor`, and confirm
the `//` comment is read instead of the `##` one
**Inject:** internal/minispecsdom/langs.go:LanguageFor
@alarm-hash: 348ba09654bf82d2
**Pulled:** 2026-10-08 — rang, by hand at `#104`'s commit after `LanguageFor` moved to `Configured.Ext`: the built-in map first gives `refs [R2], want [R1] — the configured table, not Go's` in `TestHarvestUsesAConfiguredLanguageFirst`; restore byte-clean *Earlier —* 2026-09-29 — rang: refs [R2], Go's table read instead; restore byte-clean
**Refs:** seq-harvest.md#2.1 — R527

## Test: the manifest is read in order, each file once, missing files skipped
**Purpose:** a file listed under two artifacts is harvested once; a missing file is validate's
**Input:** a manifest listing `a.go`, `b.go`, `a.go` and `gone.go`, with `gone.go` absent
**Expected:** harvested files `a.go`, `b.go` in that order; `gone.go` neither harvested nor unread
**Code:** internal/parser/harvest_test.go
**Alarm:** 5
**Fire alarm:** drop the `seen` check in `HarvestArtifacts`, and confirm `a.go` is harvested twice
**Inject:** internal/parser/harvest.go:HarvestArtifacts
@alarm-hash: 6cdd78a67922447b
**Pulled:** 2026-09-29 — rang: files [a.go b.go a.go]; restore byte-clean
**Refs:** seq-harvest.md#1.1, seq-harvest.md#1.2 — R513

## Test: another language's comment form is read by its table
**Purpose:** replaces the regex harvester's configurable-pattern test: the table, not a pattern,
decides the form
**Input:** a Python file with a `#` traceability comment
**Expected:** the comment is harvested with its CRC and Seq fields
**Refs:** seq-harvest.md#2.1 — R552

## Test: an extensionless script counts by its interpreter line, and an unknown one says where
**Purpose:** validates R552, R553, R554 — ark's frictionless case end to end through the harvest
**Input:** `install/linkapp`, `#!/bin/bash` then `# CRC: crc-LinkappScript.md | R85, R184-R188`; `install/odd`, `#!/usr/bin/perl` then the same comment
**Expected:** linkapp harvested with R85 and R184–R188 and no unread entry; odd unread with `no language for install/odd`
**Refs:** crc-Harvest.md, seq-harvest.md#2.1 — R552, R553, R554
**Code:** internal/parser/harvest_test.go
**Alarm:** 6
**Fire alarm:** choose by extension alone in `HarvestFile`, as before this item. Red: linkapp is unread, `no language for ` (ark, frictionless, 2026-10-07)
**Inject:** internal/parser/harvest.go:HarvestFile
@alarm-hash: d4bea4d62860dac5
**Pulled:** 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed HarvestFile: with the language chosen without the interpreter line, linkapp was unread, no language for install/linkapp; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #135: re-pulled because HarvestFile now records each raw comment's interior offset; with the language chosen without the interpreter line, linkapp was unread, no language for install/linkapp; restore byte-clean *Earlier —* 2026-11-30 — re-pulled after #134 added the Raw loop to HarvestFile: with the language chosen by extension alone, linkapp was unread, no language for install/linkapp; restore byte-clean *Earlier —* 2026-10-08 — rang, by hand after simplification: choosing by extension alone leaves linkapp unread — `no language for install/linkapp` — in `TestAnExtensionlessScriptCountsByItsInterpreterLine`, ark's frictionless report reproduced; restore byte-clean

## Test: a comment's UI items are harvested
**Purpose:** R661
**Input:** a Go file whose comment is `// CRC: crc-A.md | UI: ui-x.md#2.4 | R5`
**Expected:** the harvested comment carries UI `ui-x.md#2.4` beside CRC `crc-A.md` and ref R5
**Refs:** crc-Harvest.md
**Code:** internal/parser/harvest_test.go
**Alarm:** 7
**Fire alarm:** leave the UI items out of the harvested comment. Red: the comment carries no UI item, and `validate` would check nothing.
**Inject:** internal/parser/harvest.go:HarvestFile
@alarm-hash: d4bea4d62860dac5
**Pulled:** 2026-11-30 — rang, by hand after simplification at #140: with the UI items left out of the harvested comment, it carried CRC and R5 and no UI item; restore byte-clean
