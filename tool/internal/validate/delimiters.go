package validate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/zot/minispec/internal/minispecsdom"
)

// reportLimit is how many refusals or unread lines a text report prints before it says how
// many more there are. Twenty, fix, rerun is a loop a weak agent can follow. R570, R573, R574
const reportLimit = 20

// CRC: crc-Validate.md | R573, R574
//
// UnreadLine is one line a reader could not read: its file, its 1-based line, and the
// reader's reason or the line's own text.
type UnreadLine struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// unreadLines pairs one file's unread list with its name.
func unreadLines(file string, unread []minispecsdom.Unread) []UnreadLine {
	out := make([]UnreadLine, len(unread))
	for i, u := range unread {
		out[i] = UnreadLine{file, u.Line, u.Text}
	}
	return out
}

// CRC: crc-Validate.md | R573, R574
//
// unreadNoteText is the coverage note both validators print: each unread line as
// `file:line  text`, at most reportLimit of them, then how many more in how many files. A
// count per file named no line, and finding 13 lines from one cost ark four rounds of
// bisecting.
func unreadNoteText(lines []UnreadLine, why string) string {
	if len(lines) == 0 {
		return ""
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "note: %d line(s) were not read — %s\n", len(lines), why)
	for i, u := range lines {
		if i == reportLimit {
			files := map[string]bool{}
			for _, rest := range lines[reportLimit:] {
				files[rest.File] = true
			}
			fmt.Fprintf(&sb, "      … %d more in %d file(s); `--json` lists every one.\n", len(lines)-reportLimit, len(files))
			break
		}
		fmt.Fprintf(&sb, "      %s:%d  %s\n", u.File, u.Line, shorten(u.Text))
	}
	return sb.String()
}

// CRC: crc-Validate.md | Seq: seq-validate.md | R557, R566
//
// checkDelimiters holds every markdown file under specs/ and design/ to the delimiter rule,
// parsed by a reader or not. Paths are reported relative to the design root.
func (v *Validate) checkDelimiters(result *ValidationResult) {
	for _, dir := range []string{v.Project.SpecsDir(), v.Project.DesignDir} {
		for _, path := range markdownUnder(dir) {
			delimitFile(&result.Delimiters, v.Project.RootPath, path)
		}
	}
}

// markdownUnder lists every `.md` file beneath dir, recursively, in walk order.
func markdownUnder(dir string) []string {
	var out []string
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".md") {
			out = append(out, path)
		}
		return nil
	})
	return out
}

// delimitFile adds one file's refusals to the report, named relative to root. An unreadable
// file is skipped: whether it exists is another check's question.
func delimitFile(report *minispecsdom.DelimiterReport, root, path string) {
	src, err := os.ReadFile(path)
	if err != nil {
		return
	}
	name, err := filepath.Rel(root, path)
	if err != nil {
		name = path
	}
	report.Add(name, minispecsdom.CheckDelimiters(string(src)))
}

// delimiterSection is the refusals as the first issue section, each block indented under its
// heading.
func delimiterSection(report minispecsdom.DelimiterReport) string {
	if len(report) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("  markdown delimiters:\n")
	for _, line := range strings.SplitAfter(report.Text(reportLimit), "\n") {
		if line != "" {
			sb.WriteString("    " + line)
		}
	}
	return sb.String()
}

// shownRunes is how much of an unread line the note shows; a 600-character body bullet would
// bury the rest of the list, and the file and line are what a reader acts on.
const shownRunes = 100

func shorten(s string) string {
	r := []rune(s)
	if len(r) <= shownRunes {
		return s
	}
	return string(r[:shownRunes]) + "…"
}
