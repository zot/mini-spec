// CRC: crc-Query.md | Test: test-Query.md | R627, R628
package query

import (
	"slices"
	"testing"

	"github.com/zot/minispec/internal/parser"
)

func seqRefTexts(refs []SeqRef) []string {
	var out []string
	for _, r := range refs {
		out = append(out, r.Text)
	}
	return out
}

// CRC: crc-Query.md | Test: test-Query.md | R628
// A document cites a step in a Refs field, a path, prose with a closing dot and inside a
// fence alike; a name glued to a longer word is not a citation.
func TestDocSeqRefsReadsEveryCitationForm(t *testing.T) {
	doc := "**Refs:** crc-DB.md, seq-reconcile.md#2.3.3, R3803\n" +
		"see design/seq-reconcile.md#2.3 for the apply turn.\n" +
		"```\n2.1 Server -> DB: seq-add.md#2.5\n```\n" +
		"the file subseq-x.md#1 is not one, nor is seq-x.mdx\n" +
		"the whole of seq-links.md, and seq-links.md#5.3.\n"
	got := docSeqRefs("design/x.md", doc)
	want := []string{"seq-reconcile.md#2.3.3", "design/seq-reconcile.md#2.3", "seq-add.md#2.5", "seq-links.md", "seq-links.md#5.3"}
	if !slices.Equal(seqRefTexts(got), want) {
		t.Fatalf("citations %v, want %v", seqRefTexts(got), want)
	}
	if got[2].Line != 4 || got[0].Form != "markdown" || got[0].File != "design/x.md" {
		t.Errorf("first and fenced citations: %+v, %+v", got[0], got[2])
	}
}

// CRC: crc-Query.md | Test: test-Query.md | R627
// Selection is by segment: 2.3 takes 2.3, 2.3.3 and 2.3.2a.1, never 2.30 or 2.3a; a bare file
// takes every reference to it, wherever its path; another file's 2.3 is not this one's.
func TestSelectSeqRefsMatchesBySegment(t *testing.T) {
	refs := []SeqRef{
		{Text: "seq-a.md#2.3"}, {Text: "seq-a.md#2.3.3"}, {Text: "design/seq-a.md#2.3.2a.1"},
		{Text: "seq-a.md#2.30"}, {Text: "seq-a.md#2.3a"}, {Text: "seq-a.md"}, {Text: "seq-b.md#2.3"},
	}
	got := selectSeqRefs([]string{"seq-a.md#2.3", "seq-a.md#2.3a", "seq-a.md"}, refs)
	for i, want := range [][]string{
		{"seq-a.md#2.3", "seq-a.md#2.3.3", "design/seq-a.md#2.3.2a.1"},
		{"seq-a.md#2.3a"},
		{"seq-a.md#2.3", "seq-a.md#2.3.3", "design/seq-a.md#2.3.2a.1", "seq-a.md#2.30", "seq-a.md#2.3a", "seq-a.md"},
	} {
		if !slices.Equal(seqRefTexts(got[i].Refs), want) {
			t.Errorf("%s: %v, want %v", got[i].Asked, seqRefTexts(got[i].Refs), want)
		}
	}
}

// CRC: crc-Query.md | Test: test-Query.md | R628
// Code references are the harvest's Seq fields, each at its comment's line; a citation in a
// comment's text that no Seq field on its line holds — a comment the grammar read in part or
// turned away — is named.
func TestCodeSeqRefsReadTheHarvestAndNameHalfReadComments(t *testing.T) {
	files := []parser.FileHarvest{{Path: "db.go",
		Comments: []parser.HarvestComment{
			{Line: 12, Seq: []string{"seq-reconcile.md#2.3.3", "seq-add.md"}},
		},
		Raw: []parser.HarvestComment{
			{Line: 12, Text: " CRC: crc-DB.md | Seq: seq-reconcile.md#2.3.3, seq-add.md"},
			{Line: 40, Text: " CRC: crc-Monitor.md | crc-CLI.md | Seq: seq-sup.md"},
		},
	}}
	refs, halfRead := codeSeqRefs(files)
	want := []SeqRef{{File: "db.go", Line: 12, Form: "code", Text: "seq-reconcile.md#2.3.3"}, {File: "db.go", Line: 12, Form: "code", Text: "seq-add.md"}}
	if !slices.Equal(refs, want) {
		t.Fatalf("code refs %+v, want %+v", refs, want)
	}
	if want := []SeqRef{{File: "db.go", Line: 40, Form: "unread", Text: "seq-sup.md"}}; !slices.Equal(halfRead, want) {
		t.Errorf("unread citations %+v, want %+v", halfRead, want)
	}
}

// CRC: crc-Query.md | Test: test-Query.md | R628
// An unread citation is named only where it falls within a step asked about, and once however
// many asked steps hold it.
func TestUnreadWithinNamesOnlyTheStepsAsked(t *testing.T) {
	cites := []SeqRef{
		{File: "a.go", Line: 3, Text: "seq-sup.md"},
		{File: "b.go", Line: 9, Text: "seq-install.md#2.1"},
		{File: "c.go", Line: 4, Text: "seq-other.md#1"},
	}
	got := unreadWithin([]string{"seq-sup.md", "seq-install.md#2", "seq-install.md"}, cites)
	want := []string{
		"a.go:3: seq-sup.md sits in a comment the traceability grammar did not wholly read",
		"b.go:9: seq-install.md#2.1 sits in a comment the traceability grammar did not wholly read",
	}
	if !slices.Equal(got, want) {
		t.Errorf("unread %q, want %q", got, want)
	}
}
