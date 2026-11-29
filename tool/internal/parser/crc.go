// CRC: crc-Parser.md | Seq: seq-parse.md
package parser

import (
	"os"
	"strconv"

	"github.com/zot/minispec/internal/minispecsdom"
)

// ParseCRCCard reads a CRC card file through the sdom CRC card and returns the shape its callers
// read: the name, each field ref as an `Rn` followed by the field's other tokens as written, the
// field's line, and the Sequences files.
// CRC: crc-Parser.md | R6, R532, R613
func ParseCRCCard(path string) (CRCCard, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return CRCCard{}, err
	}
	c := minispecsdom.ParseCRC(string(b))
	f := c.Requirements()
	card := CRCCard{Path: path, Name: c.Name(), ReqLine: f.Line(), Sequences: c.Sequences()}
	for _, n := range f.Refs {
		card.Requirements = append(card.Requirements, "R"+strconv.Itoa(n))
	}
	card.Requirements = append(card.Requirements, f.Others...)
	return card, nil
}

// CRC: crc-Parser.md | R532, R607
// RequirementsField is the requirement-list grammar's reading of a card's field; its one home is
// minispecsdom, which the sdom CRC reader shares.
func RequirementsField(field string) (refs []int, others []string) {
	return minispecsdom.RequirementsField(field)
}
