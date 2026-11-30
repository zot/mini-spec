# Carve: the sdom conversion — one model per file, tracked across sub-carves

> **DRAFT (Daneel, 2026-09-18) — for Bill to edit before its first part is worked.**

Mini-spec is mid-conversion from ad-hoc, lossy readers to **sdom** — the
position-preserving DOM in `github.com/zot/simple-dom`, with mini-spec's document
knowledge in `internal/minispecsdom`. The payoff is whole-file: a parse that
round-trips, so a file can be *annotated* and *edited through its structure* instead
of rewritten. This master carve tracks the conversion one file-kind at a time. It is
long-running by design; each kind's own work gets a **sub-carve** as we reach it, and
this carve points at it.

**Provenance.** The DOM was built in `~/work/mini-spec-tool` as `simple-dom` plus the
`minispecsdom` readers; the package moved home into `tool/internal/minispecsdom` at
`#80` ([minispecsdom-move.md](done/minispecsdom-move.md)); the tool reclaimed over it
on branch `new-sdom` at `#67`–`#75` ([sdom-reclaim.md](done/sdom-reclaim.md)). The
per-kind landings below are **subsumed in that package/reclaim work rather than
discrete commits** — the LANDED refs point at the done carve that holds each, not at a
per-kind commit, because there isn't one.

**What "converted" means here.** The old `internal/parser` package has become a thin
file-path *wrapper* over `minispecsdom` for the converted kinds (`parser/trajectory.go`
→ `minispecsdom.ParsePending/Current/Done`, and so on). "Converted" = the parsing goes
through sdom behind that wrapper. The wrapper is not deleted — see Item 7.

## Status

- [x] ~~**Item 1 — trajectory files (PENDING/CURRENT/DONE).**~~ **LANDED (2026-09-14 — `#80`.)** `parser/trajectory.go` → `minispecsdom.Parse{Pending,Current,Done}`.
- [x] ~~**Item 2 — requirements.md.**~~ **LANDED (2026-09-14 — `#80`.)** `parser/requirements.go` → `minispecsdom.ParseRequirements`.
- [x] ~~**Item 3 — carves.**~~ **LANDED (2026-09-04 — `#67`.)** `parser/carve.go` → `minispecsdom.ParseCarve`.
- **Item 4 — design.md (one model, typed views).** **SPLIT (Bill, 2026-09-18.)** No checkbox: the sub-items carry the state. One sdom model per file; Gaps, Artifacts and Intent are views over it, never separate parses — see Decisions.
  - [x] ~~**4.1 — Gaps view.**~~ **LANDED (2026-09-14 — `#80`.)** `minispecsdom.ParseGaps`. Landed as a standalone parse; joining it to Item 4's one model is part of 4.5 — see body.
  - [x] ~~**4.2 — test designs (`design/test-*.md`).**~~ **LANDED (2026-09-14 — `#80`.)** `minispecsdom.ParseTestDoc`.
  - [x] ~~**4.3 — CRC cards (`design/crc-*.md`).**~~ **LANDED (2026-11-29 — `#129`, `#130`, `#131`.)** `minispecsdom.ParseCRC`, its readers and its field writes; the parts were [crc-cards.md](done/crc-cards.md)'s (Bill, 2026-11-29), finished the same day.
  - [x] ~~**4.4 — sequence diagrams (`design/seq-*.md`).**~~ **LANDED (2026-11-30 — `#132`, `#133`, `#134`, `#135`.)** `minispecsdom.ParseSeq` with insertion letters, `validate` on it, `query seq-refs` and `update renumber`; the parts were [seq-diagrams.md](done/seq-diagrams.md)'s (made 2026-11-29), finished 2026-11-30.
  - [x] ~~**4.5 — the Artifacts manifest.**~~ **LANDED (2026-11-30 — `#136`, `#137`, `#138`.)** `minispecsdom.ParseDesign`: design.md read once, Gaps, Artifacts and Documentation as views, joining 4.1; the readers and `check`/`uncheck` on it; the parts were [design-md.md](done/design-md.md)'s (made and finished 2026-11-30).
  - [x] ~~**4.6 — UI layouts (`design/ui-*.md`).**~~ **LANDED (2026-11-30 — `#139`, `#140`, `#141`, `#144`.)** Layouts are numbered items code cites with `UI:`: `minispecsdom.ParseUI`, the `UI:` field checked by `validate`, `query seq-refs` and `update renumber` over layouts, and callout lists read whole; the parts were [ui-layouts.md](done/ui-layouts.md)'s (made and finished 2026-11-30), and ark's search layouts are the first numbered file.
- **Item 5 — code files (traceability comments).** **SPLIT (Bill, 2026-09-25.)** No checkbox: the sub-items carry the state. The harvest itself is [traceability.md](done/traceability.md)'s work; the sub-items here track which languages sdom reads code in.
  - [x] ~~**5.1 — the harvest over sdom; the regex retires.**~~ **LANDED (2026-09-29 — `#93`.)** Owned by [traceability.md](done/traceability.md) Item 1; the parts below land with it except where marked.
  - [x] ~~**5.2 — sdom's own tables: Go, JavaScript/TypeScript, Lua, Shell, Python, Pascal.**~~ **LANDED (2026-09-29 — `#93`.)** Wired by extension; no table work here. Pascal (`.pas`, `.dpr`) is sdom's `LangPascal`, needed by NitroPascal. `LangShell` reads `#` as a comment only at a word start since mini-spec-tool `#45`, so `${#x}`, `$#` and `a#b` no longer swallow the rest of a line.
  - [x] ~~**5.3 — tables built here: C, C++, Java, HTML, Markdown, CSS, Emacs Lisp.**~~ **LANDED (2026-09-29 — `#93`.)** Three C-family tables (Java with text blocks), HTML reading its scripts and stylesheets, and Emacs Lisp (`.el`, needed by nuterm) — see [traceability.md](done/traceability.md) Decisions.
  - [x] ~~**5.4 — languages defined in the configuration.**~~ **LANDED (2026-09-29 — `#93`.)** `BracketLang` / `IndentLang` field for field in TOML, with an example in the skill directory; needs `#94` (TOML) first.
  - [x] ~~**5.5 — C++ raw strings.**~~ **LANDED (2026-09-29 — `#93`.)** `R"delim( … )delim"`, through simple-dom's `CloseRegex`: a closer whose named capture groups must equal the opener's (landed in mini-spec-tool as `#43`, 2026-09-25). Needs the simple-dom version bump — see [traceability.md](done/traceability.md) Decisions.
  - [x] ~~**5.6 — Lua long brackets.**~~ **DISCHARGED (2026-09-25 — mini-spec-tool `#44`.)** `[==[ … ]==]` and `--[==[ … ]==]` at every level, in simple-dom's `LangLua`. Before it, `[=[` was not a string at all (their measurement): `end` inside a level-n string or comment closed real groups, and a level-1 comment's later lines parsed as code. Reaches this tool with the simple-dom version bump.
  - [x] ~~**5.7 — Emacs Lisp character literals.**~~ **LANDED (2026-09-29 — `#93`.)** `?(`, `?\)` and the like: a group opening only at a token start, through simple-dom's `BeforeOpen` (landed in mini-spec-tool as `#45`, 2026-09-27). Any restricted group listing it in `AllowedInner` names it by its literal opener `?` or its exact `OpenRegex` text.
  - [x] ~~**5.8 — languages chosen by path, glob or shebang, not only extension.**~~ **LANDED (2026-10-08 — `#104`.)** Asked by ark `requests/ms-filename-lang.md` — see body.
- [ ] **Item 6 — `specs/*.md`.** **OPEN (not queued.)** Scope to settle — see body.
- [ ] **Item 7 — retire the old `parser` wrappers.** **OPEN (not queued.)** End-state to settle — see body.
- [ ] **Item 8 — explicit anchors for numeric cross-references.** **OPEN (not queued.)** Asked by ark; scope to settle — see body.

## Decisions

**DECIDED (Bill, 2026-09-18): one sdom model per file; sections are typed views, not
separate parses.** The user thinks in files, and annotation and round-trip are
whole-file operations — an annotated design.md cannot be two independent parses
stitched back together, and the user never thought of design.md as two files. So
design.md is one model with Gaps / Artifacts / Intent views, the same shape
`TraceabilityComment` already uses (`CRC`/`Seq`/`Test`/`Refs`/`Description` as views
over one node). This is why Item 4 is one item, not two.

**DECIDED (Bill, 2026-09-18): a view is an order-independent re-granulation pass over
one base parse, applied lazily.** The file is parsed once into a base DOM; each view
(Gaps, Artifacts, Intent) is a pass that splits nodes and rehomes them into inserted
view-nodes — the re-granulation the readers already do (`FindTraceComments`,
`FindDecls`, `Comments`), boundaries moving while bytes and provenance do not. The
required property is **confluence**: starting from the base parse and applying any
subset of views in any order yields the same DOM. That is what makes annotation over
any combination of views well-defined, and what lets a consumer **apply only the views
it needs** — impl-query applies the ref view alone, a gaps report applies Gaps alone,
neither pays for the other.

What must hold is confluence. **How** we get it today is the cheap way — views over
non-overlapping regions, so no two passes contend for the same nodes — but that is a
current simplifying choice, **not a property of the model**. Overlapping views are
possible (a syntax-highlighting view interleaving with declaration re-homing;
`sdom.DeclarationName`'s `Text` node retargeting to a text-behavior interface that
several views share), and nothing here forecloses them; we have simply not earned the
need, so we do not build for it yet. Confluence fails *silently* — order-dependence is
intermittent and reads as working — so Item 4 owes a fire alarm that applies the views
in several orders and asserts an identical DOM. This is uniform across file kinds:
`Comments` is already such a pass over the code base parse.

**DECIDED (Bill, 2026-09-18): sub-carves are made lazily, as the conversion reaches
each item.** Only this master carve and the currently-active sub-carve are live at
once; a finished sub-carve moves to `done/` and this carve points there. That keeps the
live-carve count small, which is the whole point of a carve.

## Item 4 — design.md

The target is **one `minispecsdom` model of the design.md file**, with `Gaps()`,
`Artifacts()` and `Intent()` as typed views over the shared node tree — not the
present split, where `minispecsdom.ParseGaps` and `parser.ParseArtifacts` parse the
same file independently. The satellite design files (crc-, seq-, test-, ui-) are
separate files with their own readers; the Artifacts manifest is design.md's index of
them.

**4.1 — Gaps view.** Gaps parsing is on sdom (`ParseGaps`), but as a *standalone* parse
of the gaps region, not a view over a whole-design.md model. Reaching the one-model
target means the Artifacts reader (4.5) and the Gaps reader share one parse; whether
that re-homes `ParseGaps` or wraps it is a call for whoever lands 4.5. *Settled at `#136`: re-homed — `Gaps` shares `ParseDesign`'s one parse through a pointer, and `ParseGaps(src)` is `ParseDesign(src).Gaps()`.*

**4.5 — the Artifacts manifest.** The remaining design.md section still on the old
parser. It carries the item↔code checkboxes, so its conversion is where the one-model
design.md actually lands — 4.1 folds in here.

## Item 5 — code files (traceability)

The code-comment reader `minispecsdom.Comments` / `TraceabilityComment` is **written and
tested but wired to nothing**; `validate` and `query` still harvest inline `Rn` refs
through the regex `parser.ParseTraceability`. Converting code files = wire `Comments`
into the harvest and retire `ParseTraceability`. This is also the reader that unlocks
positioned harvest (`file:line`), ref rewriting, and the reverse lookup ark asked for —
so the traceability sub-problem is a carve of its own: [traceability.md](done/traceability.md).

**5.8 — languages chosen by path, glob or shebang.** The harvest picks a table by extension
only, so an extensionless script is reported as not read and its refs never count. Measured by
ark 2026-10-07 in the frictionless repo: `install/linkapp` (bash, named by its installer) carries
`R85, R184–R188`, `validate` notes `no language for`, and the project had to file an `I` gap for
a reader limitation. Ark asks for a configured language to name files by exact path or glob as
well as by extension, and optionally a shebang fallback (`#!/bin/bash`, `#!/usr/bin/env
python3`) onto the built-in tables. Both forks are settled below.

**DECIDED (Bill, 2026-10-08): no GPL dependency — the shebang reader is our own.**
`github.com/liamg/magic` was considered: its FreeDesktop shared-mime-info table does carry
interpreter-line rules (`/bin/bash`, `#!/usr/bin/python3`, `/bin/env lua`), but it is GPL-2.0
and mini-spec is MIT, and Bill rules GPL out. It would also have covered only the fallback, not
the path and glob mapping, and its content heuristics (`def` → Ruby, `function` → Lua) would
pick a wrong comment syntax silently. `github.com/deitch/magic` (Apache-2.0) was considered
next: its only rule set is Linux kernel images, with importing `file(1)`'s rules still a TODO,
so it cannot name a script at all.

**DECIDED (Bill, 2026-10-08): the shebang fallback is in scope, and in-house.** It reads a real
interpreter line only — `#!`, the interpreter's base name, the next word under `env`, version
suffixes stripped — mapped onto the built-in tables; an unmapped interpreter stays "not read".
**DECIDED (Bill, 2026-10-08): one `files` field of globs.** `files = ["install/linkapp",
"bin/*"]` on a `[[languages]]` entry, matched against the repository-relative path with Go's
`path.Match` (no `**`); an exact path is a glob with no metacharacters. An entry giving only
`name` and `files` for a built-in language (`name = "shell"`) attaches files to that table
without redefining it. Ark's own case may need no configuration at all: `install/linkapp`
opens with `#!/bin/bash`, which the shebang reader maps to Shell.

## Item 6 — `specs/*.md`

`@undecided:` (resolution: settle when reached) — do specs need structural sdom reading
at all? Today specs are indexed and their `**Source:**` links checked; there may be
little document structure to model. Decide the scope before opening the item.

## Item 7 — retire the old `parser` wrappers

`@undecided:` (resolution: decide when Items 4–6 are near done) — with every kind on
sdom, the old `parser` package is only a file-path wrapper over `minispecsdom`. The
end-state could retire the wrappers (consumers call `minispecsdom` and own their file
IO), or keep them as a deliberate file-IO adapter. Not a decision to force now; named so
it is not lost.

## Item 8 — explicit anchors for numeric cross-references

@ark-request-ref: doc-anchor-convention

Ark (2026-09-22) adopted an explicit HTML anchor above each numbered section of its specs,
designs and carves — `<a id="3"></a>` on its own line, a blank line, then `## Part 3: …` — so
that a link like `carves/windows-support.md#3` resolves when rendered. GitHub's generated
slugs (`#part-3-…`) never equal a bare number, so without the anchor a numeric link lands at
the top of the file. Ark suggests mini-spec adopt the convention for its own spec and design
documents.

*Measured here 2026-10-08:* this repository's `carves/`, `tool/specs/` and `tool/design/` hold
**no** markdown link to a numeric fragment and **no** `<a id>` anchor. Cross-references here
are backtick pointers — `` `carves/x.md#3.2` ``, read by the markdown reader's `Pointers()`
and `query refs` — which a renderer never makes a link, so the convention would change nothing
they do. Where fragments are checked today: a code comment's `Seq: seq-x.md#1.4` against the
diagram's step numbers (R97). A markdown link's `#fragment` is split off (`Path`, `Fragment`)
and never resolved; a fragment-only link is listed as `local`, not checked.

`@undecided:` (resolution: settle when queued) — three questions, in order:

1. **Does mini-spec want rendered navigation at all?** If cross-references stay backtick
   pointers, the anchors serve only a reader on GitHub, and the decision is the convention
   alone (Bill's, in the skill's format docs), with no tool work.
2. **If so, which documents carry them** — carve parts, spec sections, sequence steps — and
   does `trajectory-format.md` mandate the anchor above every part heading?
3. **Should the tool check or write them?** A checker would resolve a link's fragment against
   the target's `<a id>` anchors (the classification `query links` already does by path, one
   level deeper); a writer would add the anchor when a part is minted. Either one reads the
   document through sdom, which is why the part sits in this carve: an `<a id>` line must read
   as an anchor, not as stray HTML or an unread line, in every reader that meets it.

