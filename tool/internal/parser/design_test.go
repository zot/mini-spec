// CRC: crc-Parser.md | Test: test-Parser.md | R647, R648
package parser

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zot/minispec/internal/minispecsdom"
)

// design.md is read once, and an artifact keeps its entry's mark with or without code files.
func TestDesignIsReadOnceAndAnArtifactKeepsItsMark(t *testing.T) {
	path := filepath.Join(t.TempDir(), "design.md")
	src := "# D\n\n## Artifacts\n\n- [x] crc-A.md → a.go\n- [x] seq-a.md\n- [ ] seq-b.md\n- crc-Old.md\n\n## Gaps\n\n- [ ] O1: one\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := ReadDesign(path)
	if err != nil {
		t.Fatal(err)
	}
	type mark struct {
		file    string
		checked bool
		line    int
	}
	var got []mark
	for _, a := range doc.Artifacts {
		got = append(got, mark{a.DesignFile, a.Checked, a.Line})
	}
	if want := []mark{{"crc-A.md", true, 5}, {"seq-a.md", true, 6}, {"seq-b.md", false, 7}}; !slices.Equal(got, want) {
		t.Errorf("artifacts %v, want %v", got, want)
	}
	arts, _ := ParseArtifacts(path)
	gaps, _ := ParseGaps(path)
	if len(arts) != 3 || len(gaps) != 1 || gaps[0].ID != "O1" || len(doc.Gaps) != 1 {
		t.Errorf("ParseArtifacts %v, ParseGaps %v", arts, gaps)
	}
	if !slices.Contains(doc.Unread, minispecsdom.Unread{Line: 8, Text: "- crc-Old.md"}) {
		t.Errorf("unread %v lacks the nested line at 8", doc.Unread)
	}
}
