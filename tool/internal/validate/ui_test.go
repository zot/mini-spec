// CRC: crc-Validate.md | Test: test-Validate.md | R658
package validate

import (
	"slices"
	"testing"

	"github.com/zot/minispec/internal/project"
)

// Every UI file's numbering findings are reported, one entry per file; a clean file is not named.
func TestEveryUIFilesNumberingFindingsAreReported(t *testing.T) {
	dir := designDir(t, map[string]string{
		"ui-a.md":        "# A\n\n### 1. One\n\n1.1 a\n1.3 c\n1.3 again\n\n4.1 orphan\n",
		"manifest-ui.md": "# M\n\n### 1. Shell\n\n```\n│ box │ ← 1.7\n```\n\n1.1 a\n",
		"ui-clean.md":    "# C\n\n### 1. Fine\n\n1.1 a\n1.2 b\n",
	})
	v := &Validate{Project: &project.Project{RootPath: dir, DesignDir: dir}}
	result := &ValidationResult{UINumbering: map[string][]string{}}
	v.validateUINumbering(result)
	if got, want := result.UINumbering["ui-a.md"], []string{"gap 1.2", "gap 2", "gap 3", "duplicate 1.3", "unheaded 4.1"}; !slices.Equal(got, want) {
		t.Errorf("ui-a.md %v, want %v", got, want)
	}
	if got, want := result.UINumbering["manifest-ui.md"], []string{"dangling callout 1.7 at line 6"}; !slices.Equal(got, want) {
		t.Errorf("manifest-ui.md %v, want %v", got, want)
	}
	if _, named := result.UINumbering["ui-clean.md"]; named || len(result.UINumbering) != 2 {
		t.Errorf("findings %v; ui-clean.md should not be named", result.UINumbering)
	}
}
