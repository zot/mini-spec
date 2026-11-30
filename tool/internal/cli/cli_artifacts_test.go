// CRC: crc-CLI.md | Test: test-CLI.md | R648
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

// `query artifacts` shows an arrowless entry's own mark on a line of its own.
func TestQueryArtifactsShowsAnArrowlessEntrysMark(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{".git", "design"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	body := "# D\n\n## Artifacts\n\n- [x] crc-A.md → a.go\n- [ ] seq-a.md\n"
	if err := os.WriteFile(filepath.Join(dir, "design", "design.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	c := &CLI{}
	out := captureStdout(t, func() {
		if code := c.runQuery([]string{"artifacts"}); code != 0 {
			t.Errorf("query artifacts exited %d", code)
		}
	})
	if want := "crc-A.md\n  [x] a.go\nseq-a.md\n  [ ] (no code files)\n"; out != want {
		t.Errorf("output %q, want %q", out, want)
	}
}
