# Test Design: Delimiters
**Source:** crc-Delimiters.md

## Test: bold and italics in every shape the tool writes pass
**Purpose:** R561, R562
**Input:** `## 98. **Title**.`; `**Code:** x.go`; `- [x] ~~**Item 1 — a part.**~~ **LANDED (2026-10-26.)**`; `a (*aside*) and **b**, c`; `— **x** —`; `**a *b* c**`; `**LANDED (`abc`)**`
**Expected:** no refusals
**Refs:** crc-Delimiters.md
**Code:** internal/minispecsdom/delimiters_test.go
**Alarm:** 1
**Fire alarm:** drop `~` from the characters allowed before an opener and after a closer. Red: the strike line is refused twice, as `neighbour` on `~` either side of its bold.
**Inject:** internal/minispecsdom/delimiters.go:classify
@alarm-hash: 2e53d1772442f636
**Pulled:** 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `classify`: with `~` excluded before an opener and after a closer, the strike line is refused as `neighbour` twice; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with `classify` refusing `~` beside an opener or closer, `TestDelimitersAllowWhatTheToolWrites` refuses the strike line as `[**:neighbour **:neighbour]`; restore byte-clean

## Test: each refused shape is named by its kind
**Purpose:** R560, R563
**Input:** one line each: `pattern="src/**" x`; `reads "*.md" files`; `foo*bar*`; `m map[string]*T`; `Split search_exclude now`; `**Code:** internal/x_test.go`; `***x***`; `a *_x_* b`
**Expected:** `neighbour` for the glob, the quoted `*.md` (its `.` is followed by a letter) and the Go type; `intraword` for `foo*bar*`'s first run, and `unpaired` for its second, a closer with nothing open; nothing for `search_exclude` or the `**Code:**` path, whose `_` is intraword; `long` for both `***`; `mixed` for both `*_` and `_*`; each with its line, rune column and the characters either side
**Refs:** crc-Delimiters.md
**Code:** internal/minispecsdom/delimiters_test.go

## Test: two faux-bold globs on one line are both refused
**Purpose:** R563, R564
**Input:** `the matcher takes "src/**" or "lib/**" and returns`
**Expected:** two refusals, both `neighbour`, at the two runs; none `unpaired`
**Refs:** crc-Delimiters.md
**Code:** internal/minispecsdom/delimiters_test.go
**Alarm:** 2
**Fire alarm:** let `classify` allow any run and leave the decision to `pair` — the balance check alone, the design this rule replaces. Red: zero refusals, because the two runs pair into bold around `" or "lib/`.
**Inject:** internal/minispecsdom/delimiters.go:classify
@alarm-hash: 2e53d1772442f636
**Pulled:** 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `classify`: with every run allowed and `pair` deciding alone, `two globs that pair into bold must both be refused by shape: []`; a sibling test panicked in `rewrite` on the same injection, collateral; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with `classify` making every run both opener and closer, `TestDelimitersRefuseTwoFauxBoldGlobs` gets zero refusals (the globs pair into bold), and the fix test panics indexing a refusal that no longer exists; restore byte-clean

## Test: code, fences, comments, bullets and breaks are exempt
**Purpose:** R557, R559
**Input:** a document holding `` `src/**` `` and ``` `` a `*` b `` ``` in prose; a fenced block holding `x = a*b` and `"**/*.md"`; `<!-- CRC: crc-x.md | foo_bar -->`; a `* item` bullet indented two spaces; a `***` thematic break
**Expected:** no refusals
**Refs:** crc-Delimiters.md
**Code:** internal/minispecsdom/delimiters_test.go
**Alarm:** 3
**Fire alarm:** skip marking HTML comments exempt. Red: `foo_bar` inside the comment is refused as `intraword`.
**Inject:** internal/minispecsdom/delimiters.go:exempt
@alarm-hash: 365360a5a54f28b5
**Pulled:** 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `exempt`: with HTML comments no longer masked, `exempt text was refused: [*:intraword]`; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with the HTML-comment loop in `exempt` never entered, the exempt test refuses `foo_bar` in the comment as `[*:intraword]` at line 8; restore byte-clean

## Test: pairing is by marker and length within a paragraph
**Purpose:** R564
**Input:** paragraph A: `a **b` / `c** d`; paragraph B: `a **b`, a blank line, `c** d`; paragraph C: `it is *really` alone
**Expected:** A passes — a pair across a line break; B refuses both runs as `unpaired`; C refuses the `*` as `unpaired`
**Refs:** crc-Delimiters.md
**Code:** internal/minispecsdom/delimiters_test.go
**Alarm:** 4
**Fire alarm:** let a paragraph run past a blank line. Red: B's two runs pair and nothing is refused.
**Inject:** internal/minispecsdom/delimiters.go:CheckDelimiters
@alarm-hash: deaddeb63fa3e997
**Pulled:** 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `CheckDelimiters`: with a blank line no longer ending the paragraph, `a pair across a blank line must refuse both runs: []`; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: injected at `CheckDelimiters`, not `pair`, since the blank-line break lives there and the site was moved: with a blank line no longer ending the paragraph, `a pair across a blank line must refuse both runs: []`; restore byte-clean

## Test: a backslash outside code is refused
**Purpose:** R565
**Input:** `keep it at C:\t172\docs`; `` keep it at `C:\t172\docs` ``
**Expected:** the first line refused twice as `backslash`; the second passes
**Refs:** crc-Delimiters.md
**Code:** internal/minispecsdom/delimiters_test.go

## Test: the fix wraps the smallest token, or says what to do instead
**Purpose:** R568
**Input:** `the m map[string]*T type`; ``` `` see a*b` alone `` ``` — the line `see a*b` followed by one backtick and ` alone`, which opens nothing; `it is *really` alone
**Expected:** the first fix line reads ``the m `map[string]*T` type``; the second says the token holds a backtick and to rephrase with a longer run; the third says to remove the run or backquote the literal it belongs to
**Refs:** crc-Delimiters.md
**Code:** internal/minispecsdom/delimiters_test.go
**Alarm:** 5
**Fire alarm:** wrap the run alone instead of its token. Red: the first fix reads ``the m map[string]`*`T type``.
**Inject:** internal/minispecsdom/delimiters.go:fix
@alarm-hash: f81fa94462dff198
**Pulled:** 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `fix`: with the run wrapped alone, the fix reads `the m map[string]` then the backquoted run then `T type`; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with `fix` wrapping the run alone, the first fix reads ``the m map[string]`*`T type``; restore byte-clean

## Test: the block puts the caret under the run
**Purpose:** R567, R569
**Input:** `— a "src/**" glob`, whose em dash is three bytes and one rune, refused in file `x.md` at line 4
**Expected:** a header `x.md:4: …`, the line indented four spaces, a caret line whose `^^` sits under the two `*` counted in runes, the `neighbour` reason naming `/` before and `"` after, and a `Fix:` line wrapping the quoted glob
**Refs:** crc-Delimiters.md
**Code:** internal/minispecsdom/delimiters_test.go
**Alarm:** 6
**Fire alarm:** compute the caret's indent from the byte column. Red: the caret sits two columns right of the run.
**Inject:** internal/minispecsdom/delimiters.go:carets
@alarm-hash: 3732eacb58f6b5d1
**Pulled:** 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `carets`: with the indent counted in bytes, the caret sits two columns right of the run; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with `carets` indenting by byte rather than rune, the caret sits two columns right, 15 spaces where 13 are wanted; restore byte-clean

## Test: one block per line, every token fixed, long lines windowed
**Purpose:** R567, R568
**Input:** `- **R33:** Default paths: design/, crc-*.md, seq-*.md`; a 300-rune line with `map[string]*T` in its middle
**Expected:** one block for R33 with two carets, reasons numbered 1 and 2, and one fix line wrapping `crc-*.md` and `seq-*.md` with the comma left outside; the long line shown as a window with an ellipsis at each end, at most 40 runes either side, the caret under the `*`, and the fix wrapping `map[string]*T`
**Refs:** crc-Delimiters.md
**Code:** internal/minispecsdom/delimiters_test.go
**Alarm:** 7
**Fire alarm:** stop trimming trailing punctuation from the token. Red: the R33 fix wraps `` `crc-*.md,` `` with the comma inside.
**Inject:** internal/minispecsdom/delimiters.go:tokenSpan
@alarm-hash: ffa9449f7c9d2d10
**Pulled:** 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `tokenSpan`: with trailing punctuation kept, the R33 fix wraps the comma inside the token; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with `tokenSpan` trimming no trailing punctuation, the R33 fix wraps `` `crc-*.md,` `` with the comma inside, and a heading rewrite fails too; restore byte-clean

## Test: the report caps at 20 and says how much is left
**Purpose:** R570, R571
**Input:** 25 refusals across three files, given out of order
**Expected:** `Text(20)` prints 20 blocks in file, line and column order, then `… 5 more refusals on 5 lines in 2 files; fix these and run again.`; the JSON lists all 25
**Refs:** crc-Delimiters.md
**Code:** internal/minispecsdom/delimiters_test.go
**Alarm:** 8
**Fire alarm:** print in the order given rather than sorted. Red: the first block is not the lowest file and line.
**Inject:** internal/minispecsdom/delimiters.go:DelimiterReport.Text
@alarm-hash: 49e6cdd5f65c2400
**Pulled:** 2026-10-30 — rang, by delegation in a worktree at the `#107` commit, evidence read by hand, after `#106` changed `DelimiterReport.Text`: with refusals printed in the order given rather than sorted, `the first block must be the lowest file and line`; restore clean *Earlier —* 2026-10-26 — rang, by hand after simplification at `#106`: with `DelimiterReport.Text` keeping the given order, `the first block must be the lowest file and line`, and the trailer is wrong; restore byte-clean
