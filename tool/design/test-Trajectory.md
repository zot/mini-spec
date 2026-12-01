# Test Design: Trajectory
**Source:** crc-Trajectory.md

The three alarms below target properties that **pass by default**. A parser that read
only the pending file, that scanned whole done entries, or that scanned a whole entry
header rather than its identifier slot, would satisfy any test written without these
cases — which is exactly why they are written with them.

*Every fixture here is in the done-entry shape adopted 2026-08-16. The shapes drawn from
ark's ledger are marked; they are there because a fixture contains only what its author
thought to include, and the author of the shape this replaced had read no corpus at all.*

## Test: max spans both files
**Purpose:** the maximum is taken across the pending *and* done files, not either alone (R190)
**Input:** a pending file whose highest item is `## 3.` and a done file whose highest entry leads `— #9:`; then the mirror case, pending `## 9.` and done `— #3:`
**Expected:** both directions answer 10
**Refs:** crc-Trajectory.md
**Code:** internal/parser/trajectory_test.go
**Alarm:** 1
**Fire alarm:** make `MaxItemID` return the pending file's maximum alone. The first case goes red with `next=4, want 10`; the mirror case still passes, which is the point — one direction alone cannot detect it
**Inject:** internal/parser/trajectory.go:MaxItemID
@alarm-hash: 88923aadb022279d
**Pulled:** 2026-08-16 — rang, `next = 4, want 10`, and only the done-file-highest subtest failed. Restored byte-clean. *Re-pulled the same day after `parseDoneIDs` was rewritten for the adopted shape — same signature*

## Test: a citation in an entry body does not raise the maximum
**Purpose:** only a done entry's **header** is scanned, so prose quoting another item cannot inflate the answer (R190)
**Input:** a done file with one entry `` - **2026-08-14 — #4: a thing.** `` whose body quotes an older pending entry, `- 2026-07-06 — **PENDING #99 — the older shape: seeds and scope.**`, on a later line
**Expected:** 5, not 100
**Refs:** crc-Trajectory.md
**Code:** internal/parser/trajectory_test.go
**Alarm:** 2
**Fire alarm:** drop the header guard in `parseDoneIDs` so every line is offered to the slot regex. Goes red with `next=100, want 5`. The body line is **ark's real shape** — an older pending entry quoted verbatim inside a later done entry — and measured 2026-08-16, five such lines sit in its ledger
**Inject:** internal/parser/trajectory.go:parseDoneIDs
@alarm-hash: c16fde050fe37e9c
**Pulled:** 2026-08-16 — rang, `next = 100, want 5`. Restored byte-clean. *This is the second pull: the first, earlier the same day, used a body-prose fixture that the rewritten parser would no longer have caught, so both the fixture and the injection are new*

## Test: only the identifier slot is read
**Purpose:** an entry's leading slot holds whatever it discharged — a queue ID, a gap ID, a requirement range, several separated by `/`, or nothing — so only the `#N`s in it count, and nothing after the title's colon does (R190)
**Input:** six done entries — two verbatim from ark (`— O201 / R3399:` and `— #117 / R3398:`), one discharging two items (`— #84 / #83:`), one whose `Part` pointer ends `` `carves/x.md#13` ``, one with no identifiers at all, and one whose title carries a colon followed by `#500`
**Expected:** exactly `[117 84 83 4]`, maximum 117
**Refs:** crc-Trajectory.md
**Code:** internal/parser/trajectory_test.go
**Alarm:** 3
**Fire alarm:** scan the whole header line rather than the slot. Goes red with `DONE.md contributed [117 84 83 4 13 500], want [117 84 83 4]` and `max = 500, want 117` — 13 being a **part key** and 500 prose. The part pointer is the sharp one: the adopted format appends `` Part `<doc>#<key>` `` to every entry, spelled exactly like a queue ID, so this slot restriction is load-bearing against the format's own addition
**Inject:** internal/parser/trajectory.go:parseDoneIDs
@alarm-hash: c16fde050fe37e9c
**Pulled:** 2026-08-16 — rang, both assertions, message as recorded above. Restored byte-clean

## Test: no files at all has no answer
**Purpose:** a project with no trajectory layer is reported as unanswerable rather than told the next ID is 1 (R194)
**Input:** a repository root containing neither file
**Expected:** an error naming both missing files; no number printed
**Refs:** crc-Trajectory.md
**Code:** internal/parser/trajectory_test.go

## Test: one file missing still answers, and says so
**Purpose:** a partial read is usable but must be qualified (R195, R197)
**Input:** a done file with one entry leading `— #6:` and no pending file
**Expected:** 7, with the report naming `PENDING.md` as unread
**Refs:** crc-Trajectory.md
**Code:** internal/parser/trajectory_test.go

## Test: `next-id item` needs no design root
**Purpose:** the wiring property a parser test cannot reach — the queue is repository-scoped, so the subcommand must answer in a tree with no design root at all (R191, R198)
**Input:** a temp directory with `.git/`, a pending and a done file, and deliberately no `design/` anywhere
**Expected:** exit 0 and an answer
**Refs:** crc-CLI.md, crc-Trajectory.md
**Code:** internal/cli/cli_next_id_test.go
**Alarm:** 4
**Fire alarm:** resolve the project before the `item` class is answered in `queryNextID` (until `#149`, delete the early-dispatch branch at the top of `runQuery`), so `next-id item` goes through `getProject()`. Goes red with `no design/ directory found` and exit 1. This is a **regression test for a real defect**, found by running the command rather than by reading it: the version first written failed in this very repository, whose design roots are `tool/` and `example/` while the queue sits above both
**Inject:** internal/cli/verbs.go:CLI.queryNextID
@alarm-hash: e4e8c2980b5ec3d0
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`, re-sited from the dispatcher it moved out of: with the project resolved before `item` in `queryNextID`, `runQuery` exited 1 with no design root; restore byte-clean
*Pulled at `internal/cli/cli.go:runQuery` — 2026-12-01 — rang, by hand at `#147`, re-pulled because `#147` gave `runQuery` the `decls` dispatch: with the `next-id item` early dispatch disabled, `runQuery` exited 1 with no design root; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed runQuery: with the next-id item early dispatch disabled, runQuery exited 1 with no design root; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand at #137, re-pulled because #137 changed runQuery's artifacts printing: with the next-id item early dispatch disabled, runQuery exited 1 with no design root; restore byte-clean *Earlier —* 2026-11-30 — re-pulled after #134 added the seq-refs case to runQuery: with the next-id early dispatch deleted, runQuery exited 1 in a tree with no design root; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `runQuery`: with the pre-root `next-id item` branch removed, `runQuery exited 1 in a tree with no design root; want 0`; restore byte-clean *Earlier —* 2026-10-03 — rang: with the pre-root `next-id item` branch removed from `runQuery`, `runQuery exited 1 in a tree with no design root; want 0`; re-pulled by hand after `#100` added the coverage case; restore byte-clean by copy *Earlier —* 2026-09-29 — rang: with the pre-root `next-id item` branch removed from `runQuery`, `runQuery exited 1 in a tree with no design root; want 0`; restore clean (empty diff), delegated — and the site has since moved, so this is history rather than a record.*

## Test: per-file counts accompany the answer
**Purpose:** the number carries its evidence, so a silent parse failure is visible (R197)
**Input:** a pending file with two items and a done file with three entries
**Expected:** the report states 2 for the pending file and 3 for the done file
**Refs:** crc-Trajectory.md
**Code:** internal/parser/trajectory_test.go

## Test: the identity line names its item by the whole number
**Purpose:** R575
**Input:** Active bodies opening with the `#4` line, a bare `#4` span, the `#40` line, and a hand-written line, each asked about `#4` or `#40`
**Expected:** only the exact item answers; `#4` never matches `#40` in either direction, and a hand-written line matches nothing
**Refs:** crc-Trajectory.md
**Code:** internal/parser/trajectory_test.go
**Alarm:** 5
**Fire alarm:** match a bare prefix — `namesItem` returns `strings.HasPrefix` of the identity span without its closing backtick, so `#4` is a prefix of `#40`. Red: the `#40` line answers `true` for `#4`. Dropping the backtick alone does not reach the property: the following-character check then refuses the exact item too, and the positive cases go red instead.
**Inject:** internal/parser/trajectory.go:namesItem
@alarm-hash: 1c767db9e8120a72
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#107`, on the second injection: with a bare prefix match, the `#40` line answered `true` for `#4`. The first injection, the closing backtick dropped alone, rang on the positive cases instead and never reached the property; the prose now names the injection that does; restore byte-clean

## Test: a batch chains edits to one file
**Purpose:** R589
**Input:** two edits added to one file, each appending a line
**Expected:** both applied, in order, and one write
**Refs:** crc-Trajectory.md
**Code:** internal/parser/trajectory_test.go
**Alarm:** 6
**Fire alarm:** keep only the latest edit per file in `Batch.Add`, as rendering each from disk would. Red: `chained edits = "a\nc\n"`, the first edit discarded.
**Inject:** internal/parser/batch.go:Batch.Add
@alarm-hash: ca40cabd06490632
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#117`: with only the latest edit kept per file, `chained edits = "a\nc\n"`, the first discarded; restore byte-clean
