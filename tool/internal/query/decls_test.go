// CRC: crc-Query.md | Seq: seq-alarm-freshness.md#6.5 | R674
package query

import (
	"testing"

	"github.com/zot/minispec/internal/project"
)

// Each file under a heading naming its pass; ranges aligned; the count only where a site naming
// the declaration would be refused; a file with none, and one with an error, each said in place.
func TestFormatDecls(t *testing.T) {
	got := FormatDecls([]DeclsResult{
		{File: "p.html", Pass: "HTML inline-script", Decls: []project.Declaration{
			{Name: "views", Start: 2, End: 2, Count: 2}, {Name: "show", Start: 9, End: 12, Count: 1},
		}},
		{File: "empty.go", Pass: "Go"},
		{File: "notes.md", Error: "no declaration pass reads .md files"},
	})
	want := "p.html (HTML inline-script)\n" +
		"  2-2   views  (2 declarations answer to it; a site naming it is refused)\n" +
		"  9-12  show\n" +
		"empty.go (Go)\n" +
		"  no declarations\n" +
		"notes.md\n" +
		"  error: no declaration pass reads .md files\n"
	if got != want {
		t.Errorf("FormatDecls:\n got %q\nwant %q", got, want)
	}
}
