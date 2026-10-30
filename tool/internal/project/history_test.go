// CRC: crc-Git.md | R597, R598, R600, R601
package project

import (
	"strings"
	"testing"
)

// fingerprintRepo commits x.go four times — F, then a sibling only, then F twice — and returns
// the directory, the commits newest first, and F's fingerprint at the first.
func fingerprintRepo(t *testing.T) (dir string, commits []string, first string) {
	t.Helper()
	dir = newRepo(t)
	run := dated(t, dir)
	head := func() string {
		out, err := NewGit(dir).run("rev-parse", "HEAD")
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	write(t, dir, "y.go", "package p\n\nfunc Y() int { return 0 }\n")
	write(t, dir, "x.go", "package p\n\nfunc F() int { return 1 }\n\nfunc G() int { return 1 }\n")
	run(day(1), "add", ".")
	run(day(1), "commit", "-qm", "A: F written")
	a := head()
	sites := []Site{{"x.go", "F"}}
	first, err := NewGit(dir).HeadHash(sites)
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "x.go", "package p\n\nfunc F() int { return 1 }\n\nfunc G() int { return 2 }\n")
	run(day(2), "commit", "-qam", "B: G only")
	b := head()
	write(t, dir, "x.go", "package p\n\nfunc F() int { return 3 }\n\nfunc G() int { return 2 }\n")
	run(day(3), "commit", "-qam", "C: F changed")
	c := head()
	write(t, dir, "x.go", "package p\n\nfunc F() int { return 4 }\n\nfunc G() int { return 2 }\n")
	run(day(4), "commit", "-qam", "D: F again")
	d := head()
	return dir, []string{d, c, b, a}, first
}

// R600, R601 — the newest matching commit and every newer commit that changed the sites; HEAD's
// own hash reads unchanged; a working-tree-only hash, not committed; anything else, no match.
func TestFingerprintHistoryNamesTheCommitAndWhatChangedSince(t *testing.T) {
	dir, commits, first := fingerprintRepo(t)
	d, c, b := commits[0], commits[1], commits[2]
	sites := []Site{{"x.go", "F"}}
	now, err := NewGit(dir).HeadHash(sites)
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "x.go", "package p\n\nfunc F() int { return 5 }\n\nfunc G() int { return 2 }\n")
	disk, err := NewGit(dir).DiskHash(sites)
	if err != nil {
		t.Fatal(err)
	}
	got, err := NewGit(dir).FingerprintHistory([]FingerprintRecord{
		{first, sites}, {now, sites}, {disk, sites}, {"0000000000000000", sites},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Match == nil || got[0].Match.Hash != b {
		t.Fatalf("the proof's commit = %+v, want B — the newest whose F hashes the same, though B changed the file", got[0].Match)
	}
	if len(got[0].Since) != 2 || got[0].Since[0].Hash != d || got[0].Since[1].Hash != c {
		t.Errorf("changed since = %+v, want D then C", got[0].Since)
	}
	if got[0].Since[1].Day != "2026-01-03" || got[0].Since[1].Subject != "C: F changed" {
		t.Errorf("a commit reads %+v, want its day and subject", got[0].Since[1])
	}
	if !got[1].AtHead {
		t.Errorf("HEAD's own hash = %+v, want unchanged", got[1])
	}
	if got[2].Match != nil || !got[2].OnDisk {
		t.Errorf("a working-tree hash = %+v, want not committed", got[2])
	}
	if got[3].Match != nil || got[3].OnDisk || got[3].AtHead {
		t.Errorf("a hash nothing carries = %+v, want no match", got[3])
	}
}

// R601 — a copy shared by commits is parsed once: y.go never changes, so every commit reads one blob.
func TestRevReaderIndexesEachBlobOnce(t *testing.T) {
	dir, commits, _ := fingerprintRepo(t)
	rev, err := newRevReader(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer rev.close()
	sites := []Site{{"y.go", "Y"}}
	want := rev.hashAt(commits[0], sites)
	for _, c := range commits[1:] {
		if h := rev.hashAt(c, sites); h != want || h == "" {
			t.Errorf("y.go:Y at %s hashed %q, want %q", c[:7], h, want)
		}
	}
	if rev.parses != 1 {
		t.Errorf("four reads of one blob parsed it %d times, want 1", rev.parses)
	}
	if h := rev.hashAt(commits[0], []Site{{"x.go", "Missing"}}); h != "" {
		t.Errorf("a symbol absent at a commit hashed %q, want no hash", h)
	}
}

// R598 — the blame names each committed line's commit, and a line not yet committed none.
func TestRecordingCommitsTellsCommittedFromNot(t *testing.T) {
	dir, commits, _ := fingerprintRepo(t)
	write(t, dir, "y.go", "package p\n\nfunc Y() int { return 0 }\n// new\n")
	got, err := NewGit(dir).RecordingCommits("y.go")
	if err != nil {
		t.Fatal(err)
	}
	if got[3] != commits[3] {
		t.Errorf("line 3 = %q, want A, the commit that wrote it", got[3])
	}
	if c, seen := got[4]; !seen || c != "" {
		t.Errorf("an uncommitted line = %q (seen %v), want empty", c, seen)
	}
}

// R597 — commit order, and each site's last change named by commit.
func TestLastChangeCommitsAndIsAncestor(t *testing.T) {
	dir, commits, _ := fingerprintRepo(t)
	g := NewGit(dir)
	changes, failed := g.LastChangeCommits([]Site{{"x.go", "F"}, {"x.go", "G"}, {"x.go", "Gone"}})
	if changes[Site{"x.go", "F"}].Commit != commits[0] || changes[Site{"x.go", "G"}].Commit != commits[2] {
		t.Errorf("last changes = %+v, want F at D and G at B", changes)
	}
	if failed[Site{"x.go", "Gone"}] == nil {
		t.Error("a symbol in no commit walked clean")
	}
	for _, tc := range []struct {
		a, b string
		want bool
	}{{commits[3], commits[0], true}, {commits[0], commits[0], true}, {commits[0], commits[3], false}} {
		if got, err := g.IsAncestor(tc.a, tc.b); err != nil || got != tc.want {
			t.Errorf("IsAncestor(%s, %s) = %v, %v; want %v", tc.a[:7], tc.b[:7], got, err, tc.want)
		}
	}
}
