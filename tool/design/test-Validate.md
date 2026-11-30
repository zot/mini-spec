# Test Design: Validate
**Source:** crc-Validate.md

## Test: Validate_AllPass
**Purpose:** Full validation with no issues
**Input:** Well-formed project with all files, unique Rn (may be in any file order), valid refs
**Expected:** Exit 0, output shows all findings, no issues
**Refs:** crc-Validate.md, seq-validate.md

## Test: Validate_GapInRequirements
**Purpose:** Detect gap in requirement numbering regardless of file order
**Input:** requirements.md with R1, R4, R2 (missing R3)
**Expected:** Issue reported: "gap in numbering: R3 missing (have R1, R2, R4)"
**Refs:** crc-Validate.md

## Test: Validate_DuplicateRequirements
**Purpose:** Detect duplicate requirement IDs
**Input:** requirements.md with R1, R2, R2, R3
**Expected:** Issue reported: "duplicate requirement: R2"
**Refs:** crc-Validate.md

## Test: Validate_OutOfOrderRequirements
**Purpose:** Requirements in non-sequential file order pass validation
**Input:** requirements.md with R3, R1, R2 (out of file order but complete)
**Expected:** Exit 0, no numbering issues
**Refs:** crc-Validate.md

## Test: Validate_InvalidRnRef
**Purpose:** Detect CRC card referencing non-existent requirement
**Input:** crc-Store.md references R99, but R99 not in requirements.md
**Expected:** Issue: "crc-Store.md references unknown R99"
**Refs:** crc-Validate.md

## Test: Validate_MissingCodeFile
**Purpose:** Detect artifact referencing missing file
**Input:** Artifacts lists src/missing.go but file doesn't exist
**Expected:** Issue: "src/missing.go listed but not found"
**Refs:** crc-Validate.md

## Test: Validate_MissingTraceability
**Purpose:** Detect code file without CRC comment
**Input:** src/store.go exists but has no // CRC: comment
**Expected:** Issue: "src/store.go missing traceability comment"
**Refs:** crc-Validate.md

## Test: Validate_ApprovedGapSuppressesUncovered
**Purpose:** Approved gaps with Rn references suppress uncovered-requirements issues
**Input:** R5 not in any CRC card, but gaps has `- [ ] A1: R5 (deliberate omission)`
**Expected:** R5 not listed as uncovered, no "uncovered requirements" issue for R5
**Refs:** crc-Validate.md, R65

## Test: Validate_ApprovedGapRangeSuppress
**Purpose:** Approved gaps with Rn-Rm ranges suppress all requirements in range
**Input:** R10-R13 not in CRC cards, gaps has `- [ ] A2: R10-R13 (config concern)`
**Expected:** R10, R11, R12, R13 not listed as uncovered
**Refs:** crc-Validate.md, R65

## Test: each Source diagnostic earns its own half of the fix block
**Purpose:** validates R92 and R188 — the two halves answer different questions (how a
Source line is shaped, what to do when its spec is gone), so firing the wrong one is as
bad as firing none. Also pins that both sit under a single `fix instructions:` header
**Input:** a zero-value `ValidationResult`; then one with only malformed values, only
suspicious lines, only a missing path, and both
**Expected:** empty block for the first; format half only; format half only; missing
half only; both halves under one header
**Refs:** crc-Validate.md — R92, R188
**Code:** internal/validate/validate_test.go

## Test: the missing-Source block names every repair and forecloses the renumber
**Purpose:** validates R188's content rather than its trigger. The block is only worth
emitting if it names all three repairs and rules out the fourth — deleting the orphaned
requirements — which is the failure it exists to prevent and the one no check can catch
**Input:** a `ValidationResult` with one missing Source path
**Expected:** the block mentions renamed, merged, deleted, `minispec update retire`,
`specs/deleted.md`, and that numbers are never renumbered or reused
**Alarm:** 1
**Fire alarm:** restore the pre-R188 gate — in `sourceFixInstructions`, stop appending
`missingSourceFix` (change its guard to `if false`), which is exactly how the function
read before this change — and confirm the missing-only and both cases go red along with
all six content assertions. The `both` case is the one that matters: it stays red while
the format half still emits, which a header-count-only check would sleep through
**Inject:** internal/validate/validate.go:sourceFixInstructions
@alarm-hash: d17627b75c8b8848
**Pulled:** 2026-08-13 — rang: 8 assertions red across both tests, restore byte-clean.
Pulled again after the simplification pass restructured the function — still rang
**Refs:** crc-Validate.md — R188
**Code:** internal/validate/validate_test.go

## Test: Validate_OutputShowsFindings
**Purpose:** Output includes what was found for AI verification
**Input:** Any valid project
**Expected:** Output includes "found: R1, R2, R3", "crc-Store.md: R1, R2", coverage map
**Refs:** crc-Validate.md, R30

## Test: the readers disagree over a swallowed tail
**Purpose:** validates R327 and R328 — in each of the three documents, a group never closed loses the tail to the reader and the line scan finds it; the finding leads the report; the unread lines are counted; a gap-shaped bullet outside the Gaps section is not scanned
**Input:** a design.md whose O2 opens a span it never closes, with an O3 inside a fenced example and an O9 in another section; a requirements.md whose retired R2 opens a span, with an R3 inside a fence; a test design whose first entry opens a span, with a second `## Test:` inside a fence. *Until the dependency's 2026-09-12 base the unclosed spans swallowed the tails; now the reader demotes the opener and reads on, so the fenced examples are what the two readings disagree over*
**Expected:** three findings naming O3, R3 and `2 test entries by line, 1 by the document reader`; no mention of O9; three unread counts; `issues:` leading with `the two readers disagree:`; a clean result still prints the note before `phase: validate OK`
**Refs:** crc-Validate.md — R327, R328
**Code:** internal/validate/agreement_test.go
**Alarm:** 2
**Fire alarm:** make `onlyIn` return nothing — the second opinion agrees with everything — and confirm all three findings vanish while the note stays
**Inject:** internal/validate/validate.go:onlyIn
@alarm-hash: fc92797956d1dcd5
**Pulled:** 2026-09-12 — rang again, the commit having landed five days after the pull, and once more the same day after the fixture moved to fenced samples on the dependency's `b9f4c70`; same injection and signature; restore byte-clean by copy. Previously 2026-09-07 — rang: `missing finding "design.md: the line scan read gap O3 …"` and the other two; restore byte-clean by copy, and again after the simplification pass restructured `readerAgreement`, same signature

## Test: the readers agree over healthy documents
**Purpose:** validates R327 — agreement is silence: a nested sub-bullet under a gap, a retired requirement, a sub-section, two plain test entries produce no finding and no unread line
**Input:** healthy versions of the three documents
**Expected:** no findings, no unread
**Refs:** crc-Validate.md — R327
**Code:** internal/validate/agreement_test.go
**Alarm:** 3
**Fire alarm:** widen the gap line scan to any bullet — drop the `X<n>:` key from `gapLineRe` — and confirm the sub-bullet reads as a gap the reader did not return
**Inject:** internal/validate/validate.go:readerAgreement
@alarm-hash: 00972bd8b10ec5d6
**Pulled:** 2026-11-30 — rang, by hand at #137, re-pulled because #137 changed readerAgreement: with gapLineRe widened to any bullet, the healthy documents produced findings, the sub-bullet among them; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#106` changed `readerAgreement`, with the gap line scan widened to any bullet (`gapLineRe` keyed on the first word): `healthy documents: findings [design.md: the line scan read gap A1:, O1:, sub that the document reader returned no entry for …]`, the September signature; restore byte-clean. A delegated variant stayed green first: it widened the key to `[^\s:]+:`, which still demands a colon after the label and so never reaches the fixture's sub-bullet — the injection, not the test, was what could not fire *Earlier —* 2026-09-12 — rang again, the commit having landed five days after the pull, and once more the same day after the fixture moved to fenced samples on the dependency's `b9f4c70`; same injection and signature; restore byte-clean by copy. Previously 2026-09-07 — rang: `healthy documents: findings [design.md: the line scan read gap sub …]`; restore byte-clean by copy, and again after the simplification pass restructured `readerAgreement`, same signature

## Test: validate reports the code files it could not read
**Purpose:** R516 — coverage must never read clean over code nobody searched. Found by a probe
past the alarm list, 2026-09-29: with the note dropped, every test stayed green
**Input:** a manifest listing `x.zig` (no language table) and `a.go` (a string opened on line 2
and never closed)
**Expected:** `UnreadCode` names `x.zig` with "no language for .zig" and `a.go:2`, and the text
output carries the "2 code file(s) were not read" note
**Code:** internal/validate/validate_test.go
**Alarm:** 4
**Fire alarm:** stop appending the harvest's unread entries to `UnreadCode`, and confirm the test
sees an empty list and no note
**Inject:** internal/validate/validate.go:Validate.Run
@alarm-hash: 75ca4af765cc7567
**Pulled:** 2026-11-30 — rang, by hand after #143 committed, re-pulled because #143 added SeqBareSteps to Validate.Run's result: with the harvest's unread entries not appended, UnreadCode lacked x.zig and a.go:2; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed Validate.Run (the UI anchor loop): with the harvest's unread entries not appended, UnreadCode lacked x.zig and a.go:2; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand at #139, re-pulled because #139 changed Validate.Run (it calls validateUINumbering): with the harvest's unread entries not appended, UnreadCode lacked x.zig and a.go:2; restore byte-clean *Earlier —* 2026-11-29 — rang, by hand after #133 changed Validate.Run, whose anchor check now reads sequence files through seqDoc: with the harvest unread entries no longer appended, UnreadCode was empty where x.zig and a.go:2 were wanted, and the scoped-run test failed beside it; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#113` added stage timing to `Run` the same afternoon as the last pull, a change the census cannot date: with the unread entries not appended, `UnreadCode [] does not contain "x.zig: no language for .zig"`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#111` wrapped the harvest block it sits in, a same-day change the census cannot date: with the unread entries no longer appended, `UnreadCode [] does not contain "x.zig: no language for .zig"` and the note is missing; restore byte-clean *Earlier —* 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `Validate.Run`: with the harvest's unread entries not appended, `UnreadCode [] does not contain "x.zig: no language for .zig"` and the note is missing; restore clean *Earlier —* 2026-09-29 — rang on all three assertions; restore byte-clean
**Refs:** seq-validate.md — R516

## Test: a refused delimiter in specs/ is an issue, listed first
**Purpose:** R557, R566, R570
**Input:** a design root whose `specs/a.md` holds `pattern="src/**" x` and whose `design/crc-A.md` has no Requirements field; a second root with 25 refusals across `specs/` and `design/`
**Expected:** `validate` exits 1; the issues open with `markdown delimiters:` and the block for `specs/a.md`, before the missing-Requirements issue; the second root prints 20 blocks and the `5 more` line, and `--json` lists 25
**Refs:** crc-Validate.md, crc-Delimiters.md, seq-validate.md
**Code:** internal/validate/validate_test.go
**Alarm:** 5
**Fire alarm:** walk `design/` only. Red: the first root reports no delimiter issue and the spec's glob goes unnamed.
**Inject:** internal/validate/delimiters.go:Validate.checkDelimiters
@alarm-hash: c3558b2930f20f76
**Pulled:** 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `Validate.checkDelimiters`: with `design/` walked alone, `the spec's glob must be the first issue`; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with `checkDelimiters` walking only the design directory, `the spec's glob must be the first issue` in `TestValidateRefusesDelimitersFirst`; restore byte-clean

## Test: the unread note names each line
**Purpose:** R573
**Input:** a test design whose two entries sit behind a lone `**` at line 3, and 22 further unread lines across two design documents
**Expected:** the coverage note names `design/test-A.md:3` with the reader's reason, lists 20 lines, then how many more in how many files; `--json` carries all of them with file, line and text; exit status unchanged by the note
**Refs:** crc-Validate.md
**Code:** internal/validate/agreement_test.go
**Alarm:** 6
**Fire alarm:** print the count per file, the form R328 had. Red: no `file:line` in the note.
**Inject:** internal/validate/validate.go:ValidationResult.unreadLinesNote
@alarm-hash: 4fa6fab742e8e098
**Pulled:** 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `ValidationResult.unreadLinesNote`: with the count per file printed, `the note must name the file and line with the reason`; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with `unreadLinesNote` printing a count per file, `TestUnreadNoteNamesLinesAndCaps` finds no `file:line`, lists 0 of 20 lines and no cap, and the agreement report loses its note; restore byte-clean

## Test: every category wanted alone matches the full run
**Purpose:** R577, R578
**Input:** a committed repository whose code files fill every category the harvest computes — a ref to a missing card, a step its sequence lacks, a file with no `CRC:` field, a file in no language, a requirement no code names — and an alarm whose site names nothing; `Run` once in full, then once per `ValidationResult` field with only that field wanted
**Expected:** every field wanted alone equals the full run's; the fixture is first checked to leave no harvest category and not `VoidedAlarms` empty, since an empty category could not show its stage skipped
**Refs:** crc-Validate.md, crc-Phase.md
**Code:** internal/validate/scope_test.go
**Alarm:** 7
**Fire alarm:** drop `MissingImplCoverage` from `harvestCategories`, the omission this guard exists for. Red: `MissingImplCoverage wanted alone reads []; the full run reads [R3]`.
**Inject:** internal/validate/validate.go:harvestCategories
@alarm-hash: 3ded87b5d6fa9732
**Pulled:** 2026-11-30 — rang, by hand after #140 committed, re-pulled because #140 added MissingUIFragments to harvestCategories: with MissingImplCoverage dropped from the list, MissingImplCoverage wanted alone read [] where the full run read [R3]; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after simplification at `#111`: with `MissingImplCoverage` dropped from `harvestCategories`, `MissingImplCoverage wanted alone reads []; the full run reads [R3] — a stage it needs was skipped`; restore byte-clean. The census guard, which no alarm names, was injected past the list (wanting a category that does not exist in place of `VoidedAlarms`) and the same test went red on `VoidedAlarms wanted alone reads []`; restore byte-clean

## Test: timing names every stage and the skipped ones
**Purpose:** R580
**Input:** a minimal design root; `Run` with a timing writer and only `DuplicateReqs` wanted
**Expected:** a `timing` line for each of requirements, crc cards, gaps, coverage, artifacts, sequence numbering, reader agreement and delimiters, a total, and `skipped` for the harvest and the census
**Refs:** crc-Validate.md
**Code:** internal/validate/scope_test.go
**Alarm:** 8
**Fire alarm:** drop the census's `skipped` line — the stage then says nothing when a phase skips it. Red: `census is not reported skipped under a scoped run`.
**Inject:** internal/validate/validate.go:Validate.Run
@alarm-hash: 75ca4af765cc7567
**Pulled:** 2026-11-30 — rang, by hand after #143 committed, re-pulled because #143 added SeqBareSteps to Validate.Run's result: with the census's skipped line dropped, census was not reported skipped under a scoped run; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed Validate.Run: with the census's skipped line dropped, census was not reported skipped under a scoped run; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand at #139, re-pulled because #139 changed Validate.Run: with the census's skipped line dropped, census is not reported skipped under a scoped run; restore byte-clean *Earlier —* 2026-11-29 — rang, by hand after #133 changed Validate.Run, whose anchor check now reads sequence files through seqDoc: with the census skipped line dropped, census is not reported skipped under a scoped run; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after simplification at `#113`: with the census's `skipped` line dropped, `census is not reported skipped under a scoped run`; restore byte-clean

## Test: lettered steps count for contiguity
**Purpose:** R620
**Input:** a sequence file of alternatives `1.1`, `1.2a`, `1.2b`, `1.2b.1`; one of insertions `1.1`, `1.1a`, `1.1c`, `1.2`
**Expected:** no gap in the first, since `1.2a` stands for `1.2`; `1.1b` in the second
**Refs:** crc-Validate.md
**Code:** internal/validate/seqdoc_test.go
**Alarm:** 9
**Fire alarm:** have `ParseSeqDoc` compute gaps from the step numbers with the letters dropped, as the old reader did. Red: `1.1b` is never reported.
**Inject:** internal/parser/seqdoc.go:SeqDoc.NumberingGaps
@alarm-hash: fd21e22ff6b70f4b
**Pulled:** 2026-11-29 — rang, by hand after simplification at #133: with lettered gaps dropped from the wrapper, as the old reader saw them, the insertion file reported no gap where 1.1b was wanted; restore byte-clean

## Test: a malformed ID is reported in every sequence file
**Purpose:** R624
**Input:** a file whose only numbered-looking line is `2.3.2aa doubled`; a numbered file with `1.1aa` beside a real step
**Expected:** both malformed IDs reported, the first from a file with no step at all
**Refs:** crc-Validate.md
**Code:** internal/validate/seqdoc_test.go
**Alarm:** 10
**Fire alarm:** report malformed IDs only after the numbered check, so a file with no steps is skipped first. Red: `seq-bad.md` is missing from the report.
**Inject:** internal/validate/validate.go:Validate.validateSeqNumbering
@alarm-hash: faeb83c650e5be71
**Pulled:** 2026-11-30 — rang, by hand at #143, re-pulled because validateSeqNumbering now reports bare steps: with malformed IDs reported only after the numbered check, seq-bad.md was missing; restore byte-clean *Earlier —* 2026-11-29 — rang, by hand after simplification at #133: with malformed IDs reported only after the numbered check, seq-bad.md, which has no step at all, was missing from the report; restore byte-clean

## Test: a run parses each sequence file once
**Purpose:** R625
**Input:** two sequence files; the anchor path asks for one three times, then the numbering check reads both
**Expected:** each file parsed exactly once
**Refs:** crc-Validate.md
**Code:** internal/validate/seqdoc_test.go
**Alarm:** 11
**Fire alarm:** parse on every call, skipping the cache, as the anchor check did per reference before. Red: `seq-a.md` parsed four times.
**Inject:** internal/validate/validate.go:Validate.seqDoc
@alarm-hash: 1646528a286f6b43
**Pulled:** 2026-11-29 — rang, by hand after simplification at #133: with the cache skipped on every call, seq-a.md was parsed four times where once was wanted; restore byte-clean

## Test: the manifests' unread lines are named
**Purpose:** R650
**Input:** a design directory whose design.md has a legacy nested line in Artifacts and a stray line in Documentation, run through the reader-agreement check
**Expected:** both lines named as unread under design.md with their lines
**Refs:** crc-Validate.md
**Code:** internal/validate/agreement_test.go
**Alarm:** 12
**Fire alarm:** note only the gaps section's unread lines. Red: neither manifest line is named, and a nested entry is skipped without a word.
**Inject:** internal/validate/validate.go:readerAgreement
@alarm-hash: 00972bd8b10ec5d6
**Pulled:** 2026-11-30 — rang, by hand after simplification at #137: with only the gaps section's unread lines noted, neither design.md:6 nor design.md:10 was named; restore byte-clean

## Test: every UI file's numbering findings are reported
**Purpose:** R658
**Input:** a design directory with `ui-a.md` holding a gap, a duplicate and an unheaded element, and `manifest-ui.md` holding a dangling callout
**Expected:** one line per file naming each finding — `ui-a.md`'s unheaded `4.1` also implies layouts `2` and `3` missing, which contiguity reports as gaps; a UI file with none is not named
**Refs:** crc-Validate.md
**Code:** internal/validate/ui_test.go
**Alarm:** 13
**Fire alarm:** read `ui-*.md` alone and skip `manifest-ui*.md`. Red: the manifest's dangling callout is not reported.
**Inject:** internal/validate/validate.go:Validate.validateUINumbering
@alarm-hash: 7e8fcddb1d0cab8f
**Pulled:** 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed validateUINumbering (it reads through the shared UI cache): with manifest-ui files left out, manifest-ui.md's dangling callout was not reported; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #139: with manifest-ui files left out, manifest-ui.md's dangling callout 1.7 was not reported; restore byte-clean

## Test: a UI anchor that does not resolve is reported
**Purpose:** R662
**Input:** a project whose `design/ui-a.md` numbers `### 1. A` and `1.1`, and a code file citing `UI: ui-a.md#1.1, ui-a.md#1.9, ui-none.md`
**Expected:** `ui-a.md#1.9` a missing UI anchor and `ui-none.md` a missing design ref, both under the code file; `ui-a.md#1.1` not reported
**Refs:** crc-Validate.md
**Code:** internal/validate/ui_test.go
**Alarm:** 14
**Fire alarm:** check that a `UI:` file exists but never its fragment. Red: `ui-a.md#1.9` is not reported.
**Inject:** internal/validate/validate.go:Validate.Run
@alarm-hash: 75ca4af765cc7567
**Pulled:** 2026-11-30 — rang, by hand after #143 committed, re-pulled because #143 added SeqBareSteps to Validate.Run's result: with the UI file checked but never its fragment, ui-a.md#1.9 was not reported; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #140: with the UI file checked but never its fragment, ui-a.md#1.9 was not reported; restore byte-clean

## Test: bare top-level steps are reported with their fix
**Purpose:** R668
**Input:** a design directory whose `seq-a.md` holds a fenced `3 |--POST--->|` at line 6
**Expected:** a `seq bare top-level steps` finding for `seq-a.md` naming line 6 and the fix `3.`
**Refs:** crc-Validate.md
**Code:** internal/validate/ui_test.go
**Alarm:** 15
**Fire alarm:** leave the bare steps out of the report. Red: `seq-a.md` is not named, and the step is again found only by a code anchor's missing target.
**Inject:** internal/validate/validate.go:Validate.validateSeqNumbering
@alarm-hash: faeb83c650e5be71
**Pulled:** 2026-11-30 — rang, by hand after simplification at #143: with the bare steps left out of the report, seq-a.md was not named; restore byte-clean
