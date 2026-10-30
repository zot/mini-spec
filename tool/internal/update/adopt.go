// CRC: crc-Update.md | Seq: seq-alarm-freshness.md#4 | R597, R598, R599
package update

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zot/minispec/internal/minispecsdom"
	"github.com/zot/minispec/internal/project"
)

// Adopter is what adoption asks of git: each record's recording commit, each site's last change,
// commit order, and HEAD's fingerprint. An interface for the same reason Hasher is one. R597
type Adopter interface {
	RecordingCommits(doc string) (map[int]string, error)
	LastChangeCommits(sites []project.Site) (map[project.Site]project.LastChange, map[project.Site]error)
	IsAncestor(a, b string) (bool, error)
	HeadHash(sites []project.Site) (string, error)
}

// AdoptMiss is one record not adopted: its number, and the site with the commit and day that moved
// it, or the reason it could not be resolved.
type AdoptMiss struct {
	Alarm                     int
	Site, Commit, Day, Reason string
}

// AdoptedDoc is what adoption did and did not do in one test design. R599
type AdoptedDoc struct {
	Path         string
	Adopted      []int
	Moved        []AdoptMiss
	NotCommitted []int
	Unresolved   []AdoptMiss
	Unnumbered   int
}

// candidate is an old record awaiting the walk: pulled, anchored, numbered, no fingerprint.
type candidate struct {
	doc       int
	alarm     int
	pulled    string
	recording string
	sites     []project.Site
}

// CRC: crc-Update.md | Seq: seq-alarm-freshness.md#4 | R597, R598, R599
// AdoptFingerprints gives each old record HEAD's fingerprint when its code is provably the code
// its pull proved: every site last changed in the recording commit or an ancestor of it, and not
// on a later day than the pull. Every site of every document is walked in one pool; each document
// is written once, with only its `@alarm-hash:` lines.
func (u *Update) AdoptFingerprints(names []string, g Adopter) ([]AdoptedDoc, error) {
	paths, err := u.testDocPaths(names)
	if err != nil {
		return nil, err
	}
	out := make([]AdoptedDoc, len(paths))
	var cands []candidate
	var all []project.Site
	for i, p := range paths {
		out[i].Path = p
		src, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		var blame map[int]string
		for _, e := range minispecsdom.ParseTestDoc(string(src)).Tests() {
			sites := anchoredSites(e.Inject)
			if e.Pulled == nil || e.AlarmHash != "" || len(sites) == 0 {
				continue
			}
			if e.Alarm == 0 {
				out[i].Unnumbered++
				continue
			}
			// The reader refuses any write to a deviant entry; refusing it here keeps one doubled
			// field from stopping every document after it.
			if dev := e.Deviations(); len(dev) > 0 {
				out[i].Unresolved = append(out[i].Unresolved, AdoptMiss{Alarm: e.Alarm, Reason: fmt.Sprintf("the entry deviates (%s: %s); repair it first", dev[0].Rule, dev[0].Target)})
				continue
			}
			// step 4.3 — one blame per document, and only for one holding an old record.
			if blame == nil {
				if blame, err = g.RecordingCommits(p); err != nil {
					return nil, fmt.Errorf("%s: %w", p, err)
				}
			}
			recording := blame[e.PulledLine()]
			if recording == "" {
				out[i].NotCommitted = append(out[i].NotCommitted, e.Alarm)
				continue
			}
			cands = append(cands, candidate{doc: i, alarm: e.Alarm, pulled: e.Pulled.Date, recording: recording, sites: sites})
			all = append(all, sites...)
		}
	}
	changes, failed := g.LastChangeCommits(all)
	adopt := make([]map[int]string, len(paths))
	for _, c := range cands {
		miss, err := judge(c, changes, failed, g)
		if err != nil {
			return nil, err
		}
		d := &out[c.doc]
		switch {
		case miss == nil:
			hash, herr := g.HeadHash(c.sites)
			if herr != nil {
				d.Unresolved = append(d.Unresolved, AdoptMiss{Alarm: c.alarm, Reason: herr.Error()})
				continue
			}
			if adopt[c.doc] == nil {
				adopt[c.doc] = map[int]string{}
			}
			adopt[c.doc][c.alarm] = hash
			d.Adopted = append(d.Adopted, c.alarm)
		case miss.Reason != "":
			d.Unresolved = append(d.Unresolved, *miss)
		default:
			d.Moved = append(d.Moved, *miss)
		}
	}
	for i := range out {
		slices.Sort(out[i].Adopted)
		slices.SortFunc(out[i].Moved, func(a, b AdoptMiss) int { return a.Alarm - b.Alarm })
	}
	for i, hashes := range adopt {
		if len(hashes) == 0 {
			continue
		}
		if err := editTestDoc(paths[i], func(td *minispecsdom.TestDoc) error { return td.AdoptHashes(hashes) }); err != nil {
			return out, fmt.Errorf("%s: %w", paths[i], err)
		}
	}
	return out, nil
}

// anchoredSites keeps the sites the census can check — a file and a symbol both — by the census's
// own rule (the parser's alarmOf), so a record the census calls unanchored is not an old record here.
func anchoredSites(inject []minispecsdom.Site) []project.Site {
	var sites []project.Site
	for _, s := range inject {
		file, symbol := strings.TrimSpace(s.File), strings.TrimSpace(s.Symbol)
		if file != "" && symbol != "" {
			sites = append(sites, project.Site{File: file, Symbol: symbol})
		}
	}
	return sites
}

// judge is step 4.5 for one record: nil to adopt, else the site that moved or could not resolve.
func judge(c candidate, changes map[project.Site]project.LastChange, failed map[project.Site]error, g Adopter) (*AdoptMiss, error) {
	for _, s := range c.sites {
		site := s.File + ":" + s.Symbol
		if err := failed[s]; err != nil {
			return &AdoptMiss{Alarm: c.alarm, Site: site, Reason: err.Error()}, nil
		}
		ch := changes[s]
		if ch.Commit == "" {
			return &AdoptMiss{Alarm: c.alarm, Site: site, Reason: "git named no commit for it"}, nil
		}
		day := ch.Day.Format("2006-01-02")
		before := ch.Commit == c.recording
		if !before {
			var err error
			if before, err = g.IsAncestor(ch.Commit, c.recording); err != nil {
				return nil, err
			}
		}
		if !before || day > c.pulled {
			return &AdoptMiss{Alarm: c.alarm, Site: site, Commit: ch.Commit[:min(10, len(ch.Commit))], Day: day}, nil
		}
	}
	return nil, nil
}

// testDocPaths resolves named test designs as the other alarm verbs do, all of them by default.
func (u *Update) testDocPaths(names []string) ([]string, error) {
	if len(names) == 0 {
		return filepath.Glob(filepath.Join(u.Project.DesignDir, "test-*.md"))
	}
	paths := make([]string, len(names))
	for i, n := range names {
		p, err := u.testDocPath(n)
		if err != nil {
			return nil, err
		}
		paths[i] = p
	}
	slices.Sort(paths)
	return paths, nil
}
