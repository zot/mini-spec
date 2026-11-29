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

- [x] ~~**Item 1 — a bare dunder is refused, or allowed on purpose (`O42`).**~~ **LANDED (2026-11-29 — `#126`.)**
- [x] ~~**Item 2 — a multi-line status is refused in a sentence, before the read-back (`O43`).**~~ **LANDED (2026-11-29 — `#127`.)**
- [x] ~~**Item 3 — the mini-spec skill's own text passes the rule.**~~ **LANDED (2026-11-29 — `#128`.)**

## Decisions

**DECIDED (Bill, 2026-11-29): a bare `__identifier__` stays bold; nothing is refused**
(Item 1, `O42`). Counted through the rule's own scan over 10,564 markdown files in `~/work`:
247 pairs with a single identifier inside, every one deliberate bold in third-party docs
(`- __ref__: …`, `__Note__:`), and none a real dunder or in a mini-spec project. The 75 real
dunders found sit in backticks or code blocks. A refusal would have fired only on intended
bold; one can be added if a lost literal is ever seen.

**DECIDED (Bill, 2026-11-29): refuse a line break up front, and make the read-back speak in a
sentence** (Item 2, `O43`) — not an entry that carries several lines. `trajectory-format.md`
puts the title and status inside the item's heading and `Next:` on a line of its own, so
carrying a second line would change the format and every reader of it. Reproduced first: all
three of `add-item`'s slots, inline or by file, failed the same way. Now R603 (the door) and
R604 (the read-back names the field, and an entry never prints its nodes).

**Item 3's scope, widened (Daneel, 2026-11-29, under Bill's rule of 2026-10-26 that backquoting
applies to every markdown file we write).** Counted with the real check over the 14 markdown
files a release ships, not by eye: 9 refused lines in 4 files, where the elaboration below names
2. Beside its two, `SKILL.md` held two bare globs; `trajectory-format.md` closed bold and italic
with one `***` run; `.claude/agents/coder.md` held a bare `apps/*` and `ui-*`; and the generated
`.cursor/rules/mini-spec.mdc` carried `SKILL.md`'s four. All fixed, the rules regenerated, and
the recount is 0 of 14.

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

These are carved in [gaps-2026-0929.md](../gaps-2026-0929.md) and stay there; `#106` moved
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
