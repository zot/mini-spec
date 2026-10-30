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

- [ ] **Item 1 — a census cache, so an old record costs git only when its code changed.** **OPEN (not queued.)**
- [ ] **Item 2 — old records adopt fingerprints by commit order, and the census nudges.** **OPEN (not queued.)**

## Decisions

**DECIDED (Bill, 2026-10-30): old records upgrade to fingerprints gradually, and git leaves the
census's common path.** Item 1 here, a self-validating cache, comes first; Item 2, adoption and
its nudges, after it. Rejected: recording the parent commit's hash at pull time — a history rewrite changes it (seven hashes on 2026-10-30), and it
helps neither the old records, which lack it, nor the new ones, which need no git.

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

## Item 2

**Adoption by commit order:** `minispec update adopt-fingerprints [doc...]` gives an old record a
`@alarm-hash:` from HEAD when the site's last change is in, or before, the commit that wrote the
record's `**Pulled:**` line (`git merge-base --is-ancestor`) — HEAD's code then is the code that
existed when the pull was recorded, the normal batch where code and record land together. A site
changed in a later commit, the same day or not, is stale and is never adopted. Day comparison is
not enough: several features committed in one day can each change one alarm's code (Bill,
2026-10-30). What remains invisible is an edit after the pull inside that same commit, which the
workflow guards by pulling after the simplification pass. `@undecided:` (resolution: when the part
is opened) — whether an adopted fingerprint is marked as adopted, so a reader can tell it from one
taken at a pull.

**The nudges (Bill: "a nudge is good"):** the census, read-only as ever, prints one line when old
records can adopt — the count and the verb — and names the old records whose code moved after
their recording commit, which only a re-pull can settle. Both are silent at zero, and the second
list only shrinks, since every new pull is fingerprinted.

