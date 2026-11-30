# Update Commands

Atomic modifications to structured parts of design files.

## minispec update check design.md [entry]

Check an entry of design.md's Artifacts or Documentation manifest.

```
minispec update check design.md crc-Store.md        # an Artifacts entry
minispec update check design.md docs/user-manual.md # a Documentation entry
```

## minispec update uncheck design.md [entry]

Uncheck one.

**They write design.md's manifests and nothing else** (Bill, 2026-11-30, `carves/design-md.md`
Item 3). The entry is found as an entry of the Artifacts or Documentation view of the design
root's design.md ([design-schema.md](design-schema.md)) — never by a pattern over the file, so a
line in a fence, in another section or in another file is never the one changed. The file
argument must name that design.md; any other file is refused by name. An entry neither manifest
holds is refused naming it, a gap ID with the pointer to `update resolve-gap`, and a file the
manifests hold twice is refused as ambiguous. The mark is set through the model: the file is
replaced by temp file and rename, and the render is read back — the entry must hold the mark
asked for, and every other entry its own — or nothing is written.

**Both report what they did, and a box already so is left alone.** When the box already carries
the mark asked for, nothing is written — the file's bytes and its modification time are left as
they were — and the report says the box was *already* checked or unchecked and that nothing was
written. A report of `Unchecked` over a line that was unchecked before the command ran describes
an intent rather than the file system, the shape `carves/done/verb-honesty.md` collects (met
2026-10-30: `uncheck design.md seq-alarm-freshness.md` printed `Unchecked` over a line that was
already `- [ ]`, and `git diff` showed nothing).

## minispec update add-ref [crc-file] [Rn]

Add a requirement reference to a CRC card's Requirements field.

**The whole field is rewritten in its canonical form** (Bill, 2026-09-29): the refs sorted,
each once, a run of three or more consecutive numbers written as one range, `R5-8`, and a
pair or a single ref listed, separated by a comma and a space. The form is the requirement-list
grammar's own writer, so what the field says is exactly what reads back. The first add on a card
written by hand may reorder its line; every later one is stable.

Example:
```
minispec update add-ref crc-Store.md R6
# Changes: **Requirements:** R7, R1, R5, R8
# To:      **Requirements:** R1, R5-8
```

A ref already on the card — including one inside a range — changes nothing. **A card with no
Requirements line gets one**, written beneath its `#` heading: an add that found nowhere to
write and reported success would be telling the caller something false. Anything in the field
that is not a requirement ref is kept, as written, after the refs, so `validate` still reports it.

## minispec update remove-ref [crc-file] [Rn]

Remove a requirement reference from a CRC card, rewriting the field in the same canonical form —
so removing `R6` from `R5-8` leaves `R5, R7, R8`. **Removing the last ref removes the
Requirements line** (Bill, 2026-09-30), since the grammar has no empty list; `validate` then
reports the card as having no requirements, as it would an empty field. **A ref the card does
not carry is an error naming it**, never a silent success.

## minispec update add-gap [type] [description]

Add a new gap item to design.md Gaps section with auto-numbered ID.

Types: S (spec), R (requirement), D (design), C (code), I (implementation), O (oversight), A (approved)

Example:
```
minispec update add-gap R "Requirement R5 has no design coverage"
# Adds: - [ ] R2: Requirement R5 has no design coverage
# (assuming R1 already exists)
```

## minispec update resolve-gap [id]

Mark a gap as resolved (check its checkbox).

Alias for `minispec update check design.md [id]`

## minispec update approve-gap [id]

Convert an existing gap to approved (A) type. The gap's type changes to A with a new auto-numbered A-ID. The description is preserved. Approved gaps are always unchecked (`[ ]`).

Example:
```
minispec update approve-gap D3
# Changes: - [ ] D3: Some design gap
# To:      - [ ] A1: Some design gap
# (assuming no A gaps exist yet)
```

## minispec update retire [Rold] [Rnew|-] [reason]

Retire a requirement: rewrite the `Rold` line in `requirements.md` with the
strikethrough/Retired marker and append a new `Tn` gap to `design.md`,
atomically. The assigned `Tn` is reported on **stdout** as a sentence — `Retired R12 as
T7 (see R40)` — like every other `update` verb's report, suppressed by `--quiet`, and
carried by `--json` for a caller that reads it back. *Until 2026-09-13 stdout carried the
bare `Tn` as a return value (old R103); a minted value is a report, not a return value,
and `--json` is the channel for a caller that needs it.* `migration-complete` and
`add-req` report the same way: `Completed migration <name>: <path>`, `Added R5-R6 to
"<section>"` (R331).

After retiring, the command prints a **supersede-at-source reminder** to
**stderr** (suppressed by `--quiet`). Striking out `Rold` does not remove the
prose that *described* its old behavior: a stale spec sentence or design
bullet is a trap a future agent can read as current intent and "fix" the code
back toward, reverting the change the retirement was part of. The reminder
names `Rold`'s originating spec (its feature's `**Source:**` in
`requirements.md`) so the prose to reconcile is one pointer away, prompts a
grep of `design/` for the old directives, and states the completion test:
*could an agent reading only specs + design be led to undo this change?* When
`Rold` has no recorded `**Source:**`, the reminder says so instead of naming a
file. The reminder is advisory — it never blocks the retirement.

Example:
```
minispec update retire R12 R40 "ec-rekey: keys moved to chunkID"
# stdout: Retired R12 as T7 (see R40)
# stderr: ⚠ supersede at the source: R12 is retired, but directives describing
#           its old behavior remain and can cause a future revert.
#           • originating spec prose: specs/storage.md  (R12's **Source:**)
#           • design prose: grep design/ for R12 and the old names
#           completion test: could an agent reading only specs + design undo this?
```

## minispec update add-req --section [heading] --req [text] ...

Mint the next free `Rn` for each requirement given, append them to the named section
of `design/requirements.md`, and crank out what was minted. Assignment and the write
are **one act**: the tool never hands out a bare number for the caller to write down
later, because a number the caller is holding is a second copy of the numbering state.

**A batch is the primary form, not an accommodation.** Requirements arrive in blocks —
the skill's own instruction is to *"merge all specs into numbered requirements"* — so
`--req` may be given repeatedly and the entries are appended in the order supplied. The
crank handle reports a run as a range, `R963-R966`, in the syntax the tool already
parses in traceability comments and `query gaps` arguments.

*Why a repeated flag rather than trailing positional arguments.* `add-gap` joins
everything after its type into **one** description, so a sibling verb that split the
same tail into **many** requirements would give two neighbouring commands opposite
readings of the same shape — and an unquoted five-word requirement would silently
become five requirements. The flag cannot be misread that way.

**The destination is addressed by heading text, at whatever level it exists.** Not by
`**Source:**`, which is emphatically non-unique — 195 lines carry 142 distinct values
in ark — and not by feature alone, which is too coarse: `Source Monitoring` there holds
68 entries across its sub-sections.

A heading matches when the argument is its **literal text**, or its literal text with a
leading `Feature: ` removed. So `--section "Updates"` reaches `## Feature: Updates` in a
flat file, `--section "Go API"` reaches a sub-heading, and one flag serves both without
the caller having to know which level a title lives at.

**A new requirement lands at the end of the addressed heading's *own* content, never
inside a child.** A heading's own content runs to the next heading of **any** level, so
a `## Feature:` carrying both direct requirements and sub-sections gets the new entry
after its own last one and before its first sub-heading. Four of ark's 193 features are
that shape, and the rule is what keeps `--section "Table Sort"` from appending into
`### InboxEntry statusDate field`.

**An unknown heading is refused.** The tool owns IDs, not prose: a section title is a
judgment about how the design decomposes, and inventing one would be authoring. Write
the heading by hand first — it carries no ID, so it races nothing.

**An ambiguous heading is refused, and the refusal hands back forms that are not.** Each
candidate is listed with its level and its parent, and with the exact argument that
selects it: a sub-heading is selected by `<parent>/<title>`, and a feature by its literal
`Feature: <title>`. Nothing is written.

*Measured in ark, where the ambiguity is larger than a count of sub-headings shows.*
Eight titles are ambiguous across sixteen sites: six duplicated among sub-headings
(`CLI`, `Endpoint Integration`, `Go API`, `Lua Integration`, `Package Structure`,
`Store API`), and **two that collide across levels** — `Chunk Retrieval` and
`Server Lifecycle` each exist as both a feature and a sub-heading. The level-crossing
pair is the one worth guarding: `## Feature: Server Lifecycle` and the
`### Server Lifecycle` under `## Feature: Embedded UI Engine` sit 187 lines and one
unrelated feature apart, so a wrong choice files a requirement about the embedded UI
engine under `ark serve`. Both qualified forms resolve to exactly one heading, because
no sub-heading in either corpus begins with `Feature: `.

Output conforms to the markdown-by-default rule rather than deviating from it: a prose
sentence on stdout, suppressed by `--quiet`.

Examples:
```
minispec update add-req --section "Fuzzy Search" \
  --req "search --fuzzy accepts a maximum edit distance" \
  --req "(inferred) the default maximum edit distance is 2"
# stdout: Added R963-R964 to "Fuzzy Search"

minispec update add-req --section "Server Lifecycle" --req "..."
# stderr: "Server Lifecycle" names 2 headings, so the destination is ambiguous:
#           ## Feature: Server Lifecycle          --section "Feature: Server Lifecycle"
#           ### Server Lifecycle                  --section "Embedded UI Engine/Server Lifecycle"
#              under ## Feature: Embedded UI Engine
#         Re-run with one of the forms on the right. Nothing was written.
```

**`--req-file` is the file twin of `--req`**, repeatable like it and never mixed with it: the
two are separate repeated flags and nothing preserves their interleaved order, while the order
is exactly what assigns the numbers. Measured 2026-09-07 on this repository: R317–R326 were the
first requirements minted through the verb, ten lines added and nothing else touched.

## The gap verbs and `retire` write through the readers

`add-gap`, `resolve-gap`, `approve-gap` and `retire` edit `design.md`'s Gaps section and
`requirements.md` through `minispecsdom`'s gaps and requirements readers (R326): the reader
decides every refusal — a permanent gap resolved, a gap resolved twice, a requirement retired
twice, an unknown or ambiguous section — before a byte moves, and reads its own write back.
What stays this tool's is minting: the next `On`, `An`, `Tn` or `Rn` is computed here from what
the reader returned, retired and resolved numbers counted, and passed in. `retire` is two
documents in one verb — the head line rewritten in one, the `Tn` gap added in the other.

**Prose these verbs write is held to the delimiter rule first.** `add-gap`'s description,
`retire`'s reason, `add-req`'s requirement text and `pulled`'s body are checked against
[markdown-delimiters.md](markdown-delimiters.md) before any reader is asked, and a refusal
prints that spec's block — the slot, the payload's line, a caret, the reason and the fix — and
writes nothing. `validate` would refuse the same text on its next run; refusing it at the door
keeps the agent that wrote it in the loop that can fix it.

**`retire` writes both documents or neither.** Both edits are rendered and read back in memory
before either file is touched, so a refusal from either reader — or a read-back that fails —
leaves both files as they were. Only then are they written, `design.md`'s gap first: should
the second file write itself fail, the number is held by a gap rather than by a marker
nothing lists. *Measured 2026-10-08 in ark's report on ui-engine:* the requirements half was
written, the gap half refused, and the next `retire` handed out the same `T1`.

**A `Tn` is never handed out twice.** The next `Tn` is one past the highest `T` number in
either document — a `Tn` gap in `design.md`, or a `(Retired Tn …)` marker in
`requirements.md` — and `query next-id gap` answers by the same rule, so the two cannot
disagree.

## minispec update number-alarms [file...]

Assigns `**Alarm:**` numbers to every alarm that has none, writing the field into the
document directly above its `**Fire alarm:**` line. With no argument it covers every
`design/test-*.md`; named files narrow it.

**A file is named the way the other alarm verbs name it** — design-relative, `test-Git.md`, as in
`update pulled test-Git.md#10` — from wherever the command finds the design root. A path that already resolves,
such as `design/test-Git.md` from the design root's parent, is read too, so existing habits keep
working; a name that resolves neither way is refused, naming the design-relative form it wanted.
Before 2026-10-30 only the path form worked, and the bare name was refused as a missing file:
one document spelled two ways, chosen by verb.

**It is append-only and it never renumbers.** An alarm that already carries a number keeps
it, whatever order it now sits in. A new number is the next free one **in that file** — the
maximum ever assigned there plus one, so a number freed by deleting an alarm is not handed
out again. That is the requirement rule applied to a smaller scope, and for the identical
reason: a reused number makes every recorded reference to the old one silently name the new.

**It reports what it wrote, per file, and it writes nothing else.** The check that matters
after a run is that each document differs from its previous self by added `**Alarm:**` lines
and nothing more — measured 2026-09-07 on this repository's fifteen test designs, 22 numbers
assigned across eight of them and no other line touched. *Idempotent by construction:* a
second run finds no alarm lacking a number and writes nothing, which is what makes it safe to
re-run after adding a test rather than something to schedule. A document whose unnumbered
entry carries a deviation — a doubled field — is refused whole, before any byte moves, with
the deviation named; the first run here stopped on exactly one, a `**Code:**` line written
twice the day before.

## minispec update pulled `<doc>#<n>` --body-file `<file>`

Records a fire alarm as pulled. Today's date comes from the **system clock**; the body is read
from a file, byte for byte.

**The leading date is what the census reads**, so a re-pull must move it. Appending *"re-pulled
today"* further along the line records the history for a human and leaves the alarm stale to
the tool — measured 2026-08-18, when three alarms were re-pulled, all three rang, and the census
stayed red until the leading dates moved. The previous line is folded after the new one as
` *Earlier —* …` rather than overwritten, because a pull's history is the only record of what an
injection used to do. A first pull is inserted directly after the `**Inject:**` line the record
vouches for.

**The body comes from a file and not from an argument**, and that is fidelity by construction:
a backtick inside a shell argument is command substitution, and when it fires the text is
simply gone from what the tool receives, with nothing reporting it. *The date is the system's,
not the session's:* a session that read its date from its opening greeting once wrote two days
of stamps and staled three alarms on the next commit. **No commit follows the date** (Bill,
2026-09-04): items are squashed to one commit before they finish, so a hash written during the
work names a commit the squash rewrites away.

**It fingerprints the code the pull proved.** Beside the record it writes an `@alarm-hash:`
line: each `**Inject:**` site's extent in the working tree is hashed, and an alarm with several
sites combines their hashes in strict order, sorted by file then declaration. The working tree,
because that is the code the injection was run against, committed or not. The census compares
this against HEAD's copy (see [validate.md](validate.md)), which is what lets it see a change made
the same day as the pull. A site the tool cannot fingerprint — one that resolves to nothing, or
sits in a language with no declaration reader — means no tag is written and any old one is
removed, so that record falls back to the day comparison rather than vouching for code nobody
hashed.

**What the tool does not supply is the verdict.** Whether the alarm rang, on which assertion,
with what caveat — that is the reader's judgment, and the one thing a delegate is forbidden to
send back. The tool supplies the placement, the stamp and the fold.

## minispec update adopt-fingerprints [file...]

Gives an **old record** — one pulled before fingerprints existed, with `**Inject:**` sites and no
`@alarm-hash:` — the fingerprint `update pulled` would have written, **when the code it proved is
provably the code in HEAD**. With no argument it covers every `design/test-*.md`; named files
narrow it, named as `number-alarms` names them.

**The test is commit order, not the day** (Bill, 2026-10-30): several features committed in one
day can each change one alarm's code, and a day comparison reads all of them as before the pull.
The **recording commit** is the commit that last wrote the record's `**Pulled:**` line, found by
one `git blame` per test design over the working tree. Each site's **last change** is the newest
commit `git log -L` names over its extent in HEAD. A record is adopted when, for every site, that
commit is the recording commit or an ancestor of it (`git merge-base --is-ancestor`) **and** its
day is not after the pull's date — the second because a pull recorded on disk can be committed
after a later change to its code. HEAD's code is then the code that existed when the pull was
recorded, and the fingerprint is HEAD's (`HeadHash`). What stays invisible is an edit after the
pull inside the recording commit itself, which the workflow guards by pulling after the
simplification pass. **An adopted fingerprint carries no mark** (decided in
`carves/done/alarm-perf.md`): the commit adding `@alarm-hash:` without touching `**Pulled:**` is the
adoption, and its message says so.

**What it does not adopt, it names**, and it writes nothing else:

- **moved** — a site changed in a commit after the recording commit, or on a later day: the record
  is named with the site, the commit and its day, for a re-pull, which is the only thing that can
  settle it;
- **not committed** — the `**Pulled:**` line is newer than HEAD, so there is no recording commit yet;
- **cannot resolve** — a site resolves to nothing, to two declarations, or has no history: the
  census already reports it, and the reason is named;
- **unnumbered** — every write addresses a record by `**Alarm:**` number, so these are skipped and
  counted, and `minispec update number-alarms` is named to run first (Bill, 2026-10-30: numbering
  stays a deliberate act; ark had 168 of 223 old records without one).

The only bytes written are the `@alarm-hash:` lines, each directly above its record, as `update
pulled` places them. *Idempotent by construction:* a second run finds the adopted records
fingerprinted and reports only what it could not adopt — after one run, the old records left are
the ones a re-pull must settle. The history walks run on the census's worker pool; the blame runs
once per test design.

## minispec update inject `<doc>#<n>` `<file:symbol>[, ...]`

Re-sites a fire alarm, and **voids its `**Pulled:**` when the sites resolve to different code.**

*The comparison is of resolved extents, not of the field's text.* Text is right about a move
and wrong about the three other ways a field changes — a rename, a re-formatting, and a
disambiguation from `Parse` to `Head.Parse` — all of which read as a move to a string
comparison and would void a proof still good. Extents are self-sorting: rewriting an anchor to
name the declaration it already resolved to keeps the record, and naming a different one
clears it. **The comparison is asymmetric on purpose**: the old sites are resolved in `HEAD`,
where a renamed symbol still exists, and the new sites on disk, where the rename is. `old-sdom`
resolved both on disk and so could not tell a rename from a move — its `O120`, closed here by
the extent Item 6 gave `LastChanged`.

That voiding is the whole verb. A pull date was earned at the *old* symbol, so once the site
moves it vouches for nothing — and nothing can detect that: the census asks git about whatever
the field now names and answers confidently about a function the injection was never run
against. **The claim is voided and the record is kept**: the line is demoted out of field
shape, naming the sites the pull was earned at, rather than deleted. The alarm reads
`unrecorded`, which is the truthful state. **It always removes the `@alarm-hash:` line**, voiding or not: the
fingerprint was taken over the old sites, and whether the new sites hash the same is a question
for the next pull, not one to guess at here.

**A site that resolves to nothing counts as different**, since an anchor naming no code cannot
be shown to name the *same* code, and the conservative direction is to clear: understating a
proof costs one re-pull, overstating it leaves a date vouching for a function nobody checked.
**Rewriting the sites to what they already hold changes nothing and clears nothing**, so the
verb stays usable for tidying. An empty site list is refused rather than written — an alarm
with no site is `unanchored`, a state to record rather than a value to write.

## minispec update finished-carve `<carve>`

Moves a carve from its carve directory to that directory's `done/` and rewrites every link
the move would break, both directions, in the same act — so a finished carve never enters
the state `repair-links` repairs. `carves/reference-discipline.md` Item 5; the name is
Bill's (2026-09-15): *finished* is the event, and the verb refuses to perform it on a carve
that is not.

**What is refused, before any byte moves:** a path not directly in `carves/` or `.carves/`
(a carve already under `done/` included); a carve with no status block, or whose status block
still has an open part — named, so the refusal says what is unfinished; a file already at the
destination; and any rewrite the reader cannot read back. A refusal leaves every file as it
was.

**The rewrite is computed from where each link resolves now, not searched for afterwards.**
The verb knows the destination, so there is nothing to guess: an *outgoing* link in the carve
that resolves today is rewritten to reach the same target from `done/`; an *incoming* link
in any document the tool reads that resolves to the carve is rewritten to reach it at its new
path. That is why this is not `repair-links` run after the move — a link that happens to
resolve at the relocated path to a different file would be silently retargeted, which the
repair's exactly-one rule exists to refuse and the move can avoid outright. A link in the
carve that does not resolve today is reported and left; it is not the move's to fix.

**The incoming population is the union `repair-links` uses** — every tracked markdown file
plus every document the trajectory layer sites, the moved carve excluded — and the rewrite
covers **both reference kinds**: links, and the pointers the ledgers carry (`` Part
`carves/x.md#3` ``), rewritten through the reader's `SetPointerDoc` with the key kept. The
verb rewrites exactly what `query refs --to <carve>` lists (Bill, 2026-09-16), so it is
checkable against the query. Measured 2026-09-16: after the hand move of `trajectory-tool.md`
on 09-14, every done entry that landed one of its parts still named `carves/trajectory-tool.md`
and nothing reported it.

**Every rewrite goes through the `Markdown` reader's `SetDest`**, so the text, fragments, angle
wrapping and every other byte stay; the carve's own rewritten content is written at its new
path and the old file removed — a plain rename, nothing staged (Bill, 2026-09-15): the tool
never stages, and git finds the rename at commit time.

**It reports the move, each rewrite per file with old and new destination, each link left,
and the counts**, zeros included. Resolves at the repository root; needs no design root.

## minispec update renumber `<seq-file>` (`<map>` | --open `<step>`) [--dry-run]

Renumbers steps in one sequence diagram and moves every reference with them, in one act
(`carves/seq-diagrams.md` Item 4). Letters are the cheap way to insert a step; the renumber is
the cleanup, run when an agent or the user wants the numbers tidy again. The tool does the
splicing (Bill, 2026-11-29): the agent names a map and never rewrites the file, so no content
change can ride in under a renumber.

**The map names subtree roots**: `2.3.3=2.3.4,2.3.4=2.3.5`. An entry carries every step within
its source, by segment (`2.3.3=2.3.4` moves `2.3.3.1` to `2.3.4.1`), so descendants are never
listed, and a source within another source is refused. Turning a letter back into a number is an
entry like any other (`2.3.2a=2.3.3`, beside the shift that makes room). `--open <step>` is the
common case written for you: that step and every later sibling under its parent move up by one —
by number when the step has no letter (`--open 2.3.3` moves `2.3.3`, `2.3.3a` and `2.3.4` to
`2.3.4`, `2.3.4a` and `2.3.5`), by letter when it has one (`--open 2.3.3a` moves `2.3.3a` and
`2.3.3b` to `2.3.3b` and `2.3.3c`).

**The map is applied at once, not entry by entry**, since a shift is a chain. Checked before any
byte moves, each a refusal naming the entry: every source is a step in the file; no source is
within another; every target is a step ID the grammar reads, with as many segments as its source
— a renumber changes numbers, not nesting; and no two distinct steps end on one ID, which covers
both two sources onto one target and a target meeting a step that is not moving. Gaps are
allowed: opening them is the point.

**The steps are spliced, and nothing else in the file moves.** The new ID replaces the bytes the
reader recorded for the old one; the rest of the line stays byte for byte, except the padding a
width change trades (Bill, 2026-11-29 and 2026-11-30):

- **A widened ID** (`2.3.9` to `2.3.10`) takes its extra columns from the spaces after it — after
  its trailing dot, if it has one — when at least one space would remain, so the text keeps its
  column and the ID its start. Failing that, inside a fenced diagram only, it takes them from the
  spaces before it, where indentation is drawing; outside a fence indentation decides markdown's
  nesting and is never touched.
- **A narrowed ID** gives its columns back as spaces after it, unless it ends its line.
- **Anything else is not absorbed**: the line grows, and is reported.

The reader parses the result and must find every step at its new ID, in the same order, and no
new malformed line, or nothing is written.

**Every reference moves with its step.** The population is `query seq-refs`'s: every citation of
the file in every tracked markdown file and sited document, fenced or not, and every citation in a
comment of every tracked code file a language table reads — a comment the traceability grammar
read only in part included, since its citation still names the step. A citation matches by the
file's base name, as the query does; its fragment is mapped by segment through the same map. Code
outside comments is not touched. **History keeps the ID it had** (Bill, 2026-11-30): a citation in
the done file or in any carve `done/` folder records what the step meant then, and is listed as
kept, not rewritten. A citation to a step the file does not have, within a step that is moving, is
reported, not guessed at.

**"Safe for the user" is the tool's call, and it refuses where a reference it cannot move would
come back meaning another step** (Bill, 2026-11-30). For every other local branch, the lines that
branch added since its merge base with the current branch; for every other worktree, its working
files' lines added since that merge base, untracked files whole. A citation there of a step that is
moving is a refusal naming each one — branch or worktree, file, line, citation. A branch that only
carries the current branch's references, unchanged, is not: merging it takes the rewritten lines.
Measured 2026-11-30: counting every reference would have refused on five of this repository's six
other branches, none of which had changed one.

**All or nothing.** Every file is rendered and read back in memory before any is written, through
the one all-or-nothing write the update verbs share, and a file that changed after it was read is a
refusal. Each file is replaced by temp file and rename, so none is ever half written. **There is no
backup copy** (Bill, 2026-11-30 — the carve's first draft had one): the backup slot
covers the trajectory verbs' own transitions only, so a crash between two renames is recovered from
git for tracked files, and the sequence file is written first so that an interrupted run is visible
in it; `--dry-run` shows the whole plan before anything is written.

**It reports the plan, and `--dry-run` reports it and writes nothing**: the map as applied — every
step moved, descendants included, old and new; each reference rewritten with its `file:line`, old
and new; each kept as history; each not found in the file; the width changes in two lists, absorbed
and not absorbed, each with its line's old and new text and whether it sits in a fenced diagram,
absorbed lines included because their ID now sits a column off its neighbors'; any line the splice
leaves longer than 150 characters; what was read and what could not be; and, under `--dry-run`, the
branch and worktree citations that would refuse. Resolves at the repository root; the sequence file
is found in the design directory first, then as a path.

**A UI layout renumbers the same way** (`carves/ui-layouts.md` Item 3): `update renumber
ui-x.md --open 2.3` reads the file through the UI reader ([ui-schema.md](ui-schema.md)), so only
its layout headings and prose elements are spliced — a drawing's lines are never steps, and no
drawing byte moves for a step. **Its callouts move with their elements**: a callout naming a moving
element is rewritten through the same map and listed with the references, form `callout`; its line
is not padded, since a callout sits beside the drawing's edge, and a callout whose rewrite changes
the drawing line's width is listed with the width changes not absorbed. Citations of a UI file
(`UI:` fields and bare `ui-<name>.md#<id>` tokens) move as a sequence file's do.

## minispec update repair-links [file...]

Repairs the links a carve's move broke, in both directions. When `trajectory-tool.md` moved
to `carves/done/` on 2026-09-14, every relative link in it kept pointing where it used to
live, and every document that linked it broke the other way; `query links` read 32 `missing`
in the moved file alone (gap `O27`). This is the repair for what has already broken; the
move verb that prevents it is `carves/reference-discipline.md` Item 5.

**With no file, the population is the union of the public documents and the tool's own**:
every markdown file git tracks under the repository root, plus every document the trajectory
layer sites — the three trajectory files, `carves/`, `.carves/` and each of their `done/` —
whether git tracks them or not (Bill, 2026-09-16). Two questions were being conflated: *whom a
pointer is for*, which git answers and which sets the severity, and *who wrote it*, which for
every sited document is the tool, so a move that leaves one dangling is the tool breaking its
own reference. With files, exactly those.

**The predicate is what makes writing into a human's document safe: a link is rewritten only
when it is `missing` now and exactly one sibling relocation resolves it.** The candidates are
the four a move between `carves/` and `carves/done/` can produce:

| direction | the link was written when | candidate |
|---|---|---|
| outgoing | the citing file lived in `carves/` and now lives in `carves/done/` | resolve the path from `carves/` instead |
| outgoing | the citing file lived in `carves/done/` and now lives in `carves/` | resolve it from `carves/done/` instead |
| incoming | the target lived in `carves/` and now lives in `carves/done/` | insert `done/` before the target's name |
| incoming | the target lived in `carves/done/` and now lives in `carves/` | remove `done/` before the target's name |

A candidate resolves when a file or directory is at the relocated path inside the repository.
**Exactly one must resolve.** None, and the link is not the move's doing — it is reported and
left alone; more than one, and the tool cannot tell which the author meant — reported as
ambiguous and left alone. Every other class (`tracked`, `outside`, `external`, `local`,
`untracked`, `ignored`) is untouched: the verb repairs one defect, a move, and does not
retarget links for any other reason. The fragment is kept as written.

**Pointers are repaired by the same rule** (2026-09-16): a `` `doc.md#key` `` code span that does
not resolve, and that exactly one relocation resolves, has its document bytes rewritten with
the key kept, and is reported beside the links. That is how a carve moved by hand before the
move verb existed gets its ledger entries straight.

**The rewrite is a byte-range splice through the `Markdown` reader** ([links-schema.md](links-schema.md)),
replacing the destination bytes alone: the text, the fragment, the title and everything
around the link stay byte for byte, and the reader reads its own write back. The new
destination is the relocated target relative to the citing file's directory, slash-separated,
`<…>`-wrapped only if the old one was.

**It reports every link it considered, per file: rewritten (old → new), left because no
relocation resolves, left because two do, and the counts**, zeros included. A run over
documents with no broken links writes nothing and says so; a second run finds nothing to
repair, which is what makes it safe to run after any move rather than something to schedule.
Exit status is 1 when any link was left unrepaired, so the run itself says whether the
documents are clean.

**Resolves at the repository root and needs no design root**, like `query links` and
`query carves`: carves are repository-scoped. Git is not consulted — a relocation either
exists on disk or it does not, and the class after the repair is `query links`' to report.


`pulled` takes `--body-file`, as every trajectory verb does. A backtick inside a double-quoted
shell argument is **command substitution**, and when it fires the text is simply **gone** from
what the tool receives, with nothing reporting it — measured 2026-08-20, four instances in one
session, to a caller who knew about the hazard. `add-gap` and `retire` still take their prose as
arguments here (gap `O23`).
