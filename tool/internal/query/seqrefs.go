// CRC: crc-Query.md | R627, R628, R629
package query

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/zot/minispec/internal/minispecsdom"
	"github.com/zot/minispec/internal/parser"
	"github.com/zot/minispec/internal/project"
)

// seqCitationRe is a markdown citation of a sequence step: an optional path, the file, and an
// optional `#` fragment, not glued to a word on either side; docSeqRefs checks the side after. R628
var seqCitationRe = regexp.MustCompile(`(?:^|[^A-Za-z0-9_-])((?:[A-Za-z0-9_.-]+/)*(seq-[A-Za-z0-9_-]+\.md)(?:#([0-9][0-9a-z.]*))?)`)

// SeqRef is one reference to a sequence step: where it stands, its form, and the text as written.
type SeqRef struct {
	File string `json:"file"` // repository-relative
	Line int    `json:"line"`
	Form string `json:"form"` // "code" or "markdown"
	Text string `json:"text"`
}

// SeqRefsAsked is one step asked about and every reference within it.
type SeqRefsAsked struct {
	Asked string   `json:"asked"`
	Refs  []SeqRef `json:"refs"`
}

// SeqRefsReport is the answer with its population: what was read, what could not be, and what
// was out of reach.
type SeqRefsReport struct {
	Asked          []SeqRefsAsked `json:"asked"`
	CodeFiles      int            `json:"codeFiles"`
	Documents      int            `json:"documents"`
	Unread         []string       `json:"unread"`
	OtherBranches  []string       `json:"otherBranches"`
	OtherWorktrees []string       `json:"otherWorktrees"`
}

// seqTarget is one asked reference split: the file's base name and the step, "" for the file.
type seqTarget struct{ file, step string }

func (t seqTarget) holds(ref string) bool {
	file, frag := parser.SplitSeqRef(ref)
	if filepath.Base(file) != t.file {
		return false
	}
	return t.step == "" || (frag != "" && minispecsdom.StepWithin(frag, t.step))
}

// CRC: crc-Query.md | R627
// selectSeqRefs groups refs under each asked step: the references to it and to every step
// within it, by segment; a bare file takes every reference to that file.
func selectSeqRefs(asked []string, refs []SeqRef) []SeqRefsAsked {
	out := make([]SeqRefsAsked, len(asked))
	for i, a := range asked {
		file, step := parser.SplitSeqRef(a)
		t := seqTarget{filepath.Base(file), step}
		out[i].Asked = a
		for _, r := range refs {
			if t.holds(r.Text) {
				out[i].Refs = append(out[i].Refs, r)
			}
		}
	}
	return out
}

// CRC: crc-Query.md | R628
// codeSeqRefs is every Seq field in the harvested files, each at its comment's line, and every
// citation in a comment's text, as written, that no Seq field on its line holds: a comment the
// traceability grammar read in part or not at all, named so it can be repaired.
func codeSeqRefs(files []parser.FileHarvest) (refs, unread []SeqRef) {
	for _, fh := range files {
		seqAt := map[int][]string{}
		for _, c := range fh.Comments {
			seqAt[c.Line] = append(seqAt[c.Line], c.Seq...)
			for _, ref := range c.Seq {
				refs = append(refs, SeqRef{File: fh.Path, Line: c.Line, Form: "code", Text: ref})
			}
		}
		for _, raw := range fh.Raw {
			for _, cited := range docSeqRefs(fh.Path, raw.Text) {
				if !slices.Contains(seqAt[raw.Line], cited.Text) {
					unread = append(unread, SeqRef{File: fh.Path, Line: raw.Line, Form: "unread", Text: cited.Text})
				}
			}
		}
	}
	return refs, unread
}

// CRC: crc-Query.md | R628
// unreadWithin names each citation the traceability grammar turned away that falls within a step
// asked about, once each; one outside every asked step is another question's business.
func unreadWithin(asked []string, cites []SeqRef) []string {
	var out []string
	for _, a := range selectSeqRefs(asked, cites) {
		for _, r := range a.Refs {
			line := fmt.Sprintf("%s:%d: %s sits in a comment the traceability grammar did not wholly read", r.File, r.Line, r.Text)
			if !slices.Contains(out, line) {
				out = append(out, line)
			}
		}
	}
	return out
}

// CRC: crc-Query.md | R628
// docSeqRefs is every citation of a sequence file in one document, fenced or not, a sentence's
// closing dot left off the fragment.
func docSeqRefs(doc, text string) []SeqRef {
	var refs []SeqRef
	for i, line := range strings.Split(text, "\n") {
		for _, m := range seqCitationRe.FindAllStringSubmatchIndex(line, -1) {
			if end := m[3]; end < len(line) && isWordByte(line[end]) {
				continue // seq-x.mdx is not seq-x.md
			}
			refs = append(refs, SeqRef{File: doc, Line: i + 1, Form: "markdown", Text: strings.TrimSuffix(line[m[2]:m[3]], ".")})
		}
	}
	return refs
}

func isWordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// CRC: crc-Query.md | R627, R628, R629
// SeqRefs answers `query seq-refs`: it gathers every reference in the code files git tracks
// under repoRoot that a language table reads, and in every owned document, selects those
// within each asked step, and names what it could not read and what it did not search.
func (q *Query) SeqRefs(repoRoot string, asked []string) (*SeqRefsReport, error) {
	rep := &SeqRefsReport{}
	configured, err := q.Project.Languages()
	if err != nil {
		return nil, err
	}
	git := project.NewGit(repoRoot)
	tracked, err := git.TrackedFiles()
	if err != nil {
		return nil, err
	}
	var files []parser.FileHarvest
	for _, f := range tracked {
		fh, unread, err := parser.HarvestFile(repoRoot, f, configured)
		if err != nil {
			rep.Unread = append(rep.Unread, f+": "+err.Error()) // named, never an abort
			continue
		}
		if strings.HasSuffix(f, ".md") {
			continue // a document, read whole below
		}
		if unread != nil {
			if unread.Line == 0 {
				continue // no language reads it: not code
			}
			rep.Unread = append(rep.Unread, unread.Where()+": "+unread.Reason)
		}
		files = append(files, fh)
	}
	rep.CodeFiles = len(files)
	refs, unreadCites := codeSeqRefs(files)
	docs, err := OwnedDocuments(repoRoot)
	if err != nil {
		return nil, err
	}
	for _, doc := range docs {
		b, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(doc)))
		if err != nil {
			rep.Unread = append(rep.Unread, doc+": "+err.Error())
			continue
		}
		rep.Documents++
		refs = append(refs, docSeqRefs(doc, string(b))...)
	}
	rep.Asked = selectSeqRefs(asked, refs)
	rep.Unread = append(rep.Unread, unreadWithin(asked, unreadCites)...)
	if rep.OtherBranches, err = git.OtherBranches(); err != nil {
		return nil, err
	}
	if rep.OtherWorktrees, err = git.OtherWorktrees(); err != nil {
		return nil, err
	}
	return rep, nil
}

// CRC: crc-Query.md | R627, R628, R629
// FormatSeqRefs is the report as baby food: each asked step and its references, then what was
// read, what could not be, and what was not searched.
func FormatSeqRefs(rep *SeqRefsReport) string {
	var sb strings.Builder
	for _, a := range rep.Asked {
		fmt.Fprintf(&sb, "%s — %d references\n", a.Asked, len(a.Refs))
		for _, r := range a.Refs {
			fmt.Fprintf(&sb, "  %s:%d  %-8s  %s\n", r.File, r.Line, r.Form, r.Text)
		}
	}
	fmt.Fprintf(&sb, "read: %d tracked code files a language table reads, %d markdown documents\n", rep.CodeFiles, rep.Documents)
	for _, u := range rep.Unread {
		fmt.Fprintf(&sb, "not read: %s\n", u)
	}
	fmt.Fprintf(&sb, "not searched: %d other local branches%s, %d other worktrees%s\n",
		len(rep.OtherBranches), listed(rep.OtherBranches), len(rep.OtherWorktrees), listed(rep.OtherWorktrees))
	return sb.String()
}

func listed(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return " (" + strings.Join(names, ", ") + ")"
}
