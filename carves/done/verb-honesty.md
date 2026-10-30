# Carve: verb-honesty — the verbs say what they did, and do what the work needs

The trajectory and `update` verbs exist so an agent never hand-edits a structured file, and the
saving is real: a checkbox, a gap or an alarm field costs one command, not a read and an edit.
That bargain holds only while each verb's report is exactly what it wrote, and while the verbs
cover the moves the work actually makes. A report that names a write that did not happen is the
quiet failure this project keeps naming; a move with no verb sends the agent back to the
hand edit the verbs were built to retire. Four of each kind turned up in one session
(2026-10-30, `#107`–`#109`), each met while doing ordinary work.

**Provenance.** Met while fixing ark's `finish` defects and working `carves/done/performance.md` Item 1,
2026-10-30. Carved at Bill's call as its own document, apart from the performance carve, since
none of the four is about speed.

## Status

- [x] ~~**Item 1 — `update uncheck` reports a write it did not make.**~~ **LANDED (2026-10-30 — `#115`.)**
- [x] ~~**Item 2 — `pending commit-message --amend` refuses an amend that carries only census re-pulls.**~~ **LANDED (2026-10-30 — `#116`.)**
- [x] ~~**Item 3 — a verb to move an item in the queue.**~~ **LANDED (2026-10-30 — `#118`.)**
- **Item 4 — one path form for naming a test design.** **MOVED (Bill, 2026-10-30 — `.carves/priorities.md` Item 1.)** No checkbox: nothing here left to do; the elaboration below is the record.
- [x] ~~**Item 5 — the census cannot see a change made the same day as the proof.**~~ **LANDED (2026-10-30 — `#114`.)**
- [x] ~~**Item 6 — `pending finish` writes all or nothing, and its refusal says what it wrote (`O47`).**~~ **LANDED (2026-10-30 — `#117`.)**

## Decisions

**DECIDED (Bill, 2026-10-30): Item 5 fingerprints the code an alarm proved, not the time it was
proved.** Comparing times of day would make every alarm stale on every batch, because the workflow
pulls alarms before the batch commit lands. At pull time `update pulled` hashes each `**Inject:**`
site's extent in the working tree; an alarm with several sites combines their hashes Merkle-style
in strict order, sorted by file then declaration. The hash is written on its own line as an ark
tag, `@alarm-hash:`. The census hashes the same extents in HEAD's copy: equal is verified, unequal
is stale, whatever day the change was made. A change inside an extent that alters no behaviour —
a reformat, a comment in a body — reads stale, as it does under `git log -L` today; accepted.
A record without the tag keeps the day comparison until it is next pulled.

## Item 1

`minispec update uncheck design.md seq-alarm-freshness.md` printed `Unchecked
seq-alarm-freshness.md in design.md` when the line was already `- [ ]` at HEAD and the file was
unchanged afterwards (measured 2026-10-30 against `git diff`). The report should say the artifact
was already unchecked and that nothing was written; `check` presumably has the mirror case,
unverified. Same family as `O47`, where `finish` said nothing was written after writing four
files: the report must describe the file system, not the intent.

## Item 2

After a batch commit, the census makes alarms stale and their re-pulls are amended into that
commit while it is unpushed — the skill's own rule. But `pending commit-message --amend` refuses
when no item has finished since `HEAD`: *every done entry is named by a commit; nothing to
compose*. So the one amend the workflow schedules after every batch is the one the verb will not
compose, and the message was assembled by hand on 2026-10-30 (`HEAD`'s message unchanged, a
re-pull paragraph appended above the sign-off). The verb should return `HEAD`'s message unchanged
and leave room for the appended record, or take that record from a file.

## Item 3

`add-item` places an item by `--next`, `--nth N`, `--after N` or `--last`, but nothing moves an
item once placed. Ordering is by intent and intent changes: on 2026-10-30 two items placed last
by default became the work in hand, and the only way to the top was a hand edit of the pending
file, which the verbs exist to retire, or leaving the queue saying something untrue about
priority. A `pending move <N> (--next|--nth N|--after N|--last)` with `add-item`'s placement
grammar closes it.

## Item 4

`update number-alarms` takes a path relative to the working directory
(`design/test-Git.md`; the bare `test-Git.md` was refused as a missing file), while
`update pulled` takes the design-relative name (`test-Git.md#10`). One document, two spellings,
chosen by verb. Both should accept the design-relative name, and the refusal should name the form
it wanted.

## Item 5

The census calls an alarm stale only when its site changed on a day **strictly after** the
`**Pulled:**` date, so a change made later on the day of the proof is invisible. Met 2026-10-30:
`test-Validate.md#4` was re-pulled in the morning by a delegated puller, its line in
`Validate.Run` moved into a new guarded block that afternoon (`#111`), and the post-commit census
read 273 verified, 0 stale; the alarm was re-pulled by hand only because the session knew what it
had touched. Strictly-after is right for the day the proof was taken — the change being proved is
usually committed that day — so the day alone cannot answer. A census that reports clean over a
change it could not date is the shape this carve exists for. The fix needs a finer record than a
date: a pull's time, compared against the commit time of the site's last change, or the commit the
proof was taken at. *Superseded (Bill, 2026-10-30):* a time of day is not the repair — see
Decisions; the fingerprint of the proved code is.

## Item 6

Gap `O47`, from ark (`requests/minispec-finish-partial-write.md` there, 2026-10-24): `finish` writes
the carve, the gap, the current file and the pending file each in its own `editFile`, and `DONE.md`
last, so a failed DONE prepend leaves the other four applied — the entry gone from the queue, the
part landed, nothing in the ledger — and a retry answers `no entry for #N`. The refusal then says
`nothing was written`, true of `DONE.md` alone. Both halves confirmed in `Finish` and
`CompleteItem` on 2026-10-30.

The repair is the one already promised to ark in our reply: **render and read back every file
before writing any**, so a refusal means nothing changed — the shape `update`'s `EditFiles`
already has. Their trigger, a body bullet opening `- **Word.**`, is not reproduced yet; the
repair's test starts from their fixture, and a refusal that names the offending line before
anything is written would answer their second ask.

