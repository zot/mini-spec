package validate

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/zot/minispec/internal/project"
)

// CRC: crc-Validate.md | Seq: seq-validate.md | R577, R578
// Every category, wanted alone, reports exactly what a full run reports. A category computed
// by a skipped stage would read empty — and empty reads as clean — so the fixture fills every
// category the expensive stages compute, and the test says so before comparing.
func TestEveryCategoryAloneMatchesTheFullRun(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	root := t.TempDir()
	design := filepath.Join(root, "design")
	write := func(rel, body string) {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("specs/f.md", "# F\n")
	write("design/requirements.md", "# Requirements\n\n## Feature: f\n**Source:** specs/f.md\n\n- **R1:** a thing\n- **R2:** another\n- **R3:** designed, never implemented\n")
	write("design/crc-A.md", "# A\n**Requirements:** R1, R2, R3\n")
	write("design/test-A.md", "# Test Design: A\n**Source:** crc-A.md\n\n## Test: a site that names nothing\n**Purpose:** R1\n**Code:** a.go\n**Fire alarm:** break it\n**Inject:** a.go:Missing\n**Pulled:** 2026-01-01 — rang\n")
	write("design/seq-a.md", "# Sequence: a\n**Requirements:** R1\n\n```\n1. one step\n1.1. its child\n```\n")
	write("design/design.md", "# Design\n\n## Artifacts\n\n- [x] crc-A.md → `a.go`, `b.go`, `x.zig`\n- [x] test-A.md\n- [x] seq-a.md\n- [x] ui-a.md\n\n## Gaps\n")
	// a.go: a ref to a card that does not exist, and to a step its sequence does not have.
	write("a.go", "// CRC: crc-Nope.md | Seq: seq-a.md#9 | UI: ui-a.md#9.1 | R1\npackage a\n\nfunc Present() {}\n")
	write("design/ui-a.md", "# UI: a\n\n### 1. A\n\n1.1 one element\n")
	// b.go: no CRC field at all; x.zig: no language for it.
	write("b.go", "// R2: annotated, never governed\npackage a\n")
	write("x.zig", "const x = 1;\n")
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-qm", "f"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	proj := &project.Project{RootPath: root, DesignDir: design, SrcDir: filepath.Join(root, "src"), Config: project.DefaultConfig()}
	full, err := New(proj).Run()
	if err != nil {
		t.Fatal(err)
	}
	// The comparison below can only fail if the expensive stages had something to find.
	fv := reflect.ValueOf(full).Elem()
	for _, c := range append([]string{"VoidedAlarms"}, harvestCategories...) {
		if fv.FieldByName(c).Len() == 0 {
			t.Fatalf("the fixture leaves %s empty, so this test could not see it skipped", c)
		}
	}
	for i := 0; i < fv.NumField(); i++ {
		field := fv.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		name := field.Name
		v := New(proj)
		v.Wants = map[string]bool{name: true}
		scoped, err := v.Run()
		if err != nil {
			t.Fatal(err)
		}
		got := reflect.ValueOf(scoped).Elem().Field(i).Interface()
		if want := fv.Field(i).Interface(); !reflect.DeepEqual(got, want) {
			t.Errorf("%s wanted alone reads %v; the full run reads %v — a stage it needs was skipped", name, got, want)
		}
	}
}

// CRC: crc-Validate.md | R580
// With a writer, every stage reports as it finishes and the run ends with a total; a stage the
// caller's categories do not need reports skipped.
func TestTimingNamesEveryStageAndTheSkippedOnes(t *testing.T) {
	root := t.TempDir()
	design := filepath.Join(root, "design")
	if err := os.MkdirAll(design, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"requirements.md": "# Requirements\n\n## Feature: f\n**Source:** specs/f.md\n\n- **R1:** a thing\n",
		"design.md":       "# Design\n\n## Artifacts\n\n## Gaps\n",
	} {
		if err := os.WriteFile(filepath.Join(design, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	proj := &project.Project{RootPath: root, DesignDir: design, SrcDir: filepath.Join(root, "src"), Config: project.DefaultConfig()}
	var out strings.Builder
	v := New(proj)
	v.Timing = &out
	v.Wants = map[string]bool{"DuplicateReqs": true}
	if _, err := v.Run(); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, stage := range []string{"requirements", "crc cards", "gaps", "coverage", "artifacts", "sequence numbering", "reader agreement", "delimiters", "total"} {
		if !strings.Contains(got, "timing  "+stage+" ") {
			t.Errorf("no timing line for %q:\n%s", stage, got)
		}
	}
	for _, stage := range []string{"harvest", "census"} {
		if !regexp.MustCompile(`timing  ` + stage + ` +skipped`).MatchString(got) {
			t.Errorf("%s is not reported skipped under a scoped run:\n%s", stage, got)
		}
	}
}
