# Test Design: Carve
**Source:** crc-Carve.md

Fixtures carry real shapes wherever one exists. The reader's own rules are tested in the
dependency; what is tested here is what this tool adds — the scan, the counts, the write
path's atomicity and refusals, and the rendering.

## Test: a fenced status example is not data
**Purpose:** validates R209 — a document about the format quotes a status block in a fence,
and a line-oriented scan counted it (ark's `carves/README.md`, 14 open reported where 13 existed)
**Input:** a document whose only `## Status` and only checkbox lines sit inside a fence
**Expected:** `HasStatus` false, no parts
**Alarm:** 1
**Fire alarm:** none here — the property is the dependency's, proven by its `carve_test.go`;
this test pins that the adapter does not re-scan by line
**Refs:** crc-Carve.md — R209
**Code:** internal/parser/carve_test.go

## Test: subparts are counted, and the status block bounds the count
**Purpose:** validates R209, R210 — the grep reported 9 open where 12 existed and missed every
subpart; a whole-document count reads open questions as parts
**Input:** a status block with a top-level part, a `SPLIT` parent, two subparts, then a
`## Open questions` section with two more checkboxes
**Expected:** 2 open, 1 landed, 1 stateless; the open questions contribute nothing
**Alarm:** 2
**Fire alarm:** none here — the status region and the subpart depth are the dependency's,
proven by its `carve_test.go`; this test pins that the adapter takes `Parts()` and
`Stateless()` as handed and re-scans nothing
**Refs:** crc-Carve.md — R209, R210, R216
**Code:** internal/parser/carve_test.go

## Test: a document with no status block is reported, never dropped
**Purpose:** validates R211
**Input:** a carve directory holding one document with a status block and one without
**Expected:** two carves in the scan, one with `HasStatus` false; the census names one document
with no status block
**Alarm:** 3
**Fire alarm:** skip a document with no status block in `ScanCarves` and confirm this goes red
with one carve
**Inject:** internal/parser/carve.go:ScanCarves
@alarm-hash: 39f7d9307e63afeb
**Pulled:** 2026-09-04 — rang: `carves=1 noStatus=0 withStatus=1; want 2, 1, 1`; restore byte-clean by copy
**Refs:** crc-Carve.md — R211
**Code:** internal/parser/carve_test.go

## Test: no carve directory at all has no answer
**Purpose:** validates R214 — an empty census over no directory is a confident wrong one
**Input:** a repository root with neither `carves/` nor `.carves/`
**Expected:** `ErrNoCarveDirs`
**Alarm:** 4
**Fire alarm:** return an empty scan and nil when both are absent and confirm this goes red
**Inject:** internal/parser/carve.go:ScanCarves
@alarm-hash: 39f7d9307e63afeb
**Pulled:** 2026-09-04 — rang: `got <nil>; want ErrNoCarveDirs`; restore byte-clean by copy
**Refs:** crc-Carve.md — R214
**Code:** internal/parser/carve_test.go

## Test: a stateless line carries its line number and reason
**Purpose:** validates R216 — the dependency numbers parts, not stateless lines, so the adapter
derives the number from the node's offset; a wrong derivation points a reader at the wrong line
**Input:** a status block whose third line is a `SPLIT` parent
**Expected:** one stateless entry, its `Line` the parent's 1-based line, its reason naming the
missing checkbox
**Alarm:** 5
**Fire alarm:** report the offset instead of the line and confirm this goes red
**Inject:** internal/parser/carve.go:lineOf
@alarm-hash: 08d565397f1b953e
**Pulled:** 2026-09-04 — rang: `stateless = L85 … want L6`, and the CLI listing test went red beside it on
the `L8` column; restore byte-clean by copy
**Refs:** crc-Carve.md — R216
**Code:** internal/parser/carve_test.go

## Test: a marker write is atomic and a refusal leaves the file byte-identical
**Purpose:** validates R220 — the file is rewritten by rename, and none of the reader's four
refusals reaches the file
**Input:** a carve on disk with a conforming open part and a landed part; `SetMarker` on the
open part; then `SetMarker("OPEN", …)` on the landed part, `SetPartLanded` on the landed part,
and `SetMarker` on a key no part carries
**Expected:** the first write changes exactly the marker and the file re-reads as one part
landed and one open; the three refusals return `ErrReopen`, `ErrLanded`, `ErrNoPart` and the
file's bytes are unchanged after each
**Alarm:** 6
**Fire alarm:** on a refusal, create the temp file and leave it — confirm the leftover-file
assertion goes red. *The first injection written here could not ring:* writing the rendered
bytes before checking the reader's error left the file byte-identical anyway, because the
reader does not mutate the document when it refuses — so "byte-identical on refusal" has two
independent guards, and only the cleanup half is this adapter's to prove
**Inject:** internal/parser/carve.go:editFile
@alarm-hash: a4fde6677d4d0e28
**Pulled:** 2026-10-08 — rang, by hand at `#102`'s commit after `editFile` split into `renderFile` and `writeFile`: creating the temp file on a refusal and leaving it fails `TestAMarkerWriteIsAtomicAndARefusalLeavesTheFileByteIdentical` (`temp files left behind`) and the read-back test beside it; parser and cli run unfiltered with `-count=1`; restore byte-clean *Earlier —* 2026-09-15 — rang again after `#84` gave `editFile` the unchanged-render short-circuit, same injection: `TestAMarkerWriteIsAtomicAndARefusalLeavesTheFileByteIdentical` red on the leftover temp file; restore checksummed clean *Earlier —* 2026-09-05 — rang: `temp files left behind: 4 entries in the directory`; restored byte-identical. Re-pulled twice this day: after `#69` moved the temp-and-rename into `editFile`, shared with the trajectory adapters (Inject re-sited), and after `#70` added the read-back recovery around it. *Earlier —* 2026-09-04 — rang, same signature. The write-before-check injection was pulled first the same day and stayed green, recorded above
**Refs:** crc-Carve.md — R220
**Code:** internal/parser/carve_test.go

## Test: a read-back panic becomes a refusal and the file is untouched
**Purpose:** the dependency panics with a `ReadBackError` when a write does not read itself back; `editFile` recovers exactly that into a refusal naming the file, writes nothing, and lets any other panic through (R220)
**Input:** `editFile` over a one-line file, with a render function that panics with a `ReadBackError`
**Expected:** an error naming the file and `did not read back`; the file byte-identical; no temp file left
**Refs:** crc-Carve.md, crc-Trajectory.md
**Code:** internal/parser/carve_test.go
**Alarm:** 7
**Fire alarm:** drop the `ReadBackError` branch from the deferred recover so every panic re-panics. Red is the test process dying on the panic rather than an assertion — `panic: &minispecsdom.ReadBackError{…}` — which is the crank handle the recovery exists to replace with a message a caller can read
**Inject:** internal/parser/carve.go:editFile
@alarm-hash: a4fde6677d4d0e28
**Pulled:** 2026-10-08 — rang, by hand at `#102`'s commit, the branch now in `renderFile`: with the `ReadBackError` branch unreachable the parser test process dies on `panic: minispecsdom: Carve.SetMarker on "3" did not read back`, the crank handle the recovery replaces; restore byte-clean *Earlier —* 2026-09-15 — rang again after `#84` gave `editFile` the unchanged-render short-circuit, same injection: the test binary died on the re-panicked `ReadBackError`; restore checksummed clean *Earlier —* 2026-09-05 — rang, the test binary panicked out of `TestAReadBackPanicBecomesARefusalAndTheFileIsUntouched` with the ReadBackError text; restored byte-identical

## Test: the command answers with no design root
**Purpose:** validates R213 — this repository's queue sits above two design roots
**Input:** a repository root with `carves/` and no `design/` anywhere
**Expected:** exit 0 and a census
**Alarm:** 8
**Fire alarm:** route `carves` through `getProject()` like the other subcommands and confirm
this goes red with `no design/ directory found`
**Inject:** internal/cli/verbs.go:queryVerbs
@alarm-hash: 3d3c4ed20d636620
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`, re-sited to `queryVerbs`: with `carves` made design-scoped, `runQuery` exited 1 with no design root; restore byte-clean
*Pulled at `internal/cli/cli.go:runQuery` — 2026-12-01 — rang, by hand at `#147`, re-pulled because `#147` gave `runQuery` the `decls` dispatch: with `carves` routed through `getProject`, `runQuery` exited 1 with no design root; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed runQuery: with carves routed through getProject, runQuery exited 1 with no design root; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand at #137, re-pulled because #137 changed runQuery's artifacts printing: with carves routed through getProject, runQuery exited 1 in a tree with no design root; restore byte-clean *Earlier —* 2026-11-30 — re-pulled after #134 added the seq-refs case to runQuery: with carves routed through getProject, runQuery exited 1 in a tree with no design root; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `runQuery`: with the pre-root `carves` branch removed, `runQuery exited 1 in a tree with no design root; want 0`; restore byte-clean *Earlier —* 2026-10-03 — rang: with the pre-root `carves` branch removed from `runQuery`, `runQuery exited 1 in a tree with no design root; want 0`; re-pulled by hand after `#100` added the coverage case; restore byte-clean by copy *Earlier —* 2026-09-29 — rang: with `carves` moved below the design-root resolution in `runQuery`, `runQuery exited 1 in a tree with no design root; want 0`; restore clean (empty diff), delegated — and the site has since moved, so this is history rather than a record.*
**Refs:** crc-CLI.md — R213
**Code:** internal/cli/cli_carves_test.go

## Test: the rendered line and the listing rule
**Purpose:** validates R207, R212, R216, R217, R218 — a non-conforming part is listed without
`--open`, a clean open part and a clean stateless line only with it, the census states zeros
and says `stateless`
**Input:** one carve with an open conforming part, a landed part, a part keyed on a superseded
scheme (`#4`), and a `SPLIT` parent
**Expected:** without `--open` the only part row is the non-conforming one and no stateless
row; with `--open` the open part and the stateless row appear; the census reads
`1 carve: 1 open, 1 landed, 1 stateless, 1 non-conforming; 0 documents with no status block`
**Alarm:** 9
**Fire alarm:** list a part only when `--open` is given and confirm the no-flag case goes red
with no rows
**Inject:** internal/cli/cli.go:listed
@alarm-hash: 9ca5182e4b981559
**Pulled:** 2026-09-04 — rang: `without --open, want only the non-conforming row` — no rows at all;
restore byte-clean by copy
**Refs:** crc-CLI.md — R207, R212, R216, R217, R218
**Code:** internal/cli/cli_carves_test.go

## Test: an unclosed fence is counted as unread
**Purpose:** validates R301 — a fence never closed swallows every later part; the count on the carve's line and in the census is the only number that says so, and the opener's line lists under `--open`
**Input:** the census fixture followed by a body with an opening fence that never closes and a second status block with one more part behind it
**Expected:** `1 unread` on the carve line and `, 1 unread;` in the census without `--open` and no row; with `--open` an `(unread)` row at the opener's line carrying its text; the swallowed part does not raise the open count
**Refs:** crc-Carve.md, crc-CLI.md — R301
**Code:** internal/cli/cli_carves_test.go
**Alarm:** 10
**Fire alarm:** stop carrying the reader's list — `Unread: rc.Unread()` dropped from `parseCarve` — so the carve reports zero unread while two of its parts are gone. Goes red on the carve line and the census at once
**Inject:** internal/parser/carve.go:parseCarve
@alarm-hash: f748395c0d3502cf
**Pulled:** 2026-09-06 — rang again after item 71's commit landed past midnight and staled it, same injection, `want the count on the carve line and no row` and `want the opener's line and text`; restore byte-clean by copy. First pulled 2026-09-05

## Test: this repository's carves stay conformant
**Purpose:** validates R219 against the live corpus — the reader's rules over this
repository's own carves, zero deviations
**Input:** `carves/` of this repository
**Expected:** every part conforms and every stateless line carries no deviation
**Alarm:** 11
**Fire alarm:** none — a corpus check, not a guard; it goes red when a carve is edited badly,
which is its purpose
**Refs:** crc-Carve.md — R219
**Code:** internal/parser/carve_test.go
