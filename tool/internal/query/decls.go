// CRC: crc-Query.md | Seq: seq-alarm-freshness.md#6 | R674
package query

import (
	"fmt"
	"strings"

	"github.com/zot/minispec/internal/project"
)

// DeclsResult is one file's answer to `query decls`: the pass that read it and its declarations,
// or why it could not be read.
type DeclsResult struct {
	File  string                `json:"file"`
	Pass  string                `json:"pass,omitempty"`
	Decls []project.Declaration `json:"decls"`
	Error string                `json:"error,omitempty"`
}

// CRC: crc-Query.md | Seq: seq-alarm-freshness.md#6.5 | R674
// FormatDecls renders each file as a heading naming its pass, then one line per declaration —
// line range, the name a site writes, and the count when more than one declaration answers to it.
func FormatDecls(results []DeclsResult) string {
	var b strings.Builder
	for _, r := range results {
		if r.Error != "" {
			fmt.Fprintf(&b, "%s\n  error: %s\n", r.File, r.Error)
			continue
		}
		fmt.Fprintf(&b, "%s (%s)\n", r.File, r.Pass)
		if len(r.Decls) == 0 {
			b.WriteString("  no declarations\n")
			continue
		}
		width := 0
		for _, d := range r.Decls {
			width = max(width, len(lineRange(d)))
		}
		for _, d := range r.Decls {
			fmt.Fprintf(&b, "  %-*s  %s", width, lineRange(d), d.Name)
			if d.Count > 1 {
				fmt.Fprintf(&b, "  (%d declarations answer to it; a site naming it is refused)", d.Count)
			}
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func lineRange(d project.Declaration) string {
	return fmt.Sprintf("%d-%d", d.Start, d.End)
}
