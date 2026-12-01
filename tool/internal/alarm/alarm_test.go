// CRC: crc-Alarm.md | Seq: seq-alarm-freshness.md | R179, R181, R182, R184, R185, R187
package alarm

import (
	"testing"
	"time"

	"github.com/zot/minispec/internal/parser"
	"github.com/zot/minispec/internal/project"
)

// stubGit states a world instead of consulting one, so the whole state table is
// decidable without a repository anywhere. See test-Alarm.md.
type stubGit struct {
	repo       bool
	changed    map[string]time.Time
	unresolved map[string]bool
	nohistory  map[string]bool
	// errs answers a site with exactly this error, for the reasons Git's errors carry.
	errs map[string]error
	// hash is what HeadHash answers; empty answers that the sites cannot be fingerprinted.
	hash string
	// disk is what DiskHash answers, the working tree's fingerprint; empty cannot be hashed.
	disk string
}

func (s *stubGit) IsRepo() bool                              { return s.repo }
func (s *stubGit) Ignored([]string) (map[string]bool, error) { return nil, nil }
func (s *stubGit) Tracked(string) (bool, error)              { return false, nil }
func (s *stubGit) LastChanged(file, sym string) (time.Time, error) {
	if !s.repo {
		return time.Time{}, project.ErrNoGit
	}
	site := file + ":" + sym
	if err, ok := s.errs[site]; ok {
		return time.Time{}, err
	}
	if s.unresolved[site] {
		return time.Time{}, project.ErrUnresolvedSite
	}
	if s.nohistory[site] {
		return time.Time{}, project.ErrNoHistory
	}
	return s.changed[site], nil
}

func (s *stubGit) SiteResolves(file, sym string) error {
	_, err := s.LastChanged(file, sym)
	return err
}

func (s *stubGit) DiskHash([]project.Site) (string, error) {
	if s.disk == "" {
		return "", project.ErrNoHistory
	}
	return s.disk, nil
}

func (s *stubGit) HeadHash([]project.Site) (string, error) {
	if s.hash == "" {
		return "", project.ErrNoHistory
	}
	return s.hash, nil
}

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func alarmWith(sites []parser.AlarmSite, pulled string) parser.Alarm {
	a := parser.Alarm{Doc: "test-X.md", Test: "a test", Sites: sites}
	if pulled != "" {
		a.Pulled = day(pulled)
	}
	return a
}

var siteA = []parser.AlarmSite{{File: "a.go", Symbol: "Foo"}}

// R185 — every state is reachable, and only by its own shape.
func TestEachStateIsReachableByItsOwnShape(t *testing.T) {
	git := &stubGit{repo: true, changed: map[string]time.Time{"a.go:Foo": day("2026-08-01")}}
	for _, tc := range []struct {
		name  string
		alarm parser.Alarm
		g     project.GitFacts
		want  State
	}{
		{"verified", alarmWith(siteA, "2026-08-05"), git, Verified},
		{"stale", alarmWith(siteA, "2026-07-01"), git, Stale},
		{"unrecorded", alarmWith(siteA, ""), git, Unrecorded},
		{"unanchored", alarmWith(nil, "2026-08-05"), git, Unanchored},
		{"unchecked", alarmWith(siteA, "2026-08-05"), &stubGit{repo: false}, Unchecked},
		{"unresolvable", alarmWith(siteA, "2026-08-05"),
			&stubGit{repo: true, unresolved: map[string]bool{"a.go:Foo": true}}, Unresolvable},
	} {
		got := Assess([]parser.Alarm{tc.alarm}, tc.g)[0]
		if got.State != tc.want {
			t.Errorf("%s: state = %q, want %q", tc.name, got.State, tc.want)
		}
	}
}

// R181 — the boundary, which is the rule this feature got wrong first.
//
// Same-day must be **verified**, not stale: the normal workflow commits the fix, the
// test and the pull together, so a freshly recorded alarm always shares a date with the
// code it proves. The inclusive version marked two of ark's three verified alarms stale
// the day they were written, and a check that fires on arrival is ignored.
func TestSameDayIsVerifiedAndTheNextDayIsStale(t *testing.T) {
	git := &stubGit{repo: true, changed: map[string]time.Time{"a.go:Foo": day("2026-08-05")}}

	if got := Assess([]parser.Alarm{alarmWith(siteA, "2026-08-05")}, git)[0]; got.State != Verified {
		t.Errorf("same-day = %q, want verified — an inclusive boundary fires on every fresh alarm", got.State)
	}
	if got := Assess([]parser.Alarm{alarmWith(siteA, "2026-08-04")}, git)[0]; got.State != Stale {
		t.Errorf("change one day later = %q, want stale", got.State)
	}
}

// R179 — a stale verdict names the site and the date that voided it, because a report
// that says only "something moved" leaves the reader to redo the search.
func TestStaleNamesTheSiteAndTheDate(t *testing.T) {
	git := &stubGit{repo: true, changed: map[string]time.Time{
		"a.go:Foo": day("2026-08-01"),
		"b.go:Bar": day("2026-09-09"),
	}}
	a := alarmWith([]parser.AlarmSite{{File: "a.go", Symbol: "Foo"}, {File: "b.go", Symbol: "Bar"}},
		"2026-08-05")
	got := Assess([]parser.Alarm{a}, git)[0]
	if got.State != Stale {
		t.Fatalf("state = %q, want stale", got.State)
	}
	if got.Site != "b.go:Bar" || got.Changed != "2026-09-09" {
		t.Errorf("got site %q changed %q, want b.go:Bar / 2026-09-09", got.Site, got.Changed)
	}
}

// R182 — a site git cannot resolve is reported, never treated as unchanged. Silence
// there would be the tool declining to report its own mechanism failing.
func TestUnresolvableIsReportedNotSilentlyPassed(t *testing.T) {
	git := &stubGit{repo: true, unresolved: map[string]bool{"a.go:Foo": true}}
	got := Assess([]parser.Alarm{alarmWith(siteA, "2026-08-05")}, git)[0]
	if got.State != Unresolvable {
		t.Fatalf("state = %q, want unresolvable", got.State)
	}
	if got.Site != "a.go:Foo" {
		t.Errorf("site = %q, want it named", got.Site)
	}
}

// R671 — a site no declaration pass reads is unreadable, pulled or not, carries the extension
// in its reason, and is not reported by validate: the tool could not look, which is not a
// rotted anchor.
func TestUnreadableIsNotUnresolvable(t *testing.T) {
	html := []parser.AlarmSite{{File: "a.html", Symbol: "views"}}
	git := &stubGit{repo: true, errs: map[string]error{"a.html:views": &project.UnreadableSiteError{Ext: ".html"}}}
	for _, pulled := range []string{"2026-08-05", ""} {
		got := Assess([]parser.Alarm{alarmWith(html, pulled)}, git)[0]
		if got.State != Unreadable || got.Site != "a.html:views" || got.Reason != "no declaration pass reads .html files" {
			t.Errorf("pulled %q: got %q %q %q; want unreadable a.html:views with the extension named", pulled, got.State, got.Site, got.Reason)
		}
		if v := Voided([]Assessment{got}); len(v) != 0 {
			t.Errorf("pulled %q: validate reports %v; want nothing", pulled, v)
		}
	}
}

// R672 — an unresolvable site carries what was tried, as Git said it, so neither surface
// writes a message of its own blaming git.
func TestUnresolvableCarriesWhatWasTried(t *testing.T) {
	why := "the TypeScript declaration pass finds no gone in a.ts"
	ts := []parser.AlarmSite{{File: "a.ts", Symbol: "gone"}}
	git := &stubGit{repo: true, errs: map[string]error{"a.ts:gone": &project.UnresolvedSiteError{Reason: why}}}
	for _, pulled := range []string{"2026-08-05", ""} {
		got := Assess([]parser.Alarm{alarmWith(ts, pulled)}, git)[0]
		if got.State != Unresolvable || got.Site != "a.ts:gone" || got.Reason != why {
			t.Errorf("pulled %q: got %q %q %q; want unresolvable a.ts:gone with the pass named", pulled, got.State, got.Site, got.Reason)
		}
	}
}

// R184, R187 — a check that could not look must not return a clean result. The states
// needing no git still resolve, which is what keeps the cost proportional.
func TestNoGitYieldsUncheckedNeverVerified(t *testing.T) {
	none := &stubGit{repo: false}
	if got := Assess([]parser.Alarm{alarmWith(siteA, "2026-08-05")}, none)[0]; got.State != Unchecked {
		t.Errorf("with no git = %q, want unchecked", got.State)
	}
	if got := Assess([]parser.Alarm{alarmWith(siteA, "")}, none)[0]; got.State != Unrecorded {
		t.Errorf("unrecorded needs no git, got %q", got.State)
	}
	if got := Assess([]parser.Alarm{alarmWith(nil, "")}, none)[0]; got.State != Unanchored {
		t.Errorf("unanchored needs no git, got %q", got.State)
	}
}

// R185 — the counts partition the input. A census that drops or double-counts reads as
// a measurement while being an error.
func TestCensusPartitionsEveryAlarm(t *testing.T) {
	git := &stubGit{repo: true, changed: map[string]time.Time{"a.go:Foo": day("2026-09-09")}}
	alarms := []parser.Alarm{
		alarmWith(siteA, "2026-08-05"), // stale
		alarmWith(siteA, ""),           // unrecorded
		alarmWith(nil, ""),             // unanchored
		alarmWith(nil, "2026-08-05"),   // unanchored
	}
	as := Assess(alarms, git)
	total := 0
	for _, n := range Census(as) {
		total += n
	}
	if total != len(alarms) {
		t.Errorf("census totals %d, want %d — the states must partition", total, len(alarms))
	}
}

// R183 — validate's slice is the closable one. Unrecorded and unanchored are excluded
// deliberately: they stay non-zero for months, and a permanent non-zero line is the nag
// this project distinguishes from a gripe you can discharge.
func TestVoidedCarriesOnlyTheClosableStates(t *testing.T) {
	git := &stubGit{repo: true,
		changed:    map[string]time.Time{"a.go:Foo": day("2026-09-09")},
		unresolved: map[string]bool{"b.go:Bar": true},
	}
	alarms := []parser.Alarm{
		alarmWith(siteA, "2026-08-05"),                                             // stale
		alarmWith([]parser.AlarmSite{{File: "b.go", Symbol: "Bar"}}, "2026-08-05"), // unresolvable
		alarmWith(siteA, ""),                                                       // unrecorded
		alarmWith(nil, ""),                                                         // unanchored
	}
	v := Voided(Assess(alarms, git))
	if len(v) != 2 {
		t.Fatalf("Voided returned %d, want 2 (stale + unresolvable)", len(v))
	}
	for _, a := range v {
		if a.State != Stale && a.State != Unresolvable {
			t.Errorf("Voided included %q, which validate must not report", a.State)
		}
	}
}

// R179 — an inconclusive site must not mask a definite one. A site git cannot answer
// for is remembered; if a later site is definitely stale, stale is the verdict, because
// a finding you have is worth more than one you could not reach.
func TestAnUncheckableSiteDoesNotMaskAStaleOne(t *testing.T) {
	git := &stubGit{
		repo:      true,
		nohistory: map[string]bool{"new.go:Fresh": true},
		changed:   map[string]time.Time{"old.go:Moved": day("2026-09-09")},
	}
	a := alarmWith([]parser.AlarmSite{
		{File: "new.go", Symbol: "Fresh"}, // asked first, and unanswerable
		{File: "old.go", Symbol: "Moved"}, // definitely stale
	}, "2026-08-05")

	got := Assess([]parser.Alarm{a}, git)[0]
	if got.State != Stale {
		t.Errorf("state = %q, want stale — an unanswerable first site hid a definite finding", got.State)
	}
	// With nothing worse to find, the unanswerable site is still reported rather than
	// passing as verified.
	only := alarmWith([]parser.AlarmSite{{File: "new.go", Symbol: "Fresh"}}, "2026-08-05")
	if got := Assess([]parser.Alarm{only}, git)[0]; got.State != Unchecked {
		t.Errorf("lone unanswerable site = %q, want unchecked", got.State)
	}
}

// R309 — a prescription's anchor is checked before it reads as unrecorded: the site that
// nobody has run is the one most likely to have rotted, and until now the only one never
// looked at. Without git it stays unrecorded, which is what it was.
func TestAPrescriptionsRottedAnchorIsUnresolvable(t *testing.T) {
	git := &stubGit{repo: true, unresolved: map[string]bool{"a.go:Foo": true}}
	got := Assess([]parser.Alarm{alarmWith(siteA, "")}, git)[0]
	if got.State != Unresolvable || got.Site != "a.go:Foo" {
		t.Errorf("state = %q site = %q; want unresolvable at a.go:Foo — a prescription pointing at nothing read as an ordinary prescription", got.State, got.Site)
	}
	intact := &stubGit{repo: true, changed: map[string]time.Time{"a.go:Foo": day("2026-08-01")}}
	if got := Assess([]parser.Alarm{alarmWith(siteA, "")}, intact)[0]; got.State != Unrecorded {
		t.Errorf("intact prescription = %q, want unrecorded", got.State)
	}
	if got := Assess([]parser.Alarm{alarmWith(siteA, "")}, &stubGit{repo: false})[0]; got.State != Unrecorded {
		t.Errorf("prescription with no git = %q, want unrecorded — nothing could be checked", got.State)
	}
}

// R583 — a fingerprinted record asks whether the proved code changed, not when. Git dates the
// change to the pull's own day here, which the day comparison reads as verified; the mismatched
// fingerprint must read stale. And a matching one is verified though git dates a change after
// the pull: the code the proof ran against is still the code in HEAD.
func TestAFingerprintSeesTheSameDayChange(t *testing.T) {
	sameDay := &stubGit{repo: true, changed: map[string]time.Time{"a.go:Foo": day("2026-10-30")}, hash: "new"}
	a := alarmWith(siteA, "2026-10-30")
	a.Hash = "old"
	if got := assessOne(a, sameDay); got.State != Stale || got.Changed != "2026-10-30" {
		t.Errorf("same-day change under a mismatched fingerprint = %s (changed %q), want stale on 2026-10-30", got.State, got.Changed)
	}
	later := &stubGit{repo: true, changed: map[string]time.Time{"a.go:Foo": day("2026-11-02")}, hash: "same"}
	b := alarmWith(siteA, "2026-10-30")
	b.Hash = "same"
	if got := assessOne(b, later); got.State != Verified {
		t.Errorf("matching fingerprint = %s, want verified whatever git dates", got.State)
	}
	// Pulled before the commit: HEAD still holds the old code, the working tree the proved
	// code. That is not committed yet, never stale, or every pre-commit validate would fail.
	fresh := &stubGit{repo: true, changed: map[string]time.Time{"a.go:Foo": day("2026-09-06")}, hash: "old", disk: "proved"}
	p := alarmWith(siteA, "2026-10-30")
	p.Hash = "proved"
	if got := assessOne(p, fresh); got.State != Unchecked {
		t.Errorf("a proof of uncommitted code = %s, want unchecked: the code is not committed yet", got.State)
	}
	// A record whose sites cannot be hashed falls back to the day comparison.
	fallback := &stubGit{repo: true, changed: map[string]time.Time{"a.go:Foo": day("2026-11-02")}}
	c := alarmWith(siteA, "2026-10-30")
	c.Hash = "old"
	if got := assessOne(c, fallback); got.State != Stale {
		t.Errorf("unhashable sites = %s, want the day comparison's stale", got.State)
	}
}

// savingGit counts the census-cache saves Assess asks for.
type savingGit struct {
	stubGit
	saves int
}

func (s *savingGit) SaveCensusCache() error { s.saves++; return nil }

// R596 — the census cache is saved once per assessment, after the verdicts, however many alarms.
func TestAssessSavesTheCensusCacheOnce(t *testing.T) {
	g := &savingGit{stubGit: stubGit{repo: true, changed: map[string]time.Time{"a.go:Foo": day("2026-01-01")}}}
	Assess([]parser.Alarm{alarmWith(siteA, "2026-02-01"), alarmWith(siteA, "2026-02-02"), alarmWith(siteA, "")}, g)
	if g.saves != 1 {
		t.Errorf("Assess saved the census cache %d times, want 1", g.saves)
	}
}
