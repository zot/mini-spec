// CRC: crc-Renumber.md | R635, R636, R637, R638, R639, R640
package update

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zot/minispec/internal/minispecsdom"
	"github.com/zot/minispec/internal/project"
)

const renumberSeq = "# Sequence: x\n\n```text\n1.  start\n1.1 a\n1.2 b\n   1.2.1 c\n1.3 d\n```\n"

// renumberRoot is a committed repository: a sequence file, code citing it in a comment and in a
// string literal, a spec citing a step it has and one it lacks, and two history documents.
func renumberRoot(t *testing.T, extra map[string]string) (*Update, string) {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"design/seq-x.md":  renumberSeq,
		"x.go":             "package x\n\n// CRC: crc-X.md | Seq: seq-x.md#1.2.1, seq-x.md#1.3\nfunc f() string { return \"seq-x.md#1.2\" }\n",
		"specs/a.md":       "See seq-x.md#1.2 and seq-x.md#1.2.7.\n",
		"DONE.md":          "- landed seq-x.md#1.2\n",
		"carves/done/c.md": "kept seq-x.md#1.2\n",
		"carves/c.md":      "a live carve: seq-x.md#1.1\n",
	}
	for name, body := range extra {
		files[name] = body
	}
	for name, body := range files {
		p := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitInit(t, root, ".")
	git(t, root, "commit", "-qm", "fixture")
	return &Update{Project: &project.Project{RootPath: root, DesignDir: filepath.Join(root, "design")}}, root
}

func git(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func stepIDs(src string) []string {
	var ids []string
	for _, st := range minispecsdom.ParseSeq(src).Steps() {
		ids = append(ids, st.ID)
	}
	return ids
}

// CRC: crc-Renumber.md | Test: test-Renumber.md | R635, R636, R637
// The steps and every reference move; history and code outside comments stay.
func TestTheStepsAndEveryReferenceMove(t *testing.T) {
	u, root := renumberRoot(t, nil)
	rep, err := u.Renumber(root, "seq-x.md", "", "1.2", false)
	if err != nil {
		t.Fatal(err)
	}
	if got := stepIDs(readFile(t, filepath.Join(root, "design/seq-x.md"))); !slices.Equal(got, []string{"1", "1.1", "1.3", "1.3.1", "1.4"}) {
		t.Errorf("steps = %v", got)
	}
	code := readFile(t, filepath.Join(root, "x.go"))
	if !strings.Contains(code, "Seq: seq-x.md#1.3.1, seq-x.md#1.4\n") || !strings.Contains(code, `"seq-x.md#1.2"`) {
		t.Errorf("x.go = %q", code)
	}
	if got := readFile(t, filepath.Join(root, "specs/a.md")); got != "See seq-x.md#1.3 and seq-x.md#1.2.7.\n" {
		t.Errorf("specs/a.md = %q", got)
	}
	if readFile(t, filepath.Join(root, "DONE.md")) != "- landed seq-x.md#1.2\n" || readFile(t, filepath.Join(root, "carves/done/c.md")) != "kept seq-x.md#1.2\n" {
		t.Error("history was rewritten")
	}
	if len(rep.Kept) != 2 || len(rep.NotFound) != 1 || rep.NotFound[0].Old != "seq-x.md#1.2.7" || len(rep.Rewritten) != 3 {
		t.Errorf("kept %v, not found %v, rewritten %v", rep.Kept, rep.NotFound, rep.Rewritten)
	}
}

// CRC: crc-Renumber.md | Test: test-Renumber.md | R638
// Only what another branch added since its merge base refuses.
func TestOnlyWhatAnotherBranchAddedRefuses(t *testing.T) {
	u, root := renumberRoot(t, nil)
	git(t, root, "branch", "carry")
	git(t, root, "checkout", "-q", "-b", "adds")
	os.WriteFile(filepath.Join(root, "specs/b.md"), []byte("new work on seq-x.md#1.3\n"), 0o644)
	git(t, root, "add", "specs/b.md")
	git(t, root, "commit", "-qm", "adds")
	git(t, root, "checkout", "-q", "-")
	before := treeHash(t, root)
	_, err := u.Renumber(root, "seq-x.md", "", "1.2", false)
	var refused *BranchCitationsError
	if !errors.As(err, &refused) || len(refused.Citations) != 1 || refused.Citations[0].Where != "adds" ||
		refused.Citations[0].File != "specs/b.md" || refused.Citations[0].Line != 1 {
		t.Fatalf("Renumber = %v, want a refusal naming adds alone", err)
	}
	if after := treeHash(t, root); !mapsEqual(before, after) {
		t.Error("a refused renumber wrote")
	}
	git(t, root, "branch", "-D", "-q", "adds")
	if _, err := u.Renumber(root, "seq-x.md", "", "1.2", false); err != nil {
		t.Errorf("with adds gone: %v", err)
	}
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// CRC: crc-Renumber.md | Test: test-Renumber.md | R639
// A refusal anywhere writes nothing anywhere.
func TestARenumberRefusalWritesNothingAnywhere(t *testing.T) {
	u, root := renumberRoot(t, nil)
	spec := filepath.Join(root, "specs/a.md")
	renumberBeforeWrite = func() { os.WriteFile(spec, []byte("edited meanwhile: seq-x.md#1.2\n"), 0o644) }
	defer func() { renumberBeforeWrite = func() {} }()
	_, err := u.Renumber(root, "seq-x.md", "", "1.2", false)
	if err == nil || !strings.Contains(err.Error(), "specs/a.md changed") {
		t.Fatalf("Renumber = %v, want a refusal naming specs/a.md", err)
	}
	if readFile(t, filepath.Join(root, "design/seq-x.md")) != renumberSeq || !strings.Contains(readFile(t, filepath.Join(root, "x.go")), "seq-x.md#1.2.1, seq-x.md#1.3\n") {
		t.Error("a file was written before the refusal")
	}
}

// CRC: crc-Renumber.md | Test: test-Renumber.md | R640
// The report lists every width change, and a dry run writes nothing.
func TestTheReportListsEveryWidthChangeAndADryRunWritesNothing(t *testing.T) {
	u, root := renumberRoot(t, map[string]string{"design/seq-y.md": "# Y\n\n```\n1. s\n1.9   wide\n1.9 tight\n```\n"})
	before := treeHash(t, root)
	dry, err := u.Renumber(root, "seq-y.md", "1.9=1.10", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if after := treeHash(t, root); !mapsEqual(before, after) {
		t.Error("a dry run wrote")
	}
	wet, err := u.Renumber(root, "seq-y.md", "1.9=1.10", "", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, rep := range []*RenumberReport{dry, wet} {
		if len(rep.Absorbed) != 1 || len(rep.Unabsorbed) != 1 || rep.Unabsorbed[0].New != "1.10 tight" || !rep.Unabsorbed[0].InFence {
			t.Errorf("dry %v: absorbed %v, unabsorbed %v", rep.DryRun, rep.Absorbed, rep.Unabsorbed)
		}
	}
	if got := readFile(t, filepath.Join(root, "design/seq-y.md")); got != "# Y\n\n```\n1. s\n1.10  wide\n1.10 tight\n```\n" {
		t.Errorf("seq-y.md = %q", got)
	}
}

const uiRenumberFixture = "# UI: a\n\n### 1. A\n\n```\n┌────────────┐\n│ 1.2 total  │ ← 1.2\n└────────────┘\n```\n\n1.1 one\n1.2 two\n1.3 three\n"

// CRC: crc-Renumber.md | Test: test-Renumber.md | R664
// A UI layout renumbers its prose and leaves its drawing alone; a citation of it moves too.
func TestAUILayoutRenumbersItsProseAndLeavesItsDrawingAlone(t *testing.T) {
	u, root := renumberRoot(t, map[string]string{"design/ui-a.md": uiRenumberFixture, "specs/b.md": "see ui-a.md#1.2\n"})
	if _, err := u.Renumber(root, "ui-a.md", "", "1.2", false); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, filepath.Join(root, "design/ui-a.md"))
	if !strings.Contains(got, "│ 1.2 total  │") || !strings.Contains(got, "1.1 one\n1.3 two\n1.4 three\n") {
		t.Errorf("ui-a.md:\n%s", got)
	}
	if readFile(t, filepath.Join(root, "specs/b.md")) != "see ui-a.md#1.3\n" {
		t.Errorf("specs/b.md = %q", readFile(t, filepath.Join(root, "specs/b.md")))
	}
}

// CRC: crc-Renumber.md | Test: test-Renumber.md | R665
// A callout moves with its element and is reported with the references.
func TestACalloutMovesWithItsElement(t *testing.T) {
	u, root := renumberRoot(t, map[string]string{"design/ui-a.md": uiRenumberFixture})
	rep, err := u.Renumber(root, "ui-a.md", "", "1.2", false)
	if err != nil {
		t.Fatal(err)
	}
	got := readFile(t, filepath.Join(root, "design/ui-a.md"))
	if !strings.Contains(got, "│ ← 1.3\n") {
		t.Errorf("the callout did not move:\n%s", got)
	}
	if d := minispecsdom.ParseUI(got).Dangling(); len(d) > 0 {
		t.Errorf("dangling after the renumber: %v", d)
	}
	if !slices.ContainsFunc(rep.Rewritten, func(m CitationMove) bool { return m.Form == "callout" && m.New == "ui-a.md#1.3" }) {
		t.Errorf("rewritten %v lacks the callout", rep.Rewritten)
	}
}

// CRC: crc-Renumber.md | Test: test-UISdom.md | R669, R665
// A renumber moves every ID of a callout list.
func TestARenumberMovesEveryIDOfACalloutList(t *testing.T) {
	src := "# UI: chips\n\n### 2. Chip Bar\n\n```\n[+ save] | [a x] [...]      ← 2.1, 2.2, 2.3, 2.4\n```\n\n2.1 save\n2.2 load\n2.3 remove\n2.4 overflow\n"
	u, root := renumberRoot(t, map[string]string{"design/ui-c.md": src})
	if _, err := u.Renumber(root, "ui-c.md", "", "2.2", false); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(root, "design/ui-c.md")); !strings.Contains(got, "← 2.1, 2.3, 2.4, 2.5\n") {
		t.Errorf("the list did not move whole:\n%s", got)
	}
}
