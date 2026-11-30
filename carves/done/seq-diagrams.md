# Carve: sequence diagrams onto sdom

The sub-carve for [sdom.md](../sdom.md) Item 4.4: the sequence diagrams (`design/seq-*.md`) are read
by `parser.ParseSeqDoc`, a 156-line line scanner with one regex, `seqItemRe`, that takes each
line's leading dotted number as a step ID and ignores everything else in the file. It reads every
line alike — fenced diagram, prose step list or paragraph — and nothing reads the file back as a
document. Every other converted kind now parses once into `minispecsdom` and round-trips byte for
byte.

**Provenance.** Reached 2026-11-29 as the sdom carve's next open part, after 4.3 finished
([crc-cards.md](crc-cards.md)). Measured that day:

- **Callers.** Two, both in `internal/validate/validate.go`: the fragment check behind every
  `Seq: seq-x.md#n.m` comment, and `validateSeqNumbering` (contiguity gaps and duplicate IDs). No
  other reader, and **nothing writes a sequence file** today. The one writer this carve adds is
  Item 4's renumber, decided the same day.
- **The fragment check parses per reference.** It calls `ParseSeqDoc` once for every fragment
  ref, so a file cited forty times is read forty times. Code carries 362 such refs here and 448 in
  ark.
- **Corpus.** 25 sequence files here (19 numbered, 41 `# ` headings, 7 files with more than one)
  and 83 in ark (44 numbered, one heading each).
- **Where steps sit.** The old regex matches 446 lines here and 1070 in ark. 193 of this
  repository's sit **outside any fence**, in 11 files, and so do 91 of ark's in 8: a prose step
  list — `1.` at column 0, `1.1.` indented beneath — is a deliberate second way of writing a
  sequence, as intentional as the fenced diagram. A reader that, like the CRC reader, skips code
  groups would lose every fenced step; one that reads only fences would lose these. Both are
  steps.

**Two reports ark's `validate` gives today**, both found while measuring, neither fixed here:

- `seq duplicate IDs: seq-add.md → 2.5`. Line 133 is prose wrapped so that it begins
  `2.5 and logs an error`, and the step 2.5 below it is then a duplicate. The skill already says to
  avoid prose that starts with dotted numbers, and markdown cannot tell this line from a real
  column-0 step (`1.1.` is no more a list marker than `2.5` is), so **the report is correct** and
  the repair is ark's: rewrap the sentence. The new reader keeps the rule.
- `missing seq anchors: watcher.go → seq-reconcile.md#2.3.2a`. The step exists, at line 39; the
  grammar has no lettered step, so the anchor can never resolve. Ark wrote the letter to insert a
  step between 2.3.2 and 2.3.3 without renumbering, which append-only numbering otherwise has no
  room for. One instance across both repositories. The code bears the letter out: `server.go` calls
  `applyReconcileScan` and then `watchWalkedDirs` side by side in one branch, so the step is a
  sibling inserted between two, not a child — `2.3.2.1` was free, but would have said it happens
  inside `applyReconcileScan`. Decided below: the format grows an insertion suffix.

## Status

- [x] ~~**Item 1 — a `minispecsdom` sequence reader: one parse, the steps as a view.**~~ **LANDED (2026-11-29 — `#132`.)**
- [x] ~~**Item 2 — `validate` moves onto it, one parse per file.**~~ **LANDED (2026-11-29 — `#133`.)**
- [x] ~~**Item 3 — the tool finds every reference to a step and the steps beneath it.**~~ **LANDED (2026-11-30 — `#134`.)**
- [x] ~~**Item 4 — `renumber`: the tool splices new step numbers in from a map, and moves every reference with them.**~~ **LANDED (2026-11-30 — `#135`.)**

## Decisions

**Ordering (Daneel, 2026-11-29), not yet Bill's.** Reader, then its one consumer: Item 2 needs
Item 1, and the parity measurement in Item 2 is only meaningful once the reader exists. Item 3
needs only the step grammar, which Item 1 gives its one home; it is placed last because it adds
a capability where the other two convert one.

**DECIDED (Bill, 2026-11-29): the tool must be able to find all references to a step and its
subtree** — "it's critical that the tool be able to find all references to `2.3.*`". Raised while
weighing renumbering against insertion letters: renumbering is safe only where every reference is
rewritten, and a reference missed keeps resolving, to a different step, with `validate` green. The
requirement holds whichever way steps are inserted, since nobody can safely change a step without
first asking what cites it, and today the only answer is a `grep` that matches neither by segment
nor says where it did not look. The insertion-letter decision above stands.

**DECIDED (Bill, 2026-11-29): a renumber verb, and the tool does the splicing** (Item 4).
Renumbering to open gaps first, then redrawing the diagram to fill them as an ordinary edit, lets
an agent clean up a diagram when that is safe for the user. First drafted the same day as an old
copy and a relabeled new one written by the agent, then replaced on Bill's word: "the tool could
actually manage the rename itself, given the sequence diagram and a rename map on the command
line." The agent never rewrites the file, so no content change can ride in under a renumber, and
the relabel-only check the copy form needed falls away.

**DECIDED (Bill, 2026-11-29): a widened or narrowed line is the agent's or the user's to judge.**
`9` becoming `10` adds a column to that line, which can break ASCII art, and the reader does not
model art — so the tool never reflows. It reports every line its splice changed in width, and
whether the line sits in a fenced diagram, so the judgment is made over an exact list rather than
by noticing breakage later. *Refined (Bill, the same day):* a width change can be absorbed in the
ID's own padding — "if there are leading or following spaces, an extra digit can replace a space and
likewise, losing a digit can replace it with a following space." That trade is local to the ID's
bytes and needs no model of the art.

*Edges proposed (Daneel, 2026-11-29), accepted (Bill, 2026-11-30):* a following space is taken only when at
least two follow, since the grammar needs whitespace after an ID (`2.3.9 text` would become
`2.3.10text`); it is preferred, keeping both the number's start and the text's column. A leading
space is taken only inside a fence, where indentation is drawing; outside one, in a prose step
list, indentation decides markdown's nesting and is left alone. A narrowed ID is padded with one
space after it, always. Letters remain
the cheap way to insert; the renumber is the cleanup, and can turn letters back into numbers.

**DECIDED (Bill, 2026-11-30): the branch check counts only what a branch added.** The carve first
said the verb refuses when another branch or worktree cites a moving step at all. Measured that
day, that fires on nearly every branch: a branch forked from main carries main's references
unchanged — `new-sdom` 478, `before-sdom` 133, ark's `checkpoint-before-gemini` 45 — and merging it
takes main's rewritten lines anyway. The danger is a reference the branch **added or changed since
its merge base** with the current branch, which comes back meaning another step; only `old-sdom`
has any (301 added lines citing a step). So the verb refuses on references to a moving step in
the lines a branch added since that merge base, and in a worktree's uncommitted changes, and names
each one.

**DECIDED (Bill, 2026-11-30): history is `DONE.md` and every carve `done/` folder.** References
there keep the ID they had and are listed as kept; every other owned document and all code move
with the steps. A live carve is current intent, landed parts included.

**DECIDED (Bill, 2026-11-30): no backup copy.** Proposed by Daneel the same day. Item 4 first said the file goes to
`.minispec/backup/` before the write. `specs/backup.md` scopes the backup slot to the trajectory
verbs' own transitions and says the `update` verbs do not retrofit onto it, so the verb does
without: every file is rendered and read back before the first write, each write is a temp file
and a rename, the sequence file goes first so an interrupted run shows in it, and `--dry-run`
shows the plan. A crash between two renames is recovered from git for tracked files.

**Found while building Item 4 (2026-11-30): `OtherBranches` lost the first branch.** It trimmed
git's whole output, taking the two spaces that mark the first line as another branch, so every
`query seq-refs` report since `#134` omitted this repository's `before-sdom`. The renumber's branch
test found it; fixed and given an alarm of its own in the same item.

**DECIDED (Bill, 2026-11-29): one letter per segment.** A step that would need a second —
between two lettered steps, or past `z` — is a `validate` error naming the two ways out: make it a
child, or renumber (Item 4).

**DECIDED (Bill, 2026-11-29): steps can be inserted with a letter.** "Inserting numbers looks
like it would be useful to avoid making children where it doesn't make sense." A step that belongs
between two siblings takes the earlier one's number with a letter (`2.3.2a`), so neither the
existing steps nor the code pinned to them is renumbered, and the step is not forced under a parent
it does not belong to. Weighed against the alternatives on ark's one case: `2.3.2.1` misstates the
parentage, an appended `2.3.6` puts the numbers out of line order, and renumbering `2.3.3` onward
orphans five code refs.

**DECIDED (Bill, 2026-11-29): the letter belongs to a segment, not to the last one.** First
proposed as "on the last segment only", which contradicted letting a lettered step have children;
Bill asked why an agent could not write `2.3a.2`, and it can. So:

- **Every segment is a number, optionally followed by one lowercase letter**, marking where an
  insertion was made: `2.3.2a`, `2.3a` with its children `2.3a.1` and `2.3a.2`, and `2a`, a whole
  diagram inserted between the second and third.
- **Order is segment by segment**, each segment its number then its letter, no letter first:
  `2.3` < `2.3a` < `2.3b` < `2.4`, with `2.3a.1` beneath `2.3a`.
- **Contiguity is per parent, as today, letters included**: under any parent the numbers run
  `1, 2, 3` without a gap, and the letters after a number run `a, b, c` without one, so `2.3b`
  with no `2.3a` is reported. A number never needs a letter after it.
- **A duplicate is a duplicate**, lettered or not.
- **A lettered run may stand without its bare number** (Bill, the same day): `4.1a` counts as
  `4.1` being present. Measured while writing Item 1's spec: ark's `seq-luhmann-supervisor.md`
  already writes alternative branches this way — `3.4a` to `3.4c`, `4.1a` to `4.1e`, the lettered
  `4.1c` and `4.1e` with children of their own — 16 steps with no plain `3.4` or `4.1`, all
  invisible to the old reader and cited by nothing yet. So letters mark alternatives as well as
  insertions, and that file passes as written. The same census found no line the widened grammar
  reads that a doubled-letter reading would not: no `1st.` or `2nd.` at a line's start in either
  repository.

## Item 1

`minispecsdom.ParseSeq` (or the name that fits its siblings): the file as one document, its steps
a lazy view — each step's ID, its line, and whether it sits in a fenced diagram or a prose list —
read by the old grammar, fenced and unfenced lines alike, so that duplicates and contiguity come
out as they do today — with the one widening decided above, the insertion letter, which the
reader's grammar, the ordering and the contiguity check all learn, and which the skill's
"Numbered Sequence Anchors" section documents in the same change (with the Cursor rules
regenerated), so the tool and the skill never disagree on what a step ID is. Held to the package's discipline: parse then render
reproduces every file byte for byte, over the real corpus (this repository's 25 and ark's 83) as
well as fixtures; whatever the reader cannot place is reported as unread, never dropped. If a
second view is earned — the diagrams under each `# ` heading, say — the order-free alarm the
sdom Decisions require comes with it; with one view there is no order to vary. Nothing calls it
yet.

## Item 2

`validate`'s fragment check and its numbering check read sequence files through Item 1, and each
file is parsed **once per run** however many references cite it. `parser.ParseSeqDoc` becomes a
file-path wrapper over it, as the other converted kinds' parsers did; whether the wrappers retire
is [sdom.md](../sdom.md) Item 7's question. Measured before and after on both repositories: the
missing-anchor list, the numbering gaps and the duplicate IDs must be identical — ark's two
report on `seq-add.md` included, which the reader keeps — except for the one difference decided:
the missing-anchor report for `seq-reconcile.md#2.3.2a` is gone, ark's 17 lettered steps (that one
and the supervisor's 16) are read, and no report is added.

## Item 3

A query — `query seq-refs seq-reconcile.md#2.3`, or the name that fits the `query` family — that
lists every reference to that step and every step beneath it, each with its `file:line` and the
form it was written in. **Matching is by segment**, through the one step grammar Item 1 owns:
`2.3` names `2.3`, `2.3.1`, `2.3.2a` and `2.3.2a.1`, never `2.30`; a bare `seq-x.md` names the
whole file.

**"All" is a stated population, reported with the answer.** Every code file the traceability
harvest reads, through its `Seq:` fields; and every markdown file the tool reads — `specs/`,
`design/`, the carves, the trajectory files — through the bare token `seq-<name>.md#<id>`, which is
how markdown cites steps: measured 2026-11-29, almost every one sits in a `**Refs:**` field, a
Sequences list or prose, and almost none in a code span or a link, so the pointer and link readers
alone would miss them. Inside a fence as well as out: a diagram may cite another file's step. What
the query cannot read it names, as the harvest names a file with no language: an unreadable file,
an unconfigured extension. **Other branches and worktrees are out of its reach, and the report says
so in a line**, never by silence — that is where a renumbering would go wrong without a trace.

Measured as the other parts are: on both repositories, the query's answer for a handful of steps
checked against a census taken independently over the same files, and a fire alarm that drops a
population — the markdown half, say — and watches the census disagree. If a `renumber` verb is
ever wanted, this query is what it stands on; it is not part of this carve.

## Item 4

`update renumber seq-x.md 2.3.3=2.3.4,2.3.4=2.3.5` (or the shape that fits `update`), with
`--open 2.3.3` as the shorthand for the common case — shift `2.3.3` and every later sibling up by
one, opening a gap there. The tool splices the new numbers into the spans Item 1's reader recorded
for each step ID and changes no other byte.

- **The map names subtree roots.** `2.3.3=2.3.4` carries `2.3.3.1` with it; descendants are never
  listed. Turning a letter back into a number is a map entry like any other (`2.3.2a=2.3.3`, beside
  the shift that makes room).
- **The map is applied at once, not entry by entry**, since a shift is a chain. Checked before
  anything is touched: every source exists, no two sources reach one target, and no target meets a
  step that is not moving; the result reads cleanly through Item 1's grammar, gaps allowed, since
  opening them is the point.
- **Every reference moves with it.** Item 3's query finds every reference to the file's steps
  across its stated population, and each is rewritten through the map; a reference to a step the
  file does not have is reported, not guessed at.
- **All or nothing.** The references and the file are rendered and read back before any is
  written, through `parser.EditFiles`, and the file goes to `.minispec/backup/` first, so a crash
  between writes is recoverable. No write order is safe alone: during a shift a reference
  rewritten to `2.3.4` would resolve, silently, to the old `2.3.4`.
- **Widths are absorbed where the padding allows, and reported where it does not.** A widened ID
  takes a space from its own padding and a narrowed one gives a space back, by the rules above, so
  the line keeps its width; nothing else is moved. Every line the tool could not absorb is listed
  with its old and new text and whether it sits in a fenced diagram, for the agent or the user to
  judge, and so is any line pushed past the skill's 150-character limit. Absorbed lines are listed
  too, apart, because their number now sits a column off its neighbors'. `--dry-run` prints the whole plan — the map as applied, the
  references, both width lists — and writes nothing, so the judgment can come first.
- **"Safe for the user" is the tool's call.** Item 3 cannot see other branches or worktrees, which
  is exactly where a renumber goes wrong without a trace: a branch made before it merges a
  reference to a step that now means something else. So the verb reads every other local branch's
  lines added since its merge base with the current branch, and every other worktree's uncommitted
  changes, and refuses when any cites a step it is moving, naming them (decided above). An agent
  never has to judge that for itself.
- **History is not rewritten.** `DONE.md` and every carve `done/` folder keep the ID they had,
  and the references kept are listed; commit messages are never touched. They record what it
  meant then.

Measured as the others are: a renumber of a real diagram's copy in both repositories, with the
references counted before and after by Item 3 and by an independent census, and fire alarms for the
map check (two sources onto one target), the subtree rule, the branch refusal, the width report and
the all-or-nothing write.
