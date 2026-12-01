# Sequence: Fire alarm freshness — assessing a recorded proof

**Requirements:** R178-185, R187, R199, R200, R202-204, R303, R305, R307-309, R576, R583, R594, R670-674

Three diagrams: assessing one alarm, the two surfaces that consume the assessment, and
minting the brief a delegated re-pull is spawned with.

## 1. Assessing one alarm

```
1. Assess an alarm against git
1.1. Parse the test document's alarm blocks: Inject sites, Pulled date, `@alarm-hash:` fingerprint, prose
1.2. No Inject sites — unanchored; stop, since nothing can be checked
1.3. No Pulled date — resolve each site first, at the cheap half of the cost; a site naming nothing or two things is unresolvable; otherwise unrecorded, and say only that no verification is recorded
1.4. Ask Git whether this is a working tree; if not, unchecked; stop
1.5. For each site, ask Git when that function last changed
1.5.1. Read the file as committed at HEAD and index its declarations — one parse, once per file per run   // R308, R576
1.5.2. Look the declaration up in that index: declaring line through the line its groups close on
1.5.3. Two declarations answer to the name — ambiguous; report it as unresolvable with the count
1.5.4. git log -L start,end over that range; the first format line is the answer
1.5.5. Before 1.5.4, the census cache: a line whose hash matches the extent in HEAD answers with its day and no git runs; after a successful 1.5.4, the site's line is replaced   // R595
1.6. A site no declaration answers — unresolvable; name the site and what was tried: the language's declaration pass and the file, or the `git log -L` that failed; stop   // R672
1.7. Any change dated strictly after the pull date — stale; name the site and the date
1.8. Otherwise verified
1.9. A record carrying `@alarm-hash:` is decided before 1.5, by its fingerprint: Git hashes the sites' extents in HEAD's copy through the per-file index; equal is verified with no history walk; unequal, with the working tree still hashing to the record, is unchecked because the proved code is not committed yet; otherwise stale with the latest day git dates any site; sites that cannot be hashed fall through to 1.5   // R583
1.10. Before step 1.1's first alarm is assessed, the history walks of every pulled record without a fingerprint are started together on a worker pool, skipping sites the census cache answers (1.5.5), and cached; step 1.5.4 then reads the cache, and nothing else runs concurrently   // R594
1.11. After the last alarm is assessed, the census cache is written once, atomically, if a line changed   // R596
1.12. Before step 1.3 or 1.5.1 asks anything of a site, its file's extension picks the declaration pass; an extension no pass reads is unreadable — name the extension and stop, since the tool had no way to look; an `.html` page is read through its inline scripts   // R670, R671, R673
```

**Step 1.2 needs no git at all, and step 1.3 needs only the cheap half (R309).** The
history walk stays proportional to the *verified* population: a project adopting the
convention has many unrecorded alarms and few pulled ones. But a prescription's anchor is
resolved — a lookup in HEAD's declaration index, built by one parse per file (R576) — because the site nobody has run is
the one most likely to have rotted, and until 2026-09-06 it was the only shape never
looked at. Without git, or with no history yet, the reading stays `unrecorded`.

**Step 1.5 asks about the function, not the file (R180).** The file-level question
marks every alarm in a busy file stale and so discriminates nothing. Measured before
this existed: file granularity called 8 of 13 alarms stale, function granularity called
3, and hand-checking those left 1.

**Steps 1.5.1–1.5.4 compute the range before asking git (R303, R305, R308).** Handing git a
pattern asked it to find the symbol as well as bound it, and git bounds a declaration at the
line before the next one: the successor's doc comment and the trailing blank line were in
every range, so a comment edit or an append staled the neighbour. The range is computed over
HEAD's bytes because that is the coordinate system `-L <start>,<end>` walks. Step 1.5.3 is
counted before the extent is trusted, because the extent cannot report it (R307).

**Step 1.6 reports rather than skipping (R182).** A declaration pass that read the file
and found no declaration by that name is the anchor rotting — the precise failure the
field exists to prevent. Skipping it would make the tool silent about its own mechanism
breaking. **The report says what was tried (R672)**, because until 2026-12-01 it said *git
cannot resolve* of every site, and git was never asked: ark's four TypeScript sites read
that way while `git log -L :name:file` resolved each one, and the real cause — a Go-only
parse — was invisible from the message.

**Step 1.12 keeps "could not look" apart from "looked and found nothing" (R671),** the
same distinction step 1.4 draws for a tree with no git. A site in a language with no
declaration pass is `unreadable` and names its extension; reading it as unresolvable
would send someone to repair an anchor that is fine.

**Step 1.7's boundary is exclusive, and measurement is why (R181).** It was inclusive
first, on the argument that over-reporting is safe. But the normal workflow commits the
fix, the test and the pull together, so a freshly recorded alarm always shares a date
with the code it proves — the inclusive rule marked two of ark's three verified alarms
stale the day they were written. A check that fires on arrival is ignored, which costs
more than the blind spot exclusivity leaves.

**Step 1.4 is why there is a state rather than a boolean.** A tree with no git cannot
answer, and the answer to "could not look" must never be the same as "looked and found
nothing" — the failure mode this whole feature is a response to.

## 2. The two surfaces

```
2. Report the assessments
2.1. validate: report only the stale alarms, naming the site and the date that voided each
2.2. validate: report unresolvable sites alongside them, being anchors that no longer resolve
2.3. validate: say nothing about unrecorded, unanchored or unreadable alarms
2.4. query alarms: list every alarm with its state, grouped by document
2.5. query alarms: close with the census of the four counts
2.6. query alarms --unverified: drop the verified entries from the list, and from the list only
2.7. query alarms --brief: replace each surviving entry's line with its brief — diagram 3
2.8. query alarms: while old records remain — pulled, anchored, no fingerprint — print one line counting them and naming update adopt-fingerprints; no git   // R602
```

**Step 2.3 is the load-bearing omission.** Stale is closable and should normally read
zero, so a non-zero reading is a specific worklist. Unrecorded and unanchored are
neither: a project adopting the convention carries many, the counts fall slowly, and a
line reporting a non-zero number every run for months is the recurring nag this project
distinguishes from a gripe you can discharge. They are worth knowing on demand, which
is what step 2.4 is for.

**Steps 2.6 and 2.7 are applied before the output form is chosen**, not after. Choosing
text or JSON first and filtering the text branch renders everything under `--json` while
every markdown test stays green — the silent ignore `query gaps` already met one level in,
and the reason its selection sits where this one does (R199, R204).

**Step 2.6 narrows the list and never the census.** The closing count is computed over the
whole population either way. A filtered count answers *how many are wrong* and silently
drops *out of how many*, which is the standing `| tail -2` workaround wearing the whole
question's clothes; keeping it whole means `--unverified` loses nothing at all.

## 3. Minting one brief

```
3. Mint the brief a delegated re-pull is spawned with
3.1. Express the design root as a path relative to the repository root
3.2. Look the alarm's document up in design.md's Artifacts manifest; take its test files
3.3. Reduce those files to the distinct directories holding them, in first-seen order
3.4. Head the brief with the document, the test title and the assessed state
3.5. Name the sites to edit, or say there are none and that nothing can be injected
3.6. Name the test files and their directories, or say the manifest maps the document to none
3.7. Quote the **Fire alarm:** prose verbatim
3.8. Close with the evidence contract, and with no protocol
```

**Step 3.1 is not cosmetic.** A delegated puller runs in its own git worktree, where the
absolute path of this checkout resolves to nothing. Naming the design root relative to the
repository root is the one form that is true in every checkout of this repository (R200).

**Steps 3.5 and 3.6 state an absence rather than dropping a line (R203).** A missing
*Sites:* line reads as an oversight in the generator; a line saying the alarm is
`unanchored` reads as what it is, and tells the reader the next move is to write the
anchor rather than to spawn anyone. It also keeps the number of briefs equal to the number
of selected alarms, so the two can be compared.

**Step 3.7 quotes rather than summarises.** The prose is the injection, and a paraphrase of
an injection is a different injection. The parser already folds an alarm's continuation
lines into one body for exactly this reason (R178), so what is quoted here is the whole of
what the document said.

**Step 3.8 is the boundary, and it is where the value is.** The protocol belongs to the
agent definition that runs it — invariant, so minting it per alarm would be repetition
rather than information. The contract does not: *evidence, never a verdict* is the single
sentence that decides whether the delegation is worth doing, since a puller that returns a
verdict has pre-empted the judgment the delegation exists to keep (R202).

## 4. Adopting old records

```
4. update adopt-fingerprints [file...]   // R597, R598, R599
4.1. Read every named test design (all by default); keep the old records: pulled, anchored, no fingerprint
4.2. Set aside the unnumbered ones, counted, naming update number-alarms
4.3. Per document with an old record, one git blame of the working-tree copy; each record's recording commit is its Pulled line's; none yet — not committed
4.4. Walk every remaining site's last change on the pool — the newest commit over its extent in HEAD, hash and day; a site that cannot resolve names its reason
4.5. Adopt a record when each site's commit is the recording commit or an ancestor of it, and its day is not after the pull's; otherwise moved, naming the site, commit and day
4.6. Per document, write HEAD's fingerprint above every adopted record in one window; nothing else
4.7. Report per document what was adopted, then moved, not committed, cannot resolve, unnumbered
```

**Step 4.5 checks the day as well as the order** because a pull recorded on disk can be committed
after a later change to its code: order alone would call that change older than the record.

## 5. Looking up fingerprints

```
5. query fingerprint <hash>...   // R600, R601
5.1. Read every test design; find the record carrying each hash; a hash none carries is unknown
5.2. One git log --name-only over the union of the found records' files: commits newest first, each with the files it touched
5.3. Start one git cat-file --batch process; each copy is asked for once and its declarations indexed once per blob
5.4. Per record: HEAD's hash equal — unchanged; else walk the commits that touched its files, hashing its sites at each, to the newest match; the newer commits whose hash differs from the one below are what changed it
5.5. No commit matches: the working tree hashing to it — not committed; otherwise no commit matches
5.6. Report one answer per hash, in the order given; --json one object per hash
```

## 6. Listing a file's declarations

```
6. query decls <file>...   // R674
6.1. Per file, in the order given: the declaration pass for its extension (1.12); none reads it — report it unreadable, go on
6.2. Read the working-tree copy, resolved against the project root as a site's file is
6.3. Index its declarations once (1.5.1), a page's block by block
6.4. Each declaration under the name a site writes — Type.Method when it has a receiver — counted by the lookup a site gets (1.5.2)
6.5. Report in line order, a count beside a name more than one answers to; exit 1 if any file failed; --json one object per file
```
