// CRC: crc-Query.md | Seq: seq-alarm-freshness.md#5 | R600, R602
package query

import (
	"fmt"
	"strings"

	"github.com/zot/minispec/internal/parser"
	"github.com/zot/minispec/internal/project"
)

// FingerprintHit is one record carrying a looked-up fingerprint, and where its code is in history.
type FingerprintHit struct {
	Alarm string           `json:"alarm"` // `<doc>#<n>`, or the doc while unnumbered
	Test  string           `json:"test"`
	State string           `json:"state"` // unchanged, changed since, not committed, no commit matches
	Match *project.Commit  `json:"match,omitempty"`
	Since []project.Commit `json:"since,omitempty"`
}

// FingerprintResult is one argument's answer: the records carrying it, none when it is unknown.
type FingerprintResult struct {
	Hash    string           `json:"hash"`
	Records []FingerprintHit `json:"records"`
}

// Fingerprint states, as printed. R600
const (
	FingerprintUnchanged    = "unchanged"
	FingerprintChangedSince = "changed since"
	FingerprintNotCommitted = "not committed"
	FingerprintNoMatch      = "no commit matches"
)

// CRC: crc-Query.md | Seq: seq-alarm-freshness.md#5.1 | R600
// FingerprintRecords finds, for each hash in order, the records carrying it, and the walk's input
// for every one found.
func FingerprintRecords(hashes []string, alarms []parser.Alarm) (found [][]parser.Alarm, recs []project.FingerprintRecord) {
	found = make([][]parser.Alarm, len(hashes))
	for i, h := range hashes {
		for _, a := range alarms {
			if a.Hash != h {
				continue
			}
			found[i] = append(found[i], a)
			rec := project.FingerprintRecord{Hash: h}
			for _, s := range a.Sites {
				rec.Sites = append(rec.Sites, project.Site{File: s.File, Symbol: s.Symbol})
			}
			recs = append(recs, rec)
		}
	}
	return found, recs
}

// CRC: crc-Query.md | Seq: seq-alarm-freshness.md#5.6 | R600
// FingerprintReport pairs each hash with its records' answers, in the order the hashes were given.
func FingerprintReport(hashes []string, found [][]parser.Alarm, answers []project.FingerprintAnswer) []FingerprintResult {
	out := make([]FingerprintResult, len(hashes))
	k := 0
	for i, h := range hashes {
		out[i] = FingerprintResult{Hash: h, Records: []FingerprintHit{}}
		for _, a := range found[i] {
			ans := answers[k]
			k++
			hit := FingerprintHit{Alarm: a.Key(), Test: a.Test}
			if hit.Alarm == "" {
				hit.Alarm = a.Doc
			}
			switch {
			case ans.AtHead:
				hit.State = FingerprintUnchanged
			case ans.Match != nil:
				hit.State, hit.Match, hit.Since = FingerprintChangedSince, ans.Match, ans.Since
			case ans.OnDisk:
				hit.State = FingerprintNotCommitted
			default:
				hit.State = FingerprintNoMatch
			}
			out[i].Records = append(out[i].Records, hit)
		}
	}
	return out
}

// FormatFingerprints renders the report as text: each hash, then each record and its answer.
func FormatFingerprints(results []FingerprintResult) string {
	var b strings.Builder
	for _, r := range results {
		if len(r.Records) == 0 {
			fmt.Fprintf(&b, "%s  unknown — no test design carries it\n", r.Hash)
			continue
		}
		for _, h := range r.Records {
			fmt.Fprintf(&b, "%s  %s %s\n", r.Hash, h.Alarm, h.Test)
			switch h.State {
			case FingerprintUnchanged:
				b.WriteString("  unchanged — HEAD's code is the code proved\n")
			case FingerprintChangedSince:
				fmt.Fprintf(&b, "  changed since %s\n", commitLine(*h.Match))
				for _, c := range h.Since {
					fmt.Fprintf(&b, "    %s\n", commitLine(c))
				}
			case FingerprintNotCommitted:
				b.WriteString("  not committed — only the working tree hashes to it\n")
			default:
				b.WriteString("  no commit matches — proved against code never committed, or history rewritten since\n")
			}
		}
	}
	return b.String()
}

func commitLine(c project.Commit) string {
	return fmt.Sprintf("%s %s %s", c.Hash[:min(10, len(c.Hash))], c.Day, c.Subject)
}

// CRC: crc-Query.md | Seq: seq-alarm-freshness.md#2.8 | R602
// Unfingerprinted counts the old records — pulled, anchored, no fingerprint — the census nudges
// about. No git: it reads only the parsed fields.
func Unfingerprinted(alarms []parser.Alarm) int {
	n := 0
	for _, a := range alarms {
		if a.HasPulled() && a.Hash == "" && len(a.Sites) > 0 {
			n++
		}
	}
	return n
}
