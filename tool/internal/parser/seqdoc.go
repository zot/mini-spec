// CRC: crc-Parser.md | Seq: seq-parse.md | R94, R96, R100, R617, R618, R620
package parser

import (
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/zot/minispec/internal/minispecsdom"
)

// SeqDoc holds the numbered items read from a sequence-diagram file through the sdom
// sequence reader. R96
type SeqDoc struct {
	Path      string
	Items     map[string]int // step id (no trailing dot) -> first line number
	Dupes     []string       // ids that appeared on more than one line, in id order
	Ks        []int          // sorted unique first-segment numbers present
	Malformed []string       // ids a doubled letter keeps from being steps, in line order (R618)

	seq *minispecsdom.Seq
}

// Numbered reports whether the file contains any step.
func (d *SeqDoc) Numbered() bool {
	return len(d.Items) > 0
}

// Has reports whether the given step id is present in the file.
func (d *SeqDoc) Has(id string) bool {
	_, ok := d.Items[id]
	return ok
}

// CRC: crc-Parser.md | R667
// BareSteps is every fenced top-level step written without its dot.
func (d *SeqDoc) BareSteps() []minispecsdom.Step {
	return d.seq.BareSteps()
}

// NumberingGaps returns the ids contiguity requires that are absent, in id order. R620
func (d *SeqDoc) NumberingGaps() []string {
	return d.seq.NumberingGaps()
}

// SplitSeqRef parses a Seq reference like "seq-foo.md#1.4" into its file
// and fragment parts. Fragment is "" when no '#' is present. R94
func SplitSeqRef(ref string) (file, fragment string) {
	if i := strings.Index(ref, "#"); i >= 0 {
		return ref[:i], ref[i+1:]
	}
	return ref, ""
}

// CRC: crc-Parser.md | R96, R617, R618
// ParseSeqDoc reads a sequence-diagram file through minispecsdom.ParseSeq and returns the
// shape its callers read.
func ParseSeqDoc(path string) (*SeqDoc, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := minispecsdom.ParseSeq(string(b))
	doc := &SeqDoc{Path: path, Items: map[string]int{}, Dupes: s.Duplicates(), seq: s}
	for _, st := range s.Steps() {
		if _, ok := doc.Items[st.ID]; !ok {
			doc.Items[st.ID] = st.Line()
		}
		if k := stepK(st.ID); !slices.Contains(doc.Ks, k) {
			doc.Ks = append(doc.Ks, k)
		}
	}
	slices.Sort(doc.Ks)
	for _, st := range s.Malformed() {
		doc.Malformed = append(doc.Malformed, st.ID)
	}
	return doc, nil
}

// stepK returns the number of a step id's first segment, without its letter: 2 for "2a.1".
func stepK(id string) int {
	first, _, _ := strings.Cut(id, ".")
	k, _ := strconv.Atoi(strings.TrimRight(first, "abcdefghijklmnopqrstuvwxyz"))
	return k
}

// CRC: crc-Parser.md | R653
// ParseUIDoc reads a UI layout file and parses it through the sdom UI reader.
func ParseUIDoc(path string) (*minispecsdom.UI, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return minispecsdom.ParseUI(string(b)), nil
}
