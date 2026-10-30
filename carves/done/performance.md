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
- [x] ~~**Item 2 — profile `phase implementation` and `phase requirements` on ark.**~~ **LANDED (2026-10-30 — `#110`.)**
- [x] ~~**Item 3 — a `--timing` line per stage on stderr.**~~ **LANDED (2026-10-30 — `#113`.)**
- [x] ~~**Item 4 — the cost of one `sdom` Go parse.**~~ **LANDED (2026-10-30 — `#112`.)** Likely a request to `simple-dom` rather than work here.
- [x] ~~**Item 5 — scope each phase to the corpus it checks.**~~ **LANDED (2026-10-30 — `#111`.)** Item 2 found every phase runs the whole validation; see Item 2.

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

**Measured 2026-10-30 on ark's corpus, read-only, with the build from `#109`:** `phase
implementation` 44s wall, `phase requirements` 42s — the same as `validate` (45s), because **every
phase runs the whole of `Validate.Run` and filters the result** (`Phase.runSubset` in
`internal/phase/phase.go`). Profiled, `phase requirements` spends 30% harvesting traceability
comments from code, 24% in the alarm census and about 23% in the collector — none of it on the
five checks the phase reports.

| phase | reports | needs the code harvest | needs the census |
|---|---|---|---|
| requirements | duplicate and gapped Rn, spec sources | no | no |
| design | coverage, CRC refs, unlisted files, sequences | no | no |
| implementation | artifacts, traceability, design refs, impl coverage | yes | no |
| gaps | gap IDs, permanent checkboxes | no | no |

**No phase reports alarm freshness**, so the census is paid by every phase and used by none; three
of four pay for the harvest too. This answers the condition Item 5 was deferred on.

What remains inside the harvest and the census is `sdom`'s own cost — `BracketContext.rebuild`
alone is about a third of the run, and `TraceabilityComment.Parse` reaches `Doc.Mutate` per
comment — which is Item 4.

## Item 3

ark's third ask: one line per stage on stderr, with its elapsed time, so a slow run says where
it spent the time without a profiler. Landed as `--timing` (`#113`, R580, R581), honored anywhere on
the command line, since a global flag written after the subcommand is dropped without a word.

**Its first run on ark (2026-10-30) found the next cost.** `validate --timing`: census **30.1s** of
33.8s; harvest 1.2s; delimiters 1.0s; reader agreement 0.8s; every other stage under 0.6s.
`phase implementation`: harvest 1.4s, census skipped, 3.8s total. The census's 30s is wall time,
where `perf` (CPU) put `schema.Go` at about 14s — so roughly 16s is time the CPU profile could not
see. **Unverified:** the likely candidate is waiting on the `git log -L` subprocess run once per
alarm site, about 288 on ark; if so, one git process per file is a lever in mini-spec's own code.
Not carved yet.

## Item 4

**Measured 2026-10-30** with a benchmark on ark's `db.go` (6,034 lines): `sdom.Parse` 38 ms;
`schema.Go` over it 1,496 ms; `minispecsdom.Comments` (323 comments) 1,537 ms. Both passes were
quadratic for one reason: **every `Doc.Mutate` ends in a whole-document rebuild, and each pass
opened a window per item** — per comment in ours, per declaration in simple-dom's.

- **Ours, fixed (`#112`, R579):** `Comments` parses every candidate first and makes all the splices
  in one window, 1,537 ms to 65 ms on `db.go`. `query implementation` over every requirement on ark
  (11,183 lines, 6,842 code refs) and `validate` are byte-identical before and after.
  `phase implementation` on ark went from 13.5s to 3.4s; the comment pass was most of what it had left.
- **simple-dom's, carried privately:** `schema.Go` doubles-to-quadruples (85, 357, 1,535 ms at 1.5k, 3k,
  6k lines); its own doc comment names the O(n²) as waiting for a consumer to measure it. Sent as
  `requests/sdom-schema-go-quadratic.md`, with the repro, and the two places a fix could go —
  fewer windows in `schema.Go` (Bill: find every declaration first, then carve in one pass), or an
  incremental rebuild in `Mutate`. Bill then chose to do the work ourselves (2026-10-30); it is carried
  in the private carve `.carves/sdom-performance.md`, and the request stays as the measurement's record. After `#112` it is **41% of
  ark's `validate`**, about 14 of 34 seconds.

## Item 5

ark's second ask. *The first half is answered (Item 2, measured 2026-10-30):* every phase reads a
corpus it does not check, and none reports what the census computes.

**DECIDED (Bill, 2026-10-30): one `Validate.Run`, told which categories its caller wants; the two
expensive stages run only when a wanted category consumes them.** Not a second path per phase: two
code paths computing the same facts drift, and a phase would then disagree with `validate`
silently — the failure mini-spec exists to prevent. The phases already name their categories for
`filterResult`; they pass the same list to `Run`. A full `validate` wants everything, so nothing
changes for it.

- **Guard only the expensive stages:** the code harvest (traceability comments, 30% of a run) and
  the alarm census (24%). The markdown stages are cheap and stay unconditional.
- **The risk is a silent one:** a category computed from the harvest but not marked as needing it
  would read empty in its phase, which reads as clean. So the guard test runs each phase scoped
  and unscoped over a fixture where every category is non-empty, and requires identical reports.

**Measured on landing (2026-10-30, ark's corpus, read-only, output identical to the previous
build):** `phase requirements` 42s to 2.3s, `phase design` and `phase gaps` about 43s to 2.3s and
2.4s, `phase implementation` 44s to 13.5s. What is left in `phase implementation` is the code
harvest, which is `sdom`'s cost and Item 4's.
