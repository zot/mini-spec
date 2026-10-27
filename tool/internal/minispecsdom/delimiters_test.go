package minispecsdom

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// CRC: crc-Delimiters.md | Test: test-Delimiters.md | R557-R571
// kinds is each refusal as `run:kind`, in order, for a compact comparison.
func kinds(rs []Refusal) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Run + ":" + r.Kind
	}
	return out
}

// Test: test-Delimiters.md | R561, R562
func TestDelimitersAllowWhatTheToolWrites(t *testing.T) {
	for _, line := range []string{
		"## 98. **Title**.",
		"**Code:** x.go",
		"- [x] ~~**Item 1 — a part.**~~ **LANDED (2026-10-26.)**",
		"a (*aside*) and **b**, c",
		"— **x** —",
		"**a *b* c**",
		"**LANDED (`abc`)**",
		"see [**the carve**](carves/x.md) first",
		"~~**x**.~~ done",
		"**what is mandatory; the task list is *how*, not *what*.** The fallback", // the bold opens on the line before in the done file
	} {
		if got := CheckDelimiters(line + "\n"); len(got) != 0 {
			t.Errorf("%q was refused: %v", line, kinds(got))
		}
	}
}

// Test: test-Delimiters.md | R560, R563
func TestDelimitersNameEachRefusedShape(t *testing.T) {
	cases := []struct {
		line string
		want []string
	}{
		{`pattern="src/**" x`, []string{"**:neighbour"}},
		{`reads "*.md" files`, []string{"*:neighbour"}},
		{"foo*bar*", []string{"*:intraword", "*:unpaired"}},
		{"m map[string]*T", []string{"*:neighbour"}},
		{"Split search_exclude now", nil},
		{"**Code:** internal/x_test.go", nil},
		{"***x***", []string{"***:long", "***:long"}},
		{"a *_x_* b", []string{"*_:mixed", "_*:mixed"}},
	}
	for _, c := range cases {
		got := kinds(CheckDelimiters(c.line + "\n"))
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: got %v, want %v", c.line, got, c.want)
		}
	}
	r := CheckDelimiters("é \"src/**\" x\n")
	if len(r) != 1 || r[0].Column != 8 || r[0].Before != "/" || r[0].After != `"` || r[0].Line != 1 {
		t.Errorf("the glob's position and neighbours are wrong: %+v", r)
	}
}

// Test: test-Delimiters.md | R563, R564
func TestDelimitersRefuseTwoFauxBoldGlobs(t *testing.T) {
	got := kinds(CheckDelimiters(`the matcher takes "src/**" or "lib/**" and returns` + "\n"))
	if !slices.Equal(got, []string{"**:neighbour", "**:neighbour"}) {
		t.Errorf("two globs that pair into bold must both be refused by shape: %v", got)
	}
}

// Test: test-Delimiters.md | R557, R559
func TestDelimitersExemptCodeCommentsBulletsAndBreaks(t *testing.T) {
	src := strings.Join([]string{
		"prose with `src/**` and `` a `*` b `` in it",
		"",
		"```",
		"x = a*b",
		`"**/*.md"`,
		"```",
		"",
		"<!-- CRC: crc-x.md | foo_bar and a*b -->",
		"",
		"  * item",
		"",
		"***",
		"",
	}, "\n")
	if got := CheckDelimiters(src); len(got) != 0 {
		t.Errorf("exempt text was refused: %v at lines %v", kinds(got), refusedLines(got))
	}
}

func refusedLines(rs []Refusal) []int {
	out := make([]int, len(rs))
	for i, r := range rs {
		out[i] = r.Line
	}
	return out
}

// Test: test-Delimiters.md | R564
func TestDelimitersPairWithinAParagraph(t *testing.T) {
	if got := CheckDelimiters("a **b\nc** d\n"); len(got) != 0 {
		t.Errorf("a pair across a line break was refused: %v", kinds(got))
	}
	got := CheckDelimiters("a **b\n\nc** d\n")
	if !slices.Equal(kinds(got), []string{"**:unpaired", "**:unpaired"}) || got[0].Line != 1 || got[1].Line != 3 {
		t.Errorf("a pair across a blank line must refuse both runs: %v at %v", kinds(got), refusedLines(got))
	}
	if got := kinds(CheckDelimiters("it is *really\n")); !slices.Equal(got, []string{"*:unpaired"}) {
		t.Errorf("a lone opener must be unpaired: %v", got)
	}
}

// Test: test-Delimiters.md | R565
func TestDelimitersRefuseABackslashOutsideCode(t *testing.T) {
	if got := kinds(CheckDelimiters(`keep it at C:\t172\docs` + "\n")); !slices.Equal(got, []string{`\:backslash`, `\:backslash`}) {
		t.Errorf("bare backslashes: %v", got)
	}
	if got := CheckDelimiters("keep it at `C:\\t172\\docs`\n"); len(got) != 0 {
		t.Errorf("backslashes in code were refused: %v", kinds(got))
	}
}

// Test: test-Delimiters.md | R568
func TestDelimitersFixTheSmallestToken(t *testing.T) {
	r := CheckDelimiters("the m map[string]*T type\n")
	if len(r) != 1 || !strings.HasSuffix(r[0].Fix, "the m `map[string]*T` type") {
		t.Errorf("the fix should wrap the token: %+v", r)
	}
	r = CheckDelimiters("see a*b` alone\n")
	if len(r) != 1 || !strings.Contains(r[0].Fix, "holds a backtick") {
		t.Errorf("a token holding a backtick must not be wrapped: %+v", r)
	}
	r = CheckDelimiters("it is *really\n")
	if len(r) != 1 || !strings.HasPrefix(r[0].Fix, "remove the marker") {
		t.Errorf("an unpaired run's fix must offer removal: %+v", r)
	}
	for line, want := range map[string]string{
		`**Input:** crc-Store.md with "**Requirements:** R1, R3"`: "**Input:** crc-Store.md with `**Requirements:** R1, R3`",
		`## minispec update pulled \<doc\>#\<n\> --body-file x`:   "## minispec update pulled `<doc>#<n>` --body-file x",
		`## minispec update inject \<file:symbol\>[, ...]`:        "## minispec update inject `<file:symbol>`[, ...]",
	} {
		rs := CheckDelimiters(line + "\n")
		got, _, _ := rewrite(rs, 0)
		if got != want {
			t.Errorf("rewrite of %q:\n got %q\nwant %q", line, got, want)
		}
	}
	r = CheckDelimiters("you and **countable**\". Here\n")
	if block := lineBlock("p.md", r); strings.Contains(block, "Fix:") || !strings.Contains(block, "emphasis touching a quotation mark") {
		t.Errorf("bold glued to a quote is prose, and wrapping it would make it code:\n%s", block)
	}
	r = CheckDelimiters("***Sealed*** was retired\n")
	if len(r) != 2 || !strings.Contains(r[0].Fix, "use `**` for bold or `*` for italics") || strings.Contains(lineBlock("x.md", r), "Fix:") {
		t.Errorf("a run too long is emphasis chosen wrongly, not a literal to wrap: %+v", r)
	}
}

// Test: test-Delimiters.md | R567, R569
func TestDelimitersBlockPutsTheCaretUnderTheRun(t *testing.T) {
	r := CheckDelimiters("— a \"src/**\" glob\n")
	if len(r) != 1 {
		t.Fatalf("want one refusal, got %v", kinds(r))
	}
	r[0].Line = 4
	got := strings.Split(lineBlock("x.md", r), "\n")
	want := []string{
		"x.md:4: a markdown delimiter that is not bold or italics",
		"    — a \"src/**\" glob",
		"             ^^",
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("block line %d:\n got %q\nwant %q", i, got[i], w)
		}
	}
	if !strings.Contains(got[3], "`/` before it and `\"` after it") || got[4] != "  Fix: put the literals in backticks:  — a `src/**` glob" {
		t.Errorf("reason or fix line wrong:\n%s", strings.Join(got, "\n"))
	}
}

// Test: test-Delimiters.md | R567, R568
func TestDelimitersOneBlockPerLine(t *testing.T) {
	r := CheckDelimiters("- **R33:** Default paths: design/, crc-*.md, seq-*.md\n")
	got := strings.Split(lineBlock("r.md", r), "\n")
	if got[0] != "r.md:1: 2 markdown delimiters or backslashes that are not bold, italics or code" ||
		got[2] != caretsUnder(got[1], "crc-*", "seq-*") ||
		!strings.HasPrefix(got[3], "  1–2. ") ||
		got[4] != "  Fix: put the literals in backticks:  - **R33:** Default paths: design/, `crc-*.md`, `seq-*.md`" {
		t.Errorf("one line, one block, both runs fixed and the comma left out:\n%s", strings.Join(got, "\n"))
	}
	long := strings.Repeat("word ", 30) + "the m map[string]*T type " + strings.Repeat("tail ", 30)
	got = strings.Split(lineBlock("l.md", CheckDelimiters(long+"\n")), "\n")
	if !strings.HasPrefix(got[1], "    …") || !strings.HasSuffix(got[1], "…") || utf8.RuneCountInString(got[1]) > 4+2+2*windowRunes+3 ||
		got[2] != caretsUnder(got[1], "]*") || !strings.Contains(got[4], "`map[string]*T`") {
		t.Errorf("a long line is shown as a window with the caret under its run:\n%s", strings.Join(got, "\n"))
	}
}

// Test: test-Delimiters.md | R570, R571
func TestDelimiterReportCapsAndCounts(t *testing.T) {
	var d DelimiterReport
	for f, n := range map[string]int{"d.md": 2, "a.md": 10, "c.md": 3, "b.md": 10} {
		var src strings.Builder
		for i := n; i > 0; i-- {
			fmt.Fprintf(&src, "line %d has foo*bar here\n\n", i)
		}
		d.Add(f, CheckDelimiters(src.String()))
	}
	if len(d) != 25 {
		t.Fatalf("want 25 refusals, got %d", len(d))
	}
	text := d.Text(20)
	if n := strings.Count(text, ": a markdown delimiter"); n != 20 {
		t.Errorf("want 20 blocks, got %d", n)
	}
	if !strings.HasPrefix(text, "a.md:1:") {
		t.Errorf("the first block must be the lowest file and line:\n%.80s", text)
	}
	if !strings.Contains(text, "… 5 more refusals on 5 lines in 2 files; fix these and run again.") {
		t.Errorf("missing or wrong trailer:\n%s", text[len(text)-120:])
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var back []map[string]any
	if err := json.Unmarshal(b, &back); err != nil || len(back) != 25 || back[0]["file"] == "" || back[0]["kind"] != "intraword" {
		t.Errorf("JSON must list every refusal with its fields: %v %.200s", err, b)
	}
}

// caretsUnder is the caret line a block should print under shown: a `^` under the `*` that
// ends each of the given prefixes, counted in runes.
func caretsUnder(shown string, prefixes ...string) string {
	runes := []rune(shown)
	line := []rune(strings.Repeat(" ", len(runes)))
	from := 0
	for _, p := range prefixes {
		i := strings.Index(string(runes[from:]), p)
		at := from + utf8.RuneCountInString(string(runes[from:])[:i]) + utf8.RuneCountInString(p) - 1
		line[at] = '^'
		from = at + 1
	}
	return strings.TrimRight(string(line), " ")
}
