# Test Design: CLI
**Source:** crc-CLI.md

## Test: minted values are reported, not returned
**Purpose:** validates R331 — `retire`, `migration-complete` and `add-req` print a sentence naming the minted value, `--quiet` hides it, `--json` carries it
**Input:** a design root with two requirements and an empty Gaps section; `retire R1 R2`, `add-req` quiet, `add-req --json` with two texts, `add-req` plain
**Expected:** `Retired R1 as T1 (see R2)`; nothing; JSON carrying `"range": "R4-R5"`; `Added R6 to "A"`
**Refs:** crc-CLI.md — R331
**Code:** internal/cli/cli_minted_test.go
**Alarm:** 1
**Fire alarm:** print the bare `Tn` again — `fmt.Println(tn)` in place of the sentence — and confirm the retire assertion goes red with `T1` alone on stdout
**Inject:** internal/cli/cli.go:CLI.updateRetire
@alarm-hash: 721a1c33bdb43132
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`, re-sited from the dispatcher it moved out of: with the bare `Tn` printed, `retire stdout = "T1\n", want the sentence`; restore byte-clean
*Pulled at `internal/cli/cli.go:runUpdate` — 2026-11-30 — rang, by hand after #135 committed, re-pulled because runUpdate gained the renumber dispatch: with the bare Tn printed in place of the sentence, retire's stdout was T1 alone; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `runUpdate`: with the bare `Tn` printed, `retire stdout = "T1\n", want the sentence`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#115` changed `runUpdate` the same day as the last pull, which only a fingerprint lets the census see: with the bare `Tn` printed, `retire stdout = "T1\\n", want the sentence`; restore byte-clean *Earlier —* 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `runUpdate`: with the bare `Tn` printed, `retire stdout = "T1\n", want the sentence`; restore clean *Earlier —* 2026-09-15 — rang again after `runUpdate` gained the `repair-links` dispatch for `#84`, same injection: `TestMintedValuesAreReportedNotReturned` red with the bare `T1` on stdout; restore checksummed clean *Earlier —* 2026-09-13 — rang: `retire stdout = "T1\n", want the sentence`; restore byte-clean by copy — and the site has since moved, so this is history rather than a record.*

## Test: add-gap refuses a description the delimiter rule refuses, and writes nothing
**Purpose:** R572
**Input:** `update add-gap O` with a description holding `"src/**"`; the same with `` `"src/**"` ``
**Expected:** the first exits 1, prints the block with `description` in place of a file and line 1, and leaves `design.md` byte-identical; the second adds the gap
**Refs:** crc-CLI.md, crc-Delimiters.md
**Code:** internal/cli/cli_minted_test.go
**Alarm:** 2
**Fire alarm:** run the check after the gap is added rather than before. Red: the refusal prints but `design.md` has changed.
**Inject:** internal/cli/cli.go:CLI.updateAddGap
@alarm-hash: 83eb99e030e0faae
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`, re-sited from the dispatcher it moved out of: with the delimiter check after `AddGap`, the refused description exited 1 with `design.md` changed; restore byte-clean
*Pulled at `internal/cli/cli.go:CLI.runUpdate` — 2026-11-30 — rang, by hand after simplification at #135: re-pulled because runUpdate gained the renumber dispatch; with the delimiter check after AddGap, the refused description exited 1 with design.md changed; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `runUpdate`: with the check run after the gap is added, `a refused description must exit 1 and leave design.md as it was`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#115` changed `runUpdate` the same day as the last pull, which only a fingerprint lets the census see: with the check run after the gap is added, `a refused description must exit 1 and leave design.md as it was`; restore byte-clean *Earlier —* 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `CLI.runUpdate`: with the check run after the gap is added, `a refused description must exit 1 and leave design.md as it was`, the gap written; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with the check moved after `AddGap` in `runUpdate`, the refusal exits 1 but `design.md` has changed, in `TestAddGapRefusesAMisreadDescriptionAndWritesNothing`; restore byte-clean — and the site has since moved, so this is history rather than a record.*

## Test: --timing is honored after the subcommand
**Purpose:** R580, R581
**Input:** a minted project made a repository root, with its configuration; `Run` with `phase requirements --timing`, the flag after the subcommand where global flags are dropped
**Expected:** stderr carries the timing lines, the total, and the harvest reported `skipped`
**Refs:** crc-CLI.md
**Code:** internal/cli/cli_minted_test.go
**Alarm:** 3
**Fire alarm:** stop lifting the flag — drop the `liftFlag` call, leaving `--timing` to the global flag set, which never sees a flag after the subcommand. Red: `--timing after the subcommand wrote no timing lines`.
**Inject:** internal/cli/cli.go:CLI.Run
@alarm-hash: 53d020cd31771000
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`, re-pulled because `#149` rewrote `Run`'s dispatch: with `--timing` not lifted, `--timing after the subcommand wrote no timing lines`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after simplification at `#113`: with the `liftFlag` call removed, `--timing after the subcommand wrote no timing lines`; restore byte-clean

## Test: `query artifacts` shows an arrowless entry's mark
**Purpose:** R648
**Input:** a project whose design.md lists `- [x] crc-A.md → a.go` and the arrowless `- [ ] seq-a.md`
**Expected:** `seq-a.md` is followed by `  [ ] (no code files)`; `crc-A.md` by `  [x] a.go`
**Refs:** crc-CLI.md
**Code:** internal/cli/cli_artifacts_test.go
**Alarm:** 4
**Fire alarm:** print nothing beneath an entry with no code files, as before. Red: `seq-a.md` stands alone and its unchecked mark is invisible.
**Inject:** internal/cli/cli.go:CLI.queryArtifacts
@alarm-hash: 1212df7f7628b412
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`, re-sited from the dispatcher it moved out of: with nothing printed beneath an entry with no code files, `seq-a.md` stood alone; restore byte-clean
*Pulled at `internal/cli/cli.go:CLI.runQuery` — 2026-12-01 — rang, by hand at `#147`, re-pulled because `#147` gave `runQuery` the `decls` dispatch: with nothing printed beneath an entry with no code files, `seq-a.md` stood alone; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed runQuery (query traceability prints UI): with nothing printed beneath an entry with no code files, seq-a.md stood alone; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #137: with nothing printed beneath an entry with no code files, seq-a.md stood alone and its unchecked mark was invisible; restore byte-clean — and the site has since moved, so this is history rather than a record.*

## Test: `query decls` reports every file it is given
**Purpose:** R674 — a list of files is not cut short by its first bad one, and a bad one still fails the run
**Input:** `query decls design/design.md subject.go` in a project tree
**Expected:** exit 1; `design/design.md` with its error, then `subject.go (Go)` with `Guard` 3–5
**Refs:** crc-CLI.md — R674
**Code:** internal/cli/cli_decls_test.go
**Alarm:** 5
**Fire alarm:** return at the first file that fails. Red: `subject.go` is never listed, though the exit is still 1.
**Inject:** internal/cli/cli.go:CLI.queryDecls
@alarm-hash: 95fd77a34f028c69
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#147`: with a return at the first failing file, `subject.go` was never listed and the exit stayed 1; restore byte-clean

## Test: the help lists every verb of every group
**Purpose:** R675 — the help was a hand-kept copy and omitted 15 of the 45 dispatched subcommands; read from the tables, a dispatched verb cannot be missing from it
**Input:** the printed help, read back into each section's verb names
**Expected:** each section holds exactly its table's verbs
**Refs:** crc-CLI.md — R675
**Code:** internal/cli/verbs_test.go
**Alarm:** 6
**Fire alarm:** leave `pendingVerbs` out of `helpGroups`, the groups `printUsage` prints. Red: the pending section is empty while its table holds eight verbs — the test keeps its own list of groups, so it is not dropped with them.
**Inject:** internal/cli/verbs.go:helpGroups
@alarm-hash: 29b38131697d8be7
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`: with `pendingVerbs` left out of `helpGroups`, the pending section was empty against its eight verbs; restore byte-clean

## Test: each group is listed alphabetically, phase in workflow order
**Purpose:** R676 — Bill asked for each group alphabetized, and phase kept in the order its steps run
**Input:** a group of `b`, `a`, `c` through the printer, sorted and with keepOrder; and the printed help's sections
**Expected:** `a`, `b`, `c` sorted, `b`, `a`, `c` kept; every section alphabetical but phase, which reads spec, requirements, design, implementation, gaps
**Refs:** crc-CLI.md — R676
**Code:** internal/cli/verbs_test.go
**Alarm:** 7
**Fire alarm:** never sort, returning each table as written. Red: the unsorted group prints `b`, `a`, `c` — the real tables are written sorted, so only that group can show it.
**Inject:** internal/cli/verbs.go:verbGroup.listed
@alarm-hash: 6390a69499966350
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`: with nothing sorted, the unsorted group printed `b`, `a`, `c`; restore byte-clean

## Test: phase keeps workflow order in the help
**Purpose:** R676 — the one group that is not sorted, by Bill's choice
**Input:** the printed help's phase section; a `b`, `a`, `c` group with keepOrder
**Expected:** spec, requirements, design, implementation, gaps; and `b`, `a`, `c`
**Refs:** crc-CLI.md — R676
**Code:** internal/cli/verbs_test.go
**Alarm:** 8
**Fire alarm:** sort every group, ignoring keepOrder. Red: phase lists design, gaps, implementation, requirements, spec.
**Inject:** internal/cli/verbs.go:verbGroup.listed
@alarm-hash: 6390a69499966350
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`: with `keepOrder` ignored, phase printed design, gaps, implementation, requirements, spec; restore byte-clean

## Test: an unknown subcommand is refused with the group's verbs named
**Purpose:** R676 — the refusal says what would have worked
**Input:** `update frob`
**Expected:** exit 1; stderr `Unknown update subcommand: frob` then `One of:` and every update verb, sorted
**Refs:** crc-CLI.md — R676
**Code:** internal/cli/verbs_test.go
**Alarm:** 9
**Fire alarm:** refuse without the list. Red: the stderr holds the first line alone.
**Inject:** internal/cli/verbs.go:CLI.dispatch
@alarm-hash: 2db717802d3503cf
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`: with the list dropped, the refusal held `Unknown update subcommand: frob` alone; restore byte-clean
