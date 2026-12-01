// CRC: crc-Alarm.md | Seq: seq-alarm-freshness.md | R179
package alarm

import (
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/zot/minispec/internal/parser"
	"github.com/zot/minispec/internal/project"
)

// CRC: crc-Alarm.md | R185
// State is what a recorded fault injection amounts to today. A closed set, so an
// unhandled case is a compile-time gap rather than a fifth behavior.
type State string

const (
	// Verified: pulled, and no injection site has changed since. R185
	Verified State = "verified"
	// Stale: pulled, but the proved code has changed since — by its fingerprint when the
	// record carries one, else by a change dated strictly after the pull. The proof is
	// void. R179, R583
	Stale State = "stale"
	// Unrecorded: anchored, but no verification is recorded. **Not** a claim that the
	// injection was never run — the documents cannot answer that, and asserting the
	// stronger version would be the tool manufacturing a finding. R186
	Unrecorded State = "unrecorded"
	// Unanchored: no `**Inject:**`, so the site lives only in prose and nothing can
	// check it. What a backfill cannot fix, because the person who pulled it knew the
	// file and six weeks later nobody does. R185
	Unanchored State = "unanchored"
	// Unresolvable: a named symbol is not found, or is found twice — the anchor itself has
	// rotted, which is the failure the field exists to prevent. R182
	Unresolvable State = "unresolvable"
	// Unreadable: a site is in a file no declaration pass reads, so the tool could not look.
	// Not Unresolvable, since nothing says the anchor rotted, and like Unchecked never
	// reported by `validate`. R671
	Unreadable State = "unreadable"
	// Unchecked: there is no working tree, so the question could not be asked. Never
	// collapsed into Verified: a check that could not look must not return a clean
	// result. R184, R187
	Unchecked State = "unchecked"
)

// CRC: crc-Alarm.md | R185
// Assessment is one alarm resolved to a state, with the evidence for it.
type Assessment struct {
	Alarm parser.Alarm
	State State
	// Site names the injection site responsible for a Stale, Unresolvable or Unreadable
	// verdict, so the report says which one rather than leaving the reader to find it.
	Site string
	// Reason is what the tool tried, for Unresolvable and Unreadable: Git's error, printed by
	// both surfaces in place of a message of their own. R672
	Reason string
	// Changed is the commit date that voided a Stale assessment.
	Changed string
}

// CRC: crc-Alarm.md | Seq: seq-alarm-freshness.md#1 | R179, R181, R182, R184, R187, R596
// Assess resolves every alarm against what git reports.
//
// Pure over its two inputs — the alarms and a GitFacts — which is what lets the whole
// state table be pinned against a fake with no repository anywhere.
//
// The order of the checks is the cheap-first order, and it is load-bearing rather than
// an optimisation: the two states needing no git at all are decided before git is
// consulted, so cost is proportional to the *verified* population rather than to every
// alarm. A project adopting the convention has many unrecorded alarms and few pulled
// ones, so the expensive path is the small one.
func Assess(alarms []parser.Alarm, g project.GitFacts) []Assessment {
	// R594 — the history walks the date comparison needs are started together, before any
	// assessing, when the Git can; the verdicts below then read their answers serially.
	if p, ok := g.(interface{ PrefetchLastChanged([]project.Site) }); ok {
		var sites []project.Site
		for _, a := range alarms {
			if !a.HasPulled() || a.Hash != "" { // a fingerprinted record walks history only when stale
				continue
			}
			for _, s := range a.Sites {
				sites = append(sites, project.Site{File: s.File, Symbol: s.Symbol})
			}
		}
		p.PrefetchLastChanged(sites)
	}
	out := make([]Assessment, 0, len(alarms))
	for _, a := range alarms {
		out = append(out, assessOne(a, g))
	}
	// R596 — the census cache is written once, here, after every verdict. A cache that cannot
	// be written costs only the next run's speed, so it never fails the census.
	if c, ok := g.(interface{ SaveCensusCache() error }); ok {
		_ = c.SaveCensusCache()
	}
	return out
}

func assessOne(a parser.Alarm, g project.GitFacts) Assessment {
	// step 1.2 — nothing to check against.
	if len(a.Sites) == 0 {
		return Assessment{Alarm: a, State: Unanchored}
	}
	// step 1.3 — anchored but never recorded as run. The anchor is still checked, at
	// the cheap half of the cost: a prescription is the shape most likely to have rotted,
	// because nobody has run it, and it was the only shape never looked at (R309). A site
	// that cannot be checked here — no git, no history yet — leaves the reading unrecorded,
	// which is what it was.
	if !a.HasPulled() {
		if g.IsRepo() {
			for _, site := range a.Sites {
				if as, ok := siteFailure(a, site, g.SiteResolves(site.File, site.Symbol)); ok {
					return as
				}
			}
		}
		return Assessment{Alarm: a, State: Unrecorded}
	}
	// step 1.4 — could not look.
	if !g.IsRepo() {
		return Assessment{Alarm: a, State: Unchecked}
	}
	// R583 — a fingerprinted record asks whether the proved code changed, not when: equal is
	// verified with no history walk, and unequal is stale whatever day the change was made —
	// the same-day change the date comparison below cannot see. A site that cannot be hashed
	// falls through to that comparison, which names why.
	if a.Hash != "" {
		sites := make([]project.Site, len(a.Sites))
		for i, s := range a.Sites {
			sites[i] = project.Site{File: s.File, Symbol: s.Symbol}
		}
		if h, err := g.HeadHash(sites); err == nil {
			if h == a.Hash {
				return Assessment{Alarm: a, State: Verified}
			}
			// R583 — HEAD differs, but the working tree may still hold the proved code: the
			// workflow pulls before the batch commit, so every fresh record is in this state
			// until the commit lands, and reading it stale would fail every pre-commit
			// validate. That is "not committed yet", as for a function written since HEAD.
			if d, derr := g.DiskHash(sites); derr == nil && d == a.Hash {
				return Assessment{Alarm: a, State: Unchecked, Site: "the proved code is not committed yet"}
			}
			return staleByHash(a, g)
		}
	}
	// A site git could not answer for is remembered rather than returned at once: a
	// later site may be definitely stale, and a definite finding must not be masked by
	// an inconclusive one. Only if nothing worse turns up does the alarm report as
	// unchecked.
	var unchecked *Assessment
	for _, site := range a.Sites {
		when, err := g.LastChanged(site.File, site.Symbol)
		if as, ok := siteFailure(a, site, err); ok {
			return as
		}
		switch {
		case err != nil:
			if unchecked == nil {
				unchecked = &Assessment{Alarm: a, State: Unchecked, Site: site.String()}
			}
			continue
		}
		// step 1.7 — **strictly after**, and the strictness is the whole rule. The
		// normal workflow is to fix the code, pull the alarm and commit both
		// together, so the code's last change and the pull share a date for every
		// freshly recorded alarm. An inclusive comparison was written first and
		// marked two of three verified alarms stale the day they were written; a
		// check that fires on arrival is ignored, which is worse than the blind spot
		// it avoids — a change made later the same day, caught by the next change on
		// any later day. R181
		if when.After(a.Pulled) {
			return Assessment{Alarm: a, State: Stale, Site: site.String(),
				Changed: when.Format("2006-01-02")}
		}
	}
	if unchecked != nil {
		return *unchecked
	}
	return Assessment{Alarm: a, State: Verified}
}

// CRC: crc-Alarm.md | Seq: seq-alarm-freshness.md#2.5 | R185
// Census counts the assessments by state. The counts partition the input — every alarm
// lands in exactly one — because a census that double-counts or drops reads as a
// measurement while being an error.
func Census(as []Assessment) map[State]int {
	out := make(map[State]int, 6)
	for _, a := range as {
		out[a.State]++
	}
	return out
}

// CensusOrder is the order a census reads in: what is wrong first, what is merely
// unfinished after.
var CensusOrder = []State{Stale, Unresolvable, Unreadable, Unrecorded, Unanchored, Unchecked, Verified}

// CRC: crc-Alarm.md | Seq: seq-alarm-freshness.md#1.6, seq-alarm-freshness.md#1.12 | R182, R307, R671, R672
// siteFailure is the verdict a site's resolution error decides, if it decides one: a file no pass
// reads is unreadable (step 1.12); a site naming nothing (step 1.6), or more than one thing — the
// same failure from the other side, nothing having been watched (R307) — is unresolvable. Each
// carries Git's error as its reason, which says what was tried.
func siteFailure(a parser.Alarm, site parser.AlarmSite, err error) (Assessment, bool) {
	var state State
	switch {
	case errors.Is(err, project.ErrUnreadableSite):
		state = Unreadable
	case errors.Is(err, project.ErrUnresolvedSite), errors.Is(err, project.ErrAmbiguousSite):
		state = Unresolvable
	default:
		return Assessment{}, false
	}
	return Assessment{Alarm: a, State: state, Site: site.String(), Reason: err.Error()}, true
}

// CRC: crc-Alarm.md | Seq: seq-alarm-freshness.md#2.1 | R183
// Voided returns the assessments `validate` reports: the proofs that have expired and
// the anchors that no longer resolve.
//
// Unrecorded and unanchored alarms are deliberately absent. Both are worth knowing and
// neither is closable soon — a project adopting the convention carries many, the counts
// fall slowly, and a line reporting a non-zero number every run for months is the
// recurring nag this project distinguishes from a gripe you can discharge. They belong
// to `query alarms`, which is asked rather than emitted.
func Voided(as []Assessment) []Assessment {
	var out []Assessment
	for _, a := range as {
		if a.State == Stale || a.State == Unresolvable {
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Alarm.Doc != out[j].Alarm.Doc {
			return out[i].Alarm.Doc < out[j].Alarm.Doc
		}
		return out[i].Alarm.Test < out[j].Alarm.Test
	})
	return out
}

// CRC: crc-Alarm.md | Seq: seq-alarm-freshness.md#1.7 | R583
// staleByHash reports a record whose fingerprint no longer matches. The fingerprint covers all
// the sites at once, so the report names them all, with the latest day git dates any of them —
// which may be the pull's own day, the case the fingerprint exists to catch.
func staleByHash(a parser.Alarm, g project.GitFacts) Assessment {
	names := make([]string, len(a.Sites))
	var latest time.Time
	for i, s := range a.Sites {
		names[i] = s.String()
		if when, err := g.LastChanged(s.File, s.Symbol); err == nil && when.After(latest) {
			latest = when
		}
	}
	changed := "since the pull"
	if !latest.IsZero() {
		changed = latest.Format("2006-01-02")
	}
	return Assessment{Alarm: a, State: Stale, Site: strings.Join(names, ", "), Changed: changed}
}
