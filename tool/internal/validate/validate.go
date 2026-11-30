// CRC: crc-Validate.md | Seq: seq-validate.md | R68, R69, R70, R72, R76, R78, R84, R85, R86, R88, R90, R91, R92, R93, R97, R100, R101, R188, R620, R624, R625
package validate

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zot/minispec/internal/alarm"
	"github.com/zot/minispec/internal/minispecsdom"
	"github.com/zot/minispec/internal/parser"
	"github.com/zot/minispec/internal/project"
	"github.com/zot/minispec/internal/query"
)

// ValidationResult contains issues bucketed by category. R84
type ValidationResult struct {
	UncoveredReqs         []string            // R numbers
	MissingImplCoverage   []string            // R numbers
	DuplicateReqs         []string            // R numbers
	ReqNumberingGaps      []string            // R numbers (missing in sequence)
	UnknownCRCRefs        map[string][]string // file -> []Rn
	MissingArtifacts      []string            // code paths
	MissingTraceability   []string            // code paths
	MissingDesignRefs     map[string][]string // code path -> []missing-ref
	UnlistedDesignFiles   []string            // design filenames
	MissingSpecSources    []string            // spec paths
	MalformedSpecSources  []string            // Source values that don't look like clean .md paths (R91)
	SuspiciousSourceLines []string            // lines that look like Source markers but don't match the canonical pattern (R91)
	MissingCRCSequences   map[string][]string // crc filename -> []seq-ref
	MissingSeqFragments   map[string][]string // code path -> []ref with unresolved #fragment (R97)
	MissingUIFragments    map[string][]string // code path -> []UI ref with an unresolved #fragment (R662)
	SeqNumberingGaps      map[string][]string // seq filename -> []missing dotted id (R98, R99)
	SeqDuplicateIDs       map[string][]string // seq filename -> []duplicated dotted id (R100)
	SeqMalformedIDs       map[string][]string // seq filename -> []step id with a doubled letter (R624)
	UINumbering           map[string][]string // UI filename -> [] finding, by kind (R658)
	SeqBareSteps          map[string][]string // seq filename -> [] bare top-level step with its fix (R668)
	CheckboxedPermanent   []string            // gap IDs
	DuplicateGapIDs       []string            // gap IDs
	OrphanCRCNoReqField   []string            // crc filenames
	// VoidedAlarms are recorded fault injections whose proof has expired, or whose
	// injection site no longer resolves. R179, R182, R183
	VoidedAlarms []string
	// ReaderDisagreement is the second opinion over the design documents the dependency's
	// readers own — the gaps section, requirements.md, every test design: an independent
	// line scan against what the reader returned, per file. A reader that lost a file's
	// tail to one unclosed span reports nothing wrong; the line scan says how much of the
	// file it actually saw. R327
	ReaderDisagreement []string
	// Unread is every line those readers could not read, with its file, line and reason —
	// coverage, not an issue. R573
	Unread []UnreadLine
	// Delimiters is every markdown delimiter under specs/ and design/ that is not bold or
	// italics: issues, listed first. R557, R566
	Delimiters minispecsdom.DelimiterReport
	// UnreadCode is every code file the harvest could not read, or read only up to a string
	// or comment left open, with the reason: coverage, not an issue, and never silence. R516
	UnreadCode []string
}

// Validate runs all structural validations
type Validate struct {
	Project *project.Project
	Query   *query.Query
	// Wants names the result categories the caller reports, by ValidationResult field name;
	// nil wants them all. An expensive stage runs only when a wanted category consumes it, and
	// the cheap markdown stages always run. R577
	Wants map[string]bool
	// Timing receives one line per stage of Run, then a total; nil writes nothing. R580
	Timing io.Writer

	seqDocs map[string]*seqParse // each sequence file's one parse this run, by path (R625)
	uiDocs  map[string]*uiParse  // each UI file's one parse this run, by path (R662)
}

// harvestCategories are the result categories computed from the harvest of traceability
// comments in code; the harvest runs only when one of them is wanted. A category computed
// from the harvest and missing here would read empty under a phase, which reads as clean —
// the guard test runs every category alone to catch exactly that. R577, R578
var harvestCategories = []string{"MissingDesignRefs", "MissingSeqFragments", "MissingUIFragments", "MissingTraceability", "UnreadCode", "MissingImplCoverage"}

// CRC: crc-Validate.md | R580
// stageClock writes one line per stage of Run as it finishes, then the run's total. A nil
// writer makes every call a no-op, so a run without --timing pays nothing for it.
type stageClock struct {
	w           io.Writer
	start, last time.Time
}

func newStageClock(w io.Writer) *stageClock {
	now := time.Now()
	return &stageClock{w: w, start: now, last: now}
}

// done reports the stage that just finished and starts the next one's clock.
func (c *stageClock) done(stage string) {
	if c.w == nil {
		return
	}
	now := time.Now()
	c.line(stage, now.Sub(c.last).Round(time.Millisecond))
	c.last = now
}

// skipped reports a stage this run did not need. R580
func (c *stageClock) skipped(stage string) {
	if c.w == nil {
		return
	}
	c.line(stage, "skipped")
	c.last = time.Now()
}

// total reports the whole run.
func (c *stageClock) total() {
	if c.w == nil {
		return
	}
	c.line("total", time.Since(c.start).Round(time.Millisecond))
}

// line writes one timing line, so every stage, skipped or not, lines up in the same columns.
func (c *stageClock) line(stage string, value any) {
	fmt.Fprintf(c.w, "timing  %-20s %9s\n", stage, value)
}

// R577
// wants reports whether any of categories is wanted.
func (v *Validate) wants(categories ...string) bool {
	if v.Wants == nil {
		return true
	}
	for _, c := range categories {
		if v.Wants[c] {
			return true
		}
	}
	return false
}

// New creates a new Validate instance
func New(p *project.Project) *Validate {
	return &Validate{Project: p, Query: query.New(p)}
}

// Run executes all validations and returns the bucketed result.
func (v *Validate) Run() (*ValidationResult, error) {
	result := &ValidationResult{
		UnknownCRCRefs:      make(map[string][]string),
		MissingDesignRefs:   make(map[string][]string),
		MissingCRCSequences: make(map[string][]string),
		MissingSeqFragments: make(map[string][]string),
		MissingUIFragments:  make(map[string][]string),
		SeqNumberingGaps:    make(map[string][]string),
		SeqDuplicateIDs:     make(map[string][]string),
		SeqMalformedIDs:     make(map[string][]string),
		UINumbering:         make(map[string][]string),
		SeqBareSteps:        make(map[string][]string),
	}

	clock := newStageClock(v.Timing)
	reqs, err := v.Query.Requirements()
	if err != nil {
		return nil, fmt.Errorf("requirements.md: %w", err)
	}
	validReqs, retired, dups, numberingGaps := summarizeRequirements(reqs)
	result.DuplicateReqs = dups
	result.ReqNumberingGaps = numberingGaps
	clock.done("requirements")

	cards, err := v.parseAllCRCCards()
	if err != nil {
		return nil, err
	}
	for _, c := range cards {
		if len(c.Requirements) == 0 {
			result.OrphanCRCNoReqField = append(result.OrphanCRCNoReqField, filepath.Base(c.Path))
			continue
		}
		for _, ref := range c.Requirements {
			if !validReqs[ref] {
				name := filepath.Base(c.Path)
				result.UnknownCRCRefs[name] = append(result.UnknownCRCRefs[name], ref)
			}
		}
	}

	clock.done("crc cards")

	gaps, err := v.Query.Gaps()
	if err != nil {
		return nil, fmt.Errorf("design.md Gaps: %w", err)
	}
	approvedReqs := approvedGapReqs(gaps)
	seenGap := make(map[string]bool)
	for _, g := range gaps {
		if seenGap[g.ID] {
			result.DuplicateGapIDs = append(result.DuplicateGapIDs, g.ID)
		}
		seenGap[g.ID] = true
		if g.HasCheckbox && (g.Type == "A" || g.Type == "T") {
			result.CheckboxedPermanent = append(result.CheckboxedPermanent, g.ID)
		}
	}

	clock.done("gaps")

	covered := make(map[string]bool)
	for _, c := range cards {
		for _, ref := range c.Requirements {
			covered[ref] = true
		}
	}
	for id := range approvedReqs {
		covered[id] = true
	}
	for _, r := range reqs {
		if r.Retired || covered[r.ID] {
			continue
		}
		result.UncoveredReqs = append(result.UncoveredReqs, r.ID)
	}

	clock.done("coverage")

	artifacts, err := v.Query.Artifacts()
	if err != nil {
		return nil, fmt.Errorf("design.md Artifacts: %w", err)
	}
	result.UnlistedDesignFiles = v.unlistedDesignFiles(artifacts)
	result.MissingSpecSources, result.MalformedSpecSources = v.checkSpecSources(reqs)
	if issues, err := parser.ScanSourceLineIssues(v.Project.RequirementsPath()); err == nil {
		for _, iss := range issues {
			result.SuspiciousSourceLines = append(result.SuspiciousSourceLines,
				fmt.Sprintf("line %d: %s", iss.LineNum, strings.TrimSpace(iss.Line)))
		}
	}

	for _, c := range cards {
		for _, seq := range c.Sequences {
			if _, err := os.Stat(v.Project.DesignPath(seq)); os.IsNotExist(err) {
				name := filepath.Base(c.Path)
				result.MissingCRCSequences[name] = append(result.MissingCRCSequences[name], seq)
			}
		}
	}

	// A listed code file that does not exist is a missing artifact; the harvest leaves
	// those to this check.
	for _, art := range artifacts {
		for _, cf := range art.CodeFiles {
			if _, err := os.Stat(filepath.Join(v.Project.RootPath, cf.Path)); os.IsNotExist(err) && cf.Checked {
				result.MissingArtifacts = append(result.MissingArtifacts, cf.Path)
			}
		}
	}

	clock.done("artifacts")

	// R577 — the harvest is the expensive stage; it runs only when a wanted category reads it.
	if v.wants(harvestCategories...) {
		// CRC: crc-Validate.md | Seq: seq-validate.md | R29, R42, R68, R69, R513, R516
		// Every traceability fact below comes from the one harvest query implementation also
		// reads, so a ref counts here exactly where it counts there.
		configured, err := v.Project.Languages()
		if err != nil {
			return nil, err
		}
		harvest, err := parser.HarvestArtifacts(v.Project.RootPath, artifacts, configured)
		if err != nil {
			return nil, err
		}
		for _, u := range harvest.Unread {
			result.UnreadCode = append(result.UnreadCode, u.Where()+": "+u.Reason)
		}

		implCovered := make(map[string]bool)
		for _, fh := range harvest.Files {
			hasCRC := false
			for _, c := range fh.Comments {
				if len(c.CRC) > 0 {
					hasCRC = true
				}
				// CRC and Seq refs must resolve to files in design/.
				// dedupAndSortAll handles deduplication of the result list.
				for _, ref := range c.CRC {
					if _, err := os.Stat(v.Project.DesignPath(ref)); os.IsNotExist(err) {
						result.MissingDesignRefs[fh.Path] = append(result.MissingDesignRefs[fh.Path], ref)
					}
				}
				for _, ref := range c.Seq {
					file, fragment := parser.SplitSeqRef(ref)
					if _, err := os.Stat(v.Project.DesignPath(file)); os.IsNotExist(err) {
						result.MissingDesignRefs[fh.Path] = append(result.MissingDesignRefs[fh.Path], ref)
						continue
					}
					if fragment == "" {
						continue
					}
					doc, err := v.seqDoc(v.Project.DesignPath(file))
					if err != nil || !doc.Has(fragment) {
						result.MissingSeqFragments[fh.Path] = append(result.MissingSeqFragments[fh.Path], ref)
					}
				}
				// R662 — a UI item names a layout file, and its fragment a step of that file's UI reader.
				for _, ref := range c.UI {
					file, fragment := parser.SplitSeqRef(ref)
					path := v.Project.DesignPath(file)
					if _, err := os.Stat(path); os.IsNotExist(err) {
						result.MissingDesignRefs[fh.Path] = append(result.MissingDesignRefs[fh.Path], ref)
						continue
					}
					if fragment == "" {
						continue
					}
					if u, err := v.uiDoc(path); err != nil || !u.Has(fragment) {
						result.MissingUIFragments[fh.Path] = append(result.MissingUIFragments[fh.Path], ref)
					}
				}
				for _, ref := range c.Refs {
					if !validReqs[ref] && !retired[ref] {
						result.MissingDesignRefs[fh.Path] = append(result.MissingDesignRefs[fh.Path], ref)
					}
					implCovered[ref] = true
				}
			}
			if !hasCRC {
				result.MissingTraceability = append(result.MissingTraceability, fh.Path)
			}
		}

		for _, r := range reqs {
			if r.Retired || approvedReqs[r.ID] || implCovered[r.ID] {
				continue
			}
			result.MissingImplCoverage = append(result.MissingImplCoverage, r.ID)
		}
		clock.done("harvest")
	} else {
		clock.skipped("harvest")
	}
	v.validateSeqNumbering(result)
	v.validateUINumbering(result)
	clock.done("sequence numbering")

	if v.wants("VoidedAlarms") { // R577 — no phase reports the census
		v.checkAlarmFreshness(result)
		clock.done("census")
	} else {
		clock.skipped("census")
	}
	v.checkReaderAgreement(result)
	clock.done("reader agreement")
	v.checkDelimiters(result)
	clock.done("delimiters")
	dedupAndSortAll(result)
	clock.total()
	return result, nil
}

// validateSeqNumbering reads every seq-*.md file and records per-parent contiguity gaps and
// duplicate step ids for each numbered one, and the malformed ids of every one, numbered or not:
// a file whose only numbered-looking line has a doubled letter has no steps at all.
// R100, R101, R620, R624
func (v *Validate) validateSeqNumbering(result *ValidationResult) {
	matches, err := filepath.Glob(v.Project.DesignPath("seq-*.md"))
	if err != nil {
		return
	}
	for _, path := range matches {
		doc, err := v.seqDoc(path)
		if err != nil {
			continue
		}
		name := filepath.Base(path)
		if len(doc.Malformed) > 0 {
			result.SeqMalformedIDs[name] = append(result.SeqMalformedIDs[name], doc.Malformed...)
		}
		for _, st := range doc.BareSteps() { // R668
			result.SeqBareSteps[name] = append(result.SeqBareSteps[name], fmt.Sprintf("line %d: %s (write %s.)", st.Line(), st.ID, st.ID))
		}
		if !doc.Numbered() {
			continue
		}
		if gaps := doc.NumberingGaps(); len(gaps) > 0 {
			result.SeqNumberingGaps[name] = append(result.SeqNumberingGaps[name], gaps...)
		}
		if len(doc.Dupes) > 0 {
			result.SeqDuplicateIDs[name] = append(result.SeqDuplicateIDs[name], doc.Dupes...)
		}
	}
}

// CRC: crc-Validate.md | Seq: seq-ui.md#5 | R658
// validateUINumbering reads every UI file once and records its findings by kind: numbering gaps,
// duplicates, malformed IDs, elements under no numbered heading, and callouts naming no step.
func (v *Validate) validateUINumbering(result *ValidationResult) {
	var paths []string
	for _, pat := range []string{"ui-*.md", "manifest-ui*.md"} {
		m, _ := filepath.Glob(v.Project.DesignPath(pat))
		paths = append(paths, m...)
	}
	for _, path := range paths {
		u, err := v.uiDoc(path)
		if err != nil {
			continue
		}
		var found []string
		add := func(kind string, ids []string) {
			for _, id := range ids {
				found = append(found, kind+" "+id)
			}
		}
		add("gap", u.NumberingGaps())
		add("duplicate", u.Duplicates())
		add("malformed", stepIDs(u.Malformed()))
		add("unheaded", stepIDs(u.Unheaded()))
		for _, c := range u.Dangling() {
			found = append(found, fmt.Sprintf("dangling callout %s at line %d", c.ID, c.Line()))
		}
		if len(found) > 0 {
			result.UINumbering[filepath.Base(path)] = found
		}
	}
}

// stepIDs is each step's ID, in order.
func stepIDs(steps []minispecsdom.Step) []string {
	var out []string
	for _, st := range steps {
		out = append(out, st.ID)
	}
	return out
}

// uiParse is one UI file's parse, or the error reading it.
type uiParse struct {
	ui  *minispecsdom.UI
	err error
}

// CRC: crc-Validate.md | R662
// uiDoc is a UI file's one parse this run, shared by the anchor check and the numbering check.
func (v *Validate) uiDoc(path string) (*minispecsdom.UI, error) {
	if v.uiDocs == nil {
		v.uiDocs = map[string]*uiParse{}
	}
	p, ok := v.uiDocs[path]
	if !ok {
		u, err := parser.ParseUIDoc(path)
		p = &uiParse{u, err}
		v.uiDocs[path] = p
	}
	return p.ui, p.err
}

// parseSeqDoc is how the run parses a sequence file; a test counts parses through it.
var parseSeqDoc = parser.ParseSeqDoc

// seqParse is one sequence file's parse, or the error reading it.
type seqParse struct {
	doc *parser.SeqDoc
	err error
}

// CRC: crc-Validate.md | R625
// seqDoc is the run's one parse of a sequence file: the anchor check, which asks once per
// reference, and the numbering check read the same parse.
func (v *Validate) seqDoc(path string) (*parser.SeqDoc, error) {
	if v.seqDocs == nil {
		v.seqDocs = map[string]*seqParse{}
	}
	p, ok := v.seqDocs[path]
	if !ok {
		doc, err := parseSeqDoc(path)
		p = &seqParse{doc, err}
		v.seqDocs[path] = p
	}
	return p.doc, p.err
}

// summarizeRequirements returns a set of valid Rn IDs (any), the subset that are
// retired, the list of duplicates, and the list of missing numbers in sequence.
func summarizeRequirements(reqs []parser.Requirement) (valid map[string]bool, retired map[string]bool, dups []string, numGaps []string) {
	valid = make(map[string]bool)
	retired = make(map[string]bool)
	seen := make(map[int]bool)
	var nums []int
	for _, r := range reqs {
		valid[r.ID] = true
		if r.Retired {
			retired[r.ID] = true
		}
		n, _ := strconv.Atoi(strings.TrimPrefix(r.ID, "R"))
		if seen[n] {
			dups = append(dups, r.ID)
		}
		seen[n] = true
		nums = append(nums, n)
	}
	if len(nums) > 0 {
		sort.Ints(nums)
		for missing := 1; missing < nums[0]; missing++ {
			numGaps = append(numGaps, fmt.Sprintf("R%d", missing))
		}
		for i := 1; i < len(nums); i++ {
			for missing := nums[i-1] + 1; missing < nums[i]; missing++ {
				numGaps = append(numGaps, fmt.Sprintf("R%d", missing))
			}
		}
	}
	return
}

// parseAllCRCCards walks design/crc-*.md and returns parsed cards.
func (v *Validate) parseAllCRCCards() ([]parser.CRCCard, error) {
	files, err := v.Project.GlobCRCCards()
	if err != nil {
		return nil, err
	}
	cards := make([]parser.CRCCard, 0, len(files))
	for _, p := range files {
		c, err := parser.ParseCRCCard(p)
		if err != nil {
			continue
		}
		cards = append(cards, c)
	}
	return cards, nil
}

func (v *Validate) unlistedDesignFiles(artifacts []parser.Artifact) []string {
	patterns := []string{"crc-*.md", "seq-*.md", "ui-*.md", "test-*.md", "manifest-*.md"}
	listed := make(map[string]bool)
	for _, a := range artifacts {
		listed[a.DesignFile] = true
	}
	var unlisted []string
	for _, pat := range patterns {
		matches, _ := filepath.Glob(v.Project.DesignPath(pat))
		for _, m := range matches {
			base := filepath.Base(m)
			if !listed[base] {
				unlisted = append(unlisted, base)
			}
		}
	}
	return unlisted
}

// isCleanSpecPath reports whether s looks like a relative .md path with no
// embedded annotations. Allowed: A-Z, a-z, 0-9, `_`, `.`, `/`, `-`. Rejected:
// leading `/`, leading `-`, missing `.md` suffix, any other character (spaces,
// parens, backticks, etc.). R91
func isCleanSpecPath(s string) bool {
	if s == "" || !strings.HasSuffix(s, ".md") {
		return false
	}
	if s[0] == '/' || s[0] == '-' {
		return false
	}
	for _, ch := range s {
		switch {
		case ch >= 'A' && ch <= 'Z':
		case ch >= 'a' && ch <= 'z':
		case ch >= '0' && ch <= '9':
		case ch == '_', ch == '.', ch == '/', ch == '-':
		default:
			return false
		}
	}
	return true
}

// checkSpecSources walks every Source path in every requirement and bins them
// into "missing" (clean path but file not on disk) and "malformed" (path
// shape doesn't match — has spaces, parens, absolute leading slash, missing
// .md suffix, etc.). R90, R91
func (v *Validate) checkSpecSources(reqs []parser.Requirement) (missing, malformed []string) {
	checked := make(map[string]bool)
	for _, r := range reqs {
		for _, src := range r.Sources {
			if checked[src] {
				continue
			}
			checked[src] = true
			if !isCleanSpecPath(src) {
				malformed = append(malformed, src)
				continue
			}
			if _, ok := v.Project.ResolveSpecSource(src); !ok {
				missing = append(missing, src)
			}
		}
	}
	return
}

// approvedGapReqRe matches Rn or Rn-Rm in approved-gap descriptions.
var approvedGapReqRe = regexp.MustCompile(`R(\d+)(?:-R(\d+))?`)

// approvedGapReqs extracts requirement IDs referenced by approved (A-type)
// gaps. R65
func approvedGapReqs(gaps []parser.Gap) map[string]bool {
	reqs := make(map[string]bool)
	for _, g := range gaps {
		if g.Type != "A" {
			continue
		}
		for _, m := range approvedGapReqRe.FindAllStringSubmatch(g.Description, -1) {
			lo, _ := strconv.Atoi(m[1])
			hi := lo
			if m[2] != "" {
				hi, _ = strconv.Atoi(m[2])
			}
			for n := lo; n <= hi; n++ {
				reqs[fmt.Sprintf("R%d", n)] = true
			}
		}
	}
	return reqs
}

// dedupAndSortAll deduplicates and sorts every list field in the result.
func dedupAndSortAll(r *ValidationResult) {
	r.UncoveredReqs = dedupReqIDs(r.UncoveredReqs)
	r.MissingImplCoverage = dedupReqIDs(r.MissingImplCoverage)
	r.DuplicateReqs = dedupReqIDs(r.DuplicateReqs)
	r.ReqNumberingGaps = dedupReqIDs(r.ReqNumberingGaps)
	r.MissingArtifacts = dedupStrings(r.MissingArtifacts)
	r.MissingTraceability = dedupStrings(r.MissingTraceability)
	r.UnlistedDesignFiles = dedupStrings(r.UnlistedDesignFiles)
	r.MissingSpecSources = dedupStrings(r.MissingSpecSources)
	r.MalformedSpecSources = dedupStrings(r.MalformedSpecSources)
	r.SuspiciousSourceLines = dedupStrings(r.SuspiciousSourceLines)
	r.CheckboxedPermanent = dedupStrings(r.CheckboxedPermanent)
	r.DuplicateGapIDs = dedupStrings(r.DuplicateGapIDs)
	r.OrphanCRCNoReqField = dedupStrings(r.OrphanCRCNoReqField)
	for k, v := range r.UnknownCRCRefs {
		r.UnknownCRCRefs[k] = dedupReqIDs(v)
	}
	for k, v := range r.MissingDesignRefs {
		r.MissingDesignRefs[k] = dedupStrings(v)
	}
	for k, v := range r.MissingCRCSequences {
		r.MissingCRCSequences[k] = dedupStrings(v)
	}
	for k, v := range r.MissingSeqFragments {
		r.MissingSeqFragments[k] = dedupStrings(v)
	}
	for k, v := range r.MissingUIFragments {
		r.MissingUIFragments[k] = dedupStrings(v)
	}
	for k, v := range r.SeqNumberingGaps {
		r.SeqNumberingGaps[k] = dedupStrings(v)
	}
	for k, v := range r.SeqDuplicateIDs {
		r.SeqDuplicateIDs[k] = dedupStrings(v)
	}
	for k, v := range r.SeqMalformedIDs {
		r.SeqMalformedIDs[k] = dedupStrings(v)
	}
}

func dedupStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func dedupReqIDs(in []string) []string {
	seen := make(map[int]bool, len(in))
	nums := make([]int, 0, len(in))
	for _, id := range in {
		n, err := strconv.Atoi(strings.TrimPrefix(id, "R"))
		if err != nil || seen[n] {
			continue
		}
		seen[n] = true
		nums = append(nums, n)
	}
	sort.Ints(nums)
	out := make([]string, len(nums))
	for i, n := range nums {
		out[i] = fmt.Sprintf("R%d", n)
	}
	return out
}

// FormatRanges collapses consecutive Rn IDs into hyphenated ranges. R85
// Inputs are expected to be deduplicated and sorted; non-Rn entries are ignored.
func FormatRanges(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	nums := make([]int, 0, len(ids))
	for _, id := range ids {
		n, err := strconv.Atoi(strings.TrimPrefix(id, "R"))
		if err != nil {
			continue
		}
		nums = append(nums, n)
	}
	if len(nums) == 0 {
		return ""
	}

	var parts []string
	start, prev := nums[0], nums[0]
	flush := func() {
		if start == prev {
			parts = append(parts, fmt.Sprintf("R%d", start))
		} else {
			parts = append(parts, fmt.Sprintf("R%d-%d", start, prev))
		}
	}
	for i := 1; i < len(nums); i++ {
		if nums[i] == prev+1 {
			prev = nums[i]
			continue
		}
		flush()
		start, prev = nums[i], nums[i]
	}
	flush()
	return strings.Join(parts, ", ")
}

// HasIssues returns true if any issues were found.
func (r *ValidationResult) HasIssues() bool {
	return len(r.UncoveredReqs) > 0 ||
		len(r.MissingImplCoverage) > 0 ||
		len(r.DuplicateReqs) > 0 ||
		len(r.ReqNumberingGaps) > 0 ||
		len(r.UnknownCRCRefs) > 0 ||
		len(r.MissingArtifacts) > 0 ||
		len(r.MissingTraceability) > 0 ||
		len(r.MissingDesignRefs) > 0 ||
		len(r.UnlistedDesignFiles) > 0 ||
		len(r.MissingSpecSources) > 0 ||
		len(r.MalformedSpecSources) > 0 ||
		len(r.SuspiciousSourceLines) > 0 ||
		len(r.MissingCRCSequences) > 0 ||
		len(r.MissingSeqFragments) > 0 ||
		len(r.MissingUIFragments) > 0 ||
		len(r.SeqNumberingGaps) > 0 ||
		len(r.SeqDuplicateIDs) > 0 ||
		len(r.SeqMalformedIDs) > 0 ||
		len(r.UINumbering) > 0 ||
		len(r.SeqBareSteps) > 0 ||
		len(r.CheckboxedPermanent) > 0 ||
		len(r.DuplicateGapIDs) > 0 ||
		len(r.OrphanCRCNoReqField) > 0 ||
		len(r.VoidedAlarms) > 0 ||
		len(r.ReaderDisagreement) > 0 ||
		len(r.Delimiters) > 0
}

// FormatText returns the issues-only text report. R84, R88
func (r *ValidationResult) FormatText() string {
	if !r.HasIssues() {
		return r.unreadNote() + "phase: validate OK\n"
	}

	var sb strings.Builder
	sb.WriteString("issues:\n")
	// R566 — a misread line is a likely explanation for the findings over the same documents.
	sb.WriteString(delimiterSection(r.Delimiters))
	// R327 — listed first, because every finding below it reads through the document
	// reader alone.
	if len(r.ReaderDisagreement) > 0 {
		sb.WriteString("  the two readers disagree:\n")
		for _, d := range r.ReaderDisagreement {
			fmt.Fprintf(&sb, "    %s\n", d)
		}
	}

	if s := FormatRanges(r.UncoveredReqs); s != "" {
		fmt.Fprintf(&sb, "  uncovered requirements: %s\n", s)
	}
	if s := FormatRanges(r.MissingImplCoverage); s != "" {
		fmt.Fprintf(&sb, "  missing impl coverage: %s\n", s)
	}
	if s := FormatRanges(r.DuplicateReqs); s != "" {
		fmt.Fprintf(&sb, "  duplicate requirements: %s\n", s)
	}
	if s := FormatRanges(r.ReqNumberingGaps); s != "" {
		fmt.Fprintf(&sb, "  numbering gaps: %s\n", s)
	}
	if len(r.UnknownCRCRefs) > 0 {
		fmt.Fprintf(&sb, "  unknown CRC refs: %s\n", formatFileMap(r.UnknownCRCRefs, FormatRanges))
	}
	if len(r.MissingArtifacts) > 0 {
		fmt.Fprintf(&sb, "  missing artifacts: %s\n", strings.Join(r.MissingArtifacts, ", "))
	}
	if len(r.MissingTraceability) > 0 {
		fmt.Fprintf(&sb, "  missing traceability: %s\n", strings.Join(r.MissingTraceability, ", "))
	}
	if len(r.MissingDesignRefs) > 0 {
		fmt.Fprintf(&sb, "  missing design refs: %s\n", formatFileMap(r.MissingDesignRefs, joinComma))
	}
	if len(r.UnlistedDesignFiles) > 0 {
		fmt.Fprintf(&sb, "  unlisted design files: %s\n", strings.Join(r.UnlistedDesignFiles, ", "))
	}
	if len(r.MissingSpecSources) > 0 {
		fmt.Fprintf(&sb, "  missing spec sources: %s\n", strings.Join(r.MissingSpecSources, ", "))
	}
	if len(r.MalformedSpecSources) > 0 {
		fmt.Fprintf(&sb, "  malformed Source values: %s\n", strings.Join(r.MalformedSpecSources, "; "))
	}
	if len(r.SuspiciousSourceLines) > 0 {
		fmt.Fprintf(&sb, "  suspicious Source lines: %s\n", strings.Join(r.SuspiciousSourceLines, "; "))
	}
	if len(r.MissingCRCSequences) > 0 {
		fmt.Fprintf(&sb, "  CRC sequences not found: %s\n", formatFileMap(r.MissingCRCSequences, joinComma))
	}
	if len(r.MissingSeqFragments) > 0 {
		fmt.Fprintf(&sb, "  missing seq anchors: %s\n", formatFileMap(r.MissingSeqFragments, joinComma))
	}
	if len(r.MissingUIFragments) > 0 { // R662
		fmt.Fprintf(&sb, "  missing ui anchors: %s\n", formatFileMap(r.MissingUIFragments, joinComma))
	}
	if len(r.SeqNumberingGaps) > 0 {
		fmt.Fprintf(&sb, "  seq numbering gaps: %s\n", formatFileMap(r.SeqNumberingGaps, joinComma))
	}
	if len(r.SeqDuplicateIDs) > 0 {
		fmt.Fprintf(&sb, "  seq duplicate IDs: %s\n", formatFileMap(r.SeqDuplicateIDs, joinComma))
	}
	if len(r.SeqMalformedIDs) > 0 { // R624
		fmt.Fprintf(&sb, "  seq malformed IDs (one letter per segment; make the step a child, or renumber): %s\n", formatFileMap(r.SeqMalformedIDs, joinComma))
	}
	if len(r.SeqBareSteps) > 0 { // R668
		fmt.Fprintf(&sb, "  seq bare top-level steps (a single segment needs its dot): %s\n", formatFileMap(r.SeqBareSteps, joinComma))
	}
	if len(r.UINumbering) > 0 { // R658
		fmt.Fprintf(&sb, "  ui layout numbering: %s\n", formatFileMap(r.UINumbering, joinComma))
	}
	if len(r.VoidedAlarms) > 0 {
		// One line each rather than a joined list: every entry names a different
		// document, test and site, and a comma-joined run of those is unreadable.
		sb.WriteString("  fire alarms whose proof has expired:\n")
		for _, a := range r.VoidedAlarms {
			fmt.Fprintf(&sb, "    %s\n", a)
		}
	}
	if len(r.OrphanCRCNoReqField) > 0 {
		fmt.Fprintf(&sb, "  CRCs without Requirements field: %s\n", strings.Join(r.OrphanCRCNoReqField, ", "))
	}
	if len(r.CheckboxedPermanent) > 0 {
		fmt.Fprintf(&sb, "  permanent gaps with checkbox: %s\n", strings.Join(r.CheckboxedPermanent, ", "))
	}
	if len(r.DuplicateGapIDs) > 0 {
		fmt.Fprintf(&sb, "  duplicate gap IDs: %s\n", strings.Join(r.DuplicateGapIDs, ", "))
	}

	sb.WriteString(r.sourceFixInstructions())

	sb.WriteString(r.unreadNote())
	sb.WriteString("\nphase: validate FAILED\n")
	return sb.String()
}

// sourceFormatFix describes the canonical `**Source:**` format. R92
const sourceFormatFix = `  Source lines in requirements.md must match this exact format:
    **Source:** path/to/spec.md
  Multiple sources are allowed, comma-separated:
    **Source:** path/a.md, path/b.md
  Each path must be relative (no leading slash), end in ` + "`.md`" + `, and
  contain no annotations, parenthetical comments, spaces, or backticks. If
  context about a source needs to be recorded, put it in the requirement
  text or in the spec file itself, not the Source line.
`

// missingSourceFix names the three legitimate repairs for a Source whose spec
// is gone, and forecloses the fourth — deleting the orphaned requirements —
// because the numbering gap that opens invites a renumber, and a renumber
// repoints every anchor while leaving every check green. R188
const missingSourceFix = `  A missing Source means its spec was renamed, merged, or deleted. Repair by
  case — never by deleting the requirements:
    renamed  rewrite the **Source:** to the new path
    merged   repoint the **Source:** at the absorbing spec; nothing retires
    deleted  retire each requirement (minispec update retire <Rn> - "<spec>
             deleted"), move them under a **Source:** specs/deleted.md block,
             and record the spec's name, a one-line description, and its
             requirement numbers in specs/deleted.md
  Requirement numbers are never renumbered and never reused. Deleting the
  orphaned requirements opens a numbering gap, and renumbering to close it
  points every design and code anchor at a different requirement — which
  nothing detects, because all the numbers still exist.
`

// sourceFixInstructions returns the crank-handle block for whichever Source
// diagnostics fired, or "" when none did. Both halves sit under one header.
// R92, R188
func (r *ValidationResult) sourceFixInstructions() string {
	var halves []string
	if len(r.MalformedSpecSources) > 0 || len(r.SuspiciousSourceLines) > 0 {
		halves = append(halves, sourceFormatFix)
	}
	if len(r.MissingSpecSources) > 0 {
		halves = append(halves, missingSourceFix)
	}
	if len(halves) == 0 {
		return ""
	}
	// Each half ends in a newline, so joining on one puts a blank line between them.
	return "\nfix instructions:\n" + strings.Join(halves, "\n")
}

// formatFileMap renders a map of file -> []ref entries, sorted by key, using
// the supplied renderer to stringify each value list.
func formatFileMap(m map[string][]string, render func([]string) string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s → %s", k, render(m[k])))
	}
	return strings.Join(parts, "; ")
}

func joinComma(s []string) string { return strings.Join(s, ", ") }

// CRC: crc-Validate.md | Seq: seq-alarm-freshness.md#2.1 | R179, R183, R184
// checkAlarmFreshness reports recorded fault injections whose proof has expired.
//
// Only stale and unresolvable alarms reach the result. An alarm that was never recorded
// as pulled, or that names no injection site, is real information and belongs to
// `query alarms`: a project adopting the convention carries many of each, the counts
// fall slowly, and a line reporting a non-zero number on every run for months is the
// recurring nag this project distinguishes from a closable gripe.
//
// Silent when anything goes wrong reading the documents. This check is an addition to
// an existing validator, and a malformed test design must not break the checks a
// project already depends on.
func (v *Validate) checkAlarmFreshness(result *ValidationResult) {
	docs, err := filepath.Glob(filepath.Join(v.Project.DesignDir, "test-*.md"))
	if err != nil || len(docs) == 0 {
		return
	}
	var alarms []parser.Alarm
	for _, d := range docs {
		found, err := parser.ParseTestDoc(d)
		if err != nil {
			continue
		}
		alarms = append(alarms, found...)
	}
	if len(alarms) == 0 {
		return
	}
	git := project.NewGit(v.Project.RootPath)
	for _, a := range alarm.Voided(alarm.Assess(alarms, git)) {
		switch a.State {
		case alarm.Stale:
			result.VoidedAlarms = append(result.VoidedAlarms, fmt.Sprintf(
				"%s: %s — proof pulled %s, but %s changed %s",
				a.Alarm.Doc, a.Alarm.Test, a.Alarm.Pulled.Format("2006-01-02"), a.Site, a.Changed))
		case alarm.Unresolvable:
			result.VoidedAlarms = append(result.VoidedAlarms, fmt.Sprintf(
				"%s: %s — git cannot resolve %s, so the anchor no longer points at anything",
				a.Alarm.Doc, a.Alarm.Test, a.Site))
		}
	}
}

// R328
// unreadNote is the coverage statement: what the design-document readers and the code
// harvest could not read, printed whether or not anything else fired, because a reader
// takes silence about coverage as a claim of completeness.
func (r *ValidationResult) unreadNote() string {
	return r.unreadLinesNote() + r.unreadCodeNote()
}

// CRC: crc-Validate.md | R516
// unreadCodeNote names every code file the harvest could not read, with the reason, so a
// coverage answer never reads clean over code nobody searched.
func (r *ValidationResult) unreadCodeNote() string {
	if len(r.UnreadCode) == 0 {
		return ""
	}
	return fmt.Sprintf("note: %d code file(s) were not read, so their traceability comments were not counted:\n      %s\n",
		len(r.UnreadCode), strings.Join(r.UnreadCode, "\n      "))
}

// CRC: crc-Validate.md | R573
// unreadLinesNote names each design-document line the readers could not read.
func (r *ValidationResult) unreadLinesNote() string {
	return unreadNoteText(r.Unread, "an entry-like line outside the shape, or a group never closed, which\n"+
		"      takes the rest of its file with it; every check above is blind to what they hold:")
}

var (
	gapLineRe  = regexp.MustCompile(`^\s*- (?:\[[ x]\] )?([SRDCIOAT]\d+):`)
	reqLineRe  = regexp.MustCompile(`^- \*\*(?:~~)?(R\d+):`)
	gapsHeadRe = regexp.MustCompile(`^## Gaps\s*$`)
)

// CRC: crc-Validate.md | R327, R573
// checkReaderAgreement is the second opinion over the design documents the dependency's
// readers own. The line scan is deliberately naive — a regex over lines, bounded for the
// gaps section by its heading and the next level-2 heading — so it cannot share the
// reader's blind spot: a reader that lost a file's tail to one unclosed span agrees with
// itself forever, and only a scan built on nothing it built on can say how much of the
// file it actually saw. Measured 2026-09-07 on this repository's test-Update.md: six
// alarm entries by line, two by the reader, one unread line reported.
func (v *Validate) checkReaderAgreement(result *ValidationResult) {
	design, _ := v.Query.Design() // the run's one reading; on an error the check reads for itself
	findings, unread := readerAgreement(v.Project.DesignDir, design)
	result.ReaderDisagreement = append(result.ReaderDisagreement, findings...)
	result.Unread = append(result.Unread, unread...)
}

// CRC: crc-Validate.md | R649, R650
// readerAgreement runs the three comparisons over a design directory and returns the
// findings and every unread line, named under the design directory: design.md's from every
// view, the manifests' included. design is the run's one reading of design.md, or nil to read it
// here. Separate from the Validate so a test can run it over a directory with no project.
func readerAgreement(designDir string, design *parser.DesignDoc) (findings []string, unread []UnreadLine) {
	note := func(name string, left []minispecsdom.Unread) {
		unread = append(unread, unreadLines(filepath.Join(filepath.Base(designDir), name), left)...)
	}
	designPath := filepath.Join(designDir, "design.md")
	if src, err := os.ReadFile(designPath); err == nil {
		if design == nil {
			design, _ = parser.ReadDesign(designPath)
		}
		if design != nil {
			byReader := map[string]bool{}
			for _, g := range design.Gaps {
				byReader[g.ID] = true
			}
			byLine := scanIDs(gapsSection(string(src)), gapLineRe)
			findings = append(findings, disagreements("design.md", "gap", byLine, byReader)...)
			note("design.md", design.Unread)
		}
	}
	reqPath := filepath.Join(designDir, "requirements.md")
	if src, err := os.ReadFile(reqPath); err == nil {
		if reqs, left, rerr := parser.ParseRequirementsReport(reqPath); rerr == nil {
			byReader := map[string]bool{}
			for _, r := range reqs {
				byReader[r.ID] = true
			}
			byLine := scanIDs(strings.Split(string(src), "\n"), reqLineRe)
			findings = append(findings, disagreements("requirements.md", "requirement", byLine, byReader)...)
			note("requirements.md", left)
		}
	}
	// Test designs compare entry counts rather than titles: a title is display, and the
	// reader's may differ from the heading's text.
	docs, _ := filepath.Glob(filepath.Join(designDir, "test-*.md"))
	for _, doc := range docs {
		src, err := os.ReadFile(doc)
		if err != nil {
			continue
		}
		byLine := 0
		for _, line := range strings.Split(string(src), "\n") {
			if strings.HasPrefix(line, "## Test:") {
				byLine++
			}
		}
		td := minispecsdom.ParseTestDoc(string(src))
		name := filepath.Base(doc)
		if byReader := len(td.Tests()); byReader != byLine {
			findings = append(findings, fmt.Sprintf("%s: %d test entries by line, %d by the document reader", name, byLine, byReader))
		}
		note(name, td.Unread())
	}
	return findings, unread
}

// gapsSection returns the lines of the design document's `## Gaps` section, the heading
// exclusive to the next level-2 heading: the line scan's bound.
func gapsSection(src string) []string {
	var lines []string
	in := false
	for _, line := range strings.Split(src, "\n") {
		switch {
		case gapsHeadRe.MatchString(line):
			in = true
		case strings.HasPrefix(line, "## "):
			in = false
		case in:
			lines = append(lines, line)
		}
	}
	return lines
}

// scanIDs collects the IDs the pattern captures, one line at a time — the naive reading
// the document reader is held against.
func scanIDs(lines []string, pattern *regexp.Regexp) map[string]bool {
	ids := map[string]bool{}
	for _, line := range lines {
		if m := pattern.FindStringSubmatch(line); m != nil {
			ids[m[1]] = true
		}
	}
	return ids
}

// disagreements names the IDs one reading has and the other does not, both ways, sorted,
// consecutive numbers collapsed to ranges: a reader that lost a file's tail names hundreds.
func disagreements(file, kind string, byLine, byReader map[string]bool) []string {
	var out []string
	if only := onlyIn(byLine, byReader); len(only) > 0 {
		out = append(out, fmt.Sprintf("%s: the line scan read %s %s that the document reader returned no entry for", file, kind, idRanges(only)))
	}
	if only := onlyIn(byReader, byLine); len(only) > 0 {
		out = append(out, fmt.Sprintf("%s: the document reader returned %s %s that the line scan did not read", file, kind, idRanges(only)))
	}
	return out
}

// idRanges collapses sorted IDs of one letter-prefix shape into `O3-O7` runs per prefix.
func idRanges(ids []string) string {
	byPrefix := map[string][]int{}
	var order []string
	for _, id := range ids {
		prefix, n, numbered := splitID(id)
		if !numbered {
			byPrefix[id] = nil
			order = append(order, id)
			continue
		}
		if _, seen := byPrefix[prefix]; !seen {
			order = append(order, prefix)
		}
		byPrefix[prefix] = append(byPrefix[prefix], n)
	}
	var parts []string
	for _, prefix := range order {
		nums := byPrefix[prefix]
		if nums == nil {
			parts = append(parts, prefix)
			continue
		}
		sort.Ints(nums)
		start, prev := nums[0], nums[0]
		flush := func() {
			if start == prev {
				parts = append(parts, fmt.Sprintf("%s%d", prefix, start))
			} else {
				parts = append(parts, fmt.Sprintf("%s%d-%s%d", prefix, start, prefix, prev))
			}
		}
		for _, n := range nums[1:] {
			if n == prev+1 {
				prev = n
				continue
			}
			flush()
			start, prev = n, n
		}
		flush()
	}
	return strings.Join(parts, ", ")
}

// splitID divides an ID like `O37` into its letter prefix and its number. An ID that does
// not end in one is not numbered, and stands alone as its own prefix.
func splitID(id string) (prefix string, n int, numbered bool) {
	i := 0
	for i < len(id) && (id[i] < '0' || id[i] > '9') {
		i++
	}
	n, err := strconv.Atoi(id[i:])
	if err != nil {
		return id, 0, false
	}
	return id[:i], n, true
}

func onlyIn(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
