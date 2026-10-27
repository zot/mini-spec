# Delimiters
**Requirements:** R557, R558, R559, R560, R561, R562, R563, R564, R565, R567, R568, R569, R570, R571

The delimiter rule over one markdown document, and the report an agent fixes from. It reads a
document's source and returns every refusal; it writes nothing. Both validators and every
prose-writing verb ask it the same question, so a payload refused at the door is exactly what
`validate` would refuse on its next run.

**It takes its exemptions from the readers' own parse.** It embeds
[Markdown](crc-Markdown.md)'s `markdownDoc`, so a code span or a fence is whatever the base
parse made a `code` group — the readers and the checker cannot disagree about what is code,
because there is one parse. HTML comments are not a base group, so the checker removes
`<!-- … -->` from the text outside code itself. Everything else is a lexical scan of what
remains, deliberately: the rule is about the bytes beside each run, which no reader's pairing
can be trusted to report, since two faux-bold globs pair cleanly.

## Knows
- openBefore: the characters allowed before an opener — space, tab, `(`, `[`, `~`, a dash —
  plus the line start (R561)
- closeAfter: the characters allowed after a closer — space, tab, `~`, a dash,
  `. , ; : ! ? ) ]` — plus the line end; punctuation there must itself be followed by
  whitespace, the line end or more of it, which is what refuses `*.md` and `**x**.md` (R562)
- Refusal: one refused run or backslash — its line and 1-based column, the run, the kind
  (`intraword`, `neighbour`, `long`, `mixed`, `unpaired`, `backslash`), the characters before
  and after it, the source line, and the fix
- DelimiterReport: the refusals of one command run, each with its file, in file, line and
  column order

## Does
- CheckDelimiters(src): parse with the markdown base, mark every code group's extent and every
  HTML comment as exempt, and scan each line of the rest. A list bullet, a thematic break and an
  intraword `_` are skipped (R559); a run longer than two or mixing markers is refused (R560); a run neither
  opener- nor closer-shaped is refused, its kind `intraword` for a `*` whose neighbours are both
  letters or digits and `neighbour` otherwise (R563); a backslash is refused (R565). Returns the refusals
  in line and column order
- pair(paragraph): every run the shape rule allowed, paired within its paragraph — lines up to
  a blank line, the bound the base's emphasis group uses — by marker and length. An
  opener-shaped run pushes; a closer-shaped run pops the matching key if one is open and is
  unpaired otherwise; a run of both shapes closes when it can and opens when it cannot; what is
  open at the paragraph's end is unpaired (R564)
- tokenSpan(text, run): the smallest whitespace-delimited token holding the run, less trailing
  sentence punctuation and any closing bracket the token does not open (R568)
- fix(refusal): one refusal's own repair, carried in its JSON: the line with its token wrapped
  in backticks; a token holding a backtick, and an unpaired run, say what to do instead (R568)
- lineBlock(file, refusals): the baby-food block for **one line**, however many runs it
  refuses — `file:line: <header>`, the line or a window 40 runes either side of its runs when
  it is longer than 100, a caret under every run counted in runes, one reason per run, one
  `Fix:` line wrapping every wrappable token, and a `Note:` for what cannot be wrapped or may
  only need removing (R567, R568, R569)
- Report.Text(limit): the first `limit` lines' blocks — 20 from both validators — then one line:
  how many more refusals, on how many lines, in how many files, and to fix these and run again
  (R570)
- JSON: the report marshals as every refusal, uncapped, with its file, line, column, run, kind,
  neighbours, text and fix (R571)

## Collaborators
- Markdown: the base parse and the code-group extents
- Validate, TrajectoryValidate: run it over their documents and print the report as an issue
- CLI: runs it over each prose payload before a verb writes

## Sequences
- seq-validate.md
- seq-validate-trajectory.md
