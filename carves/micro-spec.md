# Carve: micro-spec — mini-spec in a 32K window

> **DRAFT (Daneel, 2026-11-29) — for Bill to edit before its first part is worked.**

Mini-spec does not fit a small model's context. Measured 2026-11-29 as bytes ÷ 4, an
estimate only (Gemini's tokenizer will differ): `mini-spec/SKILL.md` is about 23,100
tokens, `minimap/SKILL.md` about 1,900, `trajectory-format.md` about 8,100. The two
skills together take about 25K of the free Gemini tier's 32K window, and that window
must also hold the project's specs, design, the code being edited, and the conversation.
So micro-spec is not a trim of mini-spec. It is a rewrite from mini-spec's essence, and
the binary carries everything a program can carry.

**What micro-spec is.** A second command, `microspec` (`tool/cmd/microspec`), over the
same `internal/` packages as `minispec`, plus one new skill small enough for a 32K
window. The first target is Gemini's free tier under Antigravity, which loads Agent
Skills by progressive disclosure: the name and description at the start, the full
`SKILL.md` when it is relevant, and `resources/` files on demand. Workspace skills live in
`.agents/skills/`. If it works well, it may become the view we use for our own work, with
mini-spec's other features as optional modules.

**The principle: the files hold the state, the binary holds the process.** The project
files (specs, requirements, CRC cards, code comments, carves, PENDING) are the state.
`microspec` reads them and prints only the instructions that apply now, so a rule
arrives when it applies, not 23K tokens up front. This also survives compaction:
nothing is known only to the conversation, and `microspec next` rebuilds what the agent
needs from the files. Antigravity's compaction behavior is undocumented, so assume
skill text loaded early can be lost.

**What the skill keeps.** The rules a command cannot deliver, because they must be known
before any command runs: the three levels (specs in the user's words → requirements and
CRC cards → code); numbered requirements `Rn` that are never renumbered; traceability
comments in code; no unanchored design (spec first, then requirement, then design, then
code); supersede at the source (rewrite old prose that would cause a revert); each phase
confirmed with the user before the next. Each rule gets one sentence of *why*, which is
what lets a model handle a case nobody foresaw.

## Status

- [ ] **Item 1 — the `microspec` command and its config.** **OPEN (not queued.)**
- [ ] **Item 2 — carve and PENDING verbs, through the tool only.** **OPEN (not queued.)**
- [ ] **Item 3 — the guide: `next` and `guide`.** **OPEN (not queued.)**
- [ ] **Item 4 — writers: requirements, cards, gaps.** **OPEN (not queued.)**
- [ ] **Item 5 — `anchor`: traceability comments placed by the tool.** **OPEN (not queued.)**
- [ ] **Item 6 — readers: `context`, `show`, `impact`.** **OPEN (not queued.)**
- [ ] **Item 7 — `validate`, terse and fix-naming.** **OPEN (not queued.)**
- [ ] **Item 8 — the skill: `SKILL.md` index and `resources/`.** **OPEN (not queued.)**
- [ ] **Item 9 — a real task in a 32K budget.** **OPEN (not queued.)**
- [ ] **Item 10 — the optional modules.** **OPEN (not queued.)**

## Decisions

**DECIDED (Bill, 2026-11-29): a new `microspec` binary, sdom-based, with as much of the
skill as possible moved into the program.** Parsing and editing go through simple-dom
(`github.com/zot/simple-dom`).

**DECIDED (Bill, 2026-11-29): it lives in this repository** as `tool/cmd/microspec` with
its own `main.go`, an alternate view of mini-spec rather than a fork, sharing
`tool/internal/`. No branch.

**DECIDED (Bill, 2026-11-29): configuration is `.microspec/microspec.toml`**, not
`.minispec/config.toml`. It holds the comment patterns, so they cost the context nothing,
and a `[modules]` table that turns optional modules on.

**DECIDED (Bill, 2026-11-29): `anchor` supports the languages `minispec` does** — the
simple-dom declaration schemas for Go, Python, Lua and Shell.

**DECIDED (Bill, 2026-11-29): the core phases are spec → requirements → design → code →
gaps.** Everything else is an optional module.

**DECIDED (Bill, 2026-11-29): carves and the trajectory (PENDING) are in the core.**
Bill has found them critical, and more so in a small context, because they are what lets
a session run long. **The skill uses them only through the tool**; reading the files
directly is an emergency last resort, because they grow long. So these verbs must be
robust and well tested, with bounded output.

**DECIDED (Bill, 2026-11-29): one skill**, with `SKILL.md` as a small index and the
phase files in `resources/`. One description is in context instead of several, and the
index cannot be skipped.

**DECIDED (Bill, 2026-11-29): the guide text is embedded in the binary as its single
source**, and the micro-spec skill joins the `check-version` lockstep, so there is no
second copy to drift.

**DECIDED (Bill, 2026-11-29): caveman versus tight plain English for the guide text is
settled by an A/B experiment** (Item 8), not decided in advance.

**Ordering (Daneel, 2026-11-29), not yet Bill's.** Command and config first because
everything stands on them; carves and PENDING second because Bill named them critical
and the verbs need the most testing time; the trial (Item 9) after the skill, since it
needs everything before it; modules last.

**Open forks:**

- **Does `microspec` read an existing mini-spec project?** The successor path needs it
  to work on projects that have only `.minispec/config.toml` (or a migration that writes
  `.microspec/microspec.toml`). Not needed for the first target.
- **Is a micro-spec project a strict subset of mini-spec's format,** so `minispec
  validate` passes on it and a project can move to the bigger tool? Daneel leans yes: it
  costs no tokens and keeps one format. One engine over shared readers makes it likely
  but not automatic.
- **How do we count tokens?** Bytes ÷ 4 is the estimate so far. Item 9 needs a count
  closer to Gemini's, or a margin stated in advance.

## Item 1

`tool/cmd/microspec/main.go`, its `Makefile` targets (built beside `minispec`, included
in `make release`, with `--version` in lockstep), and a loader for
`.microspec/microspec.toml`: comment patterns and `[modules]`. `microspec init` writes a
default file. Every command's output is capped and paginated by default, so the tool
cannot flood the window; this part sets that convention for the rest.

## Item 2

The carve and PENDING verbs an agent needs without opening the files: show the next
open part of a carve, add a carve's part to PENDING, start an item, record progress,
finish an item (landing the part), and list what is in flight. Reuse
`internal/minispecsdom`'s readers and `internal/pending`; the work is the agent-facing
surface and its robustness. Each verb reads back what it wrote and refuses what it cannot
place, naming the fix. Tests run over the real corpus as well as fixtures, and each
guard gets a fire alarm: break what it guards and watch it fail. Output is bounded: a
verb prints the one part or item it touched, never the whole file.

## Item 3

`microspec next`: detect the phase from the files, say what is missing, and print that
step's instructions and the exact commands to run. `microspec guide <topic>`: one
topic's instructions (spec, req, design, code, gaps, carves, retire), small enough to
re-run after compaction. The text is embedded (`embed`) and mentions only the modules
that are on. `internal/phase` already detects phases for `minispec`; start there.

## Item 4

Writers, so the agent never writes a formatted part by hand and the formats need not be
taught: `req add <spec> "<text>"` mints the next `Rn` and records its source; `req
retire` strikes it through, appends the `Tn` gap, and prints the supersede-at-source
checklist (spec sentence, cards, code sites, found by the tool); `card new`, `card ref`,
`card map`; `gap add`, `gap close`. Prose arrives through a file, never as a shell
argument.

## Item 5

`microspec anchor <file>:<Symbol> <Card> R4 R5`: simple-dom finds the declaration and
the tool inserts the traceability comment above it in the language's comment syntax,
closers included, from `microspec.toml`. The agent never needs to know comment syntax.
Go, Python, Lua and Shell.

## Item 6

Readers that load only what an edit needs, which is what makes a 32K window workable:
`context <file>` prints the cards and requirements governing a code file in a few lines,
replacing "read the design"; `show Rn` prints a requirement, its spec source, cards and
code sites; `impact <Symbol|file>` prints what anchors break or need superseding if it
changes.

## Item 7

`microspec validate`: the core's checks only, terse, and every finding names the command
that fixes it. Bounded like everything else.

## Item 8

The skill: `SKILL.md` as an index of about 500 tokens ("run `microspec next`, do what it
says, confirm each phase with the user"), plus the rules from *What the skill keeps*,
and `resources/` with one self-contained file per phase that says to reread itself at
the start of the phase. Teach formats by one worked example (a tiny spec → R1–R3 → one
CRC card → one anchored function) rather than by description. Budget: the index plus any
one resource file at most 3K tokens. Includes the A/B experiment: one phase file in
caveman and in tight plain English, counted, each given to a small model on the same task,
anchoring compared. Packaging for Antigravity's `.agents/skills/` layout goes here too.

## Item 9

Run a real small task with only the micro-spec skill loaded, under a 32K budget, on a
small model, and check whether the work stays anchored: requirements before code,
comments placed, carves and PENDING used through the tool across a long run. Record the
token counts. What it finds goes back into Items 3–8 as gaps.

## Item 10

Port mini-spec's other features as modules turned on in `[modules]`: fire alarms and the
census, migrations, summary specs, delegation briefs, sequences, test designs, UI layouts.
One module per sub-part, split when this part is reached. The switch-over for our own
work is decided when the modules we use match what mini-spec does now.
