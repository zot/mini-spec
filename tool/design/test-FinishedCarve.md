# Test Design: FinishedCarve
**Source:** crc-FinishedCarve.md

## Test: a finished carve moves and every link follows, both directions
**Purpose:** R469, R471, R490, R474
**Input:** a root with `carves/x.md` (status block, every part landed) linking `../tool/a.md#s`, `done/old.md`, `other.md` and `nowhere.md`; `carves/other.md` linking `x.md#4`; `carves/done/old.md` linking `../x.md`; a tracked `specs/index.md` linking `../carves/x.md#4`; the ignored `PENDING.md` linking `carves/x.md`; an untracked `.carves/private.md` linking and pointing at `../carves/x.md`; an ignored `DONE.md` whose Part pointer names carves/x.md#1; `carves/done/x-twin.md` that must not be touched, and `carves/done/nowhere.md`, a file the carve never pointed at
**Expected:** `carves/done/x.md` exists with `../../tool/a.md#s`, `old.md`, `../other.md`, `nowhere.md` (left and reported, not retargeted at the twin); `carves/x.md` is gone; `other.md` reads `done/x.md#4`, `old.md` reads `x.md`, `specs/index.md` reads `../carves/done/x.md#4`, `PENDING.md` reads `carves/done/x.md`, the private carve's link and pointer read `../carves/done/x.md` with the key kept, and the ledger's pointer reads `carves/done/x.md#1` (R490, R498: every owned document, both kinds, exactly what `query refs --to` lists); every other byte of every file unchanged; the twin untouched; counts rewritten 10, left 1
**Refs:** crc-FinishedCarve.md, seq-links.md#4.3
**Code:** internal/update/finish_test.go
**Alarm:** 1
**Fire alarm:** compute the outgoing rewrite by the repair's search after the move rather than from the current target, with `carves/done/nowhere.md` present. Red: `nowhere.md` is retargeted to a file the carve never pointed at.
**Inject:** internal/update/finish.go:outgoingPlan
@alarm-hash: 44c974ca42e008bd
**Pulled:** 2026-09-15 — rang, by hand after the simplification pass, with the left link re-searched from the old location: `nowhere.md` was rewritten at the twin `carves/done/nowhere.md` and the report read rewritten 7, left 0; restore checksummed clean

## Test: the refusals leave every file as it was
**Purpose:** R469, R470, R473
**Input:** a carve with an open part; one with no status block; a path under `done/`; a path outside any carve directory; and a destination already present
**Expected:** each call returns an error naming the reason — the open part by its key — and a byte-for-byte comparison of the whole tree before and after shows nothing changed, including no file at the destination
**Refs:** crc-FinishedCarve.md, seq-links.md#4.2
**Code:** internal/update/finish_test.go
**Alarm:** 2
**Fire alarm:** check the destination after the rename instead of before. Red: `os.Rename` overwrites the file already at `done/`, the twin's bytes are gone, and the tree comparison names it.
**Inject:** internal/update/finish.go:FinishCarve
@alarm-hash: c7694d4fca633b39
**Pulled:** 2026-09-15 — rang, by hand after the simplification pass, with the destination check moved after the write: `a refusal created or removed a file: 11 files before, 10 after` — the twin at `done/` overwritten and the old file removed; restore checksummed clean. *First attempt did not distinguish:* the colliding fixture carve had no status block, so it was refused on that before either ordering reached the destination, and red came from the message rather than the tree; the fixture gained a landed status block before this record

## Test: the CLI verb, the report and the design-root independence
**Purpose:** R474, R475
**Input:** the root above with a `.git` marker, run from a subdirectory with no design root
**Expected:** exit 0, the report names the move, each rewrite as `file:line old → new`, the left link, and closes with the counts; a second run exits 1 because the carve is no longer in `carves/`
**Refs:** crc-FinishedCarve.md, seq-links.md#4.6
**Code:** internal/cli/cli_finish_test.go
**Alarm:** 3
**Fire alarm:** resolve the carve through `getProject()` like the other update verbs. Red: the run refuses with no design root.
**Inject:** internal/cli/verbs.go:updateVerbs
@alarm-hash: dbc8ec523de81571
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`, re-sited to `updateVerbs`: with `finished-carve` made design-scoped, the first run exited 1 with no design root; restore byte-clean
*Pulled at `internal/cli/cli.go:runUpdate` — 2026-11-30 — rang, by hand after #135 committed, re-pulled because runUpdate gained the renumber dispatch: with the carve resolved through getProject first, the run exited 1 with no design root; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `runUpdate`: with `finished-carve` dispatched after `getProject()`, `first run exited 1; want 0 with no design root`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#115` changed `runUpdate` the same day as the last pull, which only a fingerprint lets the census see: with `finished-carve` dispatched after `getProject()`, `first run exited 1; want 0 with no design root`; restore byte-clean *Earlier —* 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `runUpdate`: with `finished-carve` dispatched after `getProject()`, `first run exited 1; want 0 with no design root`; restore clean *Earlier —* 2026-09-15 — rang, by hand after the simplification pass, with the dispatch moved into the project-bound switch: `first run exited 1; want 0 with no design root`; restore checksummed clean. The same day a probe past the list — dropping the `MkdirAll` of `done/` — rang on this test too, whose fixture is the only one without a `done/` directory — and the site has since moved, so this is history rather than a record.*
