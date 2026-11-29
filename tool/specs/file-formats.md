# File Format Inventory

**Status:** Summary spec. Indexes every file the tool reads or writes, with a link to the per-feature spec that owns each format. No new behavior is defined here — when this file and an owning spec disagree, the owning spec wins.

**Maintenance:** When you add, change, or retire a file format the tool handles, update this file by hand. Mini-spec's normal anchoring does not catch drift here.

**Every markdown format below shares one constraint:** outside code spans, fences and HTML comments, a `*` or `_` run is bold or italics and nothing else, and a backslash is refused — [markdown-delimiters.md](markdown-delimiters.md). It covers `specs/`, `design/`, the trajectory files and the carves.

## Design files (`design/`)

| File | Purpose | Owning spec(s) |
|---|---|---|
| `design.md` — Artifacts section | Inventory of design files paired with the code files that implement them. Inline-checkbox form: `- [x] crc-Foo.md → src/foo.go`. | [config.md](config.md) (canonical format), [validate.md](validate.md) (structural rules), [queries.md](queries.md) (`query artifacts`) |
| `design.md` — Gaps section | Open issues raised during design. Each line: `- [ ] S1: description` or `- A1: description` (no checkbox for `A`/`T` types), nested to any depth. Read and written through `minispecsdom`'s gaps reader (R326). | [updates.md](updates.md) (`add-gap`, `resolve-gap`, `approve-gap`), [validate.md](validate.md) (structural rules), [migrations/complete/001-migration-and-retirement.md](migrations/complete/001-migration-and-retirement.md) (no-checkbox `A`/`T` form, `Tn` retirement entries) |
| `requirements.md` | Requirements grouped by feature with source-spec backref, read and written through `minispecsdom`'s requirements reader (R326). Each requirement: `- **R5:** text` or `- **R5:** (inferred) text`. Retired form: `- **~~R5:~~** (Retired T1 — see R10) text`. | [validate.md](validate.md) (parse and format rules), [phase.md](phase.md) (`phase requirements`), [migrations/complete/001-migration-and-retirement.md](migrations/complete/001-migration-and-retirement.md) (retired form) |
| `crc-*.md` | CRC card. Heading sets class name; `**Requirements:** R1, R3, R7` line links to requirements (a range such as `R5-8` names every member); optional `## Sequences` section lists related `seq-*.md` files. | [crc-schema.md](crc-schema.md) (the reader: name, field, sections), [validate.md](validate.md) (Requirements field rules, Sequences validation), [updates.md](updates.md) (`add-ref`, `remove-ref`) |
| `seq-*.md` | Sequence diagram. Optional dotted-number anchors (`1.`, `1.1`, `1.1.1.`, `2.3.2a`) within tree/UML/lane drawings or prose step lists; a segment may carry one letter, for an insertion or an alternative. Numbering is opt-in per file; once present it must be contiguous from `1.` per diagram. | [seq-schema.md](seq-schema.md) (the reader: steps, order, contiguity), [overview.md](overview.md) (numbering), [validate.md](validate.md) (numbering rules, anchor resolution) |
| `ui-*.md`, `manifest-*.md` | Other design artifacts. Tool tracks presence/listing only — content is not parsed. | [validate.md](validate.md)
| `.minispec/backup/census-cache.md` | Machine-local and git-ignored: one line per alarm site — `` - `<repo-relative file>:<symbol>` <extent hash> <YYYY-MM-DD or never> `` — the census's cached history walks, keyed by the hash of the site's code in HEAD. Safe to delete. | [validate.md](validate.md) |
| `test-*.md` | Test designs, read through `minispecsdom`'s test-document reader: `## Test:` entries with the five alarm fields (`**Fire alarm:**`, `**Inject:**`, `**Pulled:**`, `**Code:**`, `**Alarm:**`) and the `@alarm-hash:` tag `update pulled` writes beside a record; written by `update pulled`, `update inject`, `update number-alarms`, `update adopt-fingerprints`. | [queries.md](queries.md), [updates.md](updates.md) (Artifacts manifest completeness) |

## Spec files (`specs/`)

| File | Purpose | Owning spec(s) |
|---|---|---|
| `specs/*.md` | Per-feature specs. Referenced from `requirements.md` via `**Source:** specs/foo.md`. Tool validates the path resolves; content is free-form. | [validate.md](validate.md) (Spec Source Validation), [phase.md](phase.md) (`phase spec`) |
| `specs/deleted.md` | Tombstone registry for specs deleted outright — each entry names the dead spec, a one-line description of what it covered, and the requirement numbers it owned. Keeps those (retired) requirements' `**Source:**` resolving. A convention, not a format the tool parses. | [validate.md](validate.md) (Spec Source Validation, missing-Source repairs) |
| `specs/migrations/*.md` | In-flight migration specs (non-recursive). Listed by `query migrations`. Content is free-form. | [migrations/complete/001-migration-and-retirement.md](migrations/complete/001-migration-and-retirement.md) (`query migrations`) |
| `specs/migrations/complete/<NNN>-*.md` | Completed migrations, renumbered in landing order. `update migration-complete` performs the move. | [migrations/complete/001-migration-and-retirement.md](migrations/complete/001-migration-and-retirement.md) (`update migration-complete`, Source migration-completion fallback) |

## Code files

| Format | Purpose | Owning spec(s) |
|---|---|---|
| Traceability comment | A comment like `// CRC: crc-Foo.md \| Seq: seq-bar.md#1.2 \| R5, R12` in code files listed under Artifacts, in any comment form the file's language has. `\|`-separated fields in any order, at most one each of `CRC:`, `Seq:`, `Test:` and a requirement list, then an optional description after `--`, `—`, `:`, or a `.` directly after the requirement list. Every such comment supplies its refs, a Seq-only or bare `// R5: desc` included, with `Rn-Rm` ranges expanded; a comment the grammar does not wholly read (`// see R5`) does not count. | [traceability-comment.md](traceability-comment.md) (grammar, languages, harvest), [validate.md](validate.md) (Traceability Comments, Sequence Anchor Validation, Implementation Coverage), [queries.md](queries.md) (`query traceability`, `query comment-patterns`) |

## Configuration & metadata

| File | Purpose | Owning spec(s) |
|---|---|---|
| `.minispec/config.toml` | **Repository** config, at the repository root. Same schema as below, plus `track` (`none` / `private-trajectory` / `all`), which only this scope carries. Settings shared by every design root beneath it. Where the repository root is also a design root, this is that design root's config too. Created only by `minispec init`. | [config.md](config.md) (Config Scopes), [initialization.md](initialization.md) (`track`, creation) |
| `.minispec/backup/` | The backup slot: copies of the three trajectory files as they stood before the most recent trajectory mutation, beside `stamp` — one word, `changed`, `reverted` or `replayed`. Written and read only by `internal/backup`; git-ignored, and `init` writes that ignore line. | [backup.md](backup.md), [initialization.md](initialization.md) |
| `.gitignore` (top level) | Not a tool format, but a file the tool **writes**: `init` adds the `.minispec/backup` line, and under `track: private-trajectory` the trajectory filenames. `--repair` reconciles it with `track`. Read on every non-trivial run via `git check-ignore`. | [initialization.md](initialization.md) |
| `PENDING.md`, `CURRENT.md`, `DONE.md` (repository root) | The trajectory files. Mandated location, no config key. Read and written by `internal/minispecsdom` — [pending-schema.md](pending-schema.md), [current-schema.md](current-schema.md), [done-schema.md](done-schema.md); carves by [carve-schema.md](carve-schema.md). The tool checks their ignore state against `track`, reads item IDs from the pending and done files for `query next-id item`, and **writes** all three through the `pending` verbs — the queue entry, the `## Active` section, the done entry — over `minispecsdom`'s `minispecsdom` readers, by temp-file-and-rename. **The format is owned by the skill** — `trajectory-format.md` is normative for every shape; the tool consumes it and never restates it. | [initialization.md](initialization.md), [repository-root.md](repository-root.md) (markers), [queries.md](queries.md) (`next-id`), [queue-items.md](queue-items.md) (the verbs) |
| `.claude/skills/mini-spec/languages-example.toml` | Not read by the tool: an example `[[languages]]` configuration (C, C++, Java, Go, Python) shipped with the skill, to copy from. | [config.md](config.md) (Languages) |
| `.minispec.toml` | Optional **design-root** config, TOML: `design_dir`, `src_dir`, `code_extensions`, and `[[languages]]` definitions mirroring sdom's `BracketLang` field for field, each naming extensions, `files` path patterns, or both — or attaching `files` to a built-in table by name; an unknown key is an error, and `comment_patterns` and `comment_closers` are named as retired. States only what differs from the repository config. **At the repository root this file is an error, with no exception.** | [config.md](config.md) (Config Scopes) |
| `.claude/skills/mini-spec/README.md` | Skill version source. `check-version` reads the `Version:` line, looking under the **repository root** first, then `~/`. | [config.md](config.md) (Version section), [repository-root.md](repository-root.md) |
