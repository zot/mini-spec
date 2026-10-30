# Carve: alarm-perf — the census's cost in git, and old records upgraded to fingerprints

A fingerprinted alarm (`@alarm-hash:`) needs almost no git: the census reads HEAD's code once per
file and compares. An alarm pulled before fingerprints existed is dated instead, by one `git log
-L` per site on every census — 211 walks on ark, 19.9s serial, now run in parallel (`#120`) but
still most of what git costs. ark holds 222 such records. This carve takes git off the common path
for them, and lets them upgrade to fingerprints gradually and honestly.

**Provenance.** Gap `O51` (`#120`, 2026-10-30) found the cost; Bill asked for old alarms to upgrade
gradually, then for git to leave the performance equation. Moved here from the project's root
carve, which holds carves rather than parts.

## Status

- [x] ~~**Item 1 — a census cache, so an old record costs git only when its code changed.**~~ **LANDED (2026-10-30 — `#121`.)**
- [x] ~~**Item 2 — old records adopt fingerprints by commit order, and the census nudges.**~~ **LANDED (2026-10-30 — `#122`.)** Holds the former Item 3: a fingerprint names its commit.

## Decisions

**DECIDED (Bill, 2026-10-30): old records upgrade to fingerprints gradually, and git leaves the
census's common path.** Item 1 here, a self-validating cache, comes first; Item 2, adoption and
its nudges, after it. Rejected: recording the parent commit's hash at pull time — a history rewrite changes it (seven hashes on 2026-10-30), and it
helps neither the old records, which lack it, nor the new ones, which need no git.

**DECIDED (Bill, 2026-10-30): the fingerprint-to-commit lookup folds into Item 2.** Both need the
same history walk, built once and batched over the whole set; the lookup is a query over it. Once
every record carries a fingerprint, the census's unverified list is the to-pull list and no
alarm needs a hand-check — which is what Bill asked for ("can the tool just report which alarms
need pulling by itself?").

**DECIDED (Bill, 2026-10-30): an adopted fingerprint carries no mark.** Its one weakness against
one taken at a pull is an edit after the pull inside the recording commit, which it reads as
verified. A mark would change no verdict — equal is verified, unequal stale, either way — so it is
a field a reader must learn and cannot act on. Adoption already narrows the blind spot it
replaces (the day comparison misses that edit and every same-day change), the workflow guards it
by pulling after simplification, and it ends at the site's next change, when the stale alarm is
re-pulled and fingerprinted at a pull. Git keeps the fact anyway: the commit adding `@alarm-hash:`
without touching `**Pulled:**` is the adoption, and its message says so. Rejected: an `adopted`
marker, which would touch the parser, `testdoc-schema.md`, the census and `update pulled` to carry
a fact nothing reads.

**DECIDED (Bill, at the start of `#122`, 2026-10-30): the adopt verb lists the moved records, not
the census.** The census nudge is a count and the verb, costing no git; `update
adopt-fingerprints` runs the commit-order check once, adopts what it can, and names the rest for
a re-pull with the reason. After one run every remaining old record is a moved one, and every new
pull is fingerprinted. Rejected: the census naming them (a blame per test doc and an ancestry check
per record on every run, cached in new line kinds), and the census marking them stale.

**DECIDED (Bill, same): unnumbered records are reported, not numbered.** Every write addresses a
record by `**Alarm:**` number, and ark has 168 of 223 old records without one; the verb skips them,
says how many, and names `minispec update number-alarms` to run first. Numbering stays a deliberate
act.

## Item 1

**The cost:** a pulled record without a fingerprint is dated by `git log -L` on every census — 211
walks on ark, 19.9s serial, now parallel (`#120`) but still most of what git costs. Fingerprinted
records need almost none: `git show HEAD:file` and `ls-files` once per file.

**The cache (Bill's idea, refined):** in `.minispec/`, git-ignored and machine-local, a markdown
file with one line per site — the site, a hash of its extent in HEAD, and the last-change date
`git log -L` returned. **Keyed by the extent's hash, it validates itself:** unchanged code hashes
the same, so the cached date is the one git would return and no git runs; changed code misses and
git runs, which is exactly when it must, and the answer is cached. Nothing invalidates it, and a
deleted file costs one slow run. Code that changes and changes back reads its old date — the
fingerprint's own treatment of identical text, so the cache agrees with the model. Written once at
the end of a census run, never mid-run; `.gitignore` gains the file.

**The guard:** a census over an unchanged tree runs no `git log -L` at all on its second run, and
one whose site changed runs exactly one; verdicts identical to an uncached run either way.

**As built (`#121`):** the file is `.minispec/backup/census-cache.md` rather than one beside
`config.toml`: the backup directory is already the tool's machine-local directory, ignored by
the one line R165 requires and by fossil's ignore-glob, so no `.gitignore` line was needed. The backup
slot names its own files and never sweeps the directory. Measured 2026-10-30, output identical
to the installed binary's: this repository's census 4.1s cold, 1.3s warm; ark's 16.6s cold,
11.0s warm. **What ark's warm census still costs is the parse, not git:** `validate --timing`
puts the census at 11.5s with no history walks left, which is the HEAD declaration index's
`schema.Go` pass (`.carves/sdom-performance.md` Item 1).

## Item 2

**Adoption by commit order:** `minispec update adopt-fingerprints [doc...]` gives an old record a
`@alarm-hash:` from HEAD when the site's last change is in, or before, the commit that wrote the
record's `**Pulled:**` line (`git merge-base --is-ancestor`) — HEAD's code then is the code that
existed when the pull was recorded, the normal batch where code and record land together. A site
changed in a later commit, the same day or not, is stale and is never adopted. Day comparison is
not enough: several features committed in one day can each change one alarm's code (Bill,
2026-10-30). What remains invisible is an edit after the pull inside that same commit, which the
workflow guards by pulling after the simplification pass. An adopted fingerprint is not marked as
adopted (decided below).

**The nudges (Bill: "a nudge is good"):** the census, read-only as ever, prints one line when old
records remain — the count and the verb — and the verb names the old records whose code moved
after their recording commit, which only a re-pull can settle (decided at `#122`, above). Silent
at zero, and the count only shrinks, since every new pull is fingerprinted.

**The walk, batched (from the former Item 3).** One `git log --format=%H -- <files>` over the
union of the records' files, newest first, and each candidate commit's copies streamed through one
`git cat-file --batch`; every record's extents are hashed at each commit and the record stops at
its newest match. One or two git processes for the set, not one walk per record. Adoption asks it
whether a record's sites last changed in or before its recording commit; the census nudge asks it
which have moved since.

**The lookup:** `minispec query fingerprint <hash>...` — a list of fingerprints, each found by
itself in `design/test-*.md` (the `@alarm-hash:` field is the only place one lives), answered with
the newest commit whose sites hash to it and the commits since that touched any site; a hash
matching no commit says so (proved against code never committed, or history rewritten). No
`file#n`: the agent passes what the census printed. `--json` like the other queries.

**As built (`#122`):** `update adopt-fingerprints`, the census nudge, and `query fingerprint`. The
last-change walk reuses the census's pool with the commit hash added to each result; the batched
walk is `git log --relative --name-only` plus one `git cat-file --batch` process reading
`<commit>:./<file>`, with indexes keyed by blob. A record whose entry deviates is reported, not
written, after one doubled field in ark stopped a trial run halfway. **Measured 2026-10-30, on
clones:** this repository's 239 old records in 2.5s — 228 adopted and **9 moved**, every one a
change in a later commit on the pull's own day or the commit order showed, which the day comparison
has been reading as verified (test-Gaps #3 and #5, pulled at `#101`, with `Gaps.Add` changed at
`#103` the same day); a second run adopted nothing. ark's in 8.3s — 39 adopted, 14 moved, 2 that
cannot resolve (one is the generic function of gap `O46`), and 153 unnumbered, which wait on
`update number-alarms`. `query fingerprint` answered three hashes in 0.19s.

### History of the former Item 3

**Bill (2026-10-30): "fingerprint → git hash support in the minispec tool so the agent doesn't
need to manage it by hand. Like fingerprint query support."** A fingerprint says *whether* a
site's code is the code proved, never *which commit* that was, so an agent working a stale or
moved alarm finds the commit by hand: `git log` over the site, reading diffs, matching days. The
tool already hashes extents (`HeadHash`, `DiskHash`); hashing them at an older commit is the
same walk over `git show <rev>:file`.

**The reading taken (to confirm with Bill):** `minispec query fingerprint <test-doc>#<n>` prints
the record's fingerprint, what HEAD and the working tree hash to now, and **the newest commit
whose sites hash to the recorded fingerprint** — the commit the proof was taken against —
with the commits since then that touched any site. A record with no fingerprint gets the commit
that wrote its `**Pulled:**` line instead, which is Item 2's adoption question asked for one
record; so the two parts share the walk, and this one may be built first as Item 2's instrument.
A bare fingerprint argument (`query fingerprint 9b4bf90594d8c3ee --sites …`) is the other shape
and is not assumed.

The walk is bounded by the sites' own history (`git log --format=%H -- <files>`), newest first,
stopping at the first match; a fingerprint matching no commit says so — the proof was taken
against code never committed, or history was rewritten. `--json` like the other queries.

**Bill, later the same day:** "Can the tool take a list of fingerprint hashes, find them in the
files, and return the git hashes for them? A list of fingerprints should reduce the number of
required git queries for the set and leaving out file#n should reduce thinking and tokens for the
agent. We might be able to reduce it further: can the tool just report which alarms need pulling
by itself?" Records live only in `design/test-*.md` (the `@alarm-hash:` field), so a hash alone
finds its record. Counted 2026-10-30: this repository 293 pulled records, 54 fingerprinted; ark
223, none.
