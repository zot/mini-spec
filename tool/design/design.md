# Minispec Tool Design

## Intent

A Go CLI tool that handles mechanical operations on mini-spec design files, reducing AI token usage for structural queries and updates.

## Cross-cutting Concerns

### Error Handling
All operations return errors with context (file path, line number where applicable). CLI prints errors to stderr and exits with code 1.

### File Encoding
All files are UTF-8. Tool preserves existing line endings (LF/CRLF).

## Artifacts

### CRC Cards
- [x] crc-Project.md → `cmd/minispec/main.go`, `internal/project/project.go`, `internal/project/config.go`
- [x] crc-RepoRoot.md → `internal/project/reporoot.go`
- [x] crc-Git.md → `internal/project/git.go`, `internal/project/fingerprint.go`, `internal/project/censuscache.go`, `internal/project/history.go`
- [x] crc-Track.md → `internal/project/track.go`
- [x] crc-Init.md → `internal/project/init.go`
- [x] crc-Parser.md → `internal/parser/testdoc.go`, `internal/parser/types.go`, `internal/parser/requirements.go`, `internal/parser/crc.go`, `internal/parser/design.go`, `internal/parser/seqdoc.go`
- [x] crc-Query.md → `internal/query/seqrefs.go`, `internal/query/query.go`, `internal/query/alarms.go`, `internal/query/gaps.go`, `internal/query/implementation.go`, `internal/query/coverage.go`, `internal/query/fingerprint.go`
- [x] crc-Carve.md → `internal/parser/carve.go`
- [x] crc-Backup.md → `internal/backup/backup.go`
- [x] crc-Update.md → `internal/update/update.go`, `internal/update/alarmfields.go`, `internal/update/adopt.go`
- [ ] crc-Validate.md → `internal/validate/validate.go`, `internal/validate/delimiters.go`
- [x] crc-CLI.md → `internal/cli/cli.go`, `internal/cli/bootstrap.go`, `internal/cli/pending.go`
- [x] crc-Phase.md → `internal/phase/phase.go`
- [x] crc-Alarm.md → `internal/alarm/alarm.go`, `internal/alarm/brief.go`
- [x] crc-Trajectory.md → `internal/parser/trajectory.go`, `internal/parser/batch.go`
- [x] crc-Pending.md → `internal/pending/pending.go`
- [x] crc-CommitMessage.md → `internal/pending/message.go`
- [x] crc-TrajectoryValidate.md → `internal/validate/trajectory.go`
- [x] crc-Current.md → `internal/minispecsdom/current.go`
- [x] crc-Done.md → `internal/minispecsdom/done.go`, `internal/minispecsdom/unread.go`
- [x] crc-PendingSdom.md → `internal/minispecsdom/pending.go`
- [x] crc-CarveSdom.md → `internal/minispecsdom/carve.go`
- [x] crc-PartLine.md → `internal/minispecsdom/partline.go`
- [x] crc-MarkerSpan.md → `internal/minispecsdom/partline.go`
- [x] crc-TraceabilityComment.md → `internal/minispecsdom/comment.go`
- [x] crc-Languages.md → `internal/minispecsdom/langs.go`
- [x] crc-Harvest.md → `internal/parser/harvest.go`
- [x] crc-TestDoc.md → `internal/minispecsdom/testdoc.go`, `internal/minispecsdom/mdbase.go`
- [x] crc-Gaps.md → `internal/minispecsdom/gaps.go`
- [x] crc-Requirements.md → `internal/minispecsdom/requirements.go`
- [x] crc-CRCSdom.md → `internal/minispecsdom/crc.go`
- [x] crc-SeqSdom.md → `internal/minispecsdom/seq.go`
- [x] crc-DesignSdom.md → `internal/minispecsdom/design.go`
- [x] crc-UISdom.md → `internal/minispecsdom/ui.go`
- [x] crc-Renumber.md → `internal/update/renumber.go`
- [x] crc-Markdown.md → `internal/minispecsdom/mdbase.go`
- [x] crc-Delimiters.md → `internal/minispecsdom/delimiters.go`
- [x] crc-Links.md → `internal/query/links.go`
- [x] crc-Refs.md → `internal/query/refs.go`
- [x] crc-LinkRepair.md → `internal/update/links.go`
- [x] crc-FinishedCarve.md → `internal/update/finish.go`

### Sequences
- [x] seq-queue-item.md → `internal/pending/pending.go`, `internal/parser/trajectory.go`, `internal/cli/pending.go`, `internal/pending/message.go`
- [x] seq-validate-trajectory.md → `internal/validate/trajectory.go`, `internal/cli/cli.go`
- [x] seq-init.md
- [x] seq-parse.md
- [x] seq-query.md
- [x] seq-update.md
- [x] seq-validate.md
- [x] seq-phase.md
- [x] seq-reporoot.md
- [x] seq-config.md
- [x] seq-bootstrap.md
- [ ] seq-alarm-freshness.md
- [x] seq-carve-status.md → `internal/parser/carve.go`, `internal/cli/cli.go`
- [x] seq-backup.md → `internal/backup/backup.go`, `internal/project/git.go`
- [x] seq-design.md → `internal/minispecsdom/design.go`, `internal/minispecsdom/gaps.go`
- [x] seq-ui.md → `internal/minispecsdom/ui.go`, `internal/minispecsdom/seq.go`, `internal/validate/validate.go`
- [x] seq-renumber.md → `internal/cli/cli.go`, `internal/update/renumber.go`, `internal/minispecsdom/seq.go`, `internal/query/seqrefs.go`, `internal/project/git.go`
- [x] seq-links.md → `internal/minispecsdom/mdbase.go`, `internal/query/links.go`, `internal/update/links.go`, `internal/update/finish.go`, `internal/query/refs.go`
- [x] seq-current.md → `internal/minispecsdom/current.go`
- [x] seq-done.md → `internal/minispecsdom/done.go`
- [x] seq-pending.md → `internal/minispecsdom/pending.go`
- [x] seq-carve.md → `internal/minispecsdom/carve.go`
- [x] seq-partline.md → `internal/minispecsdom/partline.go`
- [x] seq-anchor.md → `internal/minispecsdom/comment.go`
- [x] seq-harvest.md → `internal/parser/harvest.go`, `internal/minispecsdom/langs.go`
- [x] seq-testdoc.md → `internal/minispecsdom/testdoc.go`
- [x] seq-gaps.md → `internal/minispecsdom/gaps.go`
- [x] seq-requirements.md → `internal/minispecsdom/requirements.go`

### Test Designs
- [x] test-Parser.md → `internal/parser/parser_test.go`, `internal/parser/testdoc_test.go`, `internal/parser/design_test.go`
- [x] test-Update.md → `internal/update/update_test.go`, `internal/update/alarmfields_test.go`, `internal/update/addreq_test.go`, `internal/update/adopt_test.go`
- [x] test-Query.md → `internal/query/seqrefs_test.go`, `internal/query/gaps_test.go`, `internal/query/implementation_test.go`, `internal/query/coverage_test.go`, `internal/query/fingerprint_test.go`, `internal/query/design_test.go`
- [ ] test-CLI.md → `internal/cli/cli_minted_test.go`, `internal/cli/cli_artifacts_test.go`
- [ ] test-Validate.md → `internal/validate/validate_test.go`, `internal/validate/agreement_test.go`, `internal/validate/scope_test.go`, `internal/validate/ui_test.go`
- [x] test-RepoRoot.md → `internal/project/reporoot_test.go`
- [ ] test-Config.md → `internal/project/config_test.go`
- [x] test-Git.md → `internal/project/branches_test.go`, `internal/project/git_test.go`, `internal/project/history_test.go`
- [x] test-Track.md → `internal/project/track_test.go`
- [x] test-Init.md → `internal/project/init_test.go`
- [x] test-Bootstrap.md → `internal/cli/bootstrap_test.go`
- [ ] test-Alarm.md → `internal/alarm/alarm_test.go`, `internal/alarm/brief_test.go`, `internal/query/alarms_test.go`, `internal/cli/cli_alarms_test.go`
- [x] test-Carve.md → `internal/parser/carve_test.go`, `internal/cli/cli_carves_test.go`
- [x] test-Backup.md → `internal/backup/backup_test.go`, `internal/project/git_test.go`, `internal/parser/trajectory_test.go`
- [x] test-Pending.md → `internal/pending/pending_test.go`, `internal/cli/cli_pending_test.go`, `internal/pending/create_test.go`
- [x] test-CommitMessage.md → `internal/pending/message_test.go`, `internal/cli/cli_message_test.go`
- [x] test-TrajectoryValidate.md → `internal/validate/trajectory_test.go`
- [x] test-Trajectory.md → `internal/parser/trajectory_test.go`, `internal/cli/cli_next_id_test.go`
- [x] test-Markdown.md → `internal/minispecsdom/mdbase_test.go`
- [x] test-Links.md → `internal/query/links_test.go`, `internal/cli/cli_links_test.go`
- [x] test-Refs.md → `internal/query/refs_test.go`, `internal/cli/cli_refs_test.go`
- [x] test-LinkRepair.md → `internal/update/links_test.go`, `internal/cli/cli_repair_test.go`
- [x] test-FinishedCarve.md → `internal/update/finish_test.go`, `internal/cli/cli_finish_test.go`
- [x] test-Current.md → `internal/minispecsdom/current_test.go`
- [x] test-Done.md → `internal/minispecsdom/done_test.go`
- [x] test-PendingSdom.md → `internal/minispecsdom/pending_test.go`
- [x] test-CarveSdom.md → `internal/minispecsdom/carve_test.go`
- [x] test-PartLine.md → `internal/minispecsdom/partline_test.go`
- [ ] test-TraceabilityComment.md → `internal/minispecsdom/comment_test.go`
- [x] test-Languages.md → `internal/minispecsdom/langs_test.go`
- [x] test-Harvest.md → `internal/parser/harvest_test.go`
- [x] test-TestDoc.md → `internal/minispecsdom/testdoc_test.go`
- [x] test-Delimiters.md → `internal/minispecsdom/delimiters_test.go`
- [x] test-Gaps.md → `internal/minispecsdom/gaps_test.go`
- [x] test-Requirements.md → `internal/minispecsdom/requirements_test.go`
- [x] test-CRCSdom.md → `internal/minispecsdom/crc_test.go`
- [x] test-SeqSdom.md → `internal/minispecsdom/seq_test.go`
- [x] test-DesignSdom.md → `internal/minispecsdom/design_test.go`
- [x] test-UISdom.md → `internal/minispecsdom/ui_test.go`
- [x] test-Renumber.md → `internal/update/renumber_test.go`

## Documentation

- [x] docs/user-manual.md
- [x] docs/developer-guide.md

## Gaps

- A1: R37 (MCP server mode) deferred to future version
- A2: R1-R66 pre-existing code lacks inline requirement refs

- T1: R56 retired by R117 (2026-08-07 repository-root detection)
- [ ] O1: query uncovered lists retired requirements while validate skips them — R56 appears there now that its ref was correctly removed, reading as work to do. Both are defensible for their purpose, but the raw query invites a reader to re-cover a requirement that is deliberately dead
- [ ] O2: DetectFrom in project.go duplicates the new isDir helper from reporoot.go (os.Stat + IsDir inline). One-line reuse, same package, noticed during simplification of the repo-root work
- [ ] O3: Project.RootPath is the design root but its name says neither — the exact ambiguity R107 exists to remove. Renaming touches every call site, so it was left out of the repository-root work rather than folded in
- [ ] O4: No test covers loadProject end-to-end against a real design root: resolveConfigFrom is well covered, but the wiring from Detect through loadProject to a Project with Origins populated is only exercised by running the binary
- [ ] O5: gate() and runInit() have no automated test: both resolve the repository root from the process working directory, so testing them needs os.Chdir — process-global state, unsafe alongside parallel tests. The refusal messages, the exempt/known command sets and the flag table are covered directly (test-Bootstrap.md); the wiring between them is only exercised by running the binary, which was done by hand end-to-end this session. Repair: thread a start directory through gate as RepoRootFrom already does for RepoRoot. **Amended 2026-08-16: the stated blocker is softer than it reads.** internal/cli/cli_next_id_test.go now chdirs into a temp tree and drives runQuery, restoring via t.Cleanup — so chdir testing is workable today, provided the test is never marked parallel. That does not close this gap (gate and runInit are still untested and threading a start directory is still the better repair) but it removes "we cannot test it" as the reason, which is the part that would otherwise keep the gap parked forever. Note t.Chdir, the tidier form, needs go1.24 while the module declares go1.21 **Amended 2026-09-27:** the first gate test exists — `TestGateReportsAYAMLConfigBeforeNoConfig` (test-Bootstrap.md alarm 4) drives `gate` from a temporary tree with `os.Chdir`, not parallel, and covers only the YAML path; the rest of `gate` and `runInit` remain untested, so the gap stays open.
- [ ] O6: Git.Tracked reports a genuine git failure as "not tracked". ls-files --error-unmatch exits non-zero both when a path is untracked and when the command itself fails, and the error is discarded. Harm is bounded — a spurious preference note, never a refusal — but it is the project's own "report absence as error, never as silence" theme violated at a seam that exists to interrogate an external tool. Repair: distinguish exit 1 from other failures
- [ ] O7: printUsage's query-subcommand list is a hand-maintained mirror with no completeness check. knownCommands has TestKnownCommandsCoversEveryDispatchedCommand asserting it covers every dispatched top-level command; nothing does that for the query subcommands, which live in a prose block. next-id was added to it by hand and nothing would have reported the omission. Repair: a table the dispatch switch and the usage text both read, or a test that greps the switch cases against the block
- [ ] O8: strconv.Atoi(strings.TrimPrefix(id, "R")) is now a sixth copy of one idiom — validate.go:248, :431, :454, update.go:extractNum, and query.go:nextReqID. A parser.ReqNum(id) (int, bool) collapses all six. Noticed during simplification of the next-id work; left out because it is a cross-package edit of code that pass did not touch
- [ ] O9: A done entry whose header carries no identifier slot is skipped silently. `parseDoneIDs` reads the slot between the date's em dash and the title's colon; a header with no colon yields nothing and is not distinguished from one that legitimately discharged no ID. Measured 2026-08-16 in ark: 2 of 54 entries are in a pre-adoption shape with no colon, hiding queue IDs #84, #83 and #46, and the per-file count (R197) reports 46 identifiers without saying that 2 entries were unread. Latent rather than live — ark's maximum #117 comes from a conforming entry — but it is the R190 collision arriving through a third door. The fix is conformance reporting, which belongs to `validate trajectory` (carves/trajectory-tool.md#3), not to next-id

- [x] O10: A bare `**Inject:**` anchor may resolve to a *use* or a *doc comment* rather than its declaration. `sitePattern` (R206) hands git a bounded name, and git's `-L` takes the first line that matches — which in this repository's own `sdom/doc.go` on `old-sdom` was the `// Render returns …` comment two lines above `func (d *Doc) Render`. Measured 2026-09-04. The alarm then watches the comment's lines and reports a clean reading over a rewritten body. `old-sdom` fixed this with an extent computed from a parse (its R404–R406) instead of asking git for the range; that is the reclaim behind the stopgap, over `github.com/zot/simple-dom`'s declarations once the module dependency is wired.
- [x] O11: git's `-L` range for a declaration runs to the line before the next declaration, so it includes the trailing blank line — and appending code after a method makes that method report *changed*. Measured 2026-09-04 while testing R205: `func (a *A) Run()` with nothing after it was attributed to the commit that appended `B` below it, and the test had to place a function after each method to get a stable range. In a live repository this is a **spurious stale** on every alarm whose site is the last declaration in its file. The same repair as the gap above: an extent from a parse, which stops at the closing bracket.
- [x] O12: The per-item commit discipline is a rule an agent must remember, and nothing checks it. DECIDED (Bill, 2026-09-04): one squashed commit per queue item, checkpoints folded with `squash` (never `fixup`) so every message survives, the body rewritten as `Step N — <subject>` sections in commit order so the sequence is visible (successive checkpoints touch the same files and a later one can alter an earlier one), one sign-off, and no commit hash in a `**Pulled:**` line since the squash rewrites it away. The reason it is a rule and not a mechanism: the census asks git and git sees only committed code, so the honest shape was commit → pull → record → commit, three per item at the floor and five on 2026-09-04. The tool's half: `pending finish` is the natural place to perform or verify the squash — it already knows the item's first commit from the current file's context and leaves the carve flip as an uncommitted tail today — and a `**Pulled:**` record that named a commit the tool owns would close mini-spec-tool's `O20` (the same-day blind spot) at the same time. Until then the rule lives in SKILL.md and in memory.
- A3: R235 — the slot is cranked out in full by its verbs and documented in `/mini-spec`, revert especially — has no code site in this design root. The documentation half is discharged in `.claude/skills/mini-spec/SKILL.md` (*When a queue operation goes wrong*), which is **outside this design root** and so earns the requirement no implementation coverage; the crank-out half is the `pending revert`/`replay` verbs' and lands with them (carves/done/sdom-reclaim.md Item 3, landed as `#69`), at which point this entry can be revisited. Approved rather than open because nothing in `tool/` will ever satisfy the documentation half, and a check that reports a permanent absence is a nag rather than a gap.
- [x] O13: The dependency's Pending reader reads an entry title with a lazy `\*\*(.*?)\*\*` match, so a title carrying emphasis inside it would read back cut at the interior run — the flanking-rule read the August tree had (old R389's second half). Measured 2026-09-05: 0 of 11 live entries carry one. Raised with mini-spec-tool, which held the reader until the 2026-09-14 move; the write half (R255) refuses only a wrapped title
- [x] O14: `minispecsdom.Pending.Place` at the last position appends at the end of the document, after any `---` rule and commentary that follow the entries — a queue entry inside the commentary, which trajectory-format.md forbids (R260). Measured 2026-09-05 by probe on a fixture with trailing prose. The live PENDING.md ends with its entries, so `--last` places correctly there today. Raised with mini-spec-tool, which held the reader until the 2026-09-14 move; the adapter has no API to insert before the rule
- [x] O15: `add-item --last` then `finish` leaves the pending file one blank line longer than it started: `Pending.Place` at the end prepends a newline when the document does not end in one, and `Remove` does not take it back, so the two are not inverses on the file (R270). Measured 2026-09-05 with and without trailing commentary. `TestAddThenFinishLeavesTheQueueFileByteIdentical` skips naming this gap until the dependency lands the fix
- [x] O16: `minispecsdom.Carve.SetMarker` treats only `OPEN` as a transient, so `pending replay` after `pending revert` appends `**OPEN (#N.)**` beside the `**REVERTED (#N.)**` it should replace — one line asserting both states, the contradiction the marker rule exists to prevent (R230). `specs/backup.md` (R230) and the skill name REVERTED as the transient a revert writes; the format's `### Markers` section never listed it, which is the gap on our side, closed the same day. Measured 2026-09-05 by smoke test on a copy of this repository and by probe; Item 2's replay test asserted the new marker's presence and could not see the survivor. Raised with mini-spec-tool, which held the reader until the 2026-09-14 move
- [x] O17: `minispecsdom.Carve.SetMarker` with no transient to replace appends the marker at the end of the line, after any trailing prose — `… **REVERTED (#N.)** Needs Item 1. **OPEN (#N.)**` — where the format's grammar is `Head Marker* Text?`, so the written line is one the reader lists as non-conforming. Measured 2026-09-05 by probe. Raised with mini-spec-tool, which held the reader until the 2026-09-14 move
- [ ] O18: The independent flat-scan cross-check of every carve's `## Status` block (old-sdom R449, R450, R452, R453: a second opinion written from the documented format, never from the reader's own pattern, so a swallowed part line is found by something that does not read through the same parse) is not carried into `validate trajectory`; R298 reports the reader's own `Stateless()` list instead, which cannot see a line the parse never returned. Its home is queue item #55, which owns `UnreadEntries` and its callers
- [ ] O19: Two readers of the queue files coexist: `ScanTrajectory` still reads item IDs by regex for `next-id item` (its alarms in test-Trajectory.md pin `parseDoneIDs`), while `validate trajectory` reads entries through the dependency's Pending and Done readers (`ScanQueue`). They should converge on the dependency or be made an explicit second opinion that reports where they disagree; today a disagreement is silent. Measured 2026-09-05 on this repository: regex 58 IDs in DONE.md, the dependency 17 entries — see the next gap
- [x] O20: The dependency's markdown base absorbs from a double-backtick code span to the end of the file: DONE.md line 711 carries ``What vouches for an ` `` — valid CommonMark, a two-backtick span holding one backtick — which the bracket table, knowing only one- and three-backtick spans, reads as an empty span plus a stray opener, inverting the file's backtick parity from there; `minispecsdom.ParseDone` returns no further entries and lists nothing unread; 41 of 58 entries vanish silently, and every downstream check reads the remainder as the whole ledger. Found 2026-09-05 by porting `validate trajectory`, made visible by R300's second-opinion check, which lists the 42 IDs. `make validate` is red on this repository until the dependency reads the span correctly (or the sentence is rewritten, which would be repairing the subject for the instrument's sake). Sent as `requests/double-backtick-span-absorbs.md`, corrected and decided in `requests/backtick-run-groups.md` (groups for five backticks down to one)
- T2: R205 retired by R304 (2026-09-06 sdom-reclaim Item 6: the extent replaces the pattern)
- T3: R206 retired by R303 (2026-09-06 sdom-reclaim Item 6: the extent replaces the pattern)
- [ ] O21: Only Go sources have a site extent: `siteExtent` parses with `sdom.LangGo` and `schema.Go`, so an `**Inject:**` naming a markdown heading or a symbol in another bundled language reads unresolvable. Every site in this repository and mini-spec-tool is Go today (225 of 225, measured 2026-09-06); old-sdom's `headingExtent` (its R402) is the markdown half to reclaim when one appears
- [ ] O22: `validate` does not report an unclosed backtick run, fence or `<!--` in `design/` or `specs/` documents. `validate trajectory` reports it for the queue files, the current file and every carve (R302); the design-document readers here are the pre-sdom line readers and say nothing. On `old-sdom` R443 reported both, wired 2026-08-22 after one unclosed run hid 78 of 115 gap entries for a day. Returns with the readers `requests/three-readers.md` asks for
- [ ] O23: `update add-gap` and `update retire` take their prose as a shell argument; the trajectory verbs take `--…-file` forms because a backtick in a double-quoted argument is command substitution and the text vanishes silently. `old-sdom` gave every prose-taking verb a file form (`add-gap --body-file`, `retire --reason-file`); these two are the ones this tree still lacks
- [x] O24: `pending add-item` on a part marked `REVERTED` refuses ("part N already carries queue ID #M; a part records exactly one item") before the backup slot's release of the reverted attempt runs, so re-adding the very part that was reverted — the common case — is refused, while a mutation on a sibling part releases it and the re-add then succeeds. Measured by mini-spec-tool 2026-09-06 (`requests/reverted-part-readd-collision.md`). Repair: run the release before the collision check, or exempt a `REVERTED` marker naming the slot's own reverted item
- T4: R379 retired by R396 (2026-09-04 sdomification Item 4: Unread carries lines)
- T5: R373 retired by R407 (2026-09-05 sdomification Item 6: Place lands where the entries end)
- T6: R375 retired by R408 (2026-09-05 sdomification Item 6: Remove closes the tail; Place then Remove is the identity)
- T7: R367 retired by R409 (2026-09-05 sdomification Item 7: REVERTED is a transient; a marker inserts before trailing prose)
- [ ] O25: `minispecsdom.Pending.Place` accepts entry text that opens a bracket group never closed (a lone asterisk in a status), so the entry itself reads back and the check passes while every later entry falls inside the unclosed run and is not read. A write path should refuse text whose placement grows `Unread`, since the file it produces is one its own reader cannot fully read. Ported 2026-09-14 from mini-spec-tool O28, measured there 2026-09-06 on its queue
- [x] O26: `minispecsdom.Gaps.Add` appends its line to a file with no final newline without supplying one, so the new gap glues onto the last gap's line and the read-back finds nothing; the write should end the previous line before appending, as `Requirements.Add` and the trajectory writers do. Ported 2026-09-14 from mini-spec-tool O30, measured there 2026-09-07 at `ceafd0c`, where every `add-gap` was refused until a newline was added by hand
- [x] O27: Every relative link in a carve breaks when the carve moves to `carves/done/`, and nothing rewrites them: `query links carves/done/*.md` reads 32 `missing` in `carves/done/trajectory-tool.md` alone, every one written relative to `carves/` (measured 2026-09-15, the verb's first run). The skill says to rewrite the links as part of the move; the move is a hand `git mv` today, so the rule has no forcing function. Repair is two-sided: rewrite the 32 in the document, and either give the tool a move verb that rewrites `../` and `done/` links, or wire `query links` into `validate` (reference-discipline Item 3) so a broken move is reported on the next run rather than found by a cloner. Filed 2026-09-15 as [reference-discipline.md](../../carves/done/reference-discipline.md) Item 4, which carries the predicate and the two open decisions
- [x] O28: `update finished-carve` and `update repair-links` read links only in the live carves, the done carves and the three trajectory files, so a spec or design document that links a carve — `specs/index.md` links `carves/done/minispecsdom-move.md` today — is outside both and breaks unreported when that carve moves. The population is repository-scoped and the design roots are below it (two here), so widening it means walking every `design/` and `specs/` under the root; `query links` over those files after the fact is the workaround (2026-09-15, #85).
- T8: R244 retired by R476 (2026-09-15 item-identifiers: the item number is the identifier, no hash)
- T9: R245 retired by R477 (2026-09-15 item-identifiers: the item number is the identifier, no hash)
- T10: R247 retired by R478 (2026-09-15 item-identifiers: the item number is the identifier, no hash)
- T11: R455 retired by R488 (2026-09-15 reference-discipline Item 2: the class is git's, the population is every tracked markdown file)
- T12: R463 retired by R489 (2026-09-15 reference-discipline Item 2: the class is git's, the population is every tracked markdown file)
- T13: R472 retired by R490 (2026-09-15 reference-discipline Item 2: the class is git's, the population is every tracked markdown file)
- T14: R485 retired by R491 (2026-09-15 reference-discipline Item 2: the class is git's, the population is every tracked markdown file)
- [x] O29: A carve's move rewrites only the tracked documents (`#90`), so the tool's own documents go stale: the three trajectory files, the private carves under `.carves/` and both `done/` directories are ignored files and fell out of the population when public-is-tracked was applied to every verb. Two questions were conflated — *whom is a pointer for* (severity, git's to answer) and *who wrote it* (the tool, for every document it sites). Measured 2026-09-16: after `trajectory-tool.md` moved on 09-14, the done ledger still links `carves/trajectory-tool.md` at line 15 and every done entry that landed one of its parts still carries `` Part `carves/trajectory-tool.md#k` ``, a code-span pointer no link machinery reads; `validate trajectory` passes because done entries' part documents are never resolved. Repair: `finished-carve` and `repair-links` take the union of the tracked documents and the sited ones — trajectory files, `carves/`, `.carves/`, their `done/` — the move also rewrites `Part` pointers through the done reader, and `validate trajectory` reports a done entry whose part document is missing and lists the ledgers' unresolvable links as notes (Bill, 2026-09-16)
- T15: R9 retired by R513 (2026-09-25 #93 harvest through the language tables)
- T16: R38 retired by R509 (2026-09-25 #93 harvest through the language tables)
- T17: R39 retired by R509 (2026-09-25 #93 harvest through the language tables)
- T18: R57 retired by R509 (2026-09-25 #93 harvest through the language tables)
- T19: R58 retired by R509 (2026-09-25 #93 harvest through the language tables)
- T20: R59 retired by R513 (2026-09-25 #93 harvest through the language tables)
- T21: R60 retired by R518 (2026-09-25 #93 harvest through the language tables)
- T22: R67 retired by R514 (2026-09-25 #93 harvest through the language tables)
- T23: R104 retired by R514 (2026-09-25 #93 harvest through the language tables)
- T24: R105 retired by R513 (2026-09-25 #93 harvest through the language tables)
- T25: R106 retired by R511 (2026-09-25 #93 harvest through the language tables)
- T26: R126 retired (2026-09-25 #93 harvest through the language tables)
- [x] O30: Configuration is YAML and moves to TOML (Bill, 2026-09-25): `.minispec/config.toml` and a design root's `.minispec.toml`; a `config.yaml` or `.minispec.yaml` found is an error naming the file and saying to convert it by hand, and the tool exits. TOML keeps an absent array distinct from `[]` with no null (measured, BurntSushi/toml v1.5.0), which the language definitions of #93 rely on; unknown keys are named, not dropped; `init --repair` edits the `track` line in place, since the TOML encoder keeps no comments.
- T27: R177 retired by R524 (2026-09-25 #94 configuration moves to TOML)
- T28: R517 retired by R521 (2026-09-25 #94 configuration moves to TOML)
- [x] O31: The CLI help still shows `finish <N> --commit <hash>`, but `pending finish` takes no `--commit` since the item number became the identifier (2026-09-15); `#94` finished without one on 2026-09-27. The usage line misleads a reader into looking for a hash. Seen 2026-09-29 in `minispec` with no arguments.
- [x] O32: `pending commit-message` counts an item as committed when any message on HEAD's history contains `#N` anywhere (`Git.NamedItems`, `itemRefRe` over `git log --format=%B`), so a commit that only mentions a queued item lands it. Measured 2026-09-29: `ff59d9e` wrote "then `query implementation` (#92)" while planning it; after `#94`, `#93` and `#92` finished, the tool refused with "every done entry is named by a commit; nothing to compose (the newest, #92, is named)", and because the run stops at the first named entry it dropped `#93` and `#94` too. The signal to read is the line the tool itself writes — `Items #N, #M.` and, on an amend, `Also lands #N.` — not a `#N` in prose. The done entry's commit slot, the other half of the stop rule, is unaffected.
- [x] O33: `query implementation` in number mode does not say when a selected number is not a requirement: `query implementation R99999` prints `R99999` and `no impl refs`, reading as an unimplemented requirement. It should say `no such requirement` (Bill, 2026-09-29), the way `query gaps` names an ID that matches nothing.
- T29: R479 retired by R530 (2026-09-29 #95: a #N mentioned in prose read as a landing (O32))
- [ ] O34: `query alarms --brief` names each alarm's test files but not its tests, so a delegated puller chooses its own `-run` filter, and a filter that selects none of the guarding tests returns a well-formed green indistinguishable from an alarm that did not ring. Measured 2026-09-29: of twelve delegated re-pulls, test-Init alarm 2's puller ran `-run 'TestInit'`, which matches none of the `TestRepair…` / `TestSetTrack…` tests guarding `setTrack`, and came back green; the same injection over the whole package failed three tests. The brief should name the tests that guard the alarm, or direct a run of the whole package, and say that a green with no guarding test in the run is no result. **Decided (Bill, 2026-09-29): not named — the brief runs every test in its `Directories:` unfiltered and the pull records which went red; see carves/gaps-2026-0929.md Item 1.**
- [ ] O35: `pending finish --body-file` places a done-entry body its own reader cannot fully read, and says nothing: a body line beginning `- ` at column zero reads as an entry-like line outside the shape. Measured 2026-09-29: `#92`'s body carried three such bullet lines; the finish reported success, and `validate trajectory` later noted 3 unread lines in DONE.md. The write should refuse, or report, a body whose placement grows `Unread` — the done-file twin of `O25`. **Amended 2026-10-26:** measured again at `#106` — 24 body lines of `#100`–`#104` in this repository's done file, found only once the unread note named its lines (R574), hand-repaired by indenting them two spaces. The delimiter refusal (R572) does not catch it, since the line holds no refused run. Filed again in error as `O41`.
- [x] O36: `update add-ref` on a CRC card with no `**Requirements:**` line writes the file back unchanged and reports success (`Update.AddRef`: the line loop finds no match, nothing is inserted, the write and the nil return happen anyway). Live today for any card that lost its line, and made routine by Bill's rule of 2026-09-30 that removing a card's last requirement removes the line. `validate` reports such a card as an orphan, so the card is not silent — the verb is: an agent re-adding the ref is told it succeeded. Repair: insert the line beneath the card's heading when absent. Owed by carves/done/traceability.md Item 5.2, with a test and an alarm.
- [x] O37: `update retire` is not atomic: it writes `requirements.md` before `design.md`, so when the gap write is refused the requirement already carries `(Retired Tn — see …)`, and the next `retire` reads the gaps, does not find `Tn`, and assigns it again. Measured 2026-10-08 against ui-engine's `design.md` at `f13b1a1` (no final newline, so `O26` refused the write): two retirements both became `T1` (ark `requests/ms-subsections.md`). Repair: prepare and read back both writes before committing either, and draw the T number from both files
- [x] O38: `minispecsdom.Gaps.Add` appends every entry at the end of the Gaps section, so in a section grouped by `###` subsections a new `T` lands under the last subsection (often `### Oversights`) rather than at the section head or a matching subsection. Readers are unaffected (`query gaps` reads all of them); the placement is wrong. Measured 2026-10-08 on a fixture; asked for by ark `requests/ms-subsections.md`
- [x] O39: `pending finish --resolve` closes a gap only for a gap-sourced item; a part-sourced item whose part names its gaps (`3.2 — … (`O26`)`) lands the part and leaves the gaps open, saying "the resolve flag did nothing" — while the gaps carve promises the gap is resolved when its part lands. Measured on `#101`, 2026-10-08. DECIDED (Bill, 2026-10-08): `--resolve` follows the part to every gap its title names — IDs of letters S, D, C, I, O, bare or backticked (R is a requirement in practice; A and T are permanent) — and a part naming gaps needs `--resolve` or `--no-resolve` like a gap-sourced item
- T30: R433 retired by R550 (2026-10-08 #103: Add places by subsection)
- T31: R509 retired by R552 (2026-10-08 #104: tables chosen by pattern, extension or interpreter line)
- T32: R526 retired by R555 (2026-10-08 #104: definitions name files as well as extensions)
- [x] O40: A markdown special written outside backticks makes every reader skip its line without naming it: a quoted glob such as `"src/**"` reads as a `**Label:**` marker, and a lone `*` pairs with a later one into italics, in `design/`, `specs/`, both queue files, the current file and every carve; a backslash path does the same in the design-document readers only. Neither `validate` nor `validate trajectory` fails on the line, and both "lines were not read" notes give per-file counts, never lines, though the trajectory readers' `Unread` already carries line and reason (R396). Measured 2026-10-26: 13 lines on ark's `design/test-Matcher.md`, and by injection into copies of this repository's trajectory files and `carves/sdom.md`, where a glob in the status block also took the next part line and surfaced only as an orphan. ark's request `ark-to-minispec-specials` asks that `validate` fail naming file and line, sparing fields the tool parses and intended bold
- T33: R328 retired by R573 (2026-10-26 #106: the coverage note names each unread line, not a count per file)
- T34: R302 retired by R574 (2026-10-26 #106: the coverage note names each unread line, not a count per file)
- [x] O41: Duplicate of `O35`, filed in error 2026-10-26 at `#106`; its measurement is folded into `O35` as an amendment.
- [x] O42: A dunder such as `__init__` written bare passes the delimiter rule as bold: the leading `__` is opener-shaped, the trailing one closer-shaped, and they pair, so the readers see bold around `init` and the literal is lost without a word. Intraword `_` is plain text (R559) only with a letter or digit on both sides, which a dunder at a word boundary lacks. Found while writing `#106`'s tests, not measured on a corpus. Repair to weigh: refuse a `__` pair whose content is a single identifier with no space, or leave it as bold the author may have meant. Measured 2026-11-29 through the rule's own scan over 10,564 markdown files in `~/work`: 247 such pairs, all deliberate bold in third-party docs (Cordova plugins, Unity package caches, kubo), and none a real dunder or in a mini-spec project; the 75 real dunders found sit in backticks or code blocks. Bill, 2026-11-29: kept as bold, no refusal
- [x] O43: `pending add-item --status-file` with a two-line status fails the entry's read-back in `Pending.Place` (only the first line reads back) and refuses with a dump of internal fields and pointers (`head:0x…`) rather than a sentence; nothing is written, so it is safe, but an agent cannot act on the message. Found 2026-10-26 at `#106` when a test fixture used a two-line status. Repair: refuse a multi-line status up front, naming the line, or make the entry carry one
- [x] O44: `pending finish` resets the current file's Active section whatever item it finishes, so closing a non-active item wipes the active item's context. `Finish` calls `parser.ResetCurrent` unconditionally (`internal/pending/pending.go`). Reported by ark 2026-10-29 (`requests/minispec-pending-finish-defects.md` there, tool 4.0.1): finishing #122 while #185 was active left `_No active item._` and lost about 60 lines of #185's handoff; recovered only because the context file still existed. Expected: reset only when the finished item is the active one.
- [x] O45: `minispec help` still advertises `finish <N> --commit <hash>`, which `finish` rejects with "flag provided but not defined: -commit"; the commit left `finish` on 2026-09-15 when the item number became the identifier, and the usage line in `internal/cli/cli.go` was not updated. Reported by ark 2026-10-29 (`requests/minispec-pending-finish-defects.md` there). Its related claim, that flags after the item number go unparsed, does not hold: `finish` has parsed flags anywhere since v3.0.0 (`parseFlagsAnywhere`); the `--commit` refusal was the error they saw.
- [x] O46: The alarm census cannot find a generic Go function: `siteExtent` returns count 0 for `func popFront[T any](q *[]T) T` and `func readStatusOffActor[T any](...)`, while a plain function beside them resolves (probed 2026-10-30), so an alarm anchored on one reads as a rotted anchor. Probed 2026-10-30: the miss is simple-dom's — `schema.Go` emits no declaration for a generic function, though generic types and methods on generic receivers come out right; carried as Item 4 of the private sdom carve. Reported by ark 2026-10-25 (`requests/minispec-generic-anchor.md` there).
- [x] O47: `pending finish` is not atomic: the carve, the gap, the current file and the pending file are each written by their own `editFile`, and `DONE.md` last, so a failed DONE prepend leaves the other four applied — the entry gone from the queue, the part landed, nothing in the ledger — and a retry answers `no entry for #N`. The refusal then says `nothing was written`, true of `DONE.md` alone. Seen by ark 2026-10-24 on 4.0.1 with a body holding bullets that open `- **Word.**` (their guess at the trigger, unverified); the sequential writes are confirmed in `Finish` and `CompleteItem`. Reported in ark's `requests/minispec-finish-partial-write.md`.
- [ ] O48: `validate`'s per-file `missing traceability` check counts only a comment with a `CRC:` field (`hasCRC` in `Validate.Run`), though the harvest takes refs from `Test:` and `Seq:` comments and the skill names all three as traceability fields; a test file headed only by `// Test: test-X.md | R1` is reported missing. Repair needs a decision on what satisfies the per-file check. Reported by microfts2 2026-10-24 (`requests/minispec-test-field-traceability.md` there).
- [ ] O49: The shell reader loses comments in frictionless's `install/mcp` without a word: read as shell through its `#!/bin/bash` line, the harvest returns one traceability comment (line 2) and none after it, so `# CRC: crc-CheckpointManager.md | R125` at line 271 is never counted, and no unread entry names the file (probed 2026-10-30). Likely a bracket group opened mid-script and never closed — a bash `case` pattern's lone `)` is the first suspect, unverified — and the harvest does not report a code file's unclosed groups. Reported by frictionless 2026-10-22 (`requests/minispec-traceability-inject-shebang.md` there).
- [ ] O50: A bare file name in `**Inject:**` is silently `unchecked`: `Git.LastChanged` asks `ls-files` for the path as written, so `backup.go:Backup.Start` for a file at `internal/backup/backup.go` reports no site and no reason. The skill's own Test Case Format example is bare (`links.go:SyncLinkPath`). Resolve a name matching exactly one tracked file, or name the miss and the candidate; and make the example repository-relative. Reported by preserveWhatsApp 2026-10-08 (`requests/alarm-census-go-only-and-bare-names.md` there), 40 alarms unchecked until rewritten.
- T35: R346 retired by R579 (2026-10-30 one window per pass: a window per comment was quadratic (#112))
- [x] O51: The alarm census spends about 16s of wall time on ark that a CPU profile does not see: `validate --timing` reports the census at 30.1s of 33.8s, while `perf` puts `schema.Go` at about 14s of CPU (measured 2026-10-30). The likely candidate, unverified, is waiting on the `git log -L` subprocess the census runs once per alarm site (about 288 on ark); one git process per file, or per run, would be a lever in this tool's own code. Measure the git time first. Found by `carves/done/performance.md` Item 3.
- [ ] O52: SKILL.md does not say which code an `**Inject:**` site can name. Only Go declarations have a site extent (`O21`), so a site in shell, Lua or Python reads `unresolvable`, and an agent anchoring an alarm there learns it from the census, or by reading `siteExtent`, as this session did on 2026-10-30. Repair: say so beside the `**Inject:**` field, pointing at `O21`, and drop the sentence when `O21` closes.
- [ ] O53: SKILL.md does not describe `update adopt-fingerprints`, `query fingerprint` or the census's nudge line, all landed at `#122` on 2026-10-30. An agent reading the nudge has nothing telling it what the verb does, that the moved records it names need a re-pull, or that `query fingerprint <hash>...` shows what changed since a proof. Repair: a paragraph under the `**Pulled:**` field, beside the fingerprint it already describes.
- [ ] O54: No verb shows, before a commit, which alarms sit on code the working tree has changed. The census compares a fingerprint with HEAD, so an edited site reads verified until the commit lands, and an alarm whose site was renamed away reads resolved too. Measured 2026-10-30: simple-dom's `db9c1b6` left test-Declaration `#2` (anchored on the removed `goNext`) and `#3` to be found by the census after committing, and every re-pull that day began by grepping `**Inject:**` lines by hand. Repair: a census mode comparing each fingerprint with the working tree (`DiskHash`), naming the sites whose code differs and those that no longer resolve on disk.
- [ ] O55: `pending commit-message` re-claims an item an earlier commit already landed when that commit's message names it only in prose: `NamedItems` counts a line of the form `Items #N.` or `Also lands #N.` and nothing else (R530), so `614713b`, a hand-written message mentioning `#125` in a sentence, leaves `#125` uncommitted to the tool, and the composed message for `e0599c3` named `#125, #126, #127` until it was edited by hand on 2026-11-29. Nothing warned. The rule is deliberate, since a passing mention is not a landing, so the repair is a notice rather than a looser regex: when an item the message is about to name appears in an earlier commit's message in prose, say so and name that commit; and a way to record such an item as landed without rewriting history
- [ ] O56: `update finished-carve` and `query refs` cannot see a root-relative pointer in a carve: `resolvePointer` resolves a backticked pointer from its own file's directory except in the three trajectory files, so the root carve's `carves/markdown-delimiters.md`, written from the repository root as all its pointers are, resolves to `.carves/carves/markdown-delimiters.md`, comes back empty, and is skipped without being counted. Finishing that carve on 2026-11-29 rewrote three pointers in `DONE.md`, reported `left 0`, and left both of `.carves/priorities.md`'s stale; they were found by a grep and fixed by hand. Repair (Bill, 2026-11-29): resolve a carve's pointer from the repository root and from the file's own folder, both
- [ ] O57: `query uncovered` prints its requirements in a different order on every run: `Query.Uncovered` in `internal/query/query.go` ranges over the `Coverage` map and appends as it goes, so the list takes Go's randomized map order. Measured 2026-11-29 at `#130`: the installed binary run twice on ark began `R3328, R832` and then `R303, R2760`, the same 331 requirements both times. Nothing is lost, but a byte comparison of the output flaps, which cost a check while measuring `#130` against the regex reader. Repair: sort by requirement number before returning
- [ ] O58: `update pulled` on an alarm whose `**Inject:**` site has moved keeps the prior pull under `*Earlier —*` as if it were made at the current site, so the history reads as two pulls of one function. Seen 2026-11-29 at #131, re-siting test-Update.md 7 to 11 from `update.go` to `minispecsdom/crc.go`; #129 annotated the same case by hand as a separate `*Pulled at …*` line. The repair: when the earlier pull was fingerprinted at a different site, name that site in the folded history
- T36: R95 retired by R617 (the step grammar widened with insertion letters; the token shape is R617 and R618)
- T37: R98 retired by R620 (contiguity now covers insertion letters and lettered runs)
- T38: R99 retired by R620 (contiguity of the first segment is the same per-parent rule, letters included)
- T39: R7 retired by R643 (the nested Artifacts form is no longer read; entries are the inline form, and a nested line is named unread (Bill, 2026-11-30))
- [ ] O59: `--json` after a `query` subcommand is silently ignored or misread by the subcommands that do not parse their own flags, and only the leading form `minispec --json query <sub>` works for them. Measured 2026-11-30 (`#137`): `artifacts`, `uncovered`, `next-id gap`, `next-id req`, `requirements` and `comment-patterns` print text; `coverage` refuses `--json` as a requirement ref and `traceability` tries to open a file named `--json`; `gaps`, `implementation`, `alarms`, `carves`, `links`, `refs` and `seq-refs` honor it. A caller that asks for JSON and gets text parses nothing, and nothing says the flag was dropped.
- T40: R18 retired by R651 (check and uncheck reach design.md manifest entries only, found through the views (Bill, 2026-11-30))
- T41: R19 retired by R651 (check and uncheck reach design.md manifest entries only, found through the views (Bill, 2026-11-30))
- [ ] O60: A test design's last folding field owns the blank lines before the next `## Test:` heading, so a write that replaces it (`update inject` demoting `**Pulled:**`, and the pulled-line writes) removes the separator and glues the next record's heading to it. Measured 2026-11-30 (`#138`): `update inject` on test-Update.md 16 dropped the blank line (restored by hand); 119 records across 24 test designs are glued this way, and test-CarveSdom.md's 9 all lost theirs in `1c8395f` when re-pulls were recorded. The readers still parse every record, so `validate` says nothing. The repair: `TestDoc.readFields` closes a folding field at its last non-blank line, and the glued records get their blank lines back.
