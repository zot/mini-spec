# Test Design: Git
**Source:** crc-Git.md

The one component here that cannot be faked, because faking it would test the fake.
Every case builds a **real repository** in a temporary directory with `git init` and
asks the real `git` binary — cheap enough to run always, and skipped with a clear
message when `git` is not on `PATH` rather than silently passing.

These are the tests that keep watch on a dependency this tool does not control. `git
check-ignore` answering wrongly would be invisible everywhere else, because every other
component is tested against a fake that assumes this one is right.

## Test: a fresh repository reports as a working tree
**Purpose:** the baseline the whole consistency check rests on
**Input:** `git init` in a temporary directory
**Expected:** `IsRepo()` is true
**Refs:** crc-Git.md, seq-bootstrap.md#1.7 — R167

## Test: a bare directory does not report as a working tree
**Purpose:** validates that absence is an answer rather than an error — a project with
no version control is a supported shape
**Input:** a temporary directory with no `.git`
**Expected:** `IsRepo()` is false and no error is raised
**Refs:** crc-Git.md — R151, R168

## Test: a subdirectory of a repository still reports as a working tree
**Purpose:** the tool runs from wherever the user is, not from the root
**Input:** `git init` at `root`, query from `root/a/b`
**Expected:** `IsRepo()` is true
**Refs:** crc-Git.md — R167

## Test: ignore state is reported per path in one invocation
**Purpose:** validates the batching that makes checking on every run affordable
**Input:** a repository whose `.gitignore` lists two of four queried paths
**Expected:** exactly those two report ignored, in correspondence with the paths asked
about — not merely the right *count*
**Refs:** seq-bootstrap.md#1.9 — R148

## Test: a path ignored by a nested `.gitignore` is reported ignored
**Purpose:** the reason to ask git rather than parse `.gitignore` ourselves — ignore
rules compose in ways a naive reader gets wrong
**Input:** `root/.gitignore` empty, `root/sub/.gitignore` ignoring `x.md`; query
`root/sub/x.md`
**Expected:** reported ignored
**Refs:** crc-Git.md — R167

## Test: a negated pattern is reported not ignored
**Purpose:** the sentry case — `!` reverses an earlier rule, and a hand-rolled matcher
is exactly where that is missed
**Input:** `.gitignore` containing `*.md` then `!KEEP.md`; query both `x.md` and
`KEEP.md`
**Expected:** `x.md` ignored, `KEEP.md` not
**Refs:** crc-Git.md — R167

## Test: a tracked file reports as tracked, an untracked one does not
**Purpose:** the fact behind the `.minispec/config.toml` preference
**Input:** a repository with one added file and one untracked file
**Expected:** `IsTracked` distinguishes them
**Refs:** crc-Git.md — R164

## Test: a non-git tree reports ignore state as unavailable
**Purpose:** validates that the narrowing is stated rather than passed silently — the
failure mode this project is most alert to, where a check that could not look still
returns a clean answer
**Input:** a temporary directory with no repository; ask for ignore state
**Expected:** `Unavailable()` is true and no path is reported as "not ignored", which a
caller could mistake for a verified answer
**Refs:** crc-Git.md — R168

## Test: no git operation mutates the repository
**Purpose:** codifies the boundary — the tool reads git and never drives it
**Input:** a repository with a known `git status --porcelain` and `HEAD`; run every
`Git` method
**Expected:** status and `HEAD` are byte-identical afterwards
**Refs:** crc-Git.md — R166

## Test: LastChanged reads any object format
**Purpose:** validates R180 against a real repository in both `sha1` and `sha256`. The
first version gated on a 40-character hash, so in a SHA-256 repository no format line
matched, the scan fell through to "no changes", and **every alarm reported verified** —
a check that could not look returning a clean result, which is the precise failure the
freshness feature exists to prevent, inside its own implementation
**Input:** a repository per object format, one file, one function, one commit
**Expected:** a real date and no error from both
**Alarm:** 1
**Fire alarm:** restore the `len(hash) != 40` gate and confirm the `sha256` case goes
red reporting no change for a function just committed
**Inject:** internal/project/git.go:logRange
@alarm-hash: 9a2417d40ad9fa6f
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `logRange`: with the `len(hash) != 40` gate restored, `sha256: LastChanged reported no change for a function that was just committed`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `logRange`: with the `len(hash) != 40` gate restored, `sha256: LastChanged reported no change for a function that was just committed`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#120` moved the parsing into `logRange`, re-sited there with `update inject`: with the `len(hash) != 40` gate restored, `sha256: LastChanged reported no change for a function that was just committed`; restore byte-clean *Pulled at `internal/project/git.go:LastChanged` — 2026-09-06 — rang again after `LastChanged` moved to the computed extent (delegated `alarm-puller` in a worktree at `3931bcc`, evidence read by hand): `sha256: LastChanged reported no change for a function that was just committed`; restore byte-clean. Previously 2026-09-04 and 2026-08-13, same signature — and the site has since moved, so this is history rather than a record.*
**Refs:** crc-Git.md — R180

## Test: a new function is told from a gone one
**Purpose:** validates R182 and R184 — `git log -L` searches the file as committed, so
a function added since the last commit is absent from history while present on disk.
Reporting that as a rotted anchor is false and fires on every newly written function
**Input:** a repository with one committed function and one added but uncommitted; and
a symbol in neither
**Expected:** `ErrNoHistory` for the new one, `ErrUnresolvedSite` for the absent one
**Alarm:** 2
**Fire alarm:** treat every `-L` failure as a rotted anchor — the pre-fix shape — and
confirm the new function reports `ErrUnresolvedSite`
**Inject:** internal/project/git.go:LastChanged
@alarm-hash: f39bcdd9a7e402d1
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `LastChanged`: with a new function's no-history flattened to a rotted anchor, `a newly written function = no declaration by that name in that file, want ErrNoHistory — it is new, not gone`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `LastChanged`: with every failure after `siteRange` flattened to a rotted anchor, `a newly written function = git cannot resolve that symbol in that file, want ErrNoHistory`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#121` added the census cache to `LastChanged`: with every site failure after `siteRange` flattened to a rotted anchor, `a newly written function = git cannot resolve that symbol in that file, want ErrNoHistory — it is new, not gone`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#120` reshaped `LastChanged`: with every site failure flattened to a rotted anchor, `a newly written function = git cannot resolve that symbol in that file, want ErrNoHistory — it is new, not gone`; restore byte-clean *Earlier —* 2026-09-06 — rang again after `LastChanged` moved to the computed extent (delegated `alarm-puller` in a worktree at `3931bcc`, evidence read by hand): the `-L` failure is now the parse finding nothing, so the injection dropped the on-disk `siteExtent` check: `a newly written function = git cannot resolve that symbol in that file, want ErrNoHistory`; restore byte-clean. Previously 2026-09-04 and 2026-08-13, same signature
**Refs:** crc-Git.md — R182, R184

## Test: a method anchor resolves to its declaration
**Purpose:** validates R205 — `Type.Method` handed to git literally matches no line of Go,
so every method-form anchor read *unresolvable* on 2026-09-04 (69 in a sibling project);
handed as a declaration-shaped pattern it resolves, to the method and not to a
same-named method on another type
**Input:** a repository whose file declares `func (b B) Run()` first, followed by another
function so its `-L` range never grows, committed on day one; `func (a *A) Run()` appended
and committed on day two. Chosen so the wrong resolution has a different date: git's `-L`
range includes the blank line after a declaration, so a method with nothing after it is
reported changed whenever something is appended — measured 2026-09-04 while writing this
**Expected:** `LastChanged("x.go", "A.Run")` reports day two and `("x.go", "B.Run")` day one;
a pattern resolving to the first `Run` in the file reports day one for both
**Alarm:** 3
**Fire alarm:** ignore the receiver in `lookup` — compare `receiverType` against a value no receiver can be, `typ+"!"` (dropping the condition or replacing it with `false` leaves a variable unused and does not compile, which is not a pull) —
and confirm `A.Run` goes red: it resolves to the first `Run`, B's, and reports day one.
*Until 2026-09-06 the site was `sitePattern`, the stopgap the extent replaced*
**Inject:** internal/project/extent.go:declIndex.lookup
@alarm-hash: 46fd889a8e05eb0a
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `declIndex.lookup`: with the receiver compared against `typ+"!"`, `A.Run: the Go declaration pass finds no A.Run in x.go — the method anchor did not resolve`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand at `#109` after the site moved from `siteExtent` into `declIndex.lookup`: with the receiver compared against `typ+"!"`, `A.Run: … the method anchor did not resolve`; restore byte-clean *Pulled at `internal/project/extent.go:siteExtent` — 2026-09-06 — rang, and not where predicted: with the receiver ignored both `Run`s answer to `A.Run`, so it read `A.Run is declared 2 times in that file; name the receiver` — the ambiguity check caught it before the date comparison could; restore byte-clean by copy, and rang again the same day after the simplification pass restructured `siteExtent` and `groupEnd`. Previously 2026-09-04 against `sitePattern`, signature `A.Run: git holds no history for that path` — and the site has since moved, so this is history rather than a record.*
**Refs:** crc-Git.md — R304
**Code:** internal/project/git_test.go

## Test: a bare anchor is bounded, not a substring
**Purpose:** validates R206 — git takes the first line its pattern matches, so an unbounded
`Lookup` resolves to `LookupPath` and the alarm watches the wrong function with a clean
reading
**Input:** a repository whose one committed file declares `func LookupPath()` and nothing
named `Lookup`
**Expected:** `LastChanged("x.go", "Lookup")` returns `ErrUnresolvedSite`; `"LookupPath"`
returns a date
**Alarm:** 4
**Fire alarm:** match the name as a prefix in `lookup`, gathering every indexed name that starts with it — `strings.HasPrefix(text, want)`
in place of equality — and confirm `Lookup` goes green with `LookupPath`'s date. *Until
2026-09-06 the site was `sitePattern` and the injection dropped its `\b` boundaries*
**Inject:** internal/project/extent.go:declIndex.lookup
@alarm-hash: 46fd889a8e05eb0a
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `declIndex.lookup`: with every indexed name starting with the site gathered, `Lookup resolved (<nil>); want ErrUnresolvedSite — an unbounded name matched inside LookupPath`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand at `#109` after the site moved from `siteExtent` into `declIndex.lookup`: with every indexed name starting with the site gathered, `Lookup resolved (<nil>); want ErrUnresolvedSite — an unbounded name matched inside LookupPath`; restore byte-clean *Pulled at `internal/project/extent.go:siteExtent` — 2026-09-06 — rang: `Lookup resolved (<nil>); want ErrUnresolvedSite — an unbounded name matched inside LookupPath`; restore byte-clean by copy, and rang again the same day after the simplification pass restructured `siteExtent` and `groupEnd`. Previously 2026-09-04 against `sitePattern`, same signature — and the site has since moved, so this is history rather than a record.*
**Refs:** crc-Git.md — R303

## Test: a comment-only edit does not stale the declaration
**Purpose:** validates R303 and R306 — the range is the declaration's own lines and nobody's comment. Git's range gave a declaration its successor's doc block, and old-sdom's first repair gave it its own; the second turned three verified alarms stale over traceability lines rewritten inside doc blocks
**Input:** a repository committing `Foo` with a doc comment and `Bar` after it on day one; on day two only the two comments change
**Expected:** `LastChanged("x.go", "Foo")` reports day one
**Alarm:** 5
**Fire alarm:** start the extent one line above the keyword — `d.Line(from) - 1`, which takes the doc comment in — and confirm `Foo` goes red reporting day two
**Inject:** internal/project/extent.go:indexSource
@alarm-hash: 5ca69b0b9f589f55
**Pulled:** 2026-12-01 — rang, by hand at `#146` after the site moved from `indexDecls` into `indexSource`: with the extent started one line above the keyword, `Foo changed 2026-01-02 after a comment-only edit; want 2026-01-01 — a comment is in the range`; restore byte-clean
*Pulled at `internal/project/extent.go:indexDecls` — 2026-12-01 — rang, by hand after `#145` changed `indexDecls`: with the extent started one line above the keyword, `Foo changed 2026-01-02 after a comment-only edit; want 2026-01-01 — a comment is in the range`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand at `#109` after the site moved from `siteExtent` into `indexDecls`: with the extent starting one line above the keyword, `Foo changed 2026-01-02 after a comment-only edit; want 2026-01-01 — a comment is in the range`; restore byte-clean *Pulled at `internal/project/extent.go:siteExtent` — 2026-09-06 — rang: `Foo changed 2026-01-02 after a comment-only edit; want 2026-01-01`; restore byte-clean by copy, and again the same day after the simplification pass restructured `siteExtent` and `groupEnd`, same signature — and the site has since moved, so this is history rather than a record.* — and the site has since moved, so this is history rather than a record.*
**Refs:** crc-Git.md — R303, R306
**Code:** internal/project/git_test.go

## Test: an append after the last declaration does not stale it
**Purpose:** validates R305 — the range ends where the groups close, not at the line before the next declaration; git's range took the trailing blank line and staled the last function in a file on every append (gap O11)
**Input:** a repository committing `A.Run` as the last declaration on day one, and appending `B` below it on day two
**Expected:** `LastChanged("x.go", "A.Run")` reports day one
**Alarm:** 6
**Fire alarm:** extend the extent by one line past the close in `groupEnd` and confirm `A.Run` goes red reporting day two
**Inject:** internal/project/extent.go:groupEnd
@alarm-hash: 3a180ae6d5cdaec5
**Pulled:** 2026-09-06 — rang: `A.Run changed 2026-01-02 after an append below it; want 2026-01-01`; restore byte-clean by copy, and again the same day after the simplification pass restructured `siteExtent` and `groupEnd`, same signature
**Refs:** crc-Git.md — R305
**Code:** internal/project/git_test.go

## Test: an ambiguous bare name is refused, and the receiver form resolves
**Purpose:** validates R307 — two declarations answering to one name is reported with the count, never resolved to the first
**Input:** a repository committing `A.Run` and `B.Run`
**Expected:** `LastChanged("x.go", "Run")` returns an `AmbiguousSiteError` with `N` 2 matching `ErrAmbiguousSite`; `"A.Run"` returns a date
**Alarm:** 7
**Fire alarm:** stop counting past the first match in `lookup` — since `#145` a bare name is answered by the whole-name match, so return a count of 1 there; before it, `break` after the first hit in the loop — and confirm `Run` goes green with a date
**Inject:** internal/project/extent.go:declIndex.lookup
@alarm-hash: 46fd889a8e05eb0a
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `declIndex.lookup`: with the whole-name match returning a count of 1, `Run = <nil>; want AmbiguousSiteError{N: 2} — the anchor watched an arbitrary one of two`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand at `#109` after the site moved from `siteExtent` into `declIndex.lookup`: with the count stopped after the first match, `Run = <nil>; want AmbiguousSiteError{N: 2} — the anchor watched an arbitrary one of two`; restore byte-clean *Pulled at `internal/project/extent.go:siteExtent` — 2026-09-06 — rang: `Run = <nil>; want AmbiguousSiteError{N: 2}`; restore byte-clean by copy, and again the same day after the simplification pass restructured `siteExtent` and `groupEnd`, same signature — and the site has since moved, so this is history rather than a record.*
**Refs:** crc-Git.md — R307
**Code:** internal/project/git_test.go

## Test: the extent over the shapes a repository test does not reach
**Purpose:** validates R303, R304, R305 on the parse alone — a signature spanning lines, a nested group, grouped `var` members at their own lines, a receiver carrying a type parameter, the bare form of a method, a receiver that does not match
**Input:** one twenty-line Go source
**Expected:** `Multi` is lines 9–16, `A` and `B` are 4 and 5, `Set.Add` and `Add` are 18, `One` is 20, `Other.Add` and `Nope` are absent
**Alarm:** 8
**Fire alarm:** stop the walk in `groupEnd` at the first closer instead of the last — confirm `Multi` reads 9–11, the parameter group's close
**Inject:** internal/project/extent.go:groupEnd
@alarm-hash: 3a180ae6d5cdaec5
**Pulled:** 2026-09-06 — rang: `Multi: got 9-11 count 1, want 9-16 count 1`; restore byte-clean by copy, and again the same day after the simplification pass restructured `siteExtent` and `groupEnd`, same signature
**Refs:** crc-Git.md — R303, R304, R305
**Code:** internal/project/git_test.go

## Test: the changes report carries all three categories and alters nothing
**Purpose:** validates R335 — one tree-vs-tree diff yields M, A and D, the D a deleted untracked file the anchor still holds; with no anchor the query refuses; the working tree and index are untouched by the report
**Input:** a repository with a committed file and an untracked one; the anchor taken; then the tracked file changed, a new file written, the untracked one deleted
**Expected:** `ErrNoSnapshot` before the anchor; afterwards exactly `tracked.go M`, `fresh.md A`, `gone.txt D`; the deleted file still absent and `git status` unchanged after the call
**Refs:** crc-Git.md — R335
**Code:** internal/project/git_test.go
**Alarm:** 9
**Fire alarm:** diff the anchor's tree against `HEAD^{tree}` instead of the fresh scratch tree — the report then describes the last commit rather than the working tree, and the untracked `A` and the deleted `D` both vanish
**Inject:** internal/project/git.go:ChangesSinceSnapshot
@alarm-hash: 586c8a71f74831b3
**Pulled:** 2026-09-14 — rang: `fresh.md: got "", want "A"` and `tracked.go: got "", want "M"`, the report holding only `gone.txt D` — against HEAD's tree the untracked file and the uncommitted edit both vanish and only the deletion survives; restore byte-clean by copy, and again the same day after the simplification pass named the anchor's tree and reused the line splitter, same signature

## Test: HEAD's copy is parsed once per file
**Purpose:** R576
**Input:** a repository with `x.go` holding a method and two functions and `y.go` holding one, both committed; `SiteResolves` and `LastChanged` asked about each of x.go's three sites, then `SiteResolves` about y.go's
**Expected:** six questions about x.go build one index; the question about y.go builds a second
**Refs:** crc-Git.md, seq-alarm-freshness.md
**Code:** internal/project/git_test.go
**Alarm:** 10
**Fire alarm:** parse per site again — `siteRange` calls `indexDecls(head).lookup(symbol)` directly, bypassing `headIndex`. Red needs the counter to see it, so the injection also counts: the test reads `built` from `headIndex` alone, and a bypass leaves it at zero. Red: `built 0 indexes, want 1`.
**Inject:** internal/project/git.go:Git.siteRange
@alarm-hash: 1f7f5fee79776ea0
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `Git.siteRange`: with `siteRange` calling `indexDecls` past `headIndex`, `six questions about three sites in x.go built 0 indexes, want 1`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after simplification at `#109`: with `siteRange` calling `indexDecls(head).lookup` directly, bypassing `headIndex`, `six questions about three sites in x.go built 0 indexes, want 1 — HEAD's copy is being parsed per site`; restore byte-clean

## Test: the fingerprint matches across the commit and sees an edit
**Purpose:** R582, R583
**Input:** a file with two functions; `DiskHash` over them listed one way, then a commit and `HeadHash` listed the other way; then an edit inside one function
**Expected:** the two hashes equal across the commit and the reordering; the edit changes `DiskHash`
**Refs:** crc-Git.md
**Code:** internal/project/git_test.go
**Alarm:** 11
**Fire alarm:** stop sorting the sites in `fingerprint`, so the root depends on the order they are listed in. Red: `HEAD's fingerprint … differs from the one taken before the commit`, which would make every record read stale.
**Inject:** internal/project/fingerprint.go:fingerprint
@alarm-hash: 17451aa5cf1a9d6a
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#114`, on the second injection: with the site sort's comparator made constant, `HEAD's fingerprint … differs from the one taken before the commit`, red in most of five runs since the order then follows the map. The first injection, the comparator returning 0, left `cmp` unused and failed to build, which is not a pull; restore byte-clean

## Test: the prefetch answers LastChanged without another walk
**Purpose:** R594
**Input:** two functions committed on different days; a serial `Git` dating each, then a fresh `Git` prefetching both (one listed twice) and dating them
**Expected:** the prefetch runs two walks, LastChanged runs none after it, and the dates equal the serial ones; clean under the race detector
**Refs:** crc-Git.md
**Code:** internal/project/git_test.go
**Alarm:** 12
**Fire alarm:** stop LastChanged reading the prefetched answers, so every walk runs twice — the serial cost back on top of the pool. Red: `LastChanged walked again after the prefetch: 4 walks, want 2`.
**Inject:** internal/project/git.go:Git.LastChanged
@alarm-hash: f39bcdd9a7e402d1
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `Git.LastChanged`: with the prefetched walks ignored, `LastChanged walked again after the prefetch: 4 walks, want 2`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `LastChanged`: with the prefetched answers ignored, `LastChanged walked again after the prefetch: 4 walks, want 2`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#121` added the census cache to `LastChanged`: with LastChanged no longer reading the prefetched answers, `LastChanged walked again after the prefetch: 4 walks, want 2`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after simplification at `#120`: with LastChanged no longer reading the prefetched answers, `LastChanged walked again after the prefetch: 4 walks, want 2`; restore byte-clean

## Test: the census cache answers unchanged sites without git
**Purpose:** R595, R596
**Input:** two functions committed on different days; a census (prefetch, date each, save) with no `.minispec/`, then with one; a mark appended to the cache; a census again; then one function changed in a new commit and a census again
**Expected:** no `.minispec/` writes no cache; the first cached census walks twice and writes both sites with their days; the second walks none, reads the days git gives, and leaves the marked file alone; after the change exactly one walk runs, the changed site reads the new day and its line is replaced
**Refs:** crc-Git.md
**Code:** internal/project/git_test.go
**Alarm:** 13
**Fire alarm:** make the cache never answer, so every census walks every site again. Red: `a census over unchanged code ran 2 walks, want 0`.
**Inject:** internal/project/censuscache.go:Git.cachedChange
@alarm-hash: 2aa16af711fd59ed
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#121`: with `cachedChange` never answering, `a census over unchanged code ran 2 walks, want 0` and `one changed site cost 2 walks, want 1`; restore byte-clean

## Test: a fingerprint names its commit and what changed since
**Purpose:** R600, R601
**Input:** x.go committed four times — F written (A), only its sibling G changed (B), F changed (C), F changed again (D); fingerprints for F at A, at HEAD, on disk after an uncommitted edit, and one nothing carries
**Expected:** A's fingerprint matches B, the newest commit with the same F though B changed the file, with D then C as changed since, each with day and subject; HEAD's reads unchanged; the disk's, not committed; the stray one, no match
**Refs:** crc-Git.md, seq-alarm-freshness.md
**Code:** internal/project/history_test.go
**Alarm:** 14
**Fire alarm:** make the walk stop at the first commit that touched the file rather than the first whose sites hash to the fingerprint. Red: `the proof's commit = …, want B`.
**Inject:** internal/project/history.go:Git.locate
@alarm-hash: 2a3bbac24786ba8e
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#122`: with every touching commit taken as the match, `the proof's commit = … D: F again …, want B`; restore byte-clean

## Test: a revision copy is parsed once per blob
**Purpose:** R601
**Input:** y.go, unchanged across four commits, hashed at each through one `revReader`; and a symbol absent at a commit
**Expected:** every commit hashes the same, the blob is parsed once, and the absent symbol hashes to nothing
**Refs:** crc-Git.md
**Code:** internal/project/history_test.go
**Alarm:** 15
**Fire alarm:** key the index cache by commit and path instead of blob, so a shared copy is parsed at every commit — the cost the batching exists to avoid on ark's 6,000-line files. Red: `four reads of one blob parsed it 4 times, want 1`.
**Inject:** internal/project/history.go:revReader.hashAt
@alarm-hash: 6fd11bd90ef63342
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `revReader.hashAt`: with the index cache keyed by commit and path, `four reads of one blob parsed it 4 times, want 1`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after simplification at `#122`, once the test counted parses rather than map entries — the first injection keyed only the lookup by commit and path, so the map held one entry while every read parsed again, and the test, counting entries, stayed green: `four reads of one blob parsed it 4 times, want 1`; restore byte-clean

## Test: the recording commit tells committed lines from new ones
**Purpose:** R598
**Input:** a file whose third line came from the first commit, with a fourth line added on disk
**Expected:** line 3 names that commit; line 4 names none
**Refs:** crc-Git.md
**Code:** internal/project/history_test.go
**Alarm:** 16
**Fire alarm:** stop mapping git's all-zero hash to "", so an uncommitted Pulled line reads as recorded by a commit and adoption judges against a commit that does not exist. Red: `an uncommitted line = "0000…", want empty`.
**Inject:** internal/project/history.go:Git.RecordingCommits
@alarm-hash: 90b172899ae00885
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#122`: with the all-zero hash kept, `an uncommitted line = "0000000000000000000000000000000000000000" (seen true), want empty`; restore byte-clean

## Test: last changes by commit, and commit order
**Purpose:** R597
**Input:** the four-commit history; F, G and a symbol in no commit walked; three ancestry pairs
**Expected:** F last changed at D, G at B, the absent symbol failed; A before D, D before itself, D not before A
**Refs:** crc-Git.md
**Code:** internal/project/history_test.go

## Test: other branches and worktrees are named
**Purpose:** R629
**Input:** a repository on `main` with branches `topic` and `old`, and a second worktree on `wt`
**Expected:** other branches `old`, `topic`, `wt`; other worktrees the one at `side`
**Refs:** crc-Git.md
**Code:** internal/project/branches_test.go
**Alarm:** 17
**Fire alarm:** keep the checked-out branch in the list. Red: `main` is named as a branch not searched, which is the one the query did search.
**Inject:** internal/project/git.go:Git.OtherBranches
@alarm-hash: 15f1af3c83e05dbb
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: re-pulled because OtherBranches' trim changed; with the checked-out branch kept, main was named as a branch not searched; restore byte-clean *Earlier —* 2026-11-30 — rang, by hand after simplification at #134: with the checked-out branch kept, main was named as a branch not searched; restore byte-clean

## Test: the first branch in git's order is named
**Purpose:** R629, R638
**Input:** a repository on `main` with one other branch, `alpha`, which sorts before it
**Expected:** other branches `alpha`. Found 2026-11-30 by `update renumber`'s branch test: trimming git's whole output took the two spaces that mark the first line as another branch, so this repository's `before-sdom` was missing from every `query seq-refs` report since #134, and Alarm 17's fixture, whose first line was the checked-out branch, could not show it
**Refs:** crc-Git.md
**Code:** internal/project/branches_test.go
**Alarm:** 19
**Fire alarm:** trim git's output with `strings.TrimSpace` before splitting it. Red: `alpha` is not named.
**Inject:** internal/project/git.go:Git.OtherBranches
@alarm-hash: 15f1af3c83e05dbb
**Pulled:** 2026-11-30 — rang, by hand after simplification at #135: with git's whole output trimmed by TrimSpace, alpha was not named; restore byte-clean

## Test: a tracked directory is not a file
**Purpose:** R628
**Input:** a repository tracking `real/a.go` and a symlink `link` to the directory `real`
**Expected:** `TrackedFiles` is `real/a.go` alone
**Refs:** crc-Git.md
**Code:** internal/project/branches_test.go
**Alarm:** 18
**Fire alarm:** keep every path that exists, directories included. Red: `link` is listed, and the reference query that reads it aborts, as it did on ark's `.claude/skills/ark-usage/ark`.
**Inject:** internal/project/git.go:Git.TrackedFiles
@alarm-hash: 748d1b1333512c35
**Pulled:** 2026-11-30 — rang, by hand after simplification at #134: with directories kept, the symlink link was listed as a tracked file, which is what aborted the reference query on ark; restore byte-clean

## Test: each language's site is read by its own pass, through its body
**Purpose:** R670 — until 2026-12-01 every site was parsed as Go, so ark's TypeScript sites read unresolvable while `git log -L :name:file` resolved each one
**Input:** one source per language: TypeScript (a multi-line signature with a regex holding `}`, a class with a method, an arrow const), Python (a def whose string has a line at column 0, a class with two methods, a trailing comment), Lua (`local function`, `M.h = function`, `local M`), Shell (`foo() {` with an `if`, an assignment); the TypeScript one read as `.js` too
**Expected:** TypeScript `rememberBefore` 3–7, `run` 10–12, `arrow` 15–17, `K` 9–13; Python `foo` 4–10, `K` 14–19, `m` 15–16, `n` 18–19; Lua `g` 3–5, `M.h` 7–9, `M` 1–1; Shell `foo` 4–8, `X` 2–2; each answered by one declaration
**Refs:** crc-Git.md — R670
**Code:** internal/project/git_test.go
**Alarm:** 20
**Fire alarm:** read every file as Go — `declPassFor` returning `goPass` whatever the extension. Red: every TypeScript, Python, Lua and Shell site reads count 0.
**Inject:** internal/project/extent.go:declPassFor
@alarm-hash: 21e62ae4bf0cf47a
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#145`: with every file read as Go, `a.ts:rememberBefore: got 0-0 count 0, want 3-7 count 1`, and every TypeScript, Python, Lua and Shell site likewise; restore byte-clean

## Test: a Python body is its frame, and ends at a line no deeper than its declaration
**Purpose:** R670 — a Python body is an indent frame, not a bracket group, so the group rule alone gives a def its signature line and nothing a change to its body could stale
**Input:** the Python source of the test above
**Expected:** as above: `m` ends at 16, before `n`'s line at the same column
**Refs:** crc-Git.md — R670
**Code:** internal/project/git_test.go
**Alarm:** 21
**Fire alarm:** stop the frame only at a line strictly left of the declaration — `<` for `<=` in `frameEnd`. Red: `m` runs through `n`'s body to 19.
**Inject:** internal/project/extent.go:frameEnd
@alarm-hash: edc07441c5dced46
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#145`: with the frame stopped only strictly left of the declaration, `a.py:m: got 15-19 count 1, want 15-16 count 1`, and `foo` ran to 21; restore byte-clean

## Test: a body opened between the keyword and the name is in the extent
**Purpose:** R670 — Lua's `local function g` opens its body before the name, so a walk starting at the name never meets the group; the group the name sits inside is the body. Not by walking from the keyword for every language: in Go that takes a grouped `var (`'s whole group into a one-member extent
**Input:** the Lua source of the test above
**Expected:** `g` is 3–5
**Refs:** crc-Git.md — R670
**Code:** internal/project/git_test.go
**Alarm:** 22
**Fire alarm:** take no group in `enclosingEnd` — return `end` at once. Red: `g` reads 3–3.
**Inject:** internal/project/extent.go:enclosingEnd
@alarm-hash: 515acaf5b27a318a
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#145`: with no enclosing group taken, `a.lua:g: got 3-3 count 1, want 3-5 count 1`; restore byte-clean

## Test: a name recorded whole matches before it is split
**Purpose:** R670 — Lua's `M.h` is one declared name; read as `Type.Method` it asks for a receiver no Lua declaration has
**Input:** the Lua source of the test above
**Expected:** `M.h` is 7–9
**Refs:** crc-Git.md — R670
**Code:** internal/project/git_test.go
**Alarm:** 23
**Fire alarm:** drop the whole-name match at the head of `lookup`. Red: `M.h` reads count 0.
**Inject:** internal/project/extent.go:declIndex.lookup
@alarm-hash: 46fd889a8e05eb0a
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#145`: with the whole-name match dropped, `a.lua:M.h: got 0-0 count 0, want 7-9 count 1`; restore byte-clean

## Test: an unreadable site names its extension, before git is asked
**Purpose:** R671 — a site the tool cannot look at is not a rotted anchor, and an untracked one is not *no history yet*
**Input:** a repository with an untracked `x.rb`; and the name `Makefile`
**Expected:** `LastChanged`, `SiteResolves` and `DiskRange` on `x.rb:foo` return `ErrUnreadableSite`, never `ErrUnresolvedSite`, saying `no declaration pass reads .rb files`; `Makefile` says no pass reads a file with no extension
**Refs:** crc-Git.md — R671
**Code:** internal/project/git_test.go
**Alarm:** 24
**Fire alarm:** drop the pass check from `LastChanged`, so the tracked-file check answers first. Red: `x.rb:foo = git holds no history for that path`.
**Inject:** internal/project/git.go:LastChanged
@alarm-hash: f39bcdd9a7e402d1
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#145`: with the pass check dropped from `LastChanged`, `x.rb:foo = git holds no history for that path; want ErrUnreadableSite`; restore byte-clean

## Test: an unresolved site says which pass found nothing, in which file
**Purpose:** R672 — the message blamed git for a query git was never asked
**Input:** a repository committing `x.ts` with `export function there() {}`
**Expected:** `x.ts:missing` is `ErrUnresolvedSite` saying `the TypeScript declaration pass finds no missing in x.ts`; `x.ts:there` returns a date
**Refs:** crc-Git.md — R670, R672
**Code:** internal/project/git_test.go
**Alarm:** 25
**Fire alarm:** return the bare sentinel from `siteRange` when nothing answers — `ErrUnresolvedSite` for `p.unresolved(file, symbol)`. Red: the message reads `no declaration by that name in that file`.
**Inject:** internal/project/git.go:Git.siteRange
@alarm-hash: 1f7f5fee79776ea0
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#145`: with the bare sentinel returned, `message = "no declaration by that name in that file", want "the TypeScript declaration pass finds no missing in x.ts"`; restore byte-clean

## Test: a page's sites are read through its inline scripts, each where it stands
**Purpose:** R673 — a page's code often lives nowhere else, and before this an `.html` site read `unreadable`, so the census could never say when it changed
**Input:** a page with a `<script>` inside an HTML comment, a module script declaring `views` and `show`, body text holding an apostrophe and a `{`, a second block declaring `again` and `views`, an empty `src` script, a block left with an unclosed brace, and a block after it declaring `after`
**Expected:** `show` 7–9, `again` 13–13, `broken` 18–18 and `after` 21–23, each answered once; `views` 4–6 answered twice; `ghost` not at all
**Refs:** crc-Git.md — R673
**Code:** internal/project/git_test.go
**Alarm:** 26
**Fire alarm:** read every block from one source — keep every block's body and blank the rest of the page once, so the text between blocks stays out but the blocks parse as one script. Red: `broken`'s unclosed brace swallows the next block, and `after` answers count 0; every other site still reads.
**Inject:** internal/project/extent.go:scriptBodies
@alarm-hash: 29cd2c5745fb7aa5
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#146`: with every block kept in one source, `page.html:after: got 0-0 count 0, want 21-23 count 1` and nothing else red; restore byte-clean

## Test: every block's declarations are kept, in page order
**Purpose:** R673 — a name in two blocks is declared twice, and a site naming it has been watching an arbitrary one
**Input:** the page of the test above
**Expected:** as above: `views` answers twice and its range is the first block's, 4–6
**Refs:** crc-Git.md — R673
**Code:** internal/project/git_test.go
**Alarm:** 27
**Fire alarm:** keep only the first block's index in `indexDecls` — return after the first body. Red: `views` answers once, and `again`, `broken` and `after` not at all.
**Inject:** internal/project/extent.go:indexDecls
@alarm-hash: d3577a46b66d8a70
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#146`: returning after the first block's index, `views` answered count 1 and `again`, `broken` and `after` count 0; restore byte-clean

## Test: a file's declarations are listed as a site names them
**Purpose:** R674 — what a site in a file can name was learned only by anchoring on a guess and reading `unresolvable`, or by writing a probe against the reader
**Input:** a Go file declaring types `A` and `B`, a `Run` method on each, and `helper`; a page whose two script blocks each declare `views`; a markdown file; a file that does not exist
**Expected:** `A` 3, `B` 4, `B.Run` 6–7, `A.Run` 9–10, `helper` 12 in line order, each counted once; the page's two `views` lines each counted twice, under the HTML inline-script pass; the markdown file `ErrUnreadableSite`; the missing file an error
**Refs:** crc-Git.md — R674
**Code:** internal/project/git_test.go
**Alarm:** 28
**Fire alarm:** list each declaration under its bare name, dropping the receiver. Red: both methods read `Run`, each counted twice, and `A.Run`/`B.Run` never appear — the list would name a site the census refuses.
**Inject:** internal/project/extent.go:declIndex.declarations
@alarm-hash: 27eb3fe9898bffc4
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#147`: with the receiver dropped, both methods read `Run` counted 2 and `A.Run`/`B.Run` never appeared; restore byte-clean
