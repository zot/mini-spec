// CRC: crc-Validate.md | Test: test-Validate.md | R658
package validate

import (
	"os"
	"path/filepath"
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

// CRC: crc-Validate.md | Test: test-Validate.md | R662
// A UI anchor that does not resolve is reported; one that does is not.
func TestAUIAnchorThatDoesNotResolveIsReported(t *testing.T) {
	root := t.TempDir()
	design := filepath.Join(root, "design")
	if err := os.Mkdir(design, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, design, "requirements.md", "# Requirements\n\n## Feature: f\n**Source:** specs/f.md\n\n- **R1:** a thing\n")
	write(t, design, "design.md", "# Design\n\n## Artifacts\n\n- [x] crc-A.md → `a.go`\n- [x] ui-a.md\n\n## Gaps\n")
	write(t, design, "crc-A.md", "# A\n**Requirements:** R1\n")
	write(t, design, "ui-a.md", "# UI: a\n\n### 1. A\n\n1.1 one element\n")
	write(t, root, "a.go", "// CRC: crc-A.md | UI: ui-a.md#1.1, ui-a.md#1.9, ui-none.md | R1\npackage a\n")
	v := New(&project.Project{RootPath: root, DesignDir: design, SrcDir: filepath.Join(root, "src"), Config: project.DefaultConfig()})
	result, err := v.Run()
	if err != nil {
		t.Fatal(err)
	}
	if got := result.MissingUIFragments["a.go"]; !slices.Equal(got, []string{"ui-a.md#1.9"}) {
		t.Errorf("missing UI anchors %v, want [ui-a.md#1.9]", got)
	}
	if got := result.MissingDesignRefs["a.go"]; !slices.Contains(got, "ui-none.md") || slices.Contains(got, "ui-a.md#1.1") {
		t.Errorf("missing design refs %v, want ui-none.md alone of the UI items", got)
	}
}

// CRC: crc-Validate.md | Test: test-Validate.md | R668
// Bare top-level steps are reported with their line and fix.
func TestBareTopLevelStepsAreReportedWithTheirFix(t *testing.T) {
	dir := designDir(t, map[string]string{"seq-a.md": "# S\n\n```\n1. one\n1.1 two\n3 |--POST--->|\n```\n"})
	v := &Validate{Project: &project.Project{RootPath: dir, DesignDir: dir}}
	result := &ValidationResult{SeqBareSteps: map[string][]string{}, SeqMalformedIDs: map[string][]string{}, SeqNumberingGaps: map[string][]string{}, SeqDuplicateIDs: map[string][]string{}}
	v.validateSeqNumbering(result)
	if got, want := result.SeqBareSteps["seq-a.md"], []string{"line 6: 3 (write 3.)"}; !slices.Equal(got, want) {
		t.Errorf("bare steps %v, want %v", got, want)
	}
}
