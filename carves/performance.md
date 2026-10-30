# Carve: performance — a routine check that costs a coffee break

@ark-request-ref: minispec-profiling

On a large corpus the tool's routine checks are slow enough to stall the loop that runs them.
ark reported (2026-10-29, tool 4.0.1) that `phase implementation` and `validate` each take
about five minutes there, and that `phase requirements` ran past a two-minute shell timeout.
An agent working an item runs these several times per pass, so no other step costs it as much.

**The corpus**, as ark counted it: `design/requirements.md` at 5,510 lines and about 3,700
requirements, 269 design files (35,901 lines), 532 Artifacts lines naming 261 code files,
132 specs, and 5,798 lines of trajectory files.

**Measured 2026-10-29 on ark, tool 4.0.1, `validate` only.** 2m48s wall, 3m18s user: CPU-bound,
and 98% of samples are `minispec` itself, 1.8% the `git` children. Under `perf record -g`:

| inclusive | where |
|---|---|
| 64% | the alarm census — `checkAlarmFreshness` → `alarm.Assess` → `Git.siteRange` → `siteExtent` → `schema.Go` |
| ~25% | the garbage collector, mostly collecting what those parses allocate |
| 5.7% | the traceability harvest over code (`HarvestArtifacts`) |

So the cost is not which parser reads a file but how many times one file is read. **The
remaining `sdom` conversion (`carves/sdom.md` Items 4.3–4.6, 6 and 7) does not touch this
path** — the census is already on `sdom` — and is not expected to change ark's timings.

## Status

- [x] ~~**Item 1 — the census parses each file once per run, not once per site.**~~ **LANDED (2026-10-30 — `#109`.)**
- [ ] **Item 2 — profile `phase implementation` and `phase requirements` on ark.** **OPEN (not queued.)**
- [ ] **Item 3 — a `--timing` line per stage on stderr.** **OPEN (not queued.)**
- [ ] **Item 4 — the cost of one `sdom` Go parse.** **OPEN (not queued.)** Likely a request to `simple-dom` rather than work here.
- [ ] **Item 5 — scope each phase to the corpus it checks.** **DEFERRED (Daneel, 2026-10-30.)** Until Item 2 says whether any phase reads what it does not need.

## Decisions

**DECIDED (Bill, 2026-10-30): a cached parse is the file for the rest of the run, so writes
go through it.** `sdom` writes as well as reads, and a write made to a fresh parse, or straight
to disk, leaves the shared copy describing the file as it was; every later read in the same
invocation then answers about text that no longer exists, without a word. So a cache hands out
the one `Doc` it holds, a writer mutates that `Doc` and emits from it, and nothing parses a
second copy of a file the cache already holds. HEAD's text is immutable and cannot go stale,
which makes the census the trivial case; the rule is for the working-tree parses Item 1 touches
and for any cache over documents the `update` and `pending` verbs write.

**DECIDED (Bill, 2026-10-30): the census indexes HEAD only; working-tree reads stay uncached until
a cache that writers share earns its place.** The tool writes files all over — checkboxes,
references, gaps, the trajectory, and traceability comments in code once ref rewriting lands — so
an index over the working tree would go stale inside one run the moment a verb wrote the file it
covers. HEAD cannot be written, so its index is safe by construction, and it is where the cost is:
`siteRange` reads HEAD's copy. `DiskRange` serves `update inject` alone and the `n == 0` branch of
`siteRange` is rare, so leaving them uncached costs little and cannot go stale. When a working-tree
cache is wanted, it holds the one `Doc` per the decision above, and Item 1's index is not a
precedent for a copy.

*Where a shared cache pays (Bill, 2026-10-30):* this is a short-lived CLI, so a cache buys in
proportion to how many questions one run asks of one file — the census asks dozens, and so would
other queries over code. A "fixup traceability" operation, if one is made, is the clearest case:
it reads every traceability comment in a file and rewrites some, which makes it the first writer
of code files and the natural home for the shared-`Doc` cache, reads and writes through one parse.

## Item 1

`Git.headFile` caches each file's text at HEAD per invocation (R308), but `siteExtent`
(`tool/internal/project/extent.go`) builds a fresh `sdom` parse and runs `schema.Go` over that
text for every site it is asked about, and `SiteResolves` asks again on top of `LastChanged`.
A file holding N alarm sites is parsed at least 2N times. On ark the sites cluster: about 288
`**Inject:**` sites across design, specs and carves (a grep count, not the census's own), with
`db.go` (6,034 lines) holding 40 and `server.go` (7,869 lines) holding 25 — together roughly 130
whole-file parses of two files.

The repair: parse once per file and keep an index of every declaration's extent and how many
declarations answer to each name, so each site is a lookup. R308's wording ("the range is
computed once per site over the same bytes") describes caching the bytes and will need
rewriting with it. *Superseded (Bill, 2026-10-30):* the working-tree parses behind `DiskRange` and
the n == 0 branch of `siteRange` stay uncached — see Decisions.

**Measured on landing (2026-10-30, ark's corpus, read-only):** `validate` went from 3m03s wall
(3m34s user) on the installed 4.0.1 to **45s wall (38s user)**, with byte-identical output. The
estimate written here beforehand was "near a minute"; it is superseded by the measurement.

**Fire alarm wanted:** the property is a parse count, invisible when violated — a regressed
cache is merely slower. The test should count parses over a fixture with several sites in one
file, so re-introducing the per-site parse turns it red.

## Item 2

Only `validate` was profiled. `phase implementation` is the step ark runs most, and `phase
requirements` should not need the census or the code at all; if it still takes minutes, the
cause is somewhere Item 1 does not reach. Same method: `perf record -g` against the installed
binary in `~/work/ark`, read-only.

## Item 3

ark's third ask: one line per stage on stderr, with its elapsed time, so a slow run says where
it spent the time without a profiler. Cheap, and it keeps the next regression from needing
this carve's investigation to locate.

## Item 4

At roughly 0.2s for one parse of a 6k-line Go file (derived from the profile's share and the
site count, not timed directly), `sdom`'s Go reading is slow in its own right: the hot frames are
map work in `BracketContext.rebuild`, `enclose` and `pair`, and `Doc.rebuild` under
`Doc.Mutate`. That code is in `simple-dom`, so the likely shape is a measured request there.
Less urgent once Item 1 lands, because a file is then parsed once.

## Item 5

ark's second ask. `@undecided:` (resolution: settle after Item 2) — whether any phase reads a
corpus it does not check, and if so whether scoping it is worth a second code path.
