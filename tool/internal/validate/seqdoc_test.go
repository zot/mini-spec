// CRC: crc-Validate.md | Seq: seq-validate.md | R97, R100, R620
package validate

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/zot/minispec/internal/parser"
	"github.com/zot/minispec/internal/project"
)

func mkSeqProject(t *testing.T, seqFiles map[string]string) *Validate {
	t.Helper()
	root := t.TempDir()
	designDir := filepath.Join(root, "design")
	if err := os.Mkdir(designDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range seqFiles {
		if err := os.WriteFile(filepath.Join(designDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p := &project.Project{
		RootPath:  root,
		DesignDir: designDir,
		SrcDir:    filepath.Join(root, "src"),
		Config:    project.DefaultConfig(),
	}
	return New(p)
}

func TestValidateSeqNumbering_DetectsTreeGap(t *testing.T) {
	v := mkSeqProject(t, map[string]string{
		"seq-foo.md": "```\n1.1. one\n1.3. three\n```\n",
	})
	result := newResult()
	v.validateSeqNumbering(result)
	want := map[string][]string{"seq-foo.md": {"1.2"}}
	if !reflect.DeepEqual(result.SeqNumberingGaps, want) {
		t.Errorf("SeqNumberingGaps = %v, want %v", result.SeqNumberingGaps, want)
	}
}

func TestValidateSeqNumbering_DetectsKGap(t *testing.T) {
	v := mkSeqProject(t, map[string]string{
		"seq-foo.md": "```\n1.1. one\n3.1. three-one\n```\n",
	})
	result := newResult()
	v.validateSeqNumbering(result)
	want := map[string][]string{"seq-foo.md": {"2"}}
	if !reflect.DeepEqual(result.SeqNumberingGaps, want) {
		t.Errorf("SeqNumberingGaps = %v, want %v", result.SeqNumberingGaps, want)
	}
}

func TestValidateSeqNumbering_DetectsDuplicates(t *testing.T) {
	v := mkSeqProject(t, map[string]string{
		"seq-foo.md": "```\n1.1. first\n1.2. second\n1.1. duplicate\n```\n",
	})
	result := newResult()
	v.validateSeqNumbering(result)
	want := map[string][]string{"seq-foo.md": {"1.1"}}
	if !reflect.DeepEqual(result.SeqDuplicateIDs, want) {
		t.Errorf("SeqDuplicateIDs = %v, want %v", result.SeqDuplicateIDs, want)
	}
}

func TestValidateSeqNumbering_SkipsUnnumbered(t *testing.T) {
	v := mkSeqProject(t, map[string]string{
		"seq-uml.md":  "Agent -> Server: do thing\n",
		"seq-tree.md": "```\n1.1. one\n1.2. two\n```\n",
	})
	result := newResult()
	v.validateSeqNumbering(result)
	if len(result.SeqNumberingGaps) != 0 {
		t.Errorf("expected no gaps, got %v", result.SeqNumberingGaps)
	}
	if len(result.SeqDuplicateIDs) != 0 {
		t.Errorf("expected no dupes, got %v", result.SeqDuplicateIDs)
	}
}

func newResult() *ValidationResult {
	return &ValidationResult{
		UnknownCRCRefs:      make(map[string][]string),
		MissingDesignRefs:   make(map[string][]string),
		MissingCRCSequences: make(map[string][]string),
		MissingSeqFragments: make(map[string][]string),
		SeqNumberingGaps:    make(map[string][]string),
		SeqDuplicateIDs:     make(map[string][]string),
		SeqMalformedIDs:     make(map[string][]string),
	}
}

// CRC: crc-Validate.md | Test: test-Validate.md | R620
// Lettered steps count for contiguity: a lettered run stands for its bare number, and a letter
// skipped after a number is a gap.
func TestValidateSeqNumbering_CountsLetters(t *testing.T) {
	v := mkSeqProject(t, map[string]string{
		"seq-alt.md": "```\n1.1. one\n1.2a. healthy\n1.2b. crash\n1.2b.1. pause\n```\n",
		"seq-ins.md": "```\n1.1. one\n1.1a. inserted\n1.1c. skipped b\n1.2. two\n```\n",
	})
	result := newResult()
	v.validateSeqNumbering(result)
	want := map[string][]string{"seq-ins.md": {"1.1b"}}
	if !reflect.DeepEqual(result.SeqNumberingGaps, want) {
		t.Errorf("SeqNumberingGaps = %v, want %v", result.SeqNumberingGaps, want)
	}
}

// CRC: crc-Validate.md | Test: test-Validate.md | R624
// A doubled letter is reported in every sequence file — even one with no step at all, which the
// numbering checks skip.
func TestValidateSeqNumbering_ReportsMalformedInEveryFile(t *testing.T) {
	v := mkSeqProject(t, map[string]string{
		"seq-bad.md":  "```\n2.3.2aa doubled\n```\n",
		"seq-good.md": "```\n1.1. one\n1.1aa. doubled too\n```\n",
	})
	result := newResult()
	v.validateSeqNumbering(result)
	want := map[string][]string{"seq-bad.md": {"2.3.2aa"}, "seq-good.md": {"1.1aa"}}
	if !reflect.DeepEqual(result.SeqMalformedIDs, want) {
		t.Errorf("SeqMalformedIDs = %v, want %v", result.SeqMalformedIDs, want)
	}
}

// CRC: crc-Validate.md | Test: test-Validate.md | R625
// A run parses each sequence file once, however many times the anchor check and the numbering
// check ask for it.
func TestValidateSeqDoc_ParsesEachFileOnce(t *testing.T) {
	v := mkSeqProject(t, map[string]string{
		"seq-a.md": "```\n1.1. one\n```\n",
		"seq-b.md": "```\n1.1. one\n```\n",
	})
	parses := map[string]int{}
	orig := parseSeqDoc
	parseSeqDoc = func(path string) (*parser.SeqDoc, error) {
		parses[filepath.Base(path)]++
		return orig(path)
	}
	defer func() { parseSeqDoc = orig }()
	for range 3 {
		if _, err := v.seqDoc(v.Project.DesignPath("seq-a.md")); err != nil {
			t.Fatal(err)
		}
	}
	v.validateSeqNumbering(newResult())
	want := map[string]int{"seq-a.md": 1, "seq-b.md": 1}
	if !reflect.DeepEqual(parses, want) {
		t.Errorf("parses %v, want %v", parses, want)
	}
}
