// CRC: crc-CLI.md | Seq: seq-alarm-freshness.md#6.1, seq-alarm-freshness.md#6.5 | R674
package cli

import (
	"strings"
	"testing"
)

// A file no pass reads is reported in its place, the file after it is still listed, and the exit
// is 1 — so a list of files is never cut short by its first bad one.
func TestQueryDeclsReportsEveryFile(t *testing.T) {
	alarmProject(t)
	code := 0
	out := captureStdout(t, func() {
		code = (&CLI{}).runQuery([]string{"decls", "design/design.md", "subject.go"})
	})
	if code != 1 {
		t.Errorf("exit %d with an unreadable file in the list; want 1", code)
	}
	for _, want := range []string{
		"design/design.md\n  error: no declaration pass reads .md files\n",
		"subject.go (Go)\n  3-5  Guard\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}
