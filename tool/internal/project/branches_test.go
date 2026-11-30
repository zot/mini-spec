// CRC: crc-Git.md | Test: test-Git.md | R629
package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// The branches and worktrees a reference query cannot see are every local branch but the one
// checked out, and every worktree but this one.
func TestOtherBranchesAndWorktrees(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	side := filepath.Join(t.TempDir(), "side")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "a"},
		{"branch", "topic"}, {"branch", "old"}, {"worktree", "add", "-q", side, "-b", "wt"},
	} {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	g := NewGit(root)
	branches, err := g.OtherBranches()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(branches, []string{"old", "topic", "wt"}) {
		t.Errorf("other branches %v, want [old topic wt]", branches)
	}
	trees, err := g.OtherWorktrees()
	if err != nil {
		t.Fatal(err)
	}
	if len(trees) != 1 || filepath.Base(trees[0]) != "side" {
		t.Errorf("other worktrees %v, want the one at side", trees)
	}
}

// A tracked symlink to a directory is not a file to read: TrackedFiles leaves it out, as ark's
// .claude/skills symlink showed when a read of it aborted the whole reference query.
func TestTrackedFilesSkipsADirectory(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "real"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "real", "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "real", "link"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	files, err := NewGit(root).TrackedFiles()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(files, []string{"real/a.go"}) {
		t.Errorf("tracked files %v, want [real/a.go]: the symlinked directory is not a file", files)
	}
}

// CRC: crc-Git.md | Test: test-Git.md | R629, R638
// A branch that sorts before the checked-out one is named too: its line opens git's output, and
// trimming the whole output once took its marking spaces, losing this repository's before-sdom.
func TestTheFirstBranchInGitsOrderIsNamed(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "a"}, {"branch", "alpha"},
	} {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	branches, err := NewGit(root).OtherBranches()
	if err != nil || !slices.Equal(branches, []string{"alpha"}) {
		t.Errorf("other branches %v, %v; want [alpha]", branches, err)
	}
}
