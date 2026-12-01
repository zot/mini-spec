// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#4, seq-alarm-freshness.md#5 | R597, R598, R600, R601
package project

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// LastChange is a site's last change: the commit that made it and that commit's day.
type LastChange struct {
	Commit string
	Day    time.Time
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#4.4 | R597
// LastChangeCommits walks every site's history on the prefetch's pool and returns each one's
// newest commit over its extent in HEAD. Never from the census cache, which keeps only days. A
// site that cannot be walked is in the second map with the reason siteRange or git gave.
func (g *Git) LastChangeCommits(sites []Site) (map[Site]LastChange, map[Site]error) {
	changes, failed := map[Site]LastChange{}, map[Site]error{}
	if !g.IsRepo() {
		for _, s := range sites {
			failed[s] = ErrNoGit
		}
		return changes, failed
	}
	var jobs []rangeJob
	var asked []Site
	for _, s := range sites {
		if tracked, err := g.Tracked(s.File); err != nil || !tracked {
			failed[s] = ErrNoHistory
			continue
		}
		start, end, err := g.siteRange(s.File, s.Symbol)
		if err != nil {
			failed[s] = err
			continue
		}
		jobs = append(jobs, rangeJob{rangeKey(s.File, start, end), s.File, start, end})
		asked = append(asked, s)
	}
	for i, r := range walkRanges(g.workDir, jobs) {
		if r.err != nil {
			failed[asked[i]] = r.err
		} else {
			changes[asked[i]] = LastChange{r.commit, r.when}
		}
	}
	return changes, failed
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#4.5 | R597
// IsAncestor reports whether commit a is b or an ancestor of it. `merge-base --is-ancestor` exits 1
// for "no", which is an answer; any other failure is not one. Each pair is asked once.
func (g *Git) IsAncestor(a, b string) (bool, error) {
	key := a + ".." + b
	if known, seen := g.ancestors[key]; seen {
		return known, nil
	}
	_, err := g.run("merge-base", "--is-ancestor", a, b)
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit) && exit.ExitCode() == 1:
	default:
		return false, fmt.Errorf("git merge-base --is-ancestor %s %s: %w", a, b, err)
	}
	if g.ancestors == nil {
		g.ancestors = map[string]bool{}
	}
	g.ancestors[key] = err == nil
	return err == nil, nil
}

// blameHeaderRe is a porcelain blame header: the commit, the original line, the final line.
var blameHeaderRe = regexp.MustCompile(`^([0-9a-f]{40,64}) \d+ (\d+)`)

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#4.3 | R598
// RecordingCommits blames a test design's working-tree copy once and returns each line's commit,
// 1-based. A line not yet committed — git's all-zero hash — maps to "".
func (g *Git) RecordingCommits(doc string) (map[int]string, error) {
	if !g.IsRepo() {
		return nil, ErrNoGit
	}
	out, err := g.run("blame", "--porcelain", "--", g.abs(doc))
	if err != nil {
		return nil, ErrNoHistory
	}
	lines := map[int]string{}
	for _, l := range strings.Split(out, "\n") {
		m := blameHeaderRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		commit := m[1]
		if strings.Trim(commit, "0") == "" {
			commit = ""
		}
		lines[n] = commit
	}
	return lines, nil
}

// FingerprintRecord is one fingerprint to look up: the hash and the sites it was taken over.
type FingerprintRecord struct {
	Hash  string
	Sites []Site
}

// Commit is one commit as the lookup reports it.
type Commit struct {
	Hash    string `json:"hash"`
	Day     string `json:"day"`
	Subject string `json:"subject"`
	files   map[string]bool
}

// FingerprintAnswer is where a fingerprint's code is in history. AtHead: HEAD hashes to it. Else
// Match is the newest commit that does, and Since the newer commits that changed the sites' hash,
// newest first; with no Match, OnDisk says whether the working tree hashes to it.
type FingerprintAnswer struct {
	AtHead bool
	Match  *Commit
	Since  []Commit
	OnDisk bool
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#5.2, seq-alarm-freshness.md#5.3, seq-alarm-freshness.md#5.4 | R600, R601
// FingerprintHistory answers every record in one walk: one `git log --name-only` over the union of
// the records' files, and one `git cat-file --batch` process for every copy the walk reads, each
// blob's declarations indexed once however many records or commits share it.
func (g *Git) FingerprintHistory(recs []FingerprintRecord) ([]FingerprintAnswer, error) {
	if !g.IsRepo() {
		return nil, ErrNoGit
	}
	answers := make([]FingerprintAnswer, len(recs))
	var pending []int
	files := map[string]bool{}
	for i, r := range recs {
		if h, err := g.HeadHash(r.Sites); err == nil && h == r.Hash {
			answers[i].AtHead = true
			continue
		}
		pending = append(pending, i)
		for _, s := range r.Sites {
			files[s.File] = true
		}
	}
	if len(pending) == 0 {
		return answers, nil
	}
	commits, err := g.commitsTouching(files)
	if err != nil {
		return nil, err
	}
	rev, err := newRevReader(g.workDir)
	if err != nil {
		return nil, err
	}
	defer rev.close()
	for _, i := range pending {
		answers[i] = g.locate(recs[i], commits, rev)
	}
	return answers, nil
}

// locate walks one record back through the commits that touched its files, newest first, to the
// newest whose sites hash to the record's fingerprint.
func (g *Git) locate(r FingerprintRecord, commits []Commit, rev *revReader) FingerprintAnswer {
	var a FingerprintAnswer
	var walked []Commit
	var hashes []string
	for _, c := range commits {
		if !touches(c, r.Sites) {
			continue
		}
		h := rev.hashAt(c.Hash, r.Sites)
		hashes = append(hashes, h)
		if h == r.Hash {
			match := c
			a.Match = &match
			// A walked commit changed the sites when its hash differs from the one beneath it.
			for k, w := range walked {
				if hashes[k] != hashes[k+1] {
					a.Since = append(a.Since, w)
				}
			}
			return a
		}
		walked = append(walked, c)
	}
	if d, err := g.DiskHash(r.Sites); err == nil && d == r.Hash {
		a.OnDisk = true
	}
	return a
}

func touches(c Commit, sites []Site) bool {
	for _, s := range sites {
		if c.files[s.File] {
			return true
		}
	}
	return false
}

// commitsTouching is every commit that touched any of the files, newest first, with the files it
// touched, relative to the working directory as the sites name them.
func (g *Git) commitsTouching(files map[string]bool) ([]Commit, error) {
	args := []string{"log", "--relative", "--name-only", "--date=short", "--format=%x00%H%x09%ad%x09%s", "--"}
	for f := range files {
		args = append(args, "./"+f)
	}
	out, err := g.run(args...)
	if err != nil {
		return nil, fmt.Errorf("git log over the fingerprinted files: %w", err)
	}
	var commits []Commit
	for _, block := range strings.Split(out, "\x00")[1:] {
		head, names, _ := strings.Cut(block, "\n")
		parts := strings.SplitN(head, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		c := Commit{Hash: parts[0], Day: parts[1], Subject: parts[2], files: map[string]bool{}}
		for _, n := range strings.Split(names, "\n") {
			if n = strings.TrimSpace(n); n != "" {
				c.files[n] = true
			}
		}
		commits = append(commits, c)
	}
	return commits, nil
}

// revReader is one `git cat-file --batch` process, asked for `<commit>:./<file>` copies; each
// blob's declarations are indexed once. R601
type revReader struct {
	cmd     *exec.Cmd
	in      io.WriteCloser
	out     *bufio.Reader
	copies  map[string]revCopy
	indexes map[string]declIndex
	parses  int // what the per-blob cache saves: one per distinct copy
}

type revCopy struct {
	oid, src string
	ok       bool
}

func newRevReader(dir string) (*revReader, error) {
	cmd := exec.Command("git", "cat-file", "--batch")
	cmd.Dir = dir
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &revReader{cmd: cmd, in: in, out: bufio.NewReader(out), copies: map[string]revCopy{}, indexes: map[string]declIndex{}}, nil
}

// read is one copy: its blob id and text, or !ok for a path the commit does not hold.
func (r *revReader) read(commit, file string) revCopy {
	key := commit + ":./" + file
	if c, seen := r.copies[key]; seen {
		return c
	}
	c := revCopy{}
	if _, err := fmt.Fprintln(r.in, key); err == nil {
		header, _ := r.out.ReadString('\n')
		f := strings.Fields(header)
		if len(f) == 3 && f[1] == "blob" {
			size, _ := strconv.Atoi(f[2])
			buf := make([]byte, size+1) // the content, then its newline
			if _, err := io.ReadFull(r.out, buf); err == nil {
				c = revCopy{f[0], string(buf[:size]), true}
			}
		}
	}
	r.copies[key] = c
	return c
}

// hashAt fingerprints the sites as committed at commit, "" when any cannot be resolved there.
func (r *revReader) hashAt(commit string, sites []Site) string {
	texts := map[Site]string{}
	for _, s := range sites {
		p, err := declPassFor(s.File)
		if err != nil {
			return ""
		}
		c := r.read(commit, s.File)
		if !c.ok {
			return ""
		}
		ix, seen := r.indexes[c.oid]
		if !seen {
			ix = indexDecls(p, c.src)
			r.parses++
			r.indexes[c.oid] = ix
		}
		start, end, n := ix.lookup(s.Symbol)
		if n != 1 {
			return ""
		}
		texts[s] = lines(c.src, start, end)
	}
	return fingerprint(texts)
}

func (r *revReader) close() {
	r.in.Close()
	r.cmd.Wait()
}
