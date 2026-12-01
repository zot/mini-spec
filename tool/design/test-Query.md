# Test Design: Query
**Source:** crc-Query.md

## Test: the RANGE grammar and the letter as namespace
**Purpose:** validates R317 and R318 — bare IDs, ranges with the second letter optional, comma lists and mixtures expand in document-independent order; a reversed range is its low end; a range across two types is refused naming both; a non-ID is refused
**Input:** `O22-O24,A1`, `R5-7`, `O28-O22`, `O22-R5`, `gap22`
**Expected:** `O22 O23 O24 A1 R5 R6 R7`; `O28`; a refusal naming O and R; a refusal
**Refs:** crc-Query.md — R317, R318
**Code:** internal/query/gaps_test.go
**Alarm:** 1
**Fire alarm:** drop the cross-type check in `ExpandGapRefs` and confirm `O22-R5` expands
**Inject:** internal/query/gaps.go:ExpandGapRefs
@alarm-hash: ace3b879b9eff50f
**Pulled:** 2026-09-07 — rang: `a range across types was not refused: <nil>`; restore byte-clean by copy

## Test: nothing matched is an error, partly unassigned is not
**Purpose:** validates R319 and R320 — an unmatched selection refuses naming what it looked for; a range with unassigned members selects what exists, in document order
**Input:** `O99`; `O22-O26` over a pool holding O22, O23, O26
**Expected:** a refusal naming O99; `O22 O23 O26`
**Refs:** crc-Query.md — R319, R320
**Code:** internal/query/gaps_test.go

## Test: the state flags never claim a permanent gap
**Purpose:** validates R321 and R322 — `--open` and `--closed` select by checkbox and skip `A` and `T`; both flags mean every checkbox; the zero selection selects everything; a range and a flag compose
**Input:** a pool of three tracked O gaps (one resolved), A1, T2, and a tracked R5
**Expected:** open `O22 O26 R5`; closed `O23`; both `O22 O23 O26 R5`; all six; `O22,O23 --closed` gives `O23`
**Refs:** crc-Query.md — R321, R322
**Code:** internal/query/gaps_test.go
**Alarm:** 2
**Fire alarm:** drop the `HasCheckbox` guard in `SelectGaps` so `!Resolved` alone decides — confirm A1 and T2 appear under `--open`, reading exactly like work to do
**Inject:** internal/query/gaps.go:SelectGaps
@alarm-hash: 61e0440f0303af67
**Pulled:** 2026-09-07 — rang: `--open: got "O22 O26 A1 T2 R5", want O22 O26 R5 — a permanent gap read as work to do`; restore byte-clean by copy

## Test: the arguments classify into number mode or text mode
**Purpose:** validates R503 — a clean list of requirement refs is number mode, IDs ascending and deduplicated whatever order they were given in; anything else is one regexp over requirement text; a gap ID that is not an `R` is text, not number
**Input:** `R8,R5-6` `R5`; `@status`; `D3`; `foo bar`; `(`
**Expected:** number `R5 R6 R8`; text `@status`; text `D3`; a refusal (two args, not refs); a refusal (the pattern does not compile)
**Refs:** crc-Query.md — R503
**Code:** internal/query/implementation_test.go
**Alarm:** 3
**Fire alarm:** drop the every-ID-is-an-R check in `ClassifyImplArgs`, so `D3` reads as number mode — a lookup for a gap that silently answers nothing where the caller meant a text search
**Inject:** internal/query/implementation.go:ClassifyImplArgs
@alarm-hash: 590c3ef20e36a57e
**Pulled:** 2026-09-29 — rang: `D3: want text mode, got {IDs:[D3] Pattern:<nil> …}`; restore byte-clean by copy

## Test: each selected requirement is answered, in ascending order, from the harvest
**Purpose:** validates R502, R504 and R506 — a range in a comment answers each member; locations come in manifest then line order with their file, line and comment; requirements come ascending; a selected requirement with no implementing comment is kept with no locations rather than dropped; number mode carries no requirement text and text mode does
**Input:** a harvest of `a.go` (line 3 `// R5-R7`) and `b.go` (line 9 `// CRC: x.md | R6`); requirements in document order R8, R6, R7 (retired), R5 — not numeric, as in a real `requirements.md`; number `R8,R6`; text `.`
**Expected:** number `R6 → a.go:3, b.go:9` then `R8 → none`, no text; text over `.` gives R5, R6, R8 with text, R8 with no locations
**Refs:** crc-Query.md — R502, R504, R506
**Code:** internal/query/implementation_test.go
**Alarm:** 4
**Fire alarm:** skip a requirement with no locations in `SelectImplementation` — R8 vanishes from the answer, and the output reads exactly like *every match is implemented*, which is the absence the spec says must be stated
**Inject:** internal/query/implementation.go:SelectImplementation
@alarm-hash: eed667b0aab46eea
**Pulled:** 2026-10-30 — rang, by hand, named as moved by `update adopt-fingerprints` — `SelectImplementation` changed 2026-09-29, in a commit after the one recording this pull, the same day, which the day comparison read as verified: skipping a requirement with no locations, `text mode: got "R5[five] a.go:3; R6[six] a.go:3 b.go:9"` — R8 dropped; restore byte-clean *Earlier —* 2026-09-29 — rang: `text mode: got "R5[five] a.go:3; R6[six] a.go:3 b.go:9"` — R8 dropped; restore byte-clean by copy

## Test: text mode answers ascending when the document is not
**Purpose:** validates R504 — `requirements.md` holds requirements in feature order, not numeric order, and text mode reorders them ascending
**Input:** the fixture above, whose requirements are in document order R8, R6, R7, R5; text `.`
**Expected:** R5, R6, R8
**Refs:** crc-Query.md — R504
**Code:** internal/query/implementation_test.go
**Alarm:** 6
**Fire alarm:** drop the ascending sort in text mode in `SelectImplementation` — entries come in `requirements.md` document order, which reads as ordered and is not; silent on a fixture already ascending, which is how it was found
**Inject:** internal/query/implementation.go:SelectImplementation
@alarm-hash: eed667b0aab46eea
**Pulled:** 2026-10-30 — rang, by hand, named as moved by `update adopt-fingerprints` — `SelectImplementation` changed 2026-09-29, in a commit after the one recording this pull, the same day, which the day comparison read as verified: with the ascending sort dropped, text mode came back `R8[eight]; R6…; R5…` in document order; restore byte-clean *Earlier —* 2026-09-29 — rang: text mode came back `R8; R6; R5` in document order, three assertions red; restore byte-clean by copy

## Test: a number that is not a requirement says so
**Purpose:** validates R531 — in number mode an ID no requirement carries is marked unknown rather than answered as unimplemented, and code still citing it is listed
**Input:** the fixture above plus `c.go` line 2 `// R99`; number `R8,R99,R100`
**Expected:** R8 known with no locations; R99 unknown with `c.go:2`; R100 unknown with none
**Refs:** crc-Query.md, crc-CLI.md — R531
**Code:** internal/query/implementation_test.go
**Alarm:** 7
**Fire alarm:** make `Unknown` always false in `SelectImplementation` (`!known && id == ""`, which keeps `known` in use — deleting the field leaves it unused and the build fails, which is no result) — R100 reads as a requirement with no impl refs, the output `R99999` gave before this test
**Inject:** internal/query/implementation.go:SelectImplementation
@alarm-hash: eed667b0aab46eea
**Pulled:** 2026-09-29 — rang: `R99 unknown=false n=1; R100 unknown=false n=0` — a number that is not a requirement read as one; restore byte-clean by copy. The first attempt, deleting the field, broke the build and was not counted

## Test: retired requirements answer by number, and by text only with --retired
**Purpose:** validates R505 — a retired requirement selected by number is answered with its locations; text mode leaves it out unless the flag is set; the flag changes nothing in number mode
**Input:** the harvest and requirements above; number `R7` with and without the flag; text `.` with and without the flag
**Expected:** number `R7 → a.go:3` both ways; text without the flag omits R7, with it includes R7 retired
**Refs:** crc-Query.md — R505
**Code:** internal/query/implementation_test.go
**Alarm:** 5
**Fire alarm:** drop the retired filter in text mode in `SelectImplementation` — R7 appears in a survey of live intent, looking like a requirement that still holds
**Inject:** internal/query/implementation.go:SelectImplementation
@alarm-hash: eed667b0aab46eea
**Pulled:** 2026-10-30 — rang, by hand, named as moved by `update adopt-fingerprints` — `SelectImplementation` changed 2026-09-29, in a commit after the one recording this pull, the same day, which the day comparison read as verified: with the retired filter dropped, `text mode: got "R5[five] a.go:3; R7[seven](retired) a.go:3" — a retired requirement surveyed as live intent`; restore byte-clean *Earlier —* 2026-09-29 — rang: `text mode: got "R5[five] a.go:3; R7[seven](retired) a.go:3" — a retired requirement surveyed as live intent`; restore byte-clean by copy

## Test: coverage selects the named requirements, ascending, by file name
**Purpose:** validates R538 and R539 — named IDs only, in numeric order whatever order they were named or the map holds; design files by base name; an uncovered requirement kept with none; a number no requirement carries marked unknown; no IDs means every requirement
**Input:** a coverage map R5 → /d/crc-A.md, R6 → /d/crc-A.md and /d/crc-B.md, R10 → none; select `R10,R5-6` and `R99`; then select nothing
**Expected:** R5 crc-A.md; R6 crc-A.md, crc-B.md; R10 none; R99 unknown; with nothing selected, R5, R6, R10 in that order
**Refs:** crc-Query.md — R538, R539
**Code:** internal/query/coverage_test.go
**Alarm:** 8
**Fire alarm:** return the selected IDs in the order they were named in `SelectCoverage` — R10 before R5, which reads as ordered on a short list and is not
**Inject:** internal/query/coverage.go:SelectCoverage
@alarm-hash: 9cd3956cc3b8d490
**Pulled:** 2026-10-03 — rang: with the sort skipped in `SelectCoverage`, `unsorted selection: got "R99 ?; R10; R5 crc-A.md"` and the all-requirements case out of order; restore byte-clean by copy

## Test: coverage refuses an argument that is not a requirement ref
**Purpose:** validates R538 — a coverage lookup names requirements, so a pattern is refused rather than read as one
**Input:** `@status`; `D3`
**Expected:** both refused
**Refs:** crc-Query.md, crc-CLI.md — R538
**Code:** internal/query/coverage_test.go
**Alarm:** 9
**Fire alarm:** let `CoverageIDs` accept text mode — `@status` selects nothing and prints an empty answer, which reads as *nothing covers it*
**Inject:** internal/query/coverage.go:CoverageIDs
@alarm-hash: 1025cad2bf6fe1fe
**Pulled:** 2026-10-03 — rang: with text mode accepted in `CoverageIDs`, `"@status": want a refusal, got []` and the same for `D3`; restore byte-clean by copy


## Test: the fingerprint report and the census nudge
**Purpose:** R600, R602
**Input:** four fingerprinted records looked up in a different order with an unknown hash among them, against the walk's four kinds of answer; five alarms of the five shapes the nudge must tell apart
**Expected:** records in argument order; changed since, unchanged, not committed, no match; the unknown hash with no record, said in the text; the nudge counts only the two pulled, anchored records without a fingerprint
**Refs:** crc-Query.md
**Code:** internal/query/fingerprint_test.go
**Alarm:** 10
**Fire alarm:** count every pulled record in `Unfingerprinted`, fingerprinted or not, so the nudge never falls silent. Red: `Unfingerprinted = 3, want 2`.
**Inject:** internal/query/fingerprint.go:Unfingerprinted
@alarm-hash: 9008722a4eb5b18e
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#122`: counting fingerprinted records too, `Unfingerprinted = 3, want 2`; restore byte-clean

## Test: a document's citations are read in every form
**Purpose:** R628
**Input:** a document citing steps in a `**Refs:**` field, under a path, in prose ending in a dot, inside a fence, and as a bare file; with `subseq-x.md#1` and `seq-x.mdx` beside them
**Expected:** the five citations, the fenced one at its own line and the sentence's dot left off; neither glued name
**Refs:** crc-Query.md
**Code:** internal/query/seqrefs_test.go
**Alarm:** 11
**Fire alarm:** drop the check of the byte after a citation. Red: `seq-x.mdx` reads as `seq-x.md`. Found by the test itself on its first run, before any injection.
**Inject:** internal/query/seqrefs.go:docSeqRefs
@alarm-hash: e5bea860d88e3e8d
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: re-pulled because docSeqRefs now records offsets; with the byte after a citation unchecked, seq-x.mdx read as seq-x.md; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #134: with the byte after a citation unchecked, seq-x.mdx read as seq-x.md; restore byte-clean

## Test: selection goes by segment
**Purpose:** R627
**Input:** references to `seq-a.md` at `2.3`, `2.3.3`, `2.3.2a.1` under a path, `2.30`, `2.3a`, the bare file, and `seq-b.md#2.3`; asked for `#2.3`, `#2.3a`, and the bare file
**Expected:** `#2.3` takes `2.3`, `2.3.3` and `2.3.2a.1`; `#2.3a` takes `2.3a` alone; the bare file takes every `seq-a.md` reference; `seq-b.md` none of them
**Refs:** crc-Query.md
**Code:** internal/query/seqrefs_test.go
**Alarm:** 12
**Fire alarm:** match the citing file by its full path instead of its base name. Red: `design/seq-a.md#2.3.2a.1` falls out of every answer, and a reference written with a path is the one a renumber would miss.
**Inject:** internal/query/seqrefs.go:seqTarget.holds
@alarm-hash: 677d01d0070259b4
**Pulled:** 2026-11-30 — rang, by hand after simplification at #134: with the citing file matched by full path, design/seq-a.md#2.3.2a.1 fell out of both answers that should hold it; restore byte-clean

## Test: code references are the harvest's Seq fields, and a turned-away citation is kept apart
**Purpose:** R628
**Input:** a harvested file whose comment at line 12 carries two `Seq:` refs, and whose raw comment at line 40 is `CRC: crc-Monitor.md | crc-CLI.md | Seq: seq-sup.md`, which the grammar turned away
**Expected:** two references at line 12, form `code`; and one unread citation, `seq-sup.md` at line 40, form `unread`
**Refs:** crc-Query.md
**Code:** internal/query/seqrefs_test.go
**Alarm:** 13
**Fire alarm:** take only each comment's first `Seq:` ref. Red: `seq-add.md` is missing.
**Inject:** internal/query/seqrefs.go:codeSeqRefs
@alarm-hash: aae5a30e934b6cbf
**Pulled:** 2026-11-30 — rang, by hand at #141, re-pulled because #141 changed codeSeqRefs (it reads UI fields too): with only each comment's first Seq ref taken, seq-add.md was missing; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #134: with only each comment first Seq ref taken, seq-add.md was missing; restore byte-clean

## Test: an unread citation is named only within the steps asked
**Purpose:** R628
**Input:** unread citations of `seq-sup.md`, `seq-install.md#2.1` and `seq-other.md#1`; asked for `seq-sup.md`, `seq-install.md#2` and `seq-install.md`
**Expected:** the first two named, each once though two asked steps hold the second; `seq-other.md` not named
**Refs:** crc-Query.md
**Code:** internal/query/seqrefs_test.go
**Alarm:** 14
**Fire alarm:** name every unread citation, asked about or not. Red: `seq-other.md#1` is named. Measured on ark 2026-11-29: unfiltered, a question about one file printed 44 such lines, 43 of them about other files.
**Inject:** internal/query/seqrefs.go:unreadWithin
@alarm-hash: 0be4b632e8a2d1de
**Pulled:** 2026-11-30 — rang, by hand after simplification at #134: with every unread citation named, seq-other.md#1 was named in an answer about other files; restore byte-clean

## Test: every citation carries the byte offset where it stands
**Purpose:** R636
**Input:** a fixture repository: a Go file with `// CRC: crc-A.md | Seq: seq-x.md#1.2` after code on its line and a block comment citing `seq-x.md#1.3` on its second line; a markdown document citing `seq-x.md#1.4` in a fence and in prose
**Expected:** `SeqCitations` lists all four, and for each the file's bytes at its offset are its text
**Refs:** crc-Query.md
**Code:** internal/query/seqrefs_test.go
**Alarm:** 15
**Fire alarm:** offset a comment's citations from the comment's opener instead of its interior. Red: the bytes at each code citation's offset begin two characters early, and a rewrite would land beside the citation.
**Inject:** internal/minispecsdom/comment.go:CommentTexts
@alarm-hash: 1ff19e9f441c81ca
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: with each comment citation offset from the opener, the bytes at the x.go:3 and x.go:6 citations' offsets were not their text; restore byte-clean

## Test: a query reads design.md once per run
**Purpose:** R649
**Input:** a project whose design.md has one artifact and one gap; `Artifacts()` on a query, then design.md rewritten with a second gap, then `Gaps()` on the same query and on a new one
**Expected:** the same query still answers one gap, from its one reading; the new query answers two
**Refs:** crc-Query.md
**Code:** internal/query/design_test.go
**Alarm:** 16
**Fire alarm:** read design.md afresh on every call. Red: the same query answers two gaps, so `validate` parses the file once per check again.
**Inject:** internal/query/query.go:Query.Design
@alarm-hash: 78e461ad1635e2e1
**Pulled:** 2026-11-30 — rang, by hand after simplification at #137: with design.md read afresh on every call, the same query answered 2 gaps after the rewrite, want 1; restore byte-clean

## Test: references to a UI layout element are found in every form
**Purpose:** R663
**Input:** a fixture repository: `design/ui-a.md` numbering `### 1. A`, `1.1`, `1.2`, with a callout `← 1.2` in its drawing; a Go file whose comment cites `UI: ui-a.md#1.2`; a spec citing `ui-a.md#1.2` and `manifest-ui.md#1` in prose; asked `ui-a.md#1`
**Expected:** three references under `ui-a.md#1` — the code `UI:` item, the markdown token and the callout, its form `callout` — and none to `manifest-ui.md`
**Refs:** crc-Query.md
**Code:** internal/query/seqrefs_test.go
**Alarm:** 17
**Fire alarm:** leave the citation grammar reading `seq-` files only. Red: the markdown token `ui-a.md#1.2` is not found.
**Inject:** internal/query/seqrefs.go:seqCitationRe
@alarm-hash: 804b2a5792c1093c
**Pulled:** 2026-11-30 — rang, by hand after simplification at #141: with the citation grammar reading seq- files only, the markdown token ui-a.md#1.2 was not found; restore byte-clean

## Test: a declarations listing says where a site would be refused
**Purpose:** R674 — a name more than one declaration answers to is the one a site cannot use, so the listing must say so on that line
**Input:** a page with `views` counted twice and `show` once, a Go file with no declarations, and a markdown file with an error
**Expected:** each file under a heading naming its pass; ranges aligned; the count note on `views` alone; `no declarations` and the error each beneath their file
**Refs:** crc-Query.md — R674
**Code:** internal/query/decls_test.go
**Alarm:** 18
**Fire alarm:** drop the count note. Red: the `views` line ends at its name, and a reader cannot tell that a site naming it is refused.
**Inject:** internal/query/decls.go:FormatDecls
@alarm-hash: 6bcc8e3b540fa8fb
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#147`: with the count note dropped, the `views` line ended at its name; restore byte-clean
