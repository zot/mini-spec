// CRC: crc-Update.md | R597, R598, R599
package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zot/minispec/internal/project"
)

// adoptDoc holds one record of each kind adoption tells apart.
const adoptDoc = `# Test Design: X

## Test: unmoved
**Fire alarm:** f
**Inject:** a.go:F
**Pulled:** 2026-01-01 — rang
**Alarm:** 1

## Test: moved the same day
**Fire alarm:** g
**Inject:** a.go:G
**Pulled:** 2026-01-01 — rang
**Alarm:** 2

## Test: gone
**Fire alarm:** x
**Inject:** a.go:Gone
**Pulled:** 2026-01-01 — rang
**Alarm:** 4

## Test: fingerprinted
**Fire alarm:** f again
**Inject:** a.go:F
@alarm-hash: 1111111111111111
**Pulled:** 2026-01-01 — rang
**Alarm:** 5

## Test: unnumbered
**Fire alarm:** u
**Inject:** a.go:F
**Pulled:** 2026-01-01 — rang

## Test: not yet committed
**Fire alarm:** h
**Inject:** a.go:H
**Alarm:** 3
`

// adoptRepo commits the document and a.go on 2026-01-01, changes G in a later commit the same
// day, then records record 3's pull on disk only.
func adoptRepo(t *testing.T) (*Update, string) {
	t.Helper()
	u, path := alarmProject(t, adoptDoc)
	root := u.Project.RootPath
	git := func(stamp string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t",
			"GIT_COMMITTER_EMAIL=t@t", "GIT_AUTHOR_DATE="+stamp, "GIT_COMMITTER_DATE="+stamp)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	src := func(g string) {
		t.Helper()
		body := "package p\n\nfunc F() int { return 1 }\n\nfunc G() int { return " + g + " }\n\nfunc H() int { return 1 }\n"
		if err := os.WriteFile(filepath.Join(root, "a.go"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("2026-01-01T09:00:00", "init", "-q", ".")
	src("1")
	git("2026-01-01T09:00:00", "add", ".")
	git("2026-01-01T09:00:00", "commit", "-qm", "the pulls recorded")
	src("2")
	git("2026-01-01T15:00:00", "commit", "-qam", "G changed after its pull, the same day")
	doc := read(t, path)
	doc = strings.Replace(doc, "**Inject:** a.go:H\n", "**Inject:** a.go:H\n**Pulled:** 2026-01-01 — rang\n", 1)
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return u, path
}

// R597, R598, R599 — the unmoved record adopts HEAD's fingerprint; a site changed in a later commit
// of the same day is moved, which a day comparison cannot see; an uncommitted record, an
// unresolvable site and an unnumbered record are named; only tag lines are written; and a second
// run adopts nothing more.
func TestAdoptFingerprintsByCommitOrder(t *testing.T) {
	u, path := adoptRepo(t)
	before := read(t, path)
	g := project.NewGit(u.Project.RootPath)
	docs, err := u.AdoptFingerprints(nil, g)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 {
		t.Fatalf("reports for %d documents, want 1", len(docs))
	}
	d := docs[0]
	if len(d.Adopted) != 1 || d.Adopted[0] != 1 {
		t.Errorf("adopted %v, want [1]", d.Adopted)
	}
	if len(d.Moved) != 1 || d.Moved[0].Alarm != 2 || d.Moved[0].Site != "a.go:G" || d.Moved[0].Day != "2026-01-01" {
		t.Errorf("moved %+v, want #2 at a.go:G on 2026-01-01 — after its pull though the same day", d.Moved)
	}
	if len(d.NotCommitted) != 1 || d.NotCommitted[0] != 3 {
		t.Errorf("not committed %v, want [3]", d.NotCommitted)
	}
	if len(d.Unresolved) != 1 || d.Unresolved[0].Alarm != 4 {
		t.Errorf("cannot resolve %+v, want #4", d.Unresolved)
	}
	if d.Unnumbered != 1 {
		t.Errorf("unnumbered %d, want 1", d.Unnumbered)
	}
	want, err := g.HeadHash([]project.Site{{File: "a.go", Symbol: "F"}})
	if err != nil {
		t.Fatal(err)
	}
	after := read(t, path)
	if exp := strings.Replace(before, "**Inject:** a.go:F\n**Pulled:**", "**Inject:** a.go:F\n@alarm-hash: "+want+"\n**Pulled:**", 1); after != exp {
		t.Errorf("adoption wrote more than record 1's tag line:\n%s", after)
	}
	again, err := u.AdoptFingerprints(nil, project.NewGit(u.Project.RootPath))
	if err != nil {
		t.Fatal(err)
	}
	if len(again[0].Adopted) != 0 || read(t, path) != after {
		t.Errorf("a second run adopted %v", again[0].Adopted)
	}
}
