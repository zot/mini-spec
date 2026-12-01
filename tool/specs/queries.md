# Query Commands

All queries read from design files and output results. No modifications.

## minispec query project

Show the paths resolved by the tool: repository root, design root, design
directory, src directory, and specs directory. Useful for verifying which project
the tool detected (especially when running from a subdirectory or when reported
missing paths look correct). When the repository root and the design root are the
same directory — the common case — it says so rather than printing the path twice
unlabeled. See [repository-root.md](repository-root.md).

Output:
```
repo root:   /home/me/work/ark (same as design root)
design root: /home/me/work/ark
design:      /home/me/work/ark/design
src:         /home/me/work/ark/src
specs:       /home/me/work/ark/specs
```

JSON output uses keys `repo_root`, `root`, `design`, `src`, `specs`. `repo_root` is
omitted when no repository root could be resolved.

## minispec query config

Show every effective setting with its value and **the file that supplied it**,
sorted by name. Settings no configuration file set report the built-in defaults.

This exists because configuration resolves across three layers, so the effective
value is not what any single file says. Without it, "why is this value what it is"
means reading two files and knowing the precedence by heart. See the Config Scopes
section of [config.md](config.md).

Output:
```
design_dir               design                        (built-in defaults)
src_dir                  lib                           /home/me/work/ark/.minispec/config.toml
code_extensions          .go, .ts, .html               /home/me/work/ark/tool/.minispec.toml
```

JSON output is an array of objects with keys `setting`, `value`, `origin`.

## minispec query requirements

List all requirements from requirements.md.

Output: List of Rn with text and source spec.

## minispec query coverage [Rn...]

For each requirement, show which design files reference it — the design half of *where does
this requirement land?*, as `query implementation` is the code half. A card that writes a range
(`R5-8`) covers every member, so this is the lookup to use rather than a grep for `R6`, which
misses the range.

**With arguments, only those requirements**, in the ref grammar `query implementation` reads in
number mode: bare `R57`, ranges (`R5-8`, `R5-R8`), comma lists, and mixtures. An argument that is
not a requirement ref is an error. A number no requirement carries says `no such requirement`, as
in `query implementation`. With none, every requirement.

Requirements come in ascending order, each with the design files that reference it by name:

```
R1: crc-Store.md, crc-View.md
R2: crc-Store.md
R3: (none)
```

## minispec query uncovered

List requirements that have no design file references.

Output: List of Rn identifiers.

## minispec query orphan-designs

List CRC cards that have no Requirements field or an empty one.

Output: List of file paths.

## minispec query artifacts

List all artifacts from design.md with their checkbox states.

Output:
```
crc-Store.md
  [x] src/store.ts
  [ ] src/store_test.ts
crc-View.md
  [x] src/view.ts
seq-crud.md
  [ ] (no code files)
```

An entry with no code files shows its own mark on a line of its own, so its state is never
dropped; under `--json` each artifact carries `Checked` and `Line` beside its code files.

## minispec query gaps [RANGE...] [--open] [--closed]

List items from the Gaps section of design.md. With no arguments, every gap — which is what it
has always done.

Output:
```
[ ] S1: spec item not in requirements
[x] R1: resolved requirement gap
[ ] D1: design without code
```

**It can be asked a question, because a gap list outgrows a reading.** Measured 2026-08-18 in
this project: **49 lines, one long paragraph per gap** — 31 open, 11 resolved, 7 permanent. A
reader wanting one gap had no way to say so and reached for `grep` instead, which is the half
of the dogfooding rule that keeps failing, and it failed here for a reason that is not
forgetfulness: the command could not answer the question at all.

**RANGE selects by ID, in the syntax the tool already parses.** `O22`, `O22-O28`, `O22,O25`,
and mixed lists all key on the same form used for inline requirement refs, where the second
letter is optional (`O22-28`) and a reversed range contributes only its low end. Reusing it is
the point: a second grammar for the same idea is a grammar nobody chose.

- **A range may not cross types.** `O22-R5` is refused. The letter is the namespace, so `R1`
  here is the gap `R1` and never requirement `R1` — the same spelling in two ID spaces, which
  is why the command that means one of them says which.
- **A range selecting nothing is a refusal naming what it looked for**, never empty output and
  exit 0. `O99` must not read as *there are no gaps*, which is precisely the shape this project
  keeps meeting: a check that reports absence rather than error is indistinguishable from one
  that passed.
- **A range whose members are missing is not an error.** `O22-O28` where no `O25` was ever
  assigned selects what exists, because gaps in an ID sequence are expected by the ID rule
  rather than a symptom.

**`--open` and `--closed` select by checkbox state**, and **neither selects a permanent gap.**
An `A` or `T` entry carries no checkbox by rule — it records an approval or a retirement, not
work — so it is neither open nor closed, and a filter about work in progress must not claim it.
Permanent entries stay reachable by naming them in a range. Passing both flags means every gap
that *has* a checkbox, which is the natural reading rather than a refusal.

**Both are subcommand flags, deliberately.** A *global* flag placed after the subcommand is
silently ignored (`O28`), so a global `--open` would be dropped without a word on the day it
shipped. They parse wherever they sit among the positional arguments, by the shared mechanism
the queue verbs already use, so `--open O22-O28` and `O22-O28 --open` are the same command.

**Selection applies to `--json` too**, and is performed before the output form is chosen. A
filter honoured by one rendering and dropped by the other is the same silent-ignore failure one
level in.

**The section is read through `minispecsdom`'s gaps reader** (R326): a gap is a keyed bullet
at any depth with its text folded across continuation lines, nested ones included; a fenced
example is body; a permanent gap with a checkbox, a tracked one without, or a repeated ID is a
deviation the reader names and every write refuses. The pre-sdom line reader of this section
retired with it on 2026-09-07.

## minispec query traceability [file]

Check if a code file has proper traceability comments, read through the file's language
table as the harvest reads it ([traceability-comment.md](traceability-comment.md)).

Output: CRC and Seq references found, or "missing" indicator. A file the harvest cannot read
says why — no table for its extension, or a group its parse left unclosed — rather than
reporting it as missing.

## minispec query traceability --all

Scan all code files listed in Artifacts through the harvest and report traceability status,
with every file it could not read listed and the reason.

## minispec query comment-patterns

How to write a traceability comment in each extension the tool reads. For every extension in
the language table: the form to write — the table's comment style, prefix and suffix — and the
other comment forms the reader accepts, so an agent meeting an existing `/* CRC: … */` in a C
file knows it counts. **Every extension whose written form has a closer carries a warning**:
an unclosed block comment swallows all the code after it, and the closer is what the agent
most often forgets.

## minispec query implementation `<Rn... | pattern>` [--retired]

The reverse of the requirements→code coverage check: given a requirement, every code
location that implements it. Where `missing impl coverage` reports the *negative* — which
requirements no code claims — this reports the *positive*, per requirement: the `file:line`
and traceability comment of every inline `Rn` ref. It reads the same harvest `validate` does,
so a ref counts exactly where the coverage check counts it and never the parenthetical or
prose mentions a raw `grep Rn` would also catch.

**The argument is a set of `R#`s or a text pattern, and the command decides which.** If the
arguments parse cleanly as requirement refs — bare `R57`, ranges (`R5-R8`, `R5-8`), comma
lists, and mixtures, the grammar `query gaps` already uses — it is **number mode**. Otherwise
the single argument is a **regular expression** matched against requirement text. The
motivating case is the second: knowing the concern (`@status`, `@from-project`) but not the
number.

- **Number mode lists the code locations only.** The caller named the `Rn`, so echoing its
  text back is noise.
  A number that is not a requirement at all says **no such requirement** (Bill, 2026-09-29):
  `no impl refs` under it would read as a requirement nobody implemented. Any code that still
  cites the number is listed beneath it, since that is a dangling ref worth finding.
- **Text mode lists each matched requirement** — its `Rn` and one-line text — then its code
  locations, so the caller sees which requirements the pattern caught.
- **A matched requirement with no implementing code prints an explicit "no impl refs"** — the
  same fact `missing impl coverage` reports, from the other side, so absence is stated rather
  than shown as empty output.

**Retired requirements: included by number, excluded by text unless `--retired`.** Asking for
a retired `Rn` by number is a cleanup query — *what code still points at a requirement we
retired?* — so it always answers. A text pattern surveys live intent, so retired requirements
are left out unless `--retired` is passed. The flag has no effect in number mode, where the
ask was already explicit.

**Refs come from the harvest** ([traceability-comment.md](traceability-comment.md)), over
each code file the `design.md` Artifacts manifest lists. The reader carries positions, so each
location is a real `file:line`, and a range in a comment (`R5-R8`) is expanded to its members,
so a query for `R6` finds the comment that wrote the range. Files the harvest could not read
are listed after the answer, since a requirement implemented only inside one would otherwise
read as unimplemented.

Output: per requirement, the `Rn` (and, in text mode, its one-line text), then each `file:line`
with its comment; grouped by requirement, requirements ascending. `--json` gives the
machine-readable form.

## minispec query unindexed-specs

List per-feature specs (`specs/*.md`, non-recursive) that are not referenced
anywhere in the root spec index `specs/index.md`. The index file itself and
anything under `specs/migrations/` are excluded. Matching is by exact `.md`
token, so `search.md` is not treated as indexed merely because
`fuzzy-search.md` appears. When `specs/index.md` does not exist, every
per-feature spec is listed (nothing is indexed yet).

Output: relative spec paths, sorted; empty (exit 0) when every spec is indexed.

## minispec query alarms

The census of fault injections recorded in `design/test-*.md`. One line per alarm:
the test document, the test title, the `**Inject:**` sites, and its state.

Four states, and the distinction between the middle two is the point:

**An alarm is named `<document>#<n>`**, where `n` is its `**Alarm:**` field — an identifier,
never a position, local to the document as sequence-step anchors are. The listing leads each
alarm with `#n`; one with no number is listed by title with its repair named
(`update number-alarms`), never silently numbered by position. Every alarm in this repository
has carried a number since 2026-09-07.

**The test designs are read through `minispecsdom`'s test-document reader** — an entry is a
`## Test:` heading's region, a field is `**Name:**` at a line head outside any code group, the
prose fields fold, a fenced example is body, and a doubled field is a deviation the reader
names. What is judged here rather than there: a site with no file or symbol is dropped, and a
`**Pulled:**` whose date does not parse records nothing. **What the reader could not read is printed beneath the count**, never dropped: a group never closed takes every later entry with it, and a census silent about that reports clean over alarms it never saw — measured 2026-09-07 here, when a stray backslash before a backtick hid four alarms and a numbering run for a day.

| state | meaning |
|---|---|
| `verified` | has `**Pulled:**`, and no injection site has changed since |
| `stale` | has `**Pulled:**`, but a site has changed since — the proof is void |
| `unrecorded` | has `**Inject:**` and no `**Pulled:**` — a prescription, not a record; its sites still resolve, and one that does not reads `unresolvable` |
| `unanchored` | has no `**Inject:**` — describes its site in prose only, so nothing can check it |
| `unresolvable` | a site names no declaration in its file, or more than one — the anchor has rotted; the line says what was tried |
| `unreadable` | a site is in a file no declaration pass reads, and the line names its extension — the tool cannot look, which is not a rotted anchor |

`unrecorded` is **not** a claim that the injection was never run. It is a claim that
the repository does not say it was, which is the only thing readable from the
documents — the same reason a carve distinguishes `NOT VERIFIED` from unstarted.

`unanchored` is what a backfill cannot fix. The person who pulled the alarm knew the
file; six weeks later nobody does, and an anchor guessed wrong is worse than none
because every future check follows it. The count is a measure of how much of the
convention was written after the fact.

Without git, `verified` and `stale` cannot be told apart; both report as `unchecked`
rather than as a clean result.

Output: one line per alarm, grouped by document, plus a closing census —
`27 alarms: 3 verified, 0 stale, 20 unrecorded, 4 unanchored`.

**Old records are counted, and the verb that upgrades them is named.** A pulled record with
`**Inject:**` sites and no `@alarm-hash:` is dated by the day comparison, which cannot see a change
made the same day as its pull. Beneath the census, while any remain, one line gives their count and
names `minispec update adopt-fingerprints`, which fingerprints those whose code has not moved and
lists the rest for a re-pull. Silent at zero, and text only, like the closing count: `--json` prints the alarms as an array,
with no place for either. Counting needs no git, so the census pays nothing for it.

### `--unverified` — the census minus the 96% that carries no decision

A census is *asked*, not emitted, and nearly all of it is the answer *nothing to do
here*. Measured 2026-08-20 in this repository: **188 lines / 11,309 bytes**, roughly
3,000 tokens, of which **13 lines / 842 bytes** are every entry that is not `verified`.
`--unverified` selects the states that carry a decision — `stale`, `unrecorded`,
`unanchored`, `unresolvable`, `unreadable`, `unchecked` — and leaves the bare form as the full census
for the runs that want it. The command already builds the list and already labels each
entry, so this is a filter over data in hand rather than new analysis. `query gaps` has
taken `--open` and `--closed` for exactly this reason since it landed.

**The list narrows; the count does not.** The closing census still reports the whole
population under `--unverified`, so the filtered form is the full form minus 165
repetitions of *nothing to do here* and minus nothing else. A filtered count would answer
*how many are wrong* and silently drop *out of how many* — the shape of the standing
workaround this flag replaces, `| tail -2`, which reports **whether** anything is wrong
and never **which**.

When nothing is unverified the output is the census line alone.

### `--brief` — what a delegated re-pull is spawned with

Re-pulling an alarm is a read-edit-test-restore-diff cycle, and the cycle is where the
cost is. Measured 2026-08-20 by `/context` at the end of a long session: tool results
**190.9k tokens, 19% of the window**, the largest single category and roughly four times
what the exchanges themselves cost — and the bulk of it was nine pulls and re-pulls
inside a single item, not the census. So the cycle is delegated, one alarm to one agent,
and `--brief` is what that agent is spawned with.

A brief is **complete about its alarm and silent about the protocol.** It names the
design root as a path relative to the repository root, the test document and test title,
the assessed state, the `**Inject:**` sites, the test files the `design.md` Artifacts
manifest maps that document to together with the directories holding them, and the
`**Fire alarm:**` prose verbatim. The protocol — baseline first, inject, diff, re-run,
restore, prove the restore clean — belongs to the agent definition that runs it, which is
where an invariant belongs. A brief carrying it would repeat some 350 words per alarm
against a census whose entire purpose is to be small.

**The one thing a brief does restate is the contract, because it is the half that decides
whether delegating was worth anything: evidence, never a verdict.** What comes back is the
command, its output before the injection, the diff applied, the output after, and the diff
after restoring. Whether the alarm rang is read off that by someone who can weigh it. The
reason is measured rather than principled — three times in one item the naive verdict would
have been wrong: an injection at a correctly named site that did not ring because the rule
had two guards, an injection that rang across three packages while being *incapable* of
reaching the property it named, and an `**Inject:**` field naming a symbol the injection
only consulted.

**A brief names files and directories, never a command.** `minispec` knows document
structure; it does not know build systems, and a guessed command that fails to build
produces output a hurried reader scores as *rang* — which is precisely the failure
`SKILL.md` names, *an injection that breaks the build teaches nothing, because the test
never ran*. The protocol closes it from the other side: the baseline run comes first and
must be green, so a wrong command is caught before anything is injected.

**The filter selects; the output form does not second-guess it.** A brief is emitted for
every alarm the filters selected, including ones that cannot be pulled as written, and
where the material for a part is missing the brief **states the absence in place of that
part** rather than dropping the line. An `unanchored` alarm has no sites to edit and a
document with no Artifacts row has no test files to name; a missing *Tests:* line reads as
an oversight, while a stated absence reads as what it is. Suppressing those briefs would
also make their count disagree with the census, which is the one number a reader trusts.

`--brief` is an output form and `--unverified` is a filter, so they compose;
`query alarms --unverified --brief` is the ordinary call. Under `--json` the brief is a
field on each assessment rather than a separate output.

## minispec query fingerprint `<hash>...`

**Names the commit a fingerprint was proved against, and what has changed since.** Each argument
is an `@alarm-hash:` value as the census or a test design prints it; the record carrying it is
found in `design/test-*.md`, the only place a fingerprint lives, so no `<doc>#<n>` is needed (Bill,
2026-10-30: passing what the census printed saves the agent the lookup). A hash no record carries is
said to be unknown.

For each record, its sites are hashed at the commits that touched their files, newest first, until
one hashes to the record's fingerprint:

- **unchanged** — HEAD hashes to it: the proved code is the code committed now;
- **changed since** — the newest matching commit, then every newer commit that changed the sites'
  hash, each with its short hash, day and subject: what a re-pull has to account for;
- **not committed** — only the working tree hashes to it;
- **no commit matches** — the proof was taken against code never committed, or history was
  rewritten since.

**The walk is batched over the whole list** (Bill: a list should reduce the git queries for the
set): one `git log --name-only` over the union of every record's files, one `git cat-file --batch`
process streaming each needed copy, and each copy's declarations indexed once per blob, however
many records or commits share it. A site that resolves to nothing at a commit hashes to no match
there, and the walk continues past it. Under `--json`, one object per hash.

## minispec query decls `<file>...`

**Lists what an `**Inject:**` site in a file can name.** Each file is named the way a site names it
— relative to the project root, or absolute — and read from the working tree with the declaration
pass the alarm census uses for its extension, so the list is what the census would find there, `.html`
inline scripts included. Without it, the only way to learn that a name is missing was to anchor a site
on it and read `unresolvable`, or to write a probe against the reader (Bill, 2026-12-01; gap `O69`).

Each file is a heading naming the pass, then one line per declaration in line order: its line range
and the name as a site writes it — `Type.Method` for a method — with how many declarations answer to
that name when it is more than one, since a site naming it is refused as ambiguous. A file the pass
reads and finds nothing in says so. A file no pass reads, or that cannot be read, is reported under
its heading and the rest are still listed; the exit status is then 1. Under `--json`, one object per
file: its path, the pass, the declarations with name, start, end and count, and any error.

## minispec query next-id `<item|gap|req>`

The next free identifier for a class of permanent, never-reused number. Read-only and
**informational**: the verbs that mint an ID assign and write it in one act, so no
answer printed here is ever copied into a document. It exists for a human reading the
queue and for an agent orienting itself.

The class is required. It selects both what is counted and **which root the tool looks
under**, and those differ:

| class | counted across | scope |
|---|---|---|
| `item` | the pending file **and** the done file | repository root |
| `gap` | the Gaps section of `design/design.md` | design root |
| `req` | `design/requirements.md`, retired requirements included | design root |

**`item` reads both files, and reading either alone is wrong in a way that looks
right.** The pending file's maximum is too low right after several items complete; the
done file's is too low whenever the highest IDs are still live. Each in isolation
returns a plausible number that collides with an existing ID. The shapes it reads are
specified in the skill's `trajectory-format.md`, which owns them; nothing here restates
them, and the sentence that used to name one is why — it went on describing a done-entry
shape the format had already replaced.

In the done file only an entry's **header** is read, and within it only the leading
identifier slot. Entry bodies are prose that quotes other items freely, so a body scan
turns a citation into the maximum.

**`gap` reports every gap type, because gap numbering is per-type.** `S`, `R`, `D`,
`C`, `I`, `O`, `A` and `T` each run their own sequence, so a single number would have
to pick one arbitrarily or take an extra argument for a question the caller usually
wants answered in full. Types with no gaps report `1`.

**`req` counts retired requirements.** A retired `Rn` keeps its number forever so old
references still resolve, so skipping them would hand out a number that is already
taken — the precise failure the permanence rule exists to prevent.

**A class whose files are missing is reported as unanswerable, not as `1`.** A project
running no trajectory layer has no pending or done file, and "the next free item ID is
1" is a confident wrong answer rather than an absent one. When only one of the two
files exists, the answer is given and names the file it could not read, so the reader
can judge whether the number is trustworthy.

**The answer names its evidence.** Every response reports which files were read and how
many identifiers each contributed, because the number alone cannot be checked. A regex
that matches nothing and a genuinely empty queue both produce "next free ID is 1", and
those are a broken parser and a correct answer wearing the same face. Printing the
counts makes the difference visible without the reader having to know the format:

```
next free item ID: #11
read:
  PENDING.md       1
  DONE.md          9
```

The counted noun is deliberately absent: the same column carries items for the queue
files, gaps for `design.md` and requirements for `requirements.md`, so naming it would
be wrong for two classes out of three.

Output is markdown on stdout; `--json` gives the machine-readable form.

## minispec query links [file...]

Every markdown link in the named documents, resolved and classified against git: the
checker `carves/reference-discipline.md` was opened for. A public document that cites a
private working note hands a cloner a dangling link, and nothing warns that it was ever going
to.

**The reader is `internal/minispecsdom.Markdown`** ([links-schema.md](links-schema.md)); the
query adds resolution and git. A link inside a code group is an example and is never listed,
which is the whole reason the check waited for a DOM.

**With no file, the population is every markdown file git tracks under the repository root**
— the public documents, by the document-class decision of 2026-09-15 (Bill): a document is
public exactly when git tracks it, a staged file counting as tracked, and nothing is declared;
the mirror holds too — a file the index still holds but the disk does not, its deletion not yet
staged, is no longer a document.
The trajectory ledgers and ignored scratch are outside it by the same rule, and so is any
document under a `testdata/` directory — Go's own convention for a fixture, applied
mechanically (Bill, 2026-09-15): this repository's sample documents carry links that point at
nothing on purpose. With files, exactly those.

**Resolution is relative to the citing file's directory**, with the fragment removed first.
Each link is classified as exactly one of:

| class | meaning | severity |
|---|---|---|
| `tracked` | resolves to a path git's index holds | — |
| `untracked` | resolves, not ignored, not in the index | warning: usually just early — written this session, not yet committed |
| `ignored` | resolves, and `git check-ignore` matches it | error: can never resolve for a cloner |
| `missing` | nothing at the resolved path | error |
| `outside` | resolves above the repository root, or is an absolute path | error: a cloner has no such path |
| `external` | has a URL scheme | not checked; listed under `--all` |
| `local` | fragment only, into its own document | not checked; listed under `--all` |

The error-and-warning split is the 2026-08-04 decision: **error on ignored, warn on
untracked-but-not-ignored**. The first is certainly wrong; the second is the ordinary state of
a file written five minutes ago.

**The report names the citing file, its line, the link as written, and the class**, one line
per link that carries a decision; `--all` lists every link. **The closing count states every
class, zeros included**, so a clean run is evidence the check ran, not silence. A directory
target counts as resolving when it exists; it is `tracked` when git holds anything under it.

**Git only, through the command line** (Bill, 2026-08-04). Outside a git working tree the
query reports that it cannot classify rather than passing silently — a fossil-only project's
references go unchecked, and the tool says so. The verbs are `git ls-files --error-unmatch`
and `git check-ignore`, batched once per citing file.

**Exit status is 1 when any link is an error**, so the query can stand in for the `validate`
wiring (`carves/reference-discipline.md` Item 3) until that lands. Resolves at the repository
root; needs no design root. Markdown to stdout; `--json` honoured anywhere among the arguments.

## minispec query refs [--to `<path>`] [file...]

The inventory of references: every markdown link and every **pointer** — the tool's own
form, a code span holding `doc.md` or `doc.md#key`, which is how the ledgers name a part
(`` Part `carves/x.md#3` ``) and how a carve names a document without linking it. One line per
reference: the citing file, its line, the reference as written, its kind (`link` or
`pointer`) and the repository-relative path it resolves to, `—` when it does not.

**`query links` is the classifier; this is the inventory.** Links carries the cloner-facing
severities and the git classes; `refs` carries every kind of reference and passes no
judgment, which is why it is the query a move is specified against: `finished-carve`
rewrites exactly what `query refs --to <carve>` lists, so the verb is checkable against the
query before it runs.

**`--to <path>` inverts the question**: every reference in the population that resolves to
that path, which is what to ask before moving or deleting a document. With no file the
population is the union `finished-carve` uses — every tracked markdown file and every
document the trajectory layer sites; with files, exactly those.

**A pointer resolves like a link**, relative to the citing file's directory, except that a
pointer in a trajectory file resolves from the repository root, which is where the format
sites those files and how every `Part` pointer is written. A code span that does not end in
`.md` before its `#` is not a pointer: `#N` alone is a queue ID, `R5` a requirement.

## minispec query seq-refs `<seq-file>[#<step>]`...

Every reference to a sequence step **and every step beneath it**, so a step can be changed —
renumbered, moved, retired — knowing what cites it. One line per reference: the citing
`file:line`, its form (`code`, a `Seq:` field of a traceability comment, or `markdown`, a
citation in a document) and the reference as written, grouped under the step asked for.

**Matching is by segment, through the step grammar the sequence reader owns**
([seq-schema.md](seq-schema.md)). `seq-x.md#2.3` names `2.3`, `2.3.1`, `2.3.2a` and `2.3.2a.1`;
it never names `2.30`, and it never names `2.3a`, which is a step inserted after `2.3`, not one
beneath it — ask for `#2.3a` for that. A bare `seq-x.md` names every reference to the file,
fragment or none.

**"All" is a stated population, printed with the answer.** Code is every file git tracks that a
language table reads — not only the Artifacts manifest, since a test file outside it cites steps
too — read through the traceability harvest `validate` uses, its `Seq:` fields. A citation in a
harvested comment's text that its `Seq:` field does not hold is a comment the grammar read only in
part, like `CRC: a | b | Seq: …` with a second card after a bar, and it is named as not read;
markdown is every document `query refs` reads — every tracked markdown file and every document
the trajectory layer sites, the carves and their `done/` included — read for the bare token
`seq-<name>.md#<id>`, inside a fence as well as out, since that is how documents cite steps: in
a `**Refs:**` field, a Sequences list or prose, almost never in a link or a code span. The
report ends with what it read, every file it could not read and why, and a line naming the
other local branches and worktrees, which **it does not search**: a reference there is out of
its reach, and the line says so rather than letting the answer look complete.

**UI layouts are asked about the same way** (`carves/ui-layouts.md` Item 3): `ui-x.md#2` names
layout `2` and every element beneath it, `ui-x.md#2.4` one element and its children, through the
same grammar ([ui-schema.md](ui-schema.md)). Code is read through the harvest's `UI:` fields as
sequences are through `Seq:`, and markdown for the bare token `ui-<name>.md#<id>` and
`manifest-ui<name>.md#<id>`; a callout inside the layout file itself is a reference too, listed
with the form `callout`.

**`query refs` is a different question**: the inventory of links and `doc.md#key` pointers in
markdown. This query reads code as well, matches step IDs by segment, and reads bare citations.

## minispec query carves

The cross-document status view over every live carve: one line each, with how many of its
parts are open and how many have landed, and — with `--open` — the open parts themselves.
It replaces `grep -rn '^- \[ \]' carves/*.md`, the machine view the trajectory format
documents and the instrument this project used to count its own work.

**The reader is `internal/minispecsdom.Carve`, and the query adds only what a file system
and a terminal need.** What a part line is, how it is keyed, which interiors a checkbox may
carry, what an `OPEN` attribution must read — those rules are the reader's, stated in
[part-line.md](part-line.md) and [carve-schema.md](carve-schema.md), and every deviation it
reports names the rule and the shape the line must take. This tool never re-derives a rule;
it surfaces the reader's `Deviations()` and refuses on them where it writes.

**Carves are found by location, not by name.** Every `*.md` directly in `<repo root>/carves/`
and `<repo root>/.carves/` is read; `carves/done/` holds finished carves and is not read, since
the question this answers is what is still open. The siting is `trajectory-format.md`'s.
**When neither directory exists the query reports that it cannot answer** — an empty census
over no directory is a confident wrong one.

**Counts come from the status block and nowhere else.** A carve's body carries other
checkbox lists — open questions, breakdowns inside an elaboration — that track different
things. Measured 2026-08-16: `carves/trajectory-tool.md` held 16 checkbox lines inside its
status block and 9 outside, all answered open questions; a whole-document count was right
that day by luck. The reader bounds the block on heading *nodes*, so a status block or a part
line inside a fence is invisible by construction — a document *about* the format quotes one,
and a line-oriented scan counted it (ark's `carves/README.md`: 14 open reported where 13
existed).

**Subparts count, and indentation is not exclusion.** They nest one level under their parent
and the documented grep's `^- \[ \]` cannot see them at all; measured 2026-08-16 here, the
grep reported 9 open where 12 existed and the three it missed were all subparts.

**Open is `[ ]` and landed is `[x]`; a status-block line with no checkbox is `stateless`.** No
checkbox *means* something — a `SPLIT` parent, a `MOVED` part, a standing constraint — so the
line is counted and named, never dropped and never given a state the document declined to
state. It is reported as **existence and a reason**, with its line number, and is **listed
under `--open` rather than unconditionally**: a stateless line is legitimate, and printing
every one on every routine census is a warning about healthy documents. A stateless line that
carries a format deviation takes the other rule and lists always. **The word is `stateless`**
— it names the line, never the reader's action; the column beside it holds part states, and
`declined` in that column once reported two split parents as refused.

**What the reader could not read is counted on the carve's line and in the census, and listed
under `--open` — the opener's line and its marker.** Today that is every bracket group still
open at end of input: a fence or code span never closed takes the rest of its file with it,
and every part after it is gone from every count above with nothing else saying so. Measured
2026-09-05 on this repository's done file: 17 entries read where 58 existed, nothing reported.
The word is `unread`, the reader's own; it names what was not read, never a state of the part.

**Every non-conformance is listed by every read path, whatever the line's key or state, with
the shape it must take; and refused by every write path.** A count says a document needs
migrating; only the line says which one, and only the target says what to do. Never behind
`--open`: a defect behind a flag is hidden exactly when the part is landed, the case nobody
revisits. The checkbox still counts on a non-conforming line — the state is legible where the
address is not, and dropping the line would understate the open count to hide a different
defect.

**A document in a carve directory with no status block is reported as such, never dropped**,
because the tool cannot tell a carve missing its block from a file that was never a carve,
and those want opposite repairs.

**The census states every count, zeros included.** A zero is evidence the check ran.

**The query resolves at the repository root and needs no design root** — this repository has
two design roots and the queue above both. Markdown to stdout; `--json` honoured wherever it
appears among the arguments.

**The write adapters live beside the reader.** `SetMarker(path, key, verb, attribution)` and
`SetPartLanded(path, key, attribution)` read the file, apply the reader's `SetMarker` or
`Land`, and write the rendered bytes by temp-file-and-rename. The reader refuses over a line
carrying deviations, over an `OPEN` written onto a checked part, and over a landing of a
landed part; the adapter passes those refusals through unchanged and **leaves the file
byte-identical on any refusal**. A key no part carries is an error, never a silent no-op.
