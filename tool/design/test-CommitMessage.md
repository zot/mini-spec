# Test Design: CommitMessage
**Source:** crc-CommitMessage.md

## Test: the uncommitted items are the ones no message names, bounded
**Purpose:** R530, R480, R481
**Input:** the fixture with `#4` finished; then a commit whose naming line is `Items #40.`; then an old-scheme entry with a hash in its slot; then a commit whose naming line is `Items #4.`
**Expected:** first, a message with subject `#4: a part to queue`, body opening `Items #4.` and carrying the entry's body; after the `#40` commit the same, because `#40` does not name `#4`; the hash-bearing entry is never composed; after the `#4` commit a refusal naming `#4` and that commit, and an older entry with neither hash nor naming commit below `#4` stays history; the `#4` commit a refusal naming `#4` and that commit
**Refs:** crc-CommitMessage.md, seq-queue-item.md#4.2
**Code:** internal/pending/message_test.go
**Alarm:** 1
**Fire alarm:** match `#N` as a prefix rather than bounded. Red: after the `#40` commit the verb refuses, reading `#4` as named. A second injection at `uncommitted`: judge each entry alone instead of stopping at the first named one. Red: the older unnamed entry is composed.
**Inject:** internal/project/git.go:Git.NamedItems, internal/pending/message.go:uncommitted
@alarm-hash: 88bece9d4017aa7e
**Pulled:** 2026-09-29 — rang, by hand after the simplification pass, twice, over the naming-line rule: with `itemRefRe` matching one digit, `#40 was read as naming #4` and the verb refused; with `uncommitted` taking `continue` for `break`, `an entry older than a named one was composed: <nil>`; restore byte-clean by copy both times. First pulled 2026-09-15

## Test: a #N outside a naming line is a mention, not a landing
**Purpose:** R530 — only a line of its own reading `Items #N, #M.` or `Also lands #N.` names an item; a `#N` in a subject or in prose does not, and a naming line anywhere in the body counts
**Input:** the fixture with `#4` finished; then a commit `plan: then the query (#4)` with body `Next is #4, once #3 lands.`; then a commit whose body carries `Also lands #4.` after prose
**Expected:** after the planning commit, a message composing `#4`; after the amend-shaped commit, the nothing-to-compose refusal naming `#4`
**Refs:** crc-CommitMessage.md, crc-Git.md, seq-queue-item.md#4.2 — R530
**Code:** internal/pending/message_test.go
**Alarm:** 4
**Fire alarm:** scan the whole message in `Git.NamedItems` instead of its naming lines — the defect `O32` measured. Red: after the planning commit the verb refuses, reading the mentioned `#4` as landed
**Inject:** internal/project/git.go:Git.NamedItems
@alarm-hash: 6ed54e58515ae15d
**Pulled:** 2026-09-29 — rang: with `NamedItems` scanning the whole message, `a mentioned #4 was read as landed: every done entry is named by a commit`; restore byte-clean by copy

## Test: amend appends after the existing message and refuses on a remote
**Purpose:** R482, R483
**Input:** the fixture with `#4` finished and `HEAD` an ordinary commit; then `HEAD` pushed to a bare remote
**Expected:** the amended text begins with `HEAD`'s message byte for byte, then a blank line, `Also lands #4.`, the entry; after the push, a refusal naming the remote branch
**Refs:** crc-CommitMessage.md, seq-queue-item.md#4.5
**Code:** internal/pending/message_test.go
**Alarm:** 2
**Fire alarm:** compose the amend as a fresh message with the old one appended after it. Red: the text no longer begins with `HEAD`'s message.
**Inject:** internal/pending/message.go:Compose
@alarm-hash: 7fb2828254697be0
**Pulled:** 2026-10-30 — rang, by hand after `#116` reshaped `Compose`: with the amend composed fresh and the old message appended after it, the amended text began with `Also lands #4.`, not the existing subject; restore byte-clean *Earlier —* 2026-09-15 — rang, by hand after the simplification pass, with the amend composed fresh and the old message appended after: the text began with `Also lands #4.` and the existing subject came last; restore checksummed clean

## Test: the CLI writes to stdout or the file, and never commits
**Purpose:** R484
**Input:** the fixture, `pending commit-message --out <file>`, run from a subdirectory
**Expected:** exit 0, the file holds the message, `git log` has the same single commit as before, and the backup slot holds no stamp afterwards — the stamp's presence, since the recorded state is the zero value and a state comparison alone cannot see a fresh record
**Refs:** crc-CommitMessage.md, seq-queue-item.md#4.6
**Code:** internal/cli/cli_message_test.go
**Alarm:** 3
**Fire alarm:** record a no-op into the backup slot before composing — `slot.Record(func() error { return nil })` in the `commit-message` entry of `pendingVerbs` (until `#149`, `runPending`'s `commit-message` branch). Red: `the verb entered the backup slot: changed/false → changed/true`. *Rewritten 2026-10-30:* the old wording, routing the verb through the crank, reads as setting `runPending`'s `op`, which only runs a slot operation and records nothing, so that injection stayed green.
**Inject:** internal/cli/verbs.go:pendingVerbs
@alarm-hash: f3126724619d7db8
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#149`, re-sited to `pendingVerbs`: with a no-op recorded into the slot in the `commit-message` entry, `the verb entered the backup slot: changed/false → changed/true`; restore byte-clean
*Pulled at `internal/cli/pending.go:CLI.runPending` — 2026-10-30 — rang, by hand after `#118` changed `runPending`: with a no-op recorded into the slot before composing, `the verb entered the backup slot: changed/false → changed/true`. A first injection, setting `op`, stayed green: `op` only runs a slot operation and records nothing; the prose is rewritten; restore byte-clean *Earlier —* 2026-09-15 — rang, by hand after the simplification pass, with the verb recording a no-op into the slot: `the verb entered the backup slot: changed/false → changed/true`. *First attempt did not distinguish:* the test compared states alone, and `Changed` is the zero value, so a fresh stamp read equal to no stamp — the alarm found the assertion blind and the test now compares the stamp's presence too; restore checksummed clean — and the site has since moved, so this is history rather than a record.*

## Test: an amend keeps the trailers last and composes with nothing new
**Purpose:** R587, R588
**Input:** a finished `#4` under a signed-off `HEAD` — body, then a paragraph of `Daneel of Claude` and a `Co-Authored-By:` trailer; `Compose` with `--amend` and a note; then a `HEAD` that already names `#4`, amended with a note alone; then the same without `--amend`
**Expected:** `Also lands #4.` right after the existing body, the note below it, the trailer paragraph last; with nothing new, `HEAD`'s message with the note above its trailers and no items; without `--amend`, the refusal
**Refs:** crc-CommitMessage.md, seq-queue-item.md
**Code:** internal/pending/message_test.go
**Alarm:** 5
**Fire alarm:** stop separating the trailers — `splitTrailer` returns the whole message as the head — so an amend appends after the sign-off, as the verb did before. Red: `the note is not above the trailers, or the trailers are not last`.
**Inject:** internal/pending/message.go:splitTrailer
@alarm-hash: 2bac5ef401db843d
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#116`: with `splitTrailer` never separating the trailers, `the new item is not right after the existing body` and `the note is not above the trailers, or the trailers are not last`; restore byte-clean

## Test: an amend with nothing new is composed
**Purpose:** R587
**Input:** as above, the `HEAD` that already names every finished item
**Expected:** a message, not `ErrNothingToCommit`
**Refs:** crc-CommitMessage.md
**Code:** internal/pending/message_test.go
**Alarm:** 6
**Fire alarm:** refuse whenever nothing is new, amend or not — the condition this verb had. Red: `an amend with nothing new was refused`.
**Inject:** internal/pending/message.go:Compose
@alarm-hash: 7fb2828254697be0
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#116`: with nothing new refused amend or not, `an amend with nothing new was refused: every done entry is named by a commit`; restore byte-clean
