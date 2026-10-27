# Markdown Delimiters

The markdown the tool reads is markdown the project owns, so the tool can hold it to one
narrow shape for emphasis and refuse everything else. **Outside code spans, fences and HTML
comments, a `*`, `**`, `_` or `__` run is allowed only where it is bold or italics, and every
other run is refused, naming the file, the line and the fix.**

## Why refuse rather than read leniently

A delimiter that is not emphasis makes the reader skip or misread its line, and says nothing.
A quoted glob such as `"src/**"` opens what the reader takes for bold; a lone `*` pairs with a
later one into italics; a backslash path outside backticks does the same harm in the
design-document readers. Measured 2026-10-26: 13 lines of ark's `design/test-Matcher.md` not
read, every one of them a line like these; and by injection into copies of this repository's
trajectory files and `carves/sdom.md`, a glob in a carve's status block took the real part line
after it too, and `validate trajectory` named only the done entry that claimed that part, as an
orphan.

**A balance check cannot be the guard.** Two globs on one line, `"src/**" or "lib/**"`, pair
into a bold group whose body is the text between them. Nothing is unclosed, nothing is
demoted, and the line is still misread. The diagnostic goes silent at the moment the damage
happens, so the rule is about the shape of each run, and balance is checked beside it.

**Every refusal is rephrasable.** Backticks are a universal escape: a glob, a path, a quoted
literal, an identifier or a delimiter itself goes in a code span, and a backtick inside one
takes a longer run. A false refusal costs one rephrase; a false acceptance costs a line read
wrong in silence. So the rule is strict, and compatibility with documents written before it is
not a goal (Bill, 2026-10-26): an agent migrates a project by fixing what `validate` names and
running it again.

## Where it applies

- `validate`: every markdown file under the design root's `specs/` and `design/`, parsed or not.
- `validate trajectory`: the pending, current and done files, and every carve, `done/` included.
- **Every verb that writes prose into one of those files** refuses a payload the rule refuses,
  before anything is written, with the same report: `pending add-item`, `start` and `finish`,
  `update pulled`, `add-gap`, `retire`, `add-req`, and any prose slot added later.

Text inside a code span, a fenced block or an HTML comment is exempt: no reader treats it as
markup.

## The rule

A run is a maximal sequence of `*` or `_` characters. Exempt from the rule: a list bullet (a
`*` that begins its line after indentation and is followed by a space), a thematic break (a
line of three or more of one marker, spaces allowed between), and a `_` run with a letter or
digit on both sides. An intraword `_` is plain text: no reader treats it as emphasis — the
markdown base has no `_` group, and CommonMark never opens one there — and refusing it
refused the tool's own `**Code:**` paths, 277 field lines in this repository's designs alone
(Bill, 2026-10-26). An intraword `*` is refused, because the base does pair `foo*bar*`.

1. **The run is one marker, at most two long.** `***`, `___` and a mix such as `*_` are refused.
2. **The run is an opener or a closer.**
   - An *opener* has a space, a tab, a line start, `(`, `[`, `~` or a dash before it, and
     anything but whitespace or a line end after it.
   - A *closer* has anything but whitespace or a line start before it, and a space, a tab, a
     line end, `~`, a dash, or one of `. , ; : ! ? ) ]` after it — and that punctuation is
     itself followed by whitespace, the line end or more of it, so `**Title**.` closes and
     `**x**.md` does not.

   So a quote, `/`, `\`, a letter, a digit or `]` touching the outer side is refused: that
   catches `"*.md"` and `*.txt` wherever they sit, `src/**`, `"**Requirements:**"`, `foo*bar*` and
   `map[string]*T`.
3. **Every allowed run pairs** with a run of the same marker and length in the same paragraph.
   A lone opener-shaped `*` with nothing after it to close it is refused, as the readers already
   report it.
4. **A backslash outside a code span is refused** in every file, though only the
   design-document readers misread it today: one rule for every file is simpler to keep than
   two.

Quoted text is not analysed further. A delimiter touching a quote is refused by rule 2, which
covers every quoted case measured; bold wholly inside a quotation, `"a **b** c"`, is read
correctly and passes.

## The report

Baby food: an agent that knows nothing but the message can make the fix.

```
design/requirements.md:94: 2 markdown delimiters or backslashes that are not bold, italics or code
    - **R33:** Default paths: design/, src/, crc-*.md, seq-*.md
                                                 ^         ^
  1. `*` pairs with nothing in its paragraph: a lone marker pairs with a later one and misreads the text between.
  2. `*` pairs with nothing in its paragraph: a lone marker pairs with a later one and misreads the text between.
  Fix: put the literals in backticks:  - **R33:** Default paths: design/, src/, `crc-*.md`, `seq-*.md`
  Note: if `*` is prose rather than part of a literal, remove it instead.
```

- **One block per line**, however many runs it refuses: the `file:line`, the line, a caret under
  every refused run, one reason per run naming the characters either side, and **one fix line
  rewriting every token that can be wrapped**. A spec heading written with six escapes costs one
  of the twenty slots, not six. A line longer than 100 runes is shown as a window reaching 40
  either side of its refused runs, with an ellipsis at each cut end, so a long gap line does not
  bury its caret.
- **The fix wraps the smallest whitespace-delimited token** holding each run, less trailing
  sentence punctuation and any closing bracket the token does not open: in `crc-*.md,` the comma
  is prose. A token already holding a backtick cannot be wrapped and gets a note saying to
  rephrase or use a longer run; an unpaired run is wrapped with a note that a marker which is
  prose may be removed instead.
- **One reason sentence per kind**: intraword, a bad neighbour, too long or mixed, unpaired, a
  backslash.
- **Capped at 20 blocks per run**, in file and line order, then one line saying how many more
  refusals, on how many lines, in how many files, and to fix these and run again. A weak agent
  loses the thread in a wall of seven hundred blocks; twenty, fix, rerun is a loop it can follow.
  `--json` lists every refusal, uncapped, each with a fix of its own.
- **Refusals are issues**, so the command exits 1. They are listed under their own heading in
  the issues, ahead of the findings that read through the same documents, since a misread line
  is a likely explanation for them.

A verb refusing a payload prints the same block, naming the slot and the payload's own line,
and writes nothing.

## Measured before it was written

2026-10-26, across the seven mini-spec projects under `~/work` (992 files, 68,640 runs): 1,894
runs refused on 1,459 lines under the first draft of this rule. 1,809 of them were the intraword
`_` of a bare identifier or a field's path, which is why an intraword `_` is no longer a run; the
rest are bare Go types, globs, bold touching a quote, and four `***` runs. Strikethrough around bold,
`~~**Item 1**~~`, is the carve status format, which is why `~` is an allowed neighbour.
