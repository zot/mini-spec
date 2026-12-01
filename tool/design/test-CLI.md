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
**Inject:** internal/cli/cli.go:runUpdate
@alarm-hash: 90e5296627162b53
**Pulled:** 2026-11-30 — rang, by hand after #135 committed, re-pulled because runUpdate gained the renumber dispatch: with the bare Tn printed in place of the sentence, retire's stdout was T1 alone; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `runUpdate`: with the bare `Tn` printed, `retire stdout = "T1\n", want the sentence`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#115` changed `runUpdate` the same day as the last pull, which only a fingerprint lets the census see: with the bare `Tn` printed, `retire stdout = "T1\\n", want the sentence`; restore byte-clean *Earlier —* 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `runUpdate`: with the bare `Tn` printed, `retire stdout = "T1\n", want the sentence`; restore clean *Earlier —* 2026-09-15 — rang again after `runUpdate` gained the `repair-links` dispatch for `#84`, same injection: `TestMintedValuesAreReportedNotReturned` red with the bare `T1` on stdout; restore checksummed clean *Earlier —* 2026-09-13 — rang: `retire stdout = "T1\n", want the sentence`; restore byte-clean by copy

## Test: add-gap refuses a description the delimiter rule refuses, and writes nothing
**Purpose:** R572
**Input:** `update add-gap O` with a description holding `"src/**"`; the same with `` `"src/**"` ``
**Expected:** the first exits 1, prints the block with `description` in place of a file and line 1, and leaves `design.md` byte-identical; the second adds the gap
**Refs:** crc-CLI.md, crc-Delimiters.md
**Code:** internal/cli/cli_minted_test.go
**Alarm:** 2
**Fire alarm:** run the check after the gap is added rather than before. Red: the refusal prints but `design.md` has changed.
**Inject:** internal/cli/cli.go:CLI.runUpdate
@alarm-hash: 90e5296627162b53
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: re-pulled because runUpdate gained the renumber dispatch; with the delimiter check after AddGap, the refused description exited 1 with design.md changed; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `runUpdate`: with the check run after the gap is added, `a refused description must exit 1 and leave design.md as it was`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#115` changed `runUpdate` the same day as the last pull, which only a fingerprint lets the census see: with the check run after the gap is added, `a refused description must exit 1 and leave design.md as it was`; restore byte-clean *Earlier —* 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `CLI.runUpdate`: with the check run after the gap is added, `a refused description must exit 1 and leave design.md as it was`, the gap written; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with the check moved after `AddGap` in `runUpdate`, the refusal exits 1 but `design.md` has changed, in `TestAddGapRefusesAMisreadDescriptionAndWritesNothing`; restore byte-clean

## Test: --timing is honored after the subcommand
**Purpose:** R580, R581
**Input:** a minted project made a repository root, with its configuration; `Run` with `phase requirements --timing`, the flag after the subcommand where global flags are dropped
**Expected:** stderr carries the timing lines, the total, and the harvest reported `skipped`
**Refs:** crc-CLI.md
**Code:** internal/cli/cli_minted_test.go
**Alarm:** 3
**Fire alarm:** stop lifting the flag — drop the `liftFlag` call, leaving `--timing` to the global flag set, which never sees a flag after the subcommand. Red: `--timing after the subcommand wrote no timing lines`.
**Inject:** internal/cli/cli.go:CLI.Run
@alarm-hash: 2e736000f80483bf
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#113`: with the `liftFlag` call removed, `--timing after the subcommand wrote no timing lines`; restore byte-clean

## Test: `query artifacts` shows an arrowless entry's mark
**Purpose:** R648
**Input:** a project whose design.md lists `- [x] crc-A.md → a.go` and the arrowless `- [ ] seq-a.md`
**Expected:** `seq-a.md` is followed by `  [ ] (no code files)`; `crc-A.md` by `  [x] a.go`
**Refs:** crc-CLI.md
**Code:** internal/cli/cli_artifacts_test.go
**Alarm:** 4
**Fire alarm:** print nothing beneath an entry with no code files, as before. Red: `seq-a.md` stands alone and its unchecked mark is invisible.
**Inject:** internal/cli/cli.go:CLI.runQuery
@alarm-hash: df973752afc0a0cd
**Pulled:** 2026-12-01 — rang, by hand at `#147`, re-pulled because `#147` gave `runQuery` the `decls` dispatch: with nothing printed beneath an entry with no code files, `seq-a.md` stood alone; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand at #140, re-pulled because #140 changed runQuery (query traceability prints UI): with nothing printed beneath an entry with no code files, seq-a.md stood alone; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #137: with nothing printed beneath an entry with no code files, seq-a.md stood alone and its unchecked mark was invisible; restore byte-clean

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
