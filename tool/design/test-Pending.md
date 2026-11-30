# Test Design: Pending
**Source:** crc-Pending.md, crc-Trajectory.md, crc-Carve.md

**Reclaimed from `old-sdom` on 2026-09-05 (`#69`), over the dependency's readers.** Every
case below that the August tree carried is carried here with its requirement numbers remapped
(the map is in `.scratch/REVISE.md`); every `**Pulled:**` line was dropped in the port, because
a pull recorded against the August code is a claim about this one, and the injections were
re-run on this tree before being written back.

**Two of the August cases are gone rather than carried**, because their subjects moved into
the dependency: *checking off a part is three markings at once* and *a record is superseded
only when it is a transient* are `minispecsdom.Carve.Land`'s and the marker rule's (R219,
R220), tested where they live. The adapter's own guarantee — atomic write, byte-identical on
refusal — is in `test-Carve.md`.

**One case skipped for half a day, and says so.** The add-then-finish round trip was not
byte-identical on the dependency's `Place`/`Remove` pair (gaps `O14`, `O15`); the test skipped
naming them, and was un-skipped the same afternoon when their fix landed (mini-spec-tool #29).

**Pulled on this tree 2026-09-05, all thirty, with a probe past the list.** Twenty-eight rang
first time; one (the slot transaction) needed its test strengthened with a revert witness and
then rang; one (the parent part) cannot be reached from this side and says so. The probe past
the list — write the done entry *before* removing the pending entry in `CompleteItem` — rang,
though on a weak witness (`got 2 entries, want 1`, because the ordinary write then ran too);
nothing asserts the pending-first order directly, and that is left as a known thin spot rather
than a gap, since the dependency's `Remove` refusal is the only failure the order guards.

**Most of what these verbs guard is invisible when violated**, which is where the injections
belong. A wrong number is loud and any test catches it. A wrong **order** is silent: the work
still happens, the files still change, and a completion that wrote the queue before the carve
looks exactly like one that did not — until the process dies in between. Same for a write that
escapes the slot, a parent box that gets checked, and a record that gets overwritten. Those
are what the cases below spend their injections on.

## Test: both sides of the link are written, or neither is
**Purpose:** creation writes the queue entry and the part marker in one invocation, so the two cannot be created out of step (R241)
**Input:** a temp repository with a carve holding an unqueued part; run `add-item --from carves/x.md#3 "a title"`
**Expected:** the pending file gains an entry whose `Source:` names `carves/x.md#3`; the part line gains `**OPEN (#N.)**`; and the number cranked out is the one in both
**Refs:** crc-Pending.md, seq-queue-item.md#1.6
**Code:** internal/pending/pending_test.go
**Alarm:** 1
**Fire alarm:** write the queue entry and skip the marker. Goes red on the part line, and it is the failure the verb exists to prevent: a queue entry pointing at a part that does not know it is queued reads as correct from the queue side, which is the side anyone checks first
**Inject:** internal/pending/pending.go:mintAndPlace
@alarm-hash: 3d228f63a138a361
**Pulled:** 2026-09-05 — rang, `the part line is missing its marker, or lost its record`; the hand-removed-entry test rang with it. Injection is in `mintAndPlace`, where the marker write lives now — Inject re-sited

## Test: a mint and its write are one act
**Purpose:** the number is in a document the moment it exists, so `max()` over the queue files stays the whole truth (R241)
**Input:** a repository whose highest ID is in the **done** file rather than the pending one; mint twice in succession
**Expected:** the second mint is one higher than the first, and every minted number is present in a file before the command returns
**Refs:** crc-Pending.md, seq-queue-item.md#1.5
**Code:** internal/pending/pending_test.go
**Alarm:** 2
**Fire alarm:** mint from the pending file alone. Goes red on the fixture, whose maximum lives in the done file — the R190 collision, and the shape that made `next-id item` answer `DONE.md 0` correctly-by-luck in ark on 2026-08-16, right up until a high-numbered item completed
**Inject:** internal/pending/pending.go:mintAndPlace
@alarm-hash: 3d228f63a138a361
**Pulled:** 2026-09-05 — rang, `minted #4, want #10 — the maximum is in the done file`. Site is `mintAndPlace` — Inject re-sited

## Test: an unresolvable part is refused, and the refusal names what it looked for
**Purpose:** refuse rather than guess (R243)
**Input:** four pointers — a document that does not exist, a key no part carries, a key on the superseded bare-`#N` scheme, and a well-formed pointer to a part that **already carries a queue ID**
**Expected:** four refusals, each naming the document and the key; and **nothing written** in any of the four — no entry, no marker, no ID consumed
**Refs:** crc-Pending.md, seq-queue-item.md#1.4
**Code:** internal/pending/pending_test.go
**Alarm:** 3
**Fire alarm:** drop the already-queued check. Goes red with a second entry pointing at the same part — the state that leaves the *older* pointer resolving to work it never described, which nothing downstream can detect because both entries are individually well-formed
**Inject:** internal/pending/pending.go:AddItem
@alarm-hash: b0431252d722cc30
**Pulled:** 2026-10-30 — rang, by hand, named as moved by `update adopt-fingerprints` — `AddItem` changed 2026-09-13, in a commit after the one recording this pull, the same day, which the day comparison read as verified: with the already-queued check dropped, `expected a refusal`; restore byte-clean *Earlier —* 2026-09-13 — rang again after `#76` added the reverted-attempt exemption to the check: `expected a refusal`, and the new re-add test went red beside it, so the two discriminate; restore byte-clean by copy. Previously 2026-09-05 — rang, `expected a refusal` on the already-queued subtest

## Test: completion writes the source first
**Purpose:** the carve is the copy a future reader trusts, and the one nobody thinks to check (R244)
**Input:** a completion whose queue write is made to fail after the carve write succeeds
**Expected:** the carve carries the completed part line, and the failure is reported — the *recoverable* order, since the queue files are the ones the slot can restore
**Refs:** crc-Pending.md, seq-queue-item.md#2.3
**Code:** internal/pending/pending_test.go
**Alarm:** 4
**Fire alarm:** complete the queue outside the batch, before it writes — the one-by-one write the batch replaced (R589), under which a source refusal left the queue moved. Red: `the queue moved even though the source write failed`. *Rewritten 2026-10-30:* the injection used to reorder the writes so the queue moved first; inside one all-or-nothing batch the order no longer decides what a refusal leaves, so that injection can no longer reach the property.
**Inject:** internal/pending/pending.go:Finish
@alarm-hash: 5fa115ed524fe5d1
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `Finish` on one batch: with the queue completed outside the batch, `the queue moved even though the source write failed` and `a done entry was written for a completion that did not happen`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#107` changed `Finish`: with the queue moved before the parts, `TestASourceFailureLeavesTheQueueUntouched` fails `the queue moved even though the source write failed`; restore byte-clean *Earlier —* 2026-10-08 — rang, by hand at the batch commit, **after repairing the test**: `#105` reads each part's title before the slot opens, so the test's deleted carve was refused there and the swap stayed green (measured by delegation the same day). The test now makes the carve directory read-only — readable, unwritable — and the queue-first swap fails `TestASourceFailureLeavesTheQueueUntouched`: `the queue moved even though the source write failed` and `a done entry was written`; restore byte-clean *Earlier —* 2026-09-15 — re-pulled by delegation at `17d2e63` after `#86` changed `Finish`; rang with the queue moved first: `the queue moved even though the source write failed` and `a done entry was written for a completion that did not happen`; restore clean *Earlier —* 2026-09-13 — after `#78` added the missing-layer guard to `Finish` and `Start` (delegated `alarm-puller`s in worktrees at `d3cfe3e`, evidence read by hand): rang: `the queue moved even though the source write failed` and `a done entry was written for a completion that did not happen`; restore byte-clean. Previously 2026-09-05 — rang on four tests — `TestASourceFailureLeavesTheQueueUntouched` and three whose second `CompleteItem` then found no entry (`no entry for #4`). Injection: a `CompleteItem` hoisted above the parts loop

## Test: a parent part is never checked
**Purpose:** a parent completes when its subparts do — derived, never stored (R246)
**Input:** a carve holding a `SPLIT` parent with no checkbox and two subparts `8.1` and `8.2`; an item recording only `8.2`
**Expected:** `8.2` is checked; `8.1` is untouched; the parent line is byte-identical
**Refs:** crc-Pending.md, seq-queue-item.md#2.3.2
**Code:** internal/pending/pending_test.go
**Alarm:** 7
**Fire alarm:** check the parent when all its subparts are done. Goes red on the parent line — and the argument is that a parent box would be a **second copy** of a fact the subparts already carry, so the two can disagree and nothing says which is right. A parent with no checkbox *means* something, and inventing a state for it is the tool asserting what the document declined to say
**Inject:** internal/pending/pending.go:Finish
@alarm-hash: 5fa115ed524fe5d1
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `Finish` on one batch: with each subpart's parent landed too, `minispecsdom: no part with that key`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#107` changed `Finish`: landing each subpart's parent key fails `TestAParentPartIsNeverChecked` with `minispecsdom: no part with that key`. A first attempt that discarded that error stayed green — the refusal *is* the signal, so an injection that swallows it cannot reach the property; restore byte-clean *Earlier —* 2026-10-08 — rang, by hand at the batch commit: landing each subpart's parent key fails `TestAParentPartIsNeverChecked` with `minispecsdom: no part with that key`, as on 2026-09-15. A delegated conditional variant (check the parent only when every subpart is done) stayed green: the fixture never completes every subpart, so it could not fire; restore byte-clean *Earlier —* 2026-09-15 — re-pulled by delegation at `17d2e63` after `#86` changed `Finish`; rang: landing the derived parent key failed with `minispecsdom: no part with that key` — the parent line has no checkbox and the reader will not land it, so the injection cannot even reach the parent box; restore clean *Earlier —* 2026-09-13 — after `#78` added the missing-layer guard to `Finish` and `Start` (delegated `alarm-puller`s in worktrees at `d3cfe3e`, evidence read by hand): rang, through the reader rather than the assertion: the injection's `SetPartLanded` on the split parent was refused with `no part with that key`, since a checkbox-less parent is stateless to the reader and cannot be marked — the property held structurally before the test's own check ran; restore byte-clean. Previously 2026-09-05 — **did not ring, and that is the finding again.** The injection — land the parent derived from a subpart key — errors with the dependency's `ErrNoPart`: a checkbox-less `SPLIT` parent is not a part to `minispecsdom.Carve` at all (the probe lists `Item 1`, `Item 7`, `8.1`, `8.2`), so the guard is the reader's by construction and nothing on this side can reach the property

## Test: an item discharging parts in several documents checks each
**Purpose:** the cardinality is asymmetric on purpose — a part records one item, an entry records a list (R246)
**Input:** an entry recording parts in two different carves
**Expected:** both parts completed, both files written, one entry moved
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go
*No fire alarm, because there is nothing to inject into: this case is **deferred** and unwritten — the reader records at most one part per entry (the dependency's `pending-schema.md` keeps the door open as its Item 7).* The reader records at most one part, so the loop cannot be exercised
past one — and the census said so, reporting this as `unanchored` the moment the package
became visible to git. That is the distinction between a prescription and a *claim* doing its
job: an alarm with no site is not a weaker alarm, it is not one. When the reader records several, the
injection is *stop after the first part*, and this test is what will fail first.

## Test: the whole invocation is one slot transaction
**Purpose:** one level of undo covers the change rather than a fragment of it (R248)
**Input:** a completion touching three files, with the last write made to fail
**Expected:** `pending revert` restores all three trajectory files to their pre-invocation state, and the slot reports `changed` exactly once
**Refs:** crc-Pending.md, seq-queue-item.md#2.3
**Code:** internal/pending/pending_test.go
**Alarm:** 8
**Fire alarm:** wrap each file write in its own `Slot.Record`. **Silent on the happy path** — the files end up identical — and red here, where a revert undoes only the last of three writes and leaves the queue in a state no hand edit produced. This is the slot's first production caller, so nothing before this test has ever exercised the distinction
**Inject:** internal/pending/pending.go:mintAndPlace
@alarm-hash: 3d228f63a138a361
**Pulled:** 2026-09-05 — **silent first, then rang.** The August test stopped at the stamp and could not tell one Record from three; a revert is the only witness — with a Record per write the second backup already holds the entry. Test strengthened with the revert, then rang: `revert left the new entry in place — the slot covered a fragment of the invocation`. Inject re-sited to `mintAndPlace`

## Test: the done entry carries a header and no body
**Purpose:** the tool owns IDs, not prose (R478)
**Input:** a completion with a title
**Expected:** an entry header carrying the date, the identifiers, the title and the part pointer, and no commit — and **nothing after it** but the crank handle naming where the body goes
**Refs:** crc-Pending.md, crc-Trajectory.md, seq-queue-item.md#2.4
**Code:** internal/pending/pending_test.go
**Alarm:** 9
**Fire alarm:** compose a body from the title and the part list. Goes red on the entry's shape, and the reason is not fastidiousness: a generated summary reads exactly like an authored one, so the file's stated purpose — *enough to reconstruct the change without re-reading the code* — quietly becomes a claim nobody made
**Inject:** internal/pending/pending.go:doneHeader
@alarm-hash: 53bc837cb6352a69
**Pulled:** 2026-09-15 — re-pulled by delegation at `17d2e63` after `#86` changed `doneHeader`; rang on eight pending tests and two CLI tests, this time through the reader's guard — `Done.Prepend … did not read back … nothing was written` — before the shape assertion ran: a header with a composed body beneath it does not read back as a header; restore clean *Earlier —* 2026-09-05 — rang on three tests, `the entry carries a body the tool wrote`

## Test: the LANDED record carries the date and the item number, and no hash
**Purpose:** R476, R477 — the item number is the identifier (Bill, 2026-09-15), so the completion needs no commit and the flip lands in its own item's commit
**Input:** the fixture's `#4` completed with no commit
**Expected:** the part line reads `**LANDED (<today> — `#4`.)**` with the assessment before it untouched; no backquoted run opens the attribution; the done header carries no parenthesised commit
**Refs:** crc-Pending.md, seq-queue-item.md#2.3.1
**Code:** internal/pending/pending_test.go
**Alarm:** 37
**Fire alarm:** write the attribution in the old shape with an empty hash — a backquoted empty run, a comma, then the date — so the join survives and only the identifier rule breaks. Red: the part line opens its attribution with a backquote.
**Inject:** internal/pending/pending.go:Finish
@alarm-hash: 5fa115ed524fe5d1
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `Finish` on one batch: with an empty backquoted hash before the date, `the completed part line is wrong`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#107` changed `Finish`: with an empty backquoted hash before the date, `the record carries a commit hash — the item number is the identifier`; restore byte-clean *Earlier —* 2026-10-08 — rang, by delegation at the batch commit: an attribution carrying an extra run before the date fails `TestCompletionWritesAllFourSurfaces` (`the record carries a commit hash`); pending and cli run unfiltered with `-count=1`; restore clean *Earlier —* 2026-09-15 — rang, by hand: with the attribution written in the old shape around an empty hash, `the record carries a commit hash — the item number is the identifier`; restore checksummed clean

## Test: flags are parsed wherever they sit among the positional arguments
**Purpose:** an argument order the usage line advertises must not corrupt what it parses (R241, R244)
**Input:** `--skill` before, between, after and absent from a two-word positional, for both verbs
**Expected:** the positional comes back whole and the flag is seen, in every order
**Refs:** crc-CLI.md, seq-queue-item.md#1
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 10
**Fire alarm:** stop lifting positionals out and re-parsing the remainder — return at the first one, which is Go's own behavior
**Inject:** internal/cli/cli.go:parseFlagsAnywhere
@alarm-hash: 1551765e85211077
**Pulled:** 2026-09-05 — rang, `positional = "a --skill x title", want "a title" — a flag was folded into it`

*The sharp part is that this trap was **already found, fixed and commented** in `finish` an
hour earlier, and the fix was not carried across.* That is this repository's own recorded
lesson arriving inside the session that recorded it — knowing a failure mode is not a
substitute for a mechanism that holds it. The repair is therefore **one shared function**
rather than a second guard: the boilerplate was not worth factoring, and the *behavior* was.

## Test: this project's own completion, end to end
**Purpose:** the verb reproduces by command what was done by hand, which is the only test that measures the item's actual claim (R244, R245)
**Input:** a fixture repository reconstructed from this repository's state before `#20` completed — the carve part open and queued, the entry in the pending file, the current file populated
**Expected:** the four files afterwards match what the hand edits produced, modulo the done entry's body
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go

*No fire alarm on the last case, and deliberately.* It guards the composition rather than any
one property, so every injection that would ring here rings more precisely somewhere above.
What it adds is that the pieces compose into the thing that was actually done by hand on
2026-08-18 — five edits across four files, three wrong on the first attempt.

## Test: a completion clears the active section and leaves the rest of the current file alone
**Purpose:** the completion **calls** the reset, and what survives it is the preamble *and* the standing context below the active section (R244, R249)
**Input:** a current file shaped as the format has it — a preamble, a `---` rule, an active section carrying a `###` of its own, and two standing `##` sections after it
**Expected:** the active context and its `###` gone, the section reading `_No active item._`, and the preamble and both standing sections byte-identical
**Refs:** crc-Pending.md, crc-Trajectory.md, seq-queue-item.md#2.3.3
**Code:** internal/pending/pending_test.go
**Alarm:** 11
**Fire alarm:** **delete the `parser.ResetCurrent` call from `Finish`** — a *wiring* injection, and deliberately not one inside the reset itself. Every alarm on the reset's own behavior lives in `test-Trajectory.md` and every one of them keeps ringing with the call gone, which is the `O23` shape: no number of injections inside a unit proves it is reached
**Inject:** internal/pending/pending.go:Finish
@alarm-hash: 5fa115ed524fe5d1
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `Finish` on one batch: with the reset not queued, `the current file kept its context — it is a resume buffer, never a log`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#107` changed `Finish`: with the `ResetCurrent` call removed, `the current file kept its context — it is a resume buffer, never a log`; restore byte-clean *Earlier —* 2026-10-08 — rang, by delegation at the batch commit: deleting the `ResetCurrent` call fails `TestCompletionWritesAllFourSurfaces` (the current file kept its context; a `###` survived) and `TestACurrentFileWithNoActiveHeadingIsRefused`; restore clean *Earlier —* 2026-09-15 — re-pulled by delegation at `17d2e63` after `#86` changed `Finish`; rang: `the current file kept its context`, `the active section was not reset`, and the refusal test on a current file with no active heading; restore clean *Earlier —* 2026-09-13 — after `#78` added the missing-layer guard to `Finish` and `Start` (delegated `alarm-puller`s in worktrees at `d3cfe3e`, evidence read by hand): rang: `the current file kept its context` and `the active section was not reset`, plus the no-heading refusal test; restore byte-clean. Previously 2026-09-05 — rang, `the current file kept its context — it is a resume buffer, never a log`, and the `###` survived *What this case used to be, kept because the sequence is the argument.* It read "the current file's preamble survives a completion", and its alarm was the real first-implementation defect: `finish` wrote a hardcoded template over the **whole file**, which no test could catch because the fixture's current file was a bare `# Current` line with nothing to lose. The fixture gained a preamble that morning — and the file *still* had nothing to lose in the place the loss actually happened, because everything below the rule was the active item by definition and the verb was entitled to it. **320 lines of standing context went that afternoon.** A fixture contains only what its author thought to include, twice over; it now carries standing sections after the active one, which is where a real project keeps them

## Test: the reset's refusal reaches the caller
**Purpose:** a refusal from the reset fails the whole completion rather than being swallowed inside it (R250)
**Input:** a current file with no `## Active` heading, and a completion run against it
**Expected:** `Finish` returns the refusal, naming the missing heading and the repair
**Refs:** crc-Pending.md, crc-Trajectory.md
**Code:** internal/pending/pending_test.go
**Alarm:** 12
**Fire alarm:** discard the reset's error — `_ = parser.ResetCurrent(…)`. Also a wiring injection: the refusal itself is proven in `test-Trajectory.md`, and this proves it is not dropped on the floor between there and here. A swallowed refusal is the worst of both, since the completion reports success over a file it could not read
**Inject:** internal/pending/pending.go:Finish
@alarm-hash: 5fa115ed524fe5d1
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `Finish` on one batch: with the batch's error dropped, `expected a refusal — the tool cannot tell the active item from the standing context`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#107` changed `Finish`: with the reset's error discarded, `TestACurrentFileWithNoActiveHeadingIsRefused` fails `expected a refusal`; restore byte-clean *Earlier —* 2026-10-08 — rang, by delegation at the batch commit: swallowing `ResetCurrent`'s error fails `TestACurrentFileWithNoActiveHeadingIsRefused` (`expected a refusal`); pending and cli run unfiltered with `-count=1`; restore clean *Earlier —* 2026-09-15 — re-pulled by delegation at `17d2e63` after `#86` changed `Finish`; rang: `expected a refusal — the tool cannot tell the active item from the standing context`; restore clean *Earlier —* 2026-09-13 — after `#78` added the missing-layer guard to `Finish` and `Start` (delegated `alarm-puller`s in worktrees at `d3cfe3e`, evidence read by hand): rang: `expected a refusal — the tool cannot tell the active item from the standing context`; restore byte-clean. Previously 2026-09-05 — rang, `expected a refusal — the tool cannot tell the active item from the standing context`

## Test: `--next` means next to be worked, not position 1
**Purpose:** with nothing in progress the entry goes to the top; with a step in progress it goes immediately after the active item, which is position 2 by the pending file's own ordering rule (R257)
**Input:** the same queue twice — once with `## Active` holding the placeholder, once with it holding an active block
**Expected:** position 1 in the first case and position 2 in the second, from one unchanged command
**Refs:** crc-Pending.md, seq-queue-item.md#1.10.2
**Code:** internal/pending/pending_test.go
**Alarm:** 13
**Fire alarm:** resolve `--next` to position 1 unconditionally — the `--first` this flag replaced. Red reads *"the new entry displaced the item being worked, making itself active"*, which is exactly the objection `--next` was designed to dissolve
**Inject:** internal/pending/pending.go:resolveNext
@alarm-hash: a249237567b4dd5e
**Pulled:** 2026-09-05 — rang, `with a step in progress --next placed at 1, want 2 — it displaced the active item`

## Test: `--nth 1` is refused while a step is in progress
**Purpose:** position 1 is the active item's slot, so `--nth 1` is the same refusal `--next` embodies from the other side, and the message names both repairs (R258)
**Input:** a current file with an active block, and `add-item --nth 1`
**Expected:** a refusal naming `--next` *and* parking the active item first; nothing written
**Refs:** crc-Pending.md, seq-queue-item.md#1.10.4
**Code:** internal/pending/pending_test.go
**Alarm:** 14
**Fire alarm:** name only `--next` in the message. Red reads *"the refusal offered one repair, so preempting the active item reads as forbidden"* — a real thing to want, refused by omission rather than by decision
**Inject:** internal/pending/pending.go:resolvePlacement
@alarm-hash: 46b34c06a4959a9f
**Pulled:** 2026-09-05 — rang, `the refusal never mentions "park", so one repair reads as forbidden`

## Test: a prose slot given twice is refused
**Purpose:** each slot is supplied inline **or** from a file and never both, refused rather than resolved by precedence (R254)
**Input:** `--status` and `--status-file` together
**Expected:** a refusal naming the slot; nothing written, and no file read
**Refs:** crc-CLI.md, seq-queue-item.md#1.9
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 15
**Fire alarm:** let the file form win silently. Red reads *"both were given and one was used with nothing reporting the other"* — a precedence rule is a silent choice between two things the caller believed were one
**Inject:** internal/cli/pending.go:resolveSlot
@alarm-hash: e672dec73e4525a4
**Pulled:** 2026-09-05 — rang, `both forms were accepted and "from the file" was used with nothing reporting the other`

## Test: the status sentence is required
**Purpose:** the status lives inside the heading the verb mints, so a missing one would leave the agent finishing a line the tool just wrote (R253)
**Input:** `add-item` with no `--status` and no `--status-file`
**Expected:** a refusal naming the slot and its file form; nothing written
**Refs:** crc-CLI.md, crc-Pending.md, seq-queue-item.md#1.9
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 16
**Fire alarm:** default the status to the empty string. Red reads *"the heading stopped after the skill and the verb reported success"* — the original defect restored as a default, which is how a required field quietly becomes optional
**Inject:** internal/cli/pending.go:runAddItem
@alarm-hash: 616d697d32f9e97b
**Pulled:** 2026-11-29 — rang, by hand after #127 changed runAddItem: with the empty-status refusal disabled, the refusal never names --status-file, the verb failing for another reason; restore byte-clean *Earlier —* 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `runAddItem`: with the empty-status guard removed, `the refusal never names --status-file, so the verb failed for some other reason`. The fixture carries no trajectory layer, so the injected run still exits 1 on the missing layer: the message check is what rang, and the exit-code half proves nothing here; restore clean *Earlier —* 2026-09-13 — rang again after the simplification pass for `#78` folded the queue verbs' error reporting — same injection, a new signature: with the guard gone the verb ran on into the missing-layer refusal `The trajectory layer is not here: PENDING.md, CURRENT.md, DONE.md missing`, since the fixture has no queue files; restore byte-clean by copy. Previously 2026-09-12 — rang again after `#31` threaded the repository root through `reportFinished` and labelled the written line; same injection and signature; restore byte-clean by copy. Previously 2026-09-05 — rang, and the red text is the point: the refusal never names `--status`, because the verb got as far as the carve and failed there instead

## Test: a body-file slot is read byte for byte
**Purpose:** the file forms exist so prose carrying backticks reaches the document intact (R254)
**Input:** a status file whose text contains a backticked identifier and an apostrophe
**Expected:** the heading carries those bytes unchanged
**Refs:** crc-CLI.md, seq-queue-item.md#1.9
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 17
**Fire alarm:** keep the heredoc's trailing newline — trim nothing at all. Red reads *"the status came back with a line break on the end, which lands mid-heading in the line the verb mints"*. The trailing newline is the shell's, not the prose's, and it is the **only** byte that comes off: everything the file says reaches the document unaltered
**Inject:** internal/cli/pending.go:readSlot
@alarm-hash: 38f170485dbd0dda
**Pulled:** 2026-09-05 — rang, `the file's bytes came back altered`. The trim lives in `readSlot` — Inject re-sited

## Test: the placement flags are mutually exclusive
**Purpose:** giving two placements is refused rather than resolved by precedence, and every single flag resolves to the intent it names (R256)
**Input:** `--next --nth 3`; `--last --after 4`; and each flag alone, plus no flag at all
**Expected:** both pairs refused; no flag resolves to `--last`, and each single flag to its own intent
**Refs:** crc-CLI.md, seq-queue-item.md#1.11
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 18
**Fire alarm:** let the last flag given win. Red reads *"`--next --nth 3` was accepted"* — a precedence between placements silently puts the entry somewhere the caller did not ask for, in a file with no diff
**Inject:** internal/cli/pending.go:placeFrom
@alarm-hash: 2223841f540f671f
**Pulled:** 2026-09-05 — rang, `--next and --nth were both accepted`

## Test: start writes the identity line and the caller's context
**Purpose:** the ID and title come from the queue entry, the context goes beneath byte for byte, and the standing context survives (R265, R267)
**Input:** a queue holding `#4`; `Start(root, 4, "context with a `code span`")` on a current file whose `## Active` holds the placeholder
**Expected:** the region reads `` `#4` — <title> `` then a blank line then the context; the preamble and both standing sections byte-identical
**Refs:** crc-Pending.md, crc-Trajectory.md, seq-queue-item.md#3
**Code:** internal/pending/pending_test.go
**Alarm:** 29
**Fire alarm:** take the title from the caller's context instead of the entry — compose the line as `` `#N` — <context> ``. Red as `the identity line does not carry the entry's title`, which is the active block and a later done header disagreeing about what was worked
**Inject:** internal/pending/pending.go:Start
@alarm-hash: a497ff884a1ff5a4
**Pulled:** 2026-09-13 — after `#78` added the missing-layer guard to `Finish` and `Start` (delegated `alarm-puller`s in worktrees at `d3cfe3e`, evidence read by hand): rang: `the active section is missing "`#4` — a part to queue"`; restore byte-clean. Previously 2026-09-05 — rang, `the active section is missing "`#4` — a part to queue"`

## Test: start refuses an occupied active section
**Purpose:** overwriting the held item is the 320 lines one level up, in the file nothing reports a loss in (R266)
**Input:** `Start` on the fixture's current file, whose `## Active` already holds an item
**Expected:** a refusal naming the parking repair; the current file byte-identical
**Refs:** crc-Pending.md, crc-Trajectory.md, seq-queue-item.md#3.3.1
**Code:** internal/pending/pending_test.go
**Alarm:** 30
**Fire alarm:** reset the region before setting it — call `Reset` then `SetActive` in the adapter, so the occupied guard sees an empty region. Red as `an occupied active section was overwritten`
**Inject:** internal/parser/trajectory.go:SetActive
@alarm-hash: d843a97bb813ca06
**Pulled:** 2026-09-05 — rang, `an occupied `## Active` was overwritten without complaint` — a `Reset` before `SetActive` in the adapter walks past the reader's guard

## Test: the identifier slot carries what the item discharged
**Purpose:** the tool writes the `#N` and joins the caller's identifiers with the ` / ` the format mandates (R268)
**Input:** `Finish` with `Discharged: "R476–R477"`
**Expected:** the done header reads `— #N / R476–R477:`; with no `Discharged` it reads `— #N:`
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go
**Alarm:** 31
**Fire alarm:** drop the ` / ` join and write only `#N` — the half-filled field this requirement exists to end. Red as `the identifier slot lost what the item discharged`
**Inject:** internal/pending/pending.go:doneHeader
@alarm-hash: 53bc837cb6352a69
**Pulled:** 2026-09-15 — re-pulled by delegation at `17d2e63` after `#86` changed `doneHeader`; rang on two tests: `the identifier slot was written half-filled` and the CLI's `the identifier slot never reached DONE.md`; restore clean *Earlier —* 2026-09-05 — rang, `the identifier slot was written half-filled`

## Test: a colon in the identifier slot is refused
**Purpose:** a colon inside the slot ends it early for the reader, silently (R269)
**Input:** `Finish` with `Discharged: "R1: a note"`
**Expected:** a refusal naming the colon, before anything is written — `DONE.md` untouched
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go
**Alarm:** 32
**Fire alarm:** delete the colon guard in `Finish`. The header writes, the reader's slot ends at the injected colon, and every identifier after it stops being read while the header still parses. Red as `a colon in the discharged slot was accepted`
**Inject:** internal/pending/pending.go:Finish
@alarm-hash: 5fa115ed524fe5d1
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `Finish` on one batch: with the colon guard disabled, `a colon in the slot was written`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#107` changed `Finish`: with the colon guard disabled, `a colon in the slot was written, and every identifier after it stops being read`; restore byte-clean *Earlier —* 2026-10-08 — rang, by delegation at the batch commit: deleting the colon refusal fails `TestAColonInTheIdentifierSlotIsRefused` (`a colon in the slot was written`); restore clean *Earlier —* 2026-09-15 — re-pulled by delegation at `17d2e63` after `#86` changed `Finish`; rang: `a colon in the slot was written, and every identifier after it stops being read`; restore clean *Earlier —* 2026-09-13 — after `#78` added the missing-layer guard to `Finish` and `Start` (delegated `alarm-puller`s in worktrees at `d3cfe3e`, evidence read by hand): rang: `a colon in the slot was written, and every identifier after it stops being read`; restore byte-clean. Previously 2026-09-05 — rang, `a colon in the slot was written, and every identifier after it stops being read`

## Test: a gap is a source and nothing is written on its side
**Purpose:** the part case writes both halves because the carve is public; a gap has no marker
and gains none (R271, R274)
**Input:** a repository with a design root holding `O5`, and `add-item --from O5`
**Expected:** the entry carries `` gap `O5` `` and never `` part `#O5` ``; `design.md` comes back
**byte for byte**; `design.md` is not among the files reported written
**Refs:** crc-Pending.md, crc-Trajectory.md
**Code:** internal/pending/pending_test.go
**Alarm:** 19
**Fire alarm:** drop the `SourceKind` guard in `mintAndPlace` so the marker write runs for a gap
too. `SetMarker` then edits `design.md` looking for a part line, and the byte-comparison is the
only assertion that objects — a stray marker in a 145-gap document is not something a reader
finds. Red as `the gap side was written to`
**Inject:** internal/pending/pending.go:mintAndPlace
@alarm-hash: 3d228f63a138a361
**Pulled:** 2026-09-05 — rang, and as in August **not on the predicted assertion**: `SetMarker` against `design.md` errors `no part with that key`, so four gap tests fail on the error rather than on the byte comparison

## Test: a gap range is refused by the one-pointer rule
**Purpose:** a range is well-formed in the ID grammar and is not a source, so the refusal names
the **rule** rather than the syntax (R272, R276)
**Input:** `add-item --from O5-O6`
**Expected:** an error naming *one pointer*; no entry placed
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go
**Alarm:** 20
**Fire alarm:** delete the `len(ids) > 1` branch in `gapSource`, so a range takes `ids[0]` and
the rest are dropped. **Nothing errors and an entry appears**, pointing at the first gap while
the caller believes it named several — a silent narrowing of what the item claims to repair.
Red as `a range was accepted as a source`
**Inject:** internal/pending/pending.go:gapSource
@alarm-hash: 13bdf8722f9e5696
**Pulled:** 2026-09-05 — rang, `the refusal does not name the rule` — the range fell through to the not-a-gap-ID message

## Test: a gap source with no design root is refused
**Purpose:** gap IDs are scoped to a `design.md` and a repository may hold several roots, so the
root is resolved rather than searched for (R273)
**Input:** `add-item --from O5` in a tree with no design root
**Expected:** an error naming both the design root and `O5`
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go

## Test: an unknown gap is refused
**Purpose:** an ID the document holds no gap for is a refusal, not an entry pointing nowhere
(R271)
**Input:** `add-item --from O99` against a design root holding `O5` and `O6`
**Expected:** an error naming `O99`; the pending file free of it
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go

## Test: a gap-sourced entry round-trips and is not a part
**Purpose:** the pointer reads back, and `Parts()` stays empty or completion would mark a part
landed inside `design.md` (R271, R275)
**Input:** the entry `add-item --from O5` wrote, read back through `PendingEntries`
**Expected:** `Parts()` empty, `Gap()` answering `O5`
**Refs:** crc-Trajectory.md
**Code:** internal/pending/pending_test.go
**Alarm:** 21
**Fire alarm:** drop the `SourceKind == SourceGap` test from `Parts`, so a gap reads back as a
part. `finish` then opens `design.md` as a carve and looks for a part keyed `O5`. Red as
`a gap read back as 1 part(s)`
**Inject:** internal/parser/trajectory.go:QueueEntry.Parts
@alarm-hash: 9f011f2c0d4e61ec
**Pulled:** 2026-09-05 — rang, `a gap read back as 1 part(s) — completion would mark a part landed in design.md`

## Test: finish requires a decision, and the ledger keeps the pointer
**Purpose:** neither flag is a refusal before anything is written, and the done entry carries the
link the pending file held (R277, R278, R279)
**Input:** a gap-sourced item completed first with no decision, then with `DeclineResolve`
**Expected:** the first refused, naming both spellings, with `DONE.md` untouched; the second
leaving the gap unresolved, `design.md` byte-identical, and the done entry carrying
`` Gap `design/design.md#O5` ``
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go
**Alarm:** 22
**Fire alarm:** two, and the second is the one that matters. Drop the `hasGap` clause in
`doneHeader` so the pointer is never written — the ledger then records a completion whose source
survives only in whatever free text `--discharged` carried, which is a record by luck and reads
exactly like a record. Red as `the done entry lost the gap pointer`
**Inject:** internal/pending/pending.go:doneHeader
@alarm-hash: 53bc837cb6352a69
**Pulled:** 2026-09-15 — re-pulled by delegation at `17d2e63` after `#86` changed `doneHeader`; rang: `the done entry lost the gap pointer`, the clause disabled with `if false &&` since the brief's `hasGap` names no symbol — the conditional is `gap.Kind == SourceGap`, as the 2026-09-05 record already said; restore clean *Earlier —* 2026-09-05 — rang, `the done entry lost the gap pointer`. *First attempt landed on the wrong anchor* — `&& false` on the file's first `gap.Kind == SourceGap`, which is `AddItem`'s dispatch, and the four gap tests failed as part-pointer refusals; that rings and proves nothing about the header. Re-anchored on `doneHeader`'s own clause and pulled again.

## Test: finish resolves the gap when asked
**Purpose:** with the act supplied the gap is resolved, source first exactly as a part is (R277)
**Input:** a gap-sourced item completed with a `ResolveGap` callback
**Expected:** the callback called with `O5`, and `GapResolved` true
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go
**Alarm:** 23
**Fire alarm:** call `opt.ResolveGap` unconditionally in `Finish` — dropping the `!= nil` test is
a compile-safe way to write *always resolve*, so use `if hasGap` alone and have the caller pass
nothing. The gap closes on every completion, including the partial ones `#60` proves exist, and
**a wrongly closed gap is work that silently never happens.** Red on the sibling case as
`the gap was resolved without --resolve`
**Inject:** internal/pending/pending.go:Finish
@alarm-hash: 5fa115ed524fe5d1
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `Finish` on one batch: with `GapResolved` set whenever a gap exists, `HasGap=true GapResolved=true; want the gap reported and left open`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#107` changed `Finish`: with `GapResolved` set whenever a gap exists and the resolver called only when given, `HasGap=true GapResolved=true; want the gap reported and left open`; restore byte-clean *Earlier —* 2026-10-08 — rang, by hand at the batch commit: with `GapResolved` set whenever a gap exists and the resolver called only when given, `TestFinishLeavesTheGapOpenUnlessAsked` fails `HasGap=true GapResolved=true; want the gap reported and left open`. The delegated unconditional call rang on plumbing again (nil dereference); restore byte-clean *Earlier —* 2026-09-15 — re-pulled 2026-09-15 after `#86` changed `Finish`. *By delegation first:* the brief's injection — resolve on `hasGap` alone with the caller passing nothing — went red as a nil dereference in `Finish`, plumbing rather than the assertion, recorded as such. *Then by hand:* with `GapResolved` set whenever a gap exists, the resolver called only when given, rang on the assertion: `HasGap=true GapResolved=true; want the gap reported and left open`; restore checksummed clean *Earlier —* 2026-09-13 — after `#78` added the missing-layer guard to `Finish` and `Start` (delegated `alarm-puller`s in worktrees at `d3cfe3e`, evidence read by hand): rang on plumbing, not the assertion: with the `!= nil` test gone the sibling case, which passes no resolver, dereferences nil and panics inside `Finish` before `the gap was resolved without --resolve` can be checked. The prose's expected red is unreachable as the API stands, because a nil resolver *is* the not-asked case; a red is a red, but this one proves the guard is load-bearing for safety rather than for the property; restore byte-clean. Previously 2026-09-05 — rang, `HasGap=true GapResolved=true; want the gap reported and left open`

## Test: a gap left open is recorded as a decision
**Purpose:** a gap left open deliberately and one left open by oversight are identical in
`design.md`, and the completion is the only place that difference is known (R281)
**Input:** a completion report carrying an unresolved gap
**Expected:** the output names `left open`, `O136` and `--no-resolve`, and never `still open` —
which would report a decision as an oversight
**Refs:** crc-Pending.md, crc-CLI.md
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 24
**Fire alarm:** delete the left-open block in `reportFinished`. Completion succeeds and the
record of *why* the gap is open is gone — `design.md` cannot tell a decision from an oversight,
so this line is the only place it was ever written down. Red as `the record is missing "left open"`
**Inject:** internal/cli/pending.go:reportFinished
@alarm-hash: 857ba7a05b192956
**Pulled:** 2026-10-30 — rang, by hand after `#107` changed `reportFinished`: with the left-open block disabled, `the record is missing "left open"`; restore byte-clean *Earlier —* 2026-10-08 — rang, by delegation at the batch commit: deleting the gap-sourced left-open block in `reportFinished` fails `TestAGapLeftOpenIsRecordedAsADecision` on `left open`, `O136` and `--no-resolve`; the R546 part-gap block left in place does not mask it; restore clean *Earlier —* 2026-09-15 — re-pulled by delegation at `17d2e63` after `reportFinished`'s anchor comment changed for `#86`; rang on three assertions: `the record is missing "left open"`, `"O136"`, `"--no-resolve"`; restore clean *Earlier —* 2026-09-12 — rang again after `#31` threaded the repository root through `reportFinished` and labelled the written line; same injection and signature; restore byte-clean by copy. Previously 2026-09-05 — rang on all three strings, `the record is missing "left open"`

## Test: a resolved gap is reported and the notice stays quiet
**Purpose:** a report that both resolves a gap and warns it is open contradicts itself (R277)
**Input:** a completion report with the gap resolved
**Expected:** `resolved gap O136` present, `still open` absent
**Refs:** crc-CLI.md
**Code:** internal/cli/cli_pending_test.go

## Test: --resolve on a part-sourced item says it did nothing
**Purpose:** a flag that silently does nothing reads exactly like one that worked (R280)
**Input:** a completion report for an item naming a part, with `--resolve` given
**Expected:** the output says `--resolve did nothing`; the unresolved-gap notice does **not** fire
**Refs:** crc-Pending.md, crc-CLI.md
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 25
**Fire alarm:** delete the `askedResolve && !done.HasGap` block in `reportFinished`. The
completion succeeds, the flag resolved nothing, and the report is indistinguishable from one
where it worked — the same silence R279's refusal prevents, arriving on the side that has no
refusal to lean on. Red as `a flag that did nothing said nothing`
**Inject:** internal/cli/pending.go:reportFinished
@alarm-hash: 857ba7a05b192956
**Pulled:** 2026-10-30 — rang, by hand after `#107` changed `reportFinished`: with the block disabled, `a flag that did nothing said nothing`; restore byte-clean *Earlier —* 2026-10-08 — rang, by delegation at the batch commit after `#105` widened its guard to part gaps: deleting the did-nothing note fails `TestResolveOnAPartSourcedItemSaysItDidNothing`; restore clean *Earlier —* 2026-09-15 — re-pulled by delegation at `17d2e63` after `reportFinished`'s anchor comment changed for `#86`; rang: `a flag that did nothing said nothing`; restore clean *Earlier —* 2026-09-12 — rang again after `#31` threaded the repository root through `reportFinished` and labelled the written line; same injection and signature; restore byte-clean by copy. Previously 2026-09-05 — rang, `a flag that did nothing said nothing`

## Test: --resolve refuses a gap in another design root
**Purpose:** the gap resolved must be the one the **entry** named, in the document it named it
in (R277)
**Input:** a resolver bound to `tool/design/design.md`, handed a ref naming
`example/design/design.md`
**Expected:** a refusal naming the gap and both roots; the resolve act never runs; the matching
root still resolves
**Refs:** crc-Pending.md, crc-CLI.md
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 26
**Fire alarm:** drop the path comparison in `gapResolver` and resolve by ID alone. In this
repository — which has **two** design roots — a gap is then closed in whichever one the caller
is standing in: the wrong gap closes, the intended one stays open, and **both documents still
validate**, because nothing cross-checks a queue pointer against a gap. Red as `a gap in another
design root was resolved`
**Inject:** internal/cli/pending.go:gapResolver
@alarm-hash: e3e7afe2c9122775
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `gapResolver` on one batch: with the design-root check disabled, `a gap in another design root was resolved`; restore byte-clean *Earlier —* 2026-09-05 — rang, `a gap in another design root was resolved`

## Test: a near-miss gap ID reports its own refusal
**Purpose:** a gap-shaped token that fails the ID grammar gets that grammar's message, not the
part pointer's (R271)
**Input:** `--from O22-R5`, and `--from carves/x.md` for the other side
**Expected:** the first names the namespace rule and never `<doc>#<part>`; the second still gets
the part refusal
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go

## Test: --resolve and --no-resolve are refused together
**Purpose:** contradictory intents get no ordering, so honouring one would be the tool deciding
what the caller meant (R280)
**Input:** `finish 1 --commit abc1234 --resolve --no-resolve`
**Expected:** a non-zero exit and a refusal naming both flags, raised before the item is looked up
**Refs:** crc-Pending.md, crc-CLI.md
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 27
**Fire alarm:** delete the both-given test in `runFinish`. `--resolve` then wins by falling
through to the `if *resolve` branch, so a caller who wrote both — which can only mean they were
unsure — gets the **destructive** half silently. `update`'s own verbs refuse every paired slot
for this reason. Red as `contradictory flags were accepted`
**Inject:** internal/cli/pending.go:runFinish
@alarm-hash: cf82f47d2ba53564
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `runFinish` on one batch: with the contradiction guard removed, `the refusal does not name both flags`; the fixture has no trajectory layer, so the message check is what rang; restore byte-clean *Earlier —* 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `runFinish`: with the contradiction guard removed, `the refusal does not name both flags`. The fixture carries no trajectory layer, so the injected run still exits 1 on the missing layer: the message check is what rang, and the exit-code half proves nothing here; restore clean *Earlier —* 2026-10-08 — rang, by delegation at the batch commit: deleting the contradictory-flags refusal in `runFinish` fails `TestResolveAndNoResolveAreRefusedTogether` (`the refusal does not name both flags`); restore clean *Earlier —* 2026-09-15 — re-pulled by delegation at `17d2e63` after `#86` changed `runFinish`; rang: `the refusal does not name both flags` — with the guard gone the call fell through to the missing-trajectory refusal in the fixture with no queue, so the contradiction went unnamed; restore clean *Earlier —* 2026-09-13 — rang again after the simplification pass for `#78` folded the queue verbs' error reporting — same injection, a new signature: with the guard gone the verb ran on into the missing-layer refusal `The trajectory layer is not here: PENDING.md, CURRENT.md, DONE.md missing`, since the fixture has no queue files; restore byte-clean by copy. Previously 2026-09-12 — rang again after `#31` threaded the repository root through `reportFinished` and labelled the written line; same injection and signature; restore byte-clean by copy. Previously 2026-09-05 — rang, `the refusal does not name both flags` — the exit code is not the witness, as before

## Test: a gap-sourced completion with no decision is refused before anything is written
**Purpose:** what a caller must not be able to do is pass silently through the decision, and only
a refusal prevents that (R279)
**Input:** `Finish` on a gap-sourced item with neither `ResolveGap` nor `DeclineResolve`
**Expected:** an error naming both spellings, and `DONE.md` untouched — the refusal lands before
the slot opens
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go
**Alarm:** 28
**Fire alarm:** delete the undecided guard in `Finish`. The completion then succeeds with the gap
silently left open, which is **exactly the state this whole change removed** — and it is the
state a notice permitted, so the injection restores the design that was superseded rather than
inventing a broken one. Red as `a gap-sourced item completed with no decision about its gap`
**Inject:** internal/pending/pending.go:Finish
@alarm-hash: 5fa115ed524fe5d1
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `Finish` on one batch: with the undecided guard disabled, `a gap-sourced item completed with no decision about its gap`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#107` changed `Finish`: with the undecided guard disabled, `a gap-sourced item completed with no decision about its gap`; restore byte-clean *Earlier —* 2026-10-08 — rang, by delegation at the batch commit: deleting the gap-sourced decision guard fails `TestFinishLeavesTheGapOpenUnlessAsked` (`a gap-sourced item completed with no decision`); restore clean *Earlier —* 2026-09-15 — re-pulled by delegation at `17d2e63` after `#86` changed `Finish`; rang: `a gap-sourced item completed with no decision about its gap`; restore clean *Earlier —* 2026-09-13 — after `#78` added the missing-layer guard to `Finish` and `Start` (delegated `alarm-puller`s in worktrees at `d3cfe3e`, evidence read by hand): rang: `a gap-sourced item completed with no decision about its gap`; restore byte-clean. Previously 2026-09-05 — rang, `a gap-sourced item completed with no decision about its gap`

## Test: the written line says which write is tracked
**Purpose:** validates R329 — a completion's four writes are named with their kind, so the carve flip reads as the one tracked, uncommitted file beside three ignored ones
**Input:** a real repository tracking `carves/x.md` and ignoring the three trajectory files; `finish 4 --commit abc1234`
**Expected:** `carves/x.md (tracked, uncommitted)`, `CURRENT.md (ignored)`, `PENDING.md (ignored)`, `DONE.md (ignored)` on the written line
**Refs:** crc-CLI.md — R329
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 33
**Fire alarm:** print the names bare — return `strings.Join(files, ", ")` before asking git — and confirm all four words go missing while the completion still reports success
**Inject:** internal/cli/pending.go:describeWrites
@alarm-hash: 1535e88018bcd59c
**Pulled:** 2026-09-12 — rang: `the written line does not say "carves/x.md (tracked, uncommitted)"` and the three ignored ones; restore byte-clean by copy, and again after the simplification pass hoisted the git calls, same signature

## Test: a reverted part can be queued again
**Purpose:** validates R330 — the very part a revert released is the common re-add and must not be refused; a part carrying a live item still is
**Input:** `add-item` on part 7, `Revert`, `add-item` on part 7 again; then `add-item` on part 1, which carries `OPEN (#3.)`
**Expected:** the second add succeeds and the part reads `OPEN (#N.)` with no `REVERTED` left; the add on part 1 is refused
**Refs:** crc-Pending.md, crc-Backup.md — R330, R243
**Code:** internal/pending/pending_test.go
**Alarm:** 34
**Fire alarm:** drop the `releasable` conjunct from the collision check — the pre-fix shape — and confirm the re-add is refused with `already carries queue ID`
**Inject:** internal/pending/pending.go:AddItem
@alarm-hash: b0431252d722cc30
**Pulled:** 2026-10-30 — rang, by hand, named as moved by `update adopt-fingerprints` — `AddItem` changed 2026-09-13, in a commit after the one recording this pull, the same day, which the day comparison read as verified: with the `releasable` conjunct dropped, `re-adding the part the revert released was refused: … already carries queue ID #4`; restore byte-clean *Earlier —* 2026-09-13 — rang: `re-adding the part the revert released was refused: carves/x.md part 7 already carries queue ID #4; a part records exactly one item`; restore byte-clean by copy

## Test: a missing layer is refused by name and created whole
**Purpose:** validates R332 and R333 — a queue verb with no layer refuses by type naming the missing files; creation writes only the missing ones, with their preambles and rules and the current file's Active region; a second creation writes nothing; the verb then proceeds
**Input:** a project with a carve and a DONE.md but no PENDING.md or CURRENT.md
**Expected:** add-item and start refuse naming `PENDING.md, CURRENT.md`; creation writes those two and leaves DONE.md's text; a second creation writes nothing; add-item succeeds
**Refs:** crc-Pending.md — R332, R333
**Code:** internal/pending/create_test.go
**Alarm:** 35
**Fire alarm:** make `missingTrajectory` return nil — the pre-fix shape, where the verb reaches the raw open error — and confirm the refusal assertion goes red
**Inject:** internal/pending/create.go:missingTrajectory
@alarm-hash: 95c431753bcb59f8
**Pulled:** 2026-09-13 — rang: `add-item with no layer = open …/PENDING.md: no such file or directory; want a refusal naming PENDING.md and CURRENT.md`; restore byte-clean by copy

## Test: init carve scaffolds a readable carve
**Purpose:** validates R334 — the scaffold reads through the carve reader as one open conforming part; an existing file and a path-like name are refused
**Input:** `CreateCarve(root, "review-console")`, then again, then `""`, `a/b`, `x.md`, `two words`
**Expected:** `carves/review-console.md` with one open part, no stateless line, no deviation; the four refusals
**Refs:** crc-Pending.md — R334
**Code:** internal/pending/create_test.go
**Alarm:** 36
**Fire alarm:** write the block under `## Progress` instead of `## Status` and confirm the reader finds no status block
**Inject:** internal/pending/create.go:CreateCarve
@alarm-hash: 83ddde18b54d1df1
**Pulled:** 2026-09-13 — rang: `the scaffold does not read as one open conforming part: status=false open=0`; restore byte-clean by copy

## Test: finish follows the part to the gaps its title names
**Purpose:** a part's title gaps need the decision a gap source does, and `--resolve` closes the open ones (R543, R544, R545)
**Input:** a carve part titled with `` `O5` ``, `O6`, `D3`, `R7`, `A1`, `T2`, and `O8` in the prose after; finish undecided, then with a root carrying O5 and D3 open and O6 closed
**Expected:** the undecided finish is refused naming `O5, O6, D3` and both spellings, writing nothing; then `PartGaps` is `O5 O6 D3`, the root resolves `O5 D3`, `O6` is reported closed, and the written files name the design root
**Refs:** crc-Pending.md, seq-queue-item.md#2.2.2, seq-queue-item.md#2.3.6
**Code:** internal/pending/pending_test.go
**Alarm:** 38
**Fire alarm:** restore the defect `#101` met — drop the part-gap refusal and the resolve loop, so `--resolve` on a part-sourced item lands the part and leaves its gaps open. Red: the undecided finish completes (`an item whose part names gaps completed with no decision`)
**Inject:** internal/pending/pending.go:Finish
@alarm-hash: 5fa115ed524fe5d1
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `Finish` on one batch: with the part-gap refusal disabled, `an item whose part names gaps completed with no decision`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#107` changed `Finish`: with the part-gap refusal and the resolve loop disabled, `an item whose part names gaps completed with no decision`; restore byte-clean *Earlier —* 2026-10-08 — rang, by hand after simplification: dropping the part-gap refusal and resolve loop completes the undecided finish (`an item whose part names gaps completed with no decision`); both packages run unfiltered with `-count=1`; restore byte-clean. Past the list: dropping the resolve loop alone fails the same test on `resolved "", want "O5 D3"` and the written-files assertion

## Test: the title grammar reads S, D, C, I and O, and nothing after the title
**Purpose:** `R` in a title is a requirement, `A`/`T` have nothing to close, and prose after the title names nothing (R543)
**Input:** the same carve part
**Expected:** `PartGaps` is exactly `O5 O6 D3`
**Refs:** crc-Pending.md
**Code:** internal/pending/pending_test.go
**Alarm:** 39
**Fire alarm:** widen the letter class to `[SRDCIOAT]` in `titleGapRe`. Red: `PartGaps = "O5 O6 D3 R7 A1 T2"`
**Inject:** internal/pending/pending.go:titleGapRe
@alarm-hash: a7d0c87ebcc7ac37
**Pulled:** 2026-10-08 — rang, by hand after simplification: `[SRDCIOAT]` reads `R7` as a gap — `#4's parts name gap R7, which design/design.md does not carry` in the resolve test, and `PartGaps=[O5 O6 D3 R7 A1 T2]` in the --no-resolve test; restore byte-clean

## Test: a named gap the root does not carry is refused before anything is written
**Purpose:** a part naming a gap its design root lacks is a mistake to stop on, not a half-completed item (R545)
**Input:** the carve part, finished with `--resolve` against a root carrying O5 and D3 but not O6
**Expected:** refused naming `O6` and `design/design.md`; nothing resolved, the carve and the done file unchanged
**Refs:** crc-Pending.md, seq-queue-item.md#2.2.3
**Code:** internal/pending/pending_test.go
**Alarm:** 40
**Fire alarm:** treat an uncarried gap as already closed (skip it rather than refuse). Red: `want a refusal naming O6 and the root, got <nil>`
**Inject:** internal/pending/pending.go:Finish
@alarm-hash: 5fa115ed524fe5d1
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `Finish` on one batch: with an uncarried gap treated as closed, `want a refusal naming O6 and the root, got <nil>`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#107` changed `Finish`: with an uncarried gap treated as closed, `want a refusal naming O6 and the root, got <nil>`; restore byte-clean *Earlier —* 2026-10-08 — rang, by hand after simplification: an uncarried gap treated as closed gives `want a refusal naming O6 and the root, got <nil>`; restore byte-clean

## Test: the report names each part gap resolved, already closed, or left open by decision
**Purpose:** the completion is the only place a decision about a part's gaps is recorded (R545, R546)
**Input:** a report with O5 resolved and O6 already closed; a report with O5 and O6 named and nothing touched
**Expected:** `resolved gap O5, named by the part`, `gap O6 … was already resolved`, no `did nothing`; then `left open gap O5, named by the part, by decision (--no-resolve)` and O6 likewise
**Refs:** crc-CLI.md
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 41
**Fire alarm:** delete the part-gap left-open block in `reportFinished`. Red: `the --no-resolve report is missing "left open gap O5, named by the part, by decision (--no-resolve)"`
**Inject:** internal/cli/pending.go:reportFinished
@alarm-hash: 857ba7a05b192956
**Pulled:** 2026-10-30 — rang, by hand after `#107` changed `reportFinished`: with the part-gap left-open block disabled, `the --no-resolve report is missing "left open gap O5, named by the part, by decision (--no-resolve)"`; restore byte-clean *Earlier —* 2026-10-08 — rang, by hand after simplification: with the left-open block disabled, `the --no-resolve report is missing "left open gap O5, named by the part, by decision (--no-resolve)"` and the O6 line; restore byte-clean

## Test: add-item refuses a status the delimiter rule refuses, and writes nothing
**Purpose:** R572
**Input:** a whole trajectory layer and a carve holding part `#7`; `pending add-item --from carves/x.md#7 --status-file s.md` where `s.md` holds `takes "*.md" files`, then the same call with the glob backquoted
**Expected:** the first call exits 1; the block names `--status-file` and line 1; the pending file and the backup slot are byte-identical; no item number is consumed. The second call exits 0 and writes the item — the control that shows nothing but the refusal stopped the first, since a fixture missing `CURRENT.md`, or a two-line status that fails the entry's read-back, exits 1 on its own
**Refs:** crc-CLI.md, crc-Delimiters.md
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 42
**Fire alarm:** check the title and next action but not the status. Red: the item is added with the faux-italic status.
**Inject:** internal/cli/pending.go:CLI.runAddItem
@alarm-hash: 616d697d32f9e97b
**Pulled:** 2026-11-29 — rang, by hand after #127 shared the slots between both checks: with the status left out of refuseDelimiters, a refused status must exit 1 and leave the pending file as it was, code 0; restore byte-clean *Earlier —* 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `CLI.runAddItem`: with the status dropped from the delimiter check, `a refused status must exit 1 and leave the pending file as it was: code 0`; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with the status payload dropped from the check in `runAddItem`, the item is written with the faux-italic status and exits 0. The first pull did not ring this way: the fixture lacked CURRENT.md and DONE.md and used a two-line status, which fails the entry's read-back, so the write-nothing guard passed on its own and only the stderr check caught the injection. The fixture now has the whole layer, a one-line status, and a control run that must write; restore byte-clean

## Test: finish leaves the Active section of another item alone
**Purpose:** R575
**Input:** the fixture, whose current file holds `#4` active with context beneath it, and `#3` queued; `Finish(root, 3)`
**Expected:** the current file is byte-identical afterwards; `ActiveKept` is the `#4` identity line; `Files` does not name the current file, since nothing wrote it
**Refs:** crc-Pending.md, crc-Trajectory.md, seq-queue-item.md
**Code:** internal/pending/pending_test.go
**Alarm:** 43
**Fire alarm:** restore the unconditional reset — `ResetCurrent` calls `Reset` whatever the section holds. Red: the current file changed while `#4` was active, the reported defect itself.
**Inject:** internal/parser/trajectory.go:resetIfHeld
@alarm-hash: 3ed7a476f9dd5c1c
**Pulled:** 2026-10-30 — rang, by hand after `#117` rebuilt `resetIfHeld` on one batch: re-sited from `ResetCurrent` with `update inject`: with every Active section reset, `finishing #3 changed the current file while #4 was active`; restore byte-clean
*Pulled at `internal/parser/trajectory.go:ResetCurrent` — 2026-10-30 — rang, by hand after simplification at `#107`: with `ResetCurrent` resetting whatever the section holds, finishing `#3` changed the current file while `#4` was active, `ActiveKept` came back empty and `Files` named the current file; restore byte-clean — and the site has since moved, so this is history rather than a record.*

## Test: finish reports the Active section it kept
**Purpose:** R575
**Input:** a completion of `#3` whose `ActiveKept` holds the `#4` identity line, and one of `#4` with nothing kept
**Expected:** the first report carries a `kept` line naming what the section holds and the item finished; the second carries none
**Refs:** crc-CLI.md
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 44
**Fire alarm:** drop the `kept` line from `reportFinished`. Red: a kept Active section is not reported — the completion reads like the defect it repairs.
**Inject:** internal/cli/pending.go:reportFinished
@alarm-hash: 857ba7a05b192956
**Pulled:** 2026-10-30 — rang, by hand at `#107`: with the `kept` line disabled in `reportFinished`, a kept Active section is not reported; restore byte-clean

## Test: finish writes nothing when one file refuses
**Purpose:** R589
**Input:** an item whose part names gaps, finished with a gap root whose edit refuses — inside the batch, after the carve has rendered. A refusal before the batch (a done file that cannot be read) passes whether or not the writes are atomic, and was the first fixture's flaw
**Expected:** finish refuses with the gap edit's reason, and the carve, design.md, the current file and both queue files are byte for byte as before
**Refs:** crc-Pending.md, crc-Trajectory.md, seq-queue-item.md
**Code:** internal/pending/pending_test.go
**Alarm:** 45
**Fire alarm:** write each file as soon as it renders in `Batch.Write`, rather than after all have rendered — the one-by-one write `O47` reported. Red: `carves/g.md was written although the completion was refused`.
**Inject:** internal/parser/batch.go:Batch.Write
@alarm-hash: eb52663a459aa9ca
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#117`, on the second fixture: with each file written as soon as it rendered, `carves/g.md was written although the completion was refused`. The first fixture, a done file that could not be read, refused before the batch began and stayed green under the injection — it could not tell atomic from not; restore byte-clean

## Test: finish places a bold-led bullet as body
**Purpose:** R590
**Input:** ark's fixture: a body holding `- **Read as absent.** a bold-led bullet` and a plain bullet
**Expected:** finish completes; the new entry is first; no entry with an empty title; nothing unread; the bullet written two spaces in
**Refs:** crc-Pending.md, crc-Done.md
**Code:** internal/pending/pending_test.go
**Alarm:** 46
**Fire alarm:** stop indenting — `indentBody` returns the body as given. Red: `finish refused a bold-led bullet in the body`, the read-back panic ark met.
**Inject:** internal/minispecsdom/done.go:indentBody
@alarm-hash: c06ccb441eebedc6
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#117`: with the body no longer indented, `finish refused a bold-led bullet in the body`, ark's read-back failure; restore byte-clean

## Test: move reorders and refuses the active item
**Purpose:** R591, R592
**Input:** `#3` queued and `#4` queued and active; move `#4`, `#3` to `--nth 1`, `#3` after itself, and `#9`; then `#3` to the end, and revert
**Expected:** the four refused, each naming why, the pending file untouched by each; `#3` moved to position 2 of 2; revert restores the file byte for byte
**Refs:** crc-Pending.md, seq-queue-item.md
**Code:** internal/pending/pending_test.go
**Alarm:** 47
**Fire alarm:** drop the active-item refusal in `Move`, so the item being worked can be moved out of its place. Red: `the active item: want a refusal naming "active item"`.
**Inject:** internal/pending/pending.go:Move
@alarm-hash: 8e62e60d3867011b
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#118`: with the active-item refusal dropped, `the active item: want a refusal naming "active item", got <nil>`; restore byte-clean

## Test: add-item refuses a line break in a slot
**Purpose:** R603
**Input:** the whole layer and an open part; `add-item` with a two-line `--status-file`, then a two-line inline `--next-action`, then a two-line `--title-file`, then an inline `--status` holding a carriage return; each followed by the same call on one line as the control
**Expected:** each refused with exit 1, one sentence naming the slot's flag and `line 2`, no `0x` in it, the pending file and the carve unchanged; each control written
**Refs:** crc-CLI.md, seq-queue-item.md
**Code:** internal/cli/cli_pending_test.go
**Alarm:** 48
**Fire alarm:** make `refuseLineBreaks` return false, so a two-line slot reaches the write. Red: `the refusal must name the slot and the line`, the read-back's message in its place.
**Inject:** internal/cli/pending.go:refuseLineBreaks
@alarm-hash: 2072a2e291c16e9b
**Pulled:** 2026-11-29 — rang, by hand after simplification at #127: with refuseLineBreaks returning false, all four cases gave the refusal must name the slot and the line, and the carriage return case exited 0 and wrote, since the reader reads a lone CR back whole; dropping CR from the door alone also rang, on that case; restore byte-clean
