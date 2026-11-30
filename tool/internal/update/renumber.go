// CRC: crc-Renumber.md | Seq: seq-renumber.md | R635, R636, R637, R638, R639, R640
package update

import (
	"cmp"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/zot/minispec/internal/minispecsdom"
	"github.com/zot/minispec/internal/parser"
	"github.com/zot/minispec/internal/project"
	"github.com/zot/minispec/internal/query"
)

// MaxLineWidth is the skill's line limit, past which a widened line is named.
const MaxLineWidth = 150

// renumberBeforeWrite runs between the plan and the write: a test seam for a file changed in
// that window.
var renumberBeforeWrite = func() {}

// CitationMove is one citation of a moving step: where it stands, as written, and what it
// becomes; New is empty for one kept or not found.
type CitationMove struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Old  string `json:"old"`
	New  string `json:"new,omitempty"`

	offset int
}

// BranchCitation is a citation of a moving step in a line another branch or worktree added.
type BranchCitation = project.AddedLine

// BranchCitationsError is the refusal when another branch or worktree added a citation of a
// moving step: merged after the renumber, it would mean another step.
type BranchCitationsError struct{ Citations []BranchCitation }

func (e *BranchCitationsError) Error() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "%d citation(s) of a moving step were added on another branch or worktree, where a renumber cannot reach; nothing was written:", len(e.Citations))
	for _, c := range e.Citations {
		fmt.Fprintf(&sb, "\n  %s: %s:%d: %s", c.Where, c.File, c.Line, c.Text)
	}
	return sb.String()
}

// RenumberReport is the plan: what moves, every reference and what becomes of it, the width
// changes, the population, and the files written.
type RenumberReport struct {
	File       string                     `json:"file"`
	DryRun     bool                       `json:"dryRun"`
	Moves      []minispecsdom.StepRename  `json:"moves"`
	Rewritten  []CitationMove             `json:"rewritten"`
	Kept       []CitationMove             `json:"kept"`
	NotFound   []CitationMove             `json:"notFound"`
	Absorbed   []minispecsdom.WidthChange `json:"absorbed"`
	Unabsorbed []minispecsdom.WidthChange `json:"unabsorbed"`
	Long       []minispecsdom.WidthChange `json:"long"`
	CodeFiles  int                        `json:"codeFiles"`
	Documents  int                        `json:"documents"`
	Unread     []string                   `json:"unread"`
	Branches   []BranchCitation           `json:"branches"`
	Written    []string                   `json:"written"`
}

// CRC: crc-Renumber.md | R637
// isHistory reports whether a document records what a step meant then: the done file and every
// carve done/ folder.
func isHistory(rel string) bool {
	return rel == "DONE.md" ||
		strings.HasPrefix(rel, parser.PublicCarvesDir+"/done/") ||
		strings.HasPrefix(rel, parser.PrivateCarvesDir+"/done/")
}

// moving reports whether step is within any root of the map.
func moving(step string, roots []minispecsdom.StepRename) bool {
	return slices.ContainsFunc(roots, func(r minispecsdom.StepRename) bool { return minispecsdom.StepWithin(step, r.From) })
}

// citesMoving splits a citation and reports whether it names the file by base name and a step
// within a moving root.
func citesMoving(text, base string, roots []minispecsdom.StepRename) (file, frag string, ok bool) {
	file, frag = parser.SplitSeqRef(text)
	return file, frag, path.Base(file) == base && frag != "" && moving(frag, roots)
}

// CRC: crc-Renumber.md | Seq: seq-renumber.md#2 | R635, R636, R637, R638, R639, R640
//
// Renumber moves the steps of one sequence file by a map of subtree roots — mapText, or the
// map OpenMap makes for open — and rewrites every citation of a moving step through the same
// map. Every refusal comes before any write, every file is rendered and read back before the
// first is written, and under dryRun nothing is written at all.
func (u *Update) Renumber(root, file, mapText, open string, dryRun bool) (*RenumberReport, error) {
	abs := u.Project.DesignPath(file)
	if _, err := os.Stat(abs); err != nil {
		abs, _ = filepath.Abs(file)
	}
	b, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return nil, err
	}
	rel = filepath.ToSlash(rel)
	rep := &RenumberReport{File: rel, DryRun: dryRun}

	// step 2.2, 2.3 — the roots, checked against the file
	seq := minispecsdom.ParseSeq(string(b))
	var roots []minispecsdom.StepRename
	if open != "" {
		roots, err = seq.OpenMap(open)
	} else {
		roots, err = minispecsdom.ParseStepMap(mapText)
	}
	if err != nil {
		return nil, err
	}
	if rep.Moves, err = seq.Moves(roots); err != nil {
		return nil, err
	}

	// step 2.4, 2.5 — every citation of a moving step, classified
	set, err := query.New(u.Project).SeqCitations(root)
	if err != nil {
		return nil, err
	}
	rep.CodeFiles, rep.Documents, rep.Unread = set.CodeFiles, set.Documents, set.Unread
	base := path.Base(rel)
	cuts := map[string][]CitationMove{}
	for _, r := range set.Refs {
		f, frag, ok := citesMoving(r.Text, base, roots)
		if !ok {
			continue
		}
		mv := CitationMove{File: r.File, Line: r.Line, Old: r.Text, offset: r.Offset}
		switch {
		case isHistory(r.File):
			rep.Kept = append(rep.Kept, mv)
		case !seq.Has(frag):
			rep.NotFound = append(rep.NotFound, mv)
		default:
			to, _ := minispecsdom.MapStepID(frag, roots)
			mv.New = f + "#" + to
			rep.Rewritten = append(rep.Rewritten, mv)
			cuts[r.File] = append(cuts[r.File], mv)
		}
	}

	// step 2.6 — the branch check
	if rep.Branches, err = branchCitations(root, base, roots); err != nil {
		return nil, err
	}
	if len(rep.Branches) > 0 && !dryRun {
		return rep, &BranchCitationsError{Citations: rep.Branches}
	}

	// step 2.7 — every render planned and read back, the sequence file first
	files := []string{rel}
	for f := range cuts {
		if f != rel {
			files = append(files, f)
		}
	}
	slices.Sort(files[1:])
	var edits []parser.FileEdit
	for _, f := range files {
		fileAbs := filepath.Join(root, filepath.FromSlash(f))
		src, out, err := parser.RenderFile(fileAbs, func(src string) (string, error) {
			out, err := spliceCitations(f, src, cuts[f])
			if err != nil || f != rel {
				return out, err
			}
			s := minispecsdom.ParseSeq(out)
			changes, err := s.Renumber(roots)
			if err != nil {
				return "", err
			}
			widthLists(rep, changes)
			return s.Render()
		})
		if err != nil {
			return nil, err
		}
		if out == src {
			continue
		}
		rep.Written = append(rep.Written, f)
		edits = append(edits, parser.FileEdit{Path: fileAbs, Render: func(cur string) (string, error) {
			if cur != src {
				return "", fmt.Errorf("%s changed after the renumber read it; nothing was written", f)
			}
			return out, nil
		}})
	}

	// step 2.8, 2.9
	if dryRun {
		return rep, nil
	}
	renumberBeforeWrite()
	return rep, parser.EditFiles(edits...)
}

// CRC: crc-Renumber.md | R640
// widthLists sorts the sequence file's width changes into absorbed and not, and names every line
// the splice left longer than the skill's limit.
func widthLists(rep *RenumberReport, changes []minispecsdom.WidthChange) {
	for _, c := range changes {
		if c.Absorbed {
			rep.Absorbed = append(rep.Absorbed, c)
		} else {
			rep.Unabsorbed = append(rep.Unabsorbed, c)
		}
		if n := utf8.RuneCountInString(c.New); n > MaxLineWidth && n > utf8.RuneCountInString(c.Old) {
			rep.Long = append(rep.Long, c)
		}
	}
}

// CRC: crc-Renumber.md | R636, R639
// spliceCitations rewrites a file's citations from the end backward, refusing any that is not
// where it was read, then reads the file's citations back: every one as before but those
// rewritten, which must read as their new text.
func spliceCitations(file, src string, moves []CitationMove) (string, error) {
	if len(moves) == 0 {
		return src, nil
	}
	newAt := map[int]string{}
	for _, m := range moves {
		newAt[m.offset] = m.New
	}
	var want []string
	for _, r := range query.SeqCitationsIn(file, src) {
		if n, ok := newAt[r.Offset]; ok {
			want = append(want, n)
		} else {
			want = append(want, r.Text)
		}
	}
	out := src
	sorted := slices.Clone(moves)
	slices.SortFunc(sorted, func(a, b CitationMove) int { return cmp.Compare(b.offset, a.offset) })
	for _, m := range sorted {
		if m.offset+len(m.Old) > len(out) || out[m.offset:m.offset+len(m.Old)] != m.Old {
			return "", fmt.Errorf("%s:%d: %s is not where it was read; nothing was written", file, m.Line, m.Old)
		}
		out = out[:m.offset] + m.New + out[m.offset+len(m.Old):]
	}
	var got []string
	for _, r := range query.SeqCitationsIn(file, out) {
		got = append(got, r.Text)
	}
	if !slices.Equal(got, want) {
		return "", fmt.Errorf("%s: the citations did not read back as rewritten; nothing was written", file)
	}
	return out, nil
}

// CRC: crc-Renumber.md | R638
// branchCitations is every citation of a moving step in the lines another local branch or
// worktree added since its merge base with HEAD.
func branchCitations(root, base string, roots []minispecsdom.StepRename) ([]BranchCitation, error) {
	added, err := project.NewGit(root).AddedSince()
	if err != nil {
		return nil, err
	}
	var out []BranchCitation
	for _, a := range added {
		for _, r := range query.SeqCitationsIn(a.File, a.Text) {
			if _, _, ok := citesMoving(r.Text, base, roots); ok {
				out = append(out, BranchCitation{Where: a.Where, File: a.File, Line: a.Line, Text: r.Text})
			}
		}
	}
	return out, nil
}
