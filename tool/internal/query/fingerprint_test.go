// CRC: crc-Query.md | R600, R602
package query

import (
	"strings"
	"testing"
	"time"

	"github.com/zot/minispec/internal/parser"
	"github.com/zot/minispec/internal/project"
)

// R602 — the nudge counts pulled, anchored records without a fingerprint, and nothing else.
func TestUnfingerprintedCountsOldRecordsOnly(t *testing.T) {
	site := []parser.AlarmSite{{File: "a.go", Symbol: "F"}}
	pulled := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	alarms := []parser.Alarm{
		{Sites: site, Pulled: pulled},              // old
		{Sites: site, Pulled: pulled, Hash: "abc"}, // fingerprinted
		{Sites: site},                        // a prescription
		{Pulled: pulled},                     // unanchored
		{Sites: site, Pulled: pulled, ID: 7}, // old, numbered
	}
	if n := Unfingerprinted(alarms); n != 2 {
		t.Errorf("Unfingerprinted = %d, want 2", n)
	}
}

// R600 — each hash finds its records in the order given; the walk's answers map to the four
// states; an unknown hash says so.
func TestFingerprintReportStates(t *testing.T) {
	site := []parser.AlarmSite{{File: "a.go", Symbol: "F"}}
	alarms := []parser.Alarm{
		{Doc: "test-X.md", Test: "one", ID: 1, Sites: site, Hash: "h1"},
		{Doc: "test-X.md", Test: "two", ID: 2, Sites: site, Hash: "h2"},
		{Doc: "test-Y.md", Test: "three", Sites: site, Hash: "h3"},
		{Doc: "test-Y.md", Test: "four", ID: 4, Sites: site, Hash: "h4"},
	}
	hashes := []string{"h2", "nope", "h1", "h3", "h4"}
	found, recs := FingerprintRecords(hashes, alarms)
	if len(recs) != 4 || recs[0].Hash != "h2" || recs[1].Hash != "h1" {
		t.Fatalf("records %+v, want four in argument order", recs)
	}
	c := project.Commit{Hash: "0123456789abcdef", Day: "2026-01-02", Subject: "s"}
	answers := []project.FingerprintAnswer{
		{Match: &c, Since: []project.Commit{c}}, {AtHead: true}, {OnDisk: true}, {},
	}
	got := FingerprintReport(hashes, found, answers)
	states := []string{got[0].Records[0].State, got[2].Records[0].State, got[3].Records[0].State, got[4].Records[0].State}
	want := []string{FingerprintChangedSince, FingerprintUnchanged, FingerprintNotCommitted, FingerprintNoMatch}
	for i := range want {
		if states[i] != want[i] {
			t.Errorf("state %d = %q, want %q", i, states[i], want[i])
		}
	}
	if len(got[1].Records) != 0 || got[0].Records[0].Alarm != "test-X.md#2" || got[3].Records[0].Alarm != "test-Y.md" {
		t.Errorf("names: %+v", got)
	}
	text := FormatFingerprints(got)
	for _, s := range []string{"nope  unknown", "changed since 0123456789 2026-01-02 s", "    0123456789 2026-01-02 s"} {
		if !strings.Contains(text, s) {
			t.Errorf("text lacks %q:\n%s", s, text)
		}
	}
}
