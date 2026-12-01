// CRC: crc-Git.md | Seq: seq-bootstrap.md | R167
package project

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrNoGit reports that no ignore or tracking state could be determined — there is no
// usable `git`, or the directory is not inside a working tree. Returned rather than a
// map of falses because a caller can mistake "none of these are ignored" for a
// verified answer, and cannot mistake an error for one. R168
var ErrNoGit = errors.New("not a git working tree: ignore state cannot be determined")

// ErrUnresolvedSite reports that git could not find the named symbol in the named
// file. Distinguished from "has not changed" because they are opposite findings: one
// says the anchor is intact and idle, the other says the anchor no longer points at
// anything. Collapsing them would make a rotted anchor read as a fresh proof. R182
var ErrUnresolvedSite = errors.New("no declaration by that name in that file")

// CRC: crc-Git.md | R672
// UnresolvedSiteError is ErrUnresolvedSite with what was tried: the declaration pass and file
// that found nothing, the `git log -L` that failed, or the file that could not be read. Until
// 2026-12-01 every such site said git could not resolve it, git never having been asked.
type UnresolvedSiteError struct{ Reason string }

func (e *UnresolvedSiteError) Error() string        { return e.Reason }
func (e *UnresolvedSiteError) Is(target error) bool { return target == ErrUnresolvedSite }

// ErrUnreadableSite reports a site in a file no declaration pass reads. Not ErrUnresolvedSite:
// the tool had no way to look, which is not the anchor rotting (R671).
var ErrUnreadableSite = errors.New("no declaration pass reads that file")

// CRC: crc-Git.md | R671
// UnreadableSiteError is ErrUnreadableSite naming the extension.
type UnreadableSiteError struct{ Ext string }

func (e *UnreadableSiteError) Error() string {
	if e.Ext == "" {
		return "no declaration pass reads a file with no extension"
	}
	return "no declaration pass reads " + e.Ext + " files"
}
func (e *UnreadableSiteError) Is(target error) bool { return target == ErrUnreadableSite }

// ErrNoHistory reports that git holds no history for a path — it is untracked, or
// newly written and not yet committed. Distinct from ErrNoGit, whose message is about
// a missing working tree and would be untrue here, and distinct from ErrUnresolvedSite,
// which says the file is tracked and the *symbol* is what is missing. Three different
// findings that a caller must be able to tell apart. R182, R184
var ErrNoHistory = errors.New("git holds no history for that path")

// CRC: crc-Git.md | R167
// GitFacts is what a consistency check needs to know about a working tree. It exists
// as an interface so Track can be verified against a stated world instead of the
// machine's: the seam is what makes the check testable without a repository.
type GitFacts interface {
	IsRepo() bool
	Ignored(paths []string) (map[string]bool, error)
	Tracked(path string) (bool, error)
	LastChanged(file, symbol string) (time.Time, error)
	// SiteResolves answers only whether a site names exactly one declaration in the
	// file as committed — the cheap half of LastChanged, without the history walk. R309
	SiteResolves(file, symbol string) error
	// HeadHash fingerprints sites in HEAD's copy, for a record carrying `@alarm-hash:`. R583
	HeadHash(sites []Site) (string, error)
	// DiskHash fingerprints the same sites in the working tree, to tell a proof not yet
	// committed from one the code has moved past. R583
	DiskHash(sites []Site) (string, error)
}

// CRC: crc-Git.md | Seq: seq-bootstrap.md#1.7 | R166, R167
// Git answers questions about the version-controlled working tree by invoking the
// `git` command line. Every answer is a computed property, so there is nothing here to
// store and nothing to go stale.
//
// It reads git and never drives it: no staging, no commits, no resets, no branch
// state. Editing `.gitignore` is an ordinary file edit and lives in init.go.
type Git struct {
	workDir string
	// probed caches the working-tree answer for one invocation: a tree either is
	// git-managed or is not for the whole of a run, so asking twice cannot differ.
	probed bool
	isRepo bool
	// head caches each file as committed at HEAD, nil for a path HEAD does not hold. R308
	head map[string]*string
	// heads indexes each HEAD copy's declarations, parsed once per file; built counts the
	// parses, which is what keeps a census from paying one per site. R576
	heads map[string]declIndex
	built int
	// tracked answers ls-files once per file; logged holds each site range's history walk, filled
	// by PrefetchLastChanged's pool or by LastChanged itself; logs counts the walks actually run.
	// R594
	tracked map[string]bool
	logged  map[string]logResult
	logs    int
	// census is the history walks kept across runs, loaded on first use. R595
	census *censusCache
	// ancestors answers each `merge-base --is-ancestor` pair once per run. R597
	ancestors map[string]bool
}

// NewGit returns a Git answering about the given directory.
func NewGit(workDir string) *Git {
	return &Git{workDir: workDir}
}

// CRC: crc-Git.md | Seq: seq-bootstrap.md#1.7 | R151, R168
// IsRepo reports whether workDir is inside a git working tree. False is a legitimate
// answer rather than an error — a project with no version control is a supported shape,
// and `track: none` is the honest declaration for it.
func (g *Git) IsRepo() bool {
	if !g.probed {
		g.probed = true
		out, err := g.run("rev-parse", "--is-inside-work-tree")
		g.isRepo = err == nil && strings.TrimSpace(out) == "true"
	}
	return g.isRepo
}

// CRC: crc-Git.md | Seq: seq-bootstrap.md#1.9 | R148
// Ignored reports, per path, whether git would ignore it. The whole question costs one
// invocation because `check-ignore` takes a list, which is what makes verifying on
// every run affordable rather than something to sample.
//
// Paths are returned keyed exactly as they were passed, so a caller reads back the
// answer to the question it asked rather than matching on count.
func (g *Git) Ignored(paths []string) (map[string]bool, error) {
	if !g.IsRepo() {
		return nil, ErrNoGit
	}
	result := make(map[string]bool, len(paths))
	if len(paths) == 0 {
		return result, nil
	}
	byAbs := make(map[string]string, len(paths))
	args := make([]string, 0, len(paths)+1)
	args = append(args, "check-ignore")
	for _, p := range paths {
		abs := g.abs(p)
		byAbs[abs] = p
		args = append(args, abs)
		result[p] = false
	}
	// check-ignore exits 1 when nothing matched, which is an answer rather than a
	// failure; it prints the matching paths and nothing else.
	out, _ := g.run(args...)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if orig, ok := byAbs[g.abs(line)]; ok {
			result[orig] = true
		}
	}
	return result, nil
}

// abs resolves a path against the working directory, so a caller's spelling of a path
// and git's own spelling of the same path compare equal.
func (g *Git) abs(p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(g.workDir, p)
}

// CRC: crc-Git.md | R164
// Tracked reports whether a path is known to the index — the fact behind the
// `.minispec/config.toml` preference.
func (g *Git) Tracked(path string) (bool, error) {
	if !g.IsRepo() {
		return false, ErrNoGit
	}
	if known, seen := g.tracked[path]; seen { // R594 — once per file per run
		return known, nil
	}
	if g.tracked == nil {
		g.tracked = map[string]bool{}
	}
	// --error-unmatch exits non-zero for a path the index does not hold, which is the
	// answer rather than a failure.
	out, err := g.run("ls-files", "--error-unmatch", "--", path)
	known := err == nil && strings.TrimSpace(out) != ""
	g.tracked[path] = known
	return known, nil
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.5 | R180, R182, R184, R303, R307, R308, R595
// LastChanged reports when the named function in the named file last changed.
//
// **The question is asked of the function, not the file**, because a file-level answer
// marks every alarm in a busy file stale and so discriminates nothing. Measured on this
// project's sibling repository before the check existed: file granularity called 8 of
// 13 alarms stale, function granularity called 3, and hand-checking those left 1. A
// check that reports everything is discarded as noise within a week, which makes the
// coarse version worse than none.
//
// **The reader computes the range; git is asked when those lines changed.** The query
// was `git log -L :pattern:file`, which asks git to *find* the symbol as well as bound
// it, and git bounds a declaration at the line before the next one — so the range
// carried the successor's doc comment and the trailing blank line, and the last
// declaration in a file read stale on every append (gaps O10, O11). The bounds now come
// from a parse of the file **as committed at HEAD**, because `-L <start>,<end>` resolves
// those numbers against HEAD and walks them backwards: an uncommitted edit higher in
// the file moves every later declaration, and working-tree numbers would then name
// somebody else's code in history. Measured on old-sdom, 2026-08-21: two alarms stale
// over a function nobody had touched.
//
// `git log` output interleaves format lines with diff hunks, and commits arrive
// newest-first, so the first format line is the answer.
//
// Five outcomes are kept apart deliberately: no working tree (ErrNoGit), a path git
// holds no history for (ErrNoHistory), a tracked file whose symbol the parse cannot
// find (ErrUnresolvedSite), a symbol declared more than once (AmbiguousSiteError), and
// a function that exists and has never changed (zero time, no error). Only the last is
// a clean result, and the four before it must never be mistaken for one.
func (g *Git) LastChanged(file, symbol string) (time.Time, error) {
	if !g.IsRepo() {
		return time.Time{}, ErrNoGit
	}
	if _, err := declPassFor(file); err != nil { // R671
		return time.Time{}, err
	}
	// A file git does not track has no history to search, which is "could not look"
	// rather than "the anchor points at nothing". Collapsing the two would make every
	// alarm anchored into a newly written file report as a rotted anchor — found by
	// running this check against its own uncommitted source.
	if tracked, terr := g.Tracked(file); terr != nil || !tracked {
		return time.Time{}, ErrNoHistory
	}
	start, end, err := g.siteRange(file, symbol)
	if err != nil {
		return time.Time{}, err
	}
	key := rangeKey(file, start, end)
	r, done := g.logged[key] // R594 — walked by the prefetch pool
	if !done {
		if when, hit := g.cachedChange(file, symbol, start, end); hit { // R595
			return when, nil
		}
		r = logRange(g.workDir, file, start, end)
		g.remember(key, r)
	}
	if r.err == nil {
		g.recordChange(file, symbol, start, end, r.when)
	}
	return r.when, r.err
}

// logResult is one site range's history walk: the day it last changed and the commit that
// changed it, or why it could not say.
type logResult struct {
	when   time.Time
	commit string
	err    error
}

func rangeKey(file string, start, end int) string {
	return fmt.Sprintf("%s\x00%d,%d", file, start, end)
}

// remember records a walk that was run, so logs counts exactly the walks recorded.
func (g *Git) remember(key string, r logResult) {
	if g.logged == nil {
		g.logged = map[string]logResult{}
	}
	g.logged[key] = r
	g.logs++
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.5.4 | R594, R595
// PrefetchLastChanged walks the history of every site's range at once, on a pool as wide as the
// machine, so LastChanged answers from what was gathered. Only the `git log -L` subprocesses run
// in parallel; resolving the sites, the caches and every verdict stay on the calling goroutine,
// so a census reads exactly what a serial one would. A site that cannot be resolved is left for
// LastChanged to report in its own words.
func (g *Git) PrefetchLastChanged(sites []Site) {
	if !g.IsRepo() {
		return
	}
	var jobs []rangeJob
	seen := map[string]bool{}
	for _, s := range sites {
		if tracked, err := g.Tracked(s.File); err != nil || !tracked {
			continue
		}
		start, end, err := g.siteRange(s.File, s.Symbol)
		if err != nil {
			continue
		}
		key := rangeKey(s.File, start, end)
		if _, done := g.logged[key]; done || seen[key] {
			continue
		}
		if _, hit := g.cachedChange(s.File, s.Symbol, start, end); hit { // R595
			continue
		}
		seen[key] = true
		jobs = append(jobs, rangeJob{key, s.File, start, end})
	}
	for i, r := range walkRanges(g.workDir, jobs) {
		g.remember(jobs[i].key, r)
	}
}

// rangeJob is one site range for the pool to walk.
type rangeJob struct {
	key, file  string
	start, end int
}

// walkRanges runs every job's history walk on a pool as wide as the machine. The workers touch no
// Git field — they are handed the directory — and each writes only its own jobs' slots of got,
// which nothing reads until all have finished. R594
func walkRanges(dir string, jobs []rangeJob) []logResult {
	got := make([]logResult, len(jobs))
	next := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.NumCPU(), len(jobs)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				got[i] = logRange(dir, jobs[i].file, jobs[i].start, jobs[i].end)
			}
		}()
	}
	for i := range jobs {
		next <- i
	}
	close(next)
	wg.Wait()
	return got
}

// R303, R594
// logRange is the history walk itself, touching no Git state so the prefetch pool can run it on
// any goroutine: `git log -L` over the range, the newest commit's date and hash.
func logRange(workDir, file string, start, end int) logResult {
	span := fmt.Sprintf("%d,%d:%s", start, end, file)
	cmd := exec.Command("git", "log", "-L", span, "--format=%H|%ad", "--date=short")
	cmd.Dir = workDir
	out, err := cmd.Output()
	if err != nil {
		// R672 — this one is git's failure, so it says so, and says which query.
		return logResult{err: &UnresolvedSiteError{Reason: fmt.Sprintf("git log -L %s failed: %v", span, err)}}
	}
	for _, line := range strings.Split(string(out), "\n") {
		hash, date, ok := strings.Cut(strings.TrimSpace(line), "|")
		// Any object-format hash, not just SHA-1's forty characters. Pinning the
		// length to 40 made every line of a SHA-256 repository fail to match, so the
		// loop fell through to "no changes" and reported every alarm verified — a
		// check that could not look returning a clean result, which is the precise
		// failure this whole feature exists to prevent, inside its own implementation.
		if !ok || !isObjectHash(hash) {
			continue
		}
		when, perr := time.Parse("2006-01-02", date)
		if perr != nil {
			continue
		}
		return logResult{when: when, commit: hash}
	}
	return logResult{}
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.3 | R309
// SiteResolves reports whether a site names exactly one declaration in the file as
// committed, with the same four failures LastChanged keeps apart and none of its cost:
// no history walk, so a census can ask it of every prescription without the expensive
// path growing past the verified population.
func (g *Git) SiteResolves(file, symbol string) error {
	if !g.IsRepo() {
		return ErrNoGit
	}
	if _, err := declPassFor(file); err != nil { // R671
		return err
	}
	if tracked, terr := g.Tracked(file); terr != nil || !tracked {
		return ErrNoHistory
	}
	_, _, err := g.siteRange(file, symbol)
	return err
}

// CRC: crc-Git.md | R315
// SiteRange is the site's line range in HEAD's copy of the file — what a recorded pull
// was earned against — and DiskRange the same over the working tree, which is what a
// rewritten anchor names now. `update inject` compares the two: the old sites in
// history, where a renamed symbol still exists, and the new sites on disk.
func (g *Git) SiteRange(file, symbol string) (start, end int, err error) {
	if !g.IsRepo() {
		return 0, 0, ErrNoGit
	}
	return g.siteRange(file, symbol)
}

// R315
func (g *Git) DiskRange(file, symbol string) (start, end int, err error) {
	p, err := declPassFor(file)
	if err != nil {
		return 0, 0, err
	}
	src, rerr := os.ReadFile(g.abs(file))
	if rerr != nil {
		return 0, 0, &UnresolvedSiteError{Reason: rerr.Error()}
	}
	start, end, n := siteExtent(p, string(src), symbol)
	switch {
	case n > 1:
		return 0, 0, &AmbiguousSiteError{Symbol: symbol, N: n}
	case n == 0:
		return 0, 0, p.unresolved(file, symbol)
	}
	return start, end, nil
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#6.1, seq-alarm-freshness.md#6.2, seq-alarm-freshness.md#6.3 | R674
// DiskDeclarations is the working-tree copy's declarations in line order, as a site in the file
// can name them, and the name of the pass that read them.
func (g *Git) DiskDeclarations(file string) (lang string, ds []Declaration, err error) {
	p, err := declPassFor(file)
	if err != nil {
		return "", nil, err
	}
	src, err := os.ReadFile(g.abs(file))
	if err != nil {
		return p.lang, nil, err
	}
	return p.lang, indexDecls(p, string(src)).declarations(), nil
}

// Seq: seq-alarm-freshness.md#1.5.1, seq-alarm-freshness.md#1.5.2, seq-alarm-freshness.md#1.5.3 | R307, R308
// siteRange is the site's line range in HEAD's copy of the file, or the failure that
// stands in for it.
func (g *Git) siteRange(file, symbol string) (start, end int, err error) {
	p, err := declPassFor(file)
	if err != nil {
		return 0, 0, err
	}
	head, ok := g.headFile(file)
	if !ok {
		return 0, 0, ErrNoHistory
	}
	start, end, n := g.headIndex(p, file, head).lookup(symbol)
	switch {
	case n > 1:
		// R307 — counted before the extent is trusted, because the extent cannot report
		// this: the anchor has been watching an arbitrary one of them since it was
		// written, and every answer about it has been confident and unfounded.
		return 0, 0, &AmbiguousSiteError{Symbol: symbol, N: n}
	case n == 0:
		// A symbol absent from HEAD's file and present on disk is one written since the
		// last commit — *no history yet* rather than a rotted anchor, which is the
		// distinction this check would otherwise get backwards on every new function.
		if src, rerr := os.ReadFile(g.abs(file)); rerr == nil {
			if _, _, live := siteExtent(p, string(src), symbol); live > 0 {
				return 0, 0, ErrNoHistory
			}
		}
		return 0, 0, p.unresolved(file, symbol)
	}
	return start, end, nil
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.5.1 | R576
// headIndex is HEAD's copy of file indexed once per invocation, so every site in the file is a
// lookup. Only HEAD: nothing writes to a commit, so this index cannot go stale under a verb
// that writes the working tree.
func (g *Git) headIndex(p declPass, file, head string) declIndex {
	if ix, seen := g.heads[file]; seen {
		return ix
	}
	if g.heads == nil {
		g.heads = map[string]declIndex{}
	}
	ix := indexDecls(p, head)
	g.heads[file] = ix
	g.built++
	return ix
}

// R308
// headFile is the file's content as committed at HEAD, cached per file for one
// invocation: a census asks about many sites in one file. The bytes are read once here and
// parsed once by headIndex, so each site is a lookup (R576). False when HEAD holds no such
// path.
func (g *Git) headFile(file string) (string, bool) {
	if g.head == nil {
		g.head = map[string]*string{}
	}
	if cached, seen := g.head[file]; seen {
		if cached == nil {
			return "", false
		}
		return *cached, true
	}
	// `./` makes the path relative to the working directory, as `-L` already treats it;
	// bare `HEAD:path` is relative to the repository root, and a design root beneath
	// it (this repository's `tool/`) read every site as having no history.
	out, err := g.run("show", "HEAD:./"+filepath.ToSlash(file))
	if err != nil {
		g.head[file] = nil
		return "", false
	}
	g.head[file] = &out
	return out, true
}

// CRC: crc-Git.md | R307
// AmbiguousSiteError reports a symbol declared more than once in its file. A state of
// its own rather than ErrUnresolvedSite, because the repair differs: the anchor points
// at something, and the fix is to say which one — `Type.Method`.
type AmbiguousSiteError struct {
	Symbol string
	N      int
}

func (e *AmbiguousSiteError) Error() string {
	return fmt.Sprintf("%s is declared %d times in that file; name the receiver", e.Symbol, e.N)
}

// ErrAmbiguousSite is the sentinel every AmbiguousSiteError matches under errors.Is.
var ErrAmbiguousSite = errors.New("symbol declared more than once")

func (e *AmbiguousSiteError) Is(target error) bool { return target == ErrAmbiguousSite }

// isObjectHash reports whether a token is a full object name in any format git
// supports — 40 hex characters for SHA-1, 64 for SHA-256.
func isObjectHash(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// ErrGitFailed reports a git invocation that failed for a reason other than the ones the
// callers name; the wrapped message carries git's own words.
var ErrGitFailed = errors.New("git failed")

// SnapshotRef is where the worktree anchor lives — a ref the tool owns outright.
//
// **Deliberately not the stash**: a stash entry can be applied by someone reaching for their
// own work, `git stash clear` destroys it at any position in the stack, and replacing it
// would mean finding the previous entry by message and dropping it instead of one atomic
// write. R236
const SnapshotRef = "refs/minispec/snapshot"

// CRC: crc-Git.md | Seq: seq-backup.md#4 | R236, R237, R238
// Snapshot writes the worktree anchor: the working tree as it stands, recorded and reachable,
// with nothing moved, staged or restored.
//
// **Reference, not undo.** Building the object destroys nothing, which is what makes it safe
// to take over work in progress the tool has no business owning.
//
// **The obvious command is the wrong one and it is one word away**: the familiar stash verb
// *relocates* the changes. Worse, the flag that looks like the fix is a lie — `git stash
// create -u` exits 0, hands back a plausible object, and holds no untracked file at all
// (measured 2026-08-17). A check asking only "did it error?" reports it working.
func (g *Git) Snapshot() error {
	if !g.IsRepo() {
		return ErrNoGit
	}
	tree, err := g.scratchTree()
	if err != nil {
		return err
	}
	// The current commit becomes the anchor's first parent, so what it was taken from is
	// recoverable from the anchor itself. A repository with no commits has no parent. R238
	//
	// **Both guards are load-bearing, and the error one is the half that looks droppable.**
	// In a repository with no commits `git rev-parse HEAD` exits 128 *and prints `HEAD` to
	// stdout* — measured 2026-08-17. Keeping only the emptiness check passes `-p HEAD` to
	// `commit-tree` and the anchor cannot be written at all.
	args := []string{"commit-tree", tree, "-m", "minispec worktree anchor"}
	if head, err := g.run("rev-parse", "HEAD"); err == nil {
		if h := strings.TrimSpace(head); h != "" {
			args = append(args, "-p", h)
		}
	}
	out, err := g.run(args...)
	if err != nil {
		return fmt.Errorf("%w: git commit-tree: %v", ErrGitFailed, err)
	}
	// One write, so exactly one anchor exists and nothing has to be found and dropped. R236
	if _, err := g.run("update-ref", SnapshotRef, strings.TrimSpace(out)); err != nil {
		return fmt.Errorf("%w: git update-ref: %v", ErrGitFailed, err)
	}
	return nil
}

// CRC: crc-Git.md | Seq: seq-backup.md#4 | R335, R336
// Change is one path that has moved since the anchor: M changed, A new — tracked or not —
// D deleted, and recoverable, because the anchor holds the contents.
type Change struct {
	Status string `json:"status"` // "M", "A" or "D"
	Path   string `json:"path"`
}

// ErrNoSnapshot reports that no transition has anchored the tree yet, so there is nothing to
// diff against; a report built on nothing would read as clean for exactly one run.
var ErrNoSnapshot = errors.New("no worktree anchor: nothing has transitioned since this repository was initialised")

// CRC: crc-Git.md | Seq: seq-backup.md#4 | R335
// ChangesSinceSnapshot reports what has moved in the working tree since the anchor: a tree of
// the tree as it stands now, built by the same scratch-index method the anchor was, diffed
// against the anchor's tree. Three categories from one tree-vs-tree diff, no side-car list and
// no second source to keep in step; renames are reported as their two halves so the
// categories stay three. It reads and builds objects and alters nothing.
func (g *Git) ChangesSinceSnapshot() ([]Change, error) {
	if !g.IsRepo() {
		return nil, ErrNoGit
	}
	anchorTree := SnapshotRef + "^{tree}"
	if _, err := g.run("rev-parse", "--verify", "--quiet", anchorTree); err != nil {
		return nil, ErrNoSnapshot
	}
	now, err := g.scratchTree()
	if err != nil {
		return nil, err
	}
	out, err := g.run("diff-tree", "-r", "--no-renames", "--name-status", anchorTree, now)
	if err != nil {
		return nil, fmt.Errorf("%w: git diff-tree: %v", ErrGitFailed, err)
	}
	var changes []Change
	for _, line := range splitLines(out) {
		status, path, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		changes = append(changes, Change{Status: status[:1], Path: path})
	}
	return changes, nil
}

// R237
// scratchTree writes a tree object for the whole working tree, using an index of its own.
//
// The scratch index is the entire mechanism, and it buys three properties **structurally**:
// untracked file *contents* are included, ignored paths are excluded — so the trajectory
// files remain the backup slot's business and the two mechanisms cannot overlap — and the
// repository's real index and working tree are never touched.
func (g *Git) scratchTree() (string, error) {
	f, err := os.CreateTemp("", "minispec-index-")
	if err != nil {
		return "", err
	}
	idx := f.Name()
	f.Close()
	// Removed rather than truncated: git wants to create this file itself, and an existing
	// empty file is not a valid index.
	os.Remove(idx)
	defer os.Remove(idx)

	env := []string{"GIT_INDEX_FILE=" + idx}
	if _, err := g.runEnv(env, "add", "-A"); err != nil {
		return "", fmt.Errorf("%w: git add -A: %v", ErrGitFailed, err)
	}
	out, err := g.runEnv(env, "write-tree")
	if err != nil {
		return "", fmt.Errorf("%w: git write-tree: %v", ErrGitFailed, err)
	}
	return strings.TrimSpace(out), nil
}

// runEnv is run with additional environment. Separate rather than a variadic option on run
// because exactly one caller needs it and the whole point of that caller is that its index
// is *not* the repository's.
func (g *Git) runEnv(env []string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.workDir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.Output()
	return string(out), err
}

// run invokes git in the working directory. Shelling out rather than linking a library
// is deliberate: it gets tracked and ignored status for free and stays correct as git
// changes, at the stated cost that no other VCS is supported. R167
func (g *Git) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.workDir
	out, err := cmd.Output()
	return string(out), err
}

var itemRefRe = regexp.MustCompile(`#(\d+)(?:\D|$)`)

// namingLineRe is a line `pending commit-message` writes to name what a commit lands: `Items`
// or `Also lands`, then the `#N` list, then a full stop. R530
var namingLineRe = regexp.MustCompile(`(?m)^[ \t]*(?:Items|Also lands) (#\d+(?:, *#\d+)*)\.[ \t]*$`)

// CRC: crc-Git.md | R628
// TrackedFiles is every file the index holds under the working directory that the disk still
// has as a file, repository-relative and slash-separated, fixtures under testdata/ left out as
// TrackedMarkdown leaves them.
func (g *Git) TrackedFiles() ([]string, error) {
	if !g.IsRepo() {
		return nil, ErrNoGit
	}
	out, err := g.run("ls-files", "-z")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, f := range strings.Split(out, "\x00") {
		if f == "" || isFixture(f) {
			continue
		}
		// A path git tracks may be a symlink to a directory or a submodule: not a file to read.
		if fi, err := os.Stat(filepath.Join(g.workDir, f)); err == nil && !fi.IsDir() {
			files = append(files, f)
		}
	}
	return files, nil
}

// CRC: crc-Git.md | R629
// OtherBranches is every local branch but the one checked out, by short name, in git's order.
// Only newlines are trimmed: each other branch's line begins with the two spaces that mark it.
func (g *Git) OtherBranches() ([]string, error) {
	out, err := g.run("for-each-ref", "--format=%(HEAD) %(refname:short)", "refs/heads")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if name, ok := strings.CutPrefix(l, "  "); ok {
			names = append(names, name)
		}
	}
	return names, nil
}

// CRC: crc-Git.md | R629
// OtherWorktrees is every worktree of the repository but this one, by path.
func (g *Git) OtherWorktrees() ([]string, error) {
	out, err := g.run("worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	top, err := g.run("rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	here := strings.TrimSpace(top)
	var paths []string
	for _, l := range strings.Split(out, "\n") {
		if p, ok := strings.CutPrefix(l, "worktree "); ok && p != here {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

// CRC: crc-Git.md | Seq: seq-links.md#2.1 | R488
//
// TrackedMarkdown is every markdown file the index holds under the working directory,
// repository-relative and slash-separated. The index, not history: a staged file counts as
// tracked (Bill, 2026-09-15), so a document written and staged this session is public
// before its first commit.
func (g *Git) TrackedMarkdown() ([]string, error) {
	if !g.IsRepo() {
		return nil, ErrNoGit
	}
	out, err := g.run("ls-files", "-z", "--", "*.md")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, f := range strings.Split(out, "\x00") {
		// R492 — a document under a testdata/ directory is a fixture, not a public document:
		// Go's own convention, applied mechanically (Bill, 2026-09-15).
		if f == "" || isFixture(f) {
			continue
		}
		// The mirror of the staged rule: a file the index still holds but the disk does not —
		// deleted or moved, the deletion not yet staged — is no longer a document. R488
		if _, err := os.Stat(filepath.Join(g.workDir, f)); err != nil {
			continue
		}
		files = append(files, filepath.ToSlash(f))
	}
	return files, nil
}

// isFixture reports a path with a `testdata` directory component.
func isFixture(rel string) bool {
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if part == "testdata" {
			return true
		}
	}
	return false
}

// CRC: crc-Git.md | Seq: seq-queue-item.md#4.2 | R530
//
// NamedItems is every queue ID a commit message on HEAD's history names on a naming line —
// `Items #N, #M.` or `Also lands #N.` — `#N` bounded by a non-digit, so `#40` does not name
// `#4`. A `#N` anywhere else is a mention: a planning commit writes the number of an item not
// yet worked. The done file is private and never in a commit, so the question is asked this
// way round. A repository with no commits names nothing.
func (g *Git) NamedItems() (map[int]bool, error) {
	if !g.IsRepo() {
		return nil, ErrNoGit
	}
	named := map[int]bool{}
	out, err := g.run("log", "--format=%B")
	if err != nil {
		return named, nil // no commits yet
	}
	for _, line := range namingLineRe.FindAllStringSubmatch(out, -1) {
		for _, m := range itemRefRe.FindAllStringSubmatch(line[1], -1) {
			n, _ := strconv.Atoi(m[1])
			named[n] = true
		}
	}
	return named, nil
}

// CRC: crc-Git.md | Seq: seq-queue-item.md#4.5 | R482
// HeadMessage is HEAD's full commit message.
func (g *Git) HeadMessage() (string, error) {
	if !g.IsRepo() {
		return "", ErrNoGit
	}
	return g.run("log", "-1", "--format=%B")
}

// CRC: crc-Git.md | Seq: seq-queue-item.md#4.5 | R483
// HeadOnRemote names the remote branches that contain HEAD; none means the commit is safe
// to amend.
func (g *Git) HeadOnRemote() ([]string, error) {
	if !g.IsRepo() {
		return nil, ErrNoGit
	}
	out, err := g.run("branch", "-r", "--contains", "HEAD")
	if err != nil {
		return nil, nil // no commits yet
	}
	return strings.Fields(out), nil
}

// AddedLine is one line another branch or worktree added since its merge base with HEAD.
type AddedLine struct {
	Where string `json:"where"` // the branch name, or the worktree's path
	File  string `json:"file"`
	Line  int    `json:"line"`
	Text  string `json:"text"`
}

// emptyTree is git's empty tree, the base for a branch that shares no history with HEAD.
const emptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// CRC: crc-Git.md | R638
// AddedSince is every line another local branch added since its merge base with HEAD, and every
// line another worktree's files added since that merge base — its commits and its uncommitted
// changes in one diff, its untracked files whole. A branch that only carries HEAD's history adds
// nothing, however much it holds.
func (g *Git) AddedSince() ([]AddedLine, error) {
	var out []AddedLine
	branches, err := g.OtherBranches()
	if err != nil {
		return nil, err
	}
	for _, b := range branches {
		diff, err := g.zeroContextDiff(g.mergeBase(b), "refs/heads/"+b)
		if err != nil {
			return nil, fmt.Errorf("diff of branch %s: %w", b, err)
		}
		out = append(out, addedLines(b, diff)...)
	}
	worktrees, err := g.OtherWorktrees()
	if err != nil {
		return nil, err
	}
	for _, wt := range worktrees {
		w := NewGit(wt)
		head, err := w.run("rev-parse", "HEAD")
		if err != nil {
			return nil, fmt.Errorf("worktree %s: %w", wt, err)
		}
		diff, err := w.zeroContextDiff(g.mergeBase(strings.TrimSpace(head)))
		if err != nil {
			return nil, fmt.Errorf("diff of worktree %s: %w", wt, err)
		}
		out = append(out, addedLines(wt, diff)...)
		untracked, err := w.run("ls-files", "--others", "--exclude-standard", "-z")
		if err != nil {
			return nil, fmt.Errorf("worktree %s: %w", wt, err)
		}
		for _, f := range strings.Split(strings.TrimRight(untracked, "\x00"), "\x00") {
			if f == "" {
				continue
			}
			b, err := os.ReadFile(filepath.Join(wt, f))
			if err != nil {
				continue // vanished, or not a file: nothing added
			}
			for i, l := range strings.Split(string(b), "\n") {
				out = append(out, AddedLine{Where: wt, File: f, Line: i + 1, Text: l})
			}
		}
	}
	return out, nil
}

// zeroContextDiff is git's diff of revs with no context lines, the paths prefixed a/ and b/
// whatever the user's configuration, for addedLines to read.
func (g *Git) zeroContextDiff(revs ...string) (string, error) {
	args := []string{"diff", "-U0", "--no-color", "--no-ext-diff", "--no-renames", "--src-prefix=a/", "--dst-prefix=b/"}
	return g.run(append(args, revs...)...)
}

// mergeBase is the merge base of HEAD and rev, or the empty tree when they share no history.
func (g *Git) mergeBase(rev string) string {
	mb, err := g.run("merge-base", "HEAD", rev)
	if err != nil {
		return emptyTree
	}
	return strings.TrimSpace(mb)
}

// addedLines reads a zero-context unified diff for its added lines, each at its new line number.
func addedLines(where, diff string) []AddedLine {
	var out []AddedLine
	file, line := "", 0
	for _, l := range strings.Split(diff, "\n") {
		switch {
		case strings.HasPrefix(l, "+++ "):
			file = strings.TrimPrefix(strings.Trim(strings.TrimPrefix(l, "+++ "), `"`), "b/")
		case strings.HasPrefix(l, "@@ "):
			// @@ -a,b +c,d @@
			if _, plus, ok := strings.Cut(l, " +"); ok {
				num, _, _ := strings.Cut(plus, " ")
				num, _, _ = strings.Cut(num, ",")
				line, _ = strconv.Atoi(num)
			}
		case strings.HasPrefix(l, "+") && file != "/dev/null":
			out = append(out, AddedLine{Where: where, File: file, Line: line, Text: l[1:]})
			line++
		}
	}
	return out
}
