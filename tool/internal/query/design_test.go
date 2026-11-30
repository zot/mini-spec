// CRC: crc-Query.md | Test: test-Query.md | R649
package query

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zot/minispec/internal/project"
)

// A query reads design.md once per run: a rewrite after its first reading is not seen by it, and
// is seen by a new query.
func TestAQueryReadsDesignMdOncePerRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "design.md")
	write := func(body string) {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("# D\n\n## Artifacts\n\n- [x] crc-A.md → a.go\n\n## Gaps\n\n- [ ] O1: one\n")
	p := &project.Project{RootPath: dir, DesignDir: dir}
	q := New(p)
	if arts, err := q.Artifacts(); err != nil || len(arts) != 1 {
		t.Fatalf("Artifacts %v, %v", arts, err)
	}
	write("# D\n\n## Artifacts\n\n- [x] crc-A.md → a.go\n\n## Gaps\n\n- [ ] O1: one\n- [ ] O2: two\n")
	if gaps, _ := q.Gaps(); len(gaps) != 1 {
		t.Errorf("the same query answered %d gaps; want 1, from its one reading", len(gaps))
	}
	if gaps, _ := New(p).Gaps(); len(gaps) != 2 {
		t.Errorf("a new query answered %d gaps; want 2", len(gaps))
	}
}
