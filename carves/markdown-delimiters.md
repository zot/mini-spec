# Carve: markdown delimiters — what the rule left open

> **DRAFT (Daneel, 2026-10-26) — for Bill to edit before its first part is worked.**

`#106` made both validators fail on a markdown special outside backticks and made both
"lines were not read" notes name their lines. Building it and migrating this repository
through it turned up two gaps it does not close, and showed where three older ones stand.
This carve lists them so they are not lost between sessions.

**Provenance.** `#106`, 2026-10-26, from ark's request `ark-to-minispec-specials`. `O42` was
found writing the checker's tests; `O43` when a test fixture for the verb refusal used a
two-line status.

**The gaps stay the record.** Each part names the gap it discharges; the gap is resolved
when the part lands (`pending finish --resolve`), so `design.md` and this carve never hold
two open copies of one fact.

## Status

- [ ] **Item 1 — a bare dunder is refused, or allowed on purpose (`O42`).** **OPEN (not queued.)**
- [ ] **Item 2 — a multi-line status is refused in a sentence, before the read-back (`O43`).** **OPEN (not queued.)**
- [ ] **Item 3 — the mini-spec skill's own text passes the rule.** **OPEN (not queued.)**

## Items

**Item 1** (`O42`). An intraword `_` is plain text only with a letter or digit on both sides
(R559), so `__init__` at a word boundary reads as an opener and a closer that pair: the
readers see bold around `init`, and nothing is refused. Not measured on a corpus. The choice
is Bill's: refuse a `__` pair whose content is a single identifier with no space, or keep it
as bold an author may have meant. Measure first — count bare dunders across `~/work`, the
way the intraword `_` decision was counted (1,809 of the first draft's 1,894 refusals).

**Item 2** (`O43`). `pending add-item --status-file` with two lines fails `Pending.Place`'s
read-back, because only the first line reads back, and the refusal prints the entry's
internal fields and pointers (`head:0x…`). Nothing is written, so it is safe; but the
message gives an agent nothing to act on, which breaks the baby-food rule `#106` held its
own output to. Repair: refuse a multi-line status up front, naming the line, or make the
entry able to carry one.

**Item 3** (no gap). Bill, 2026-10-26: backquoting applies to every markdown file we write,
not only those the tool reads. `.claude/skills/mini-spec/SKILL.md` still holds two
quoted-bold lines — its description line and an example of the requirement format. The tool
does not read the skill, so nothing reports them; fix them by hand, then regenerate the
Cursor rules (`python3 tool/gen_cursor_rule.py`).

## Where the older gaps stand

These are carved in [gaps-2026-0929.md](gaps-2026-0929.md) and stay there; `#106` moved
each of them.

- **`O35` (its Item 3.3).** Measured again at `#106`: 24 column-0 body bullets of
  `#100`–`#104` in the done file, hand-repaired. Filed again in error as `O41`, now resolved
  into `O35`. The delimiter refusal does not catch it, since such a line holds no refused run.
- **`O25` (its Item 3.1).** The gap's own example, a lone `*` in a status, is now refused at
  the verb (R572), before `Place` sees it. `Place` itself still accepts text that grows
  `Unread`, so the gap stands for every other shape and every other caller.
- **`O22` (its Item 2).** Left out of `#106` on purpose: the design-document readers still
  do not report an unclosed backtick run, fence or `<!--`. The unread note now names its
  lines, which narrows how far one can hide, but not whether it is reported.
- **`O23` (its Item 4).** `add-gap` and `retire` now refuse a misread payload, but still take
  it only as an argument, so `"$(cat file)"` is still the way to pass it.

## Not parts

- **Other projects will fail `validate` when they upgrade.** ark, microfts2, frictionless,
  preserveWhatsApp and ui-engine all keep markdown the new rule may refuse. The output is
  written to be fixed in the loop — twenty blocks, fix, rerun — but each project should hear
  it before the release reaches them, not from a red run.
- **The example design root has no `requirements.md`.** It predates `#106`, and `validate`
  is not run there.
