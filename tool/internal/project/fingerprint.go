// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.5 | R582, R583
package project

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"slices"
	"strings"
)

// Site is one injection site a fingerprint covers: a file and the declaration in it.
type Site struct {
	File, Symbol string
}

// fingerprint combines each site's extent text into one short hash, in strict order — by file,
// then declaration — so the same sites hash the same however the `**Inject:**` field lists them.
// Each site is hashed alone and the root is the hash of those hashes, Merkle-style, so a change
// to any one extent changes the root. R582
func fingerprint(texts map[Site]string) string {
	sites := make([]Site, 0, len(texts))
	for s := range texts {
		sites = append(sites, s)
	}
	slices.SortFunc(sites, func(a, b Site) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Symbol, b.Symbol))
	})
	root := sha256.New()
	for _, s := range sites {
		leaf := sha256.Sum256([]byte(texts[s]))
		root.Write([]byte(hex.EncodeToString(leaf[:]) + "\n"))
	}
	return hex.EncodeToString(root.Sum(nil))[:16]
}

// lines is the 1-based inclusive line range [start, end] of src.
func lines(src string, start, end int) string {
	all := strings.SplitAfter(src, "\n")
	if start < 1 || end > len(all) || start > end {
		return ""
	}
	return strings.Join(all[start-1:end], "")
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.5 | R583
// HeadHash fingerprints the sites in HEAD's copy, through the per-file index, and fails as
// siteRange does — unresolved, ambiguous, or no history yet — rather than hashing a guess.
func (g *Git) HeadHash(sites []Site) (string, error) {
	if !g.IsRepo() {
		return "", ErrNoGit
	}
	texts := map[Site]string{}
	for _, s := range sites {
		start, end, err := g.siteRange(s.File, s.Symbol)
		if err != nil {
			return "", err
		}
		head, _ := g.headFile(s.File)
		texts[s] = lines(head, start, end)
	}
	return fingerprint(texts), nil
}

// CRC: crc-Git.md | R582
// DiskHash fingerprints the sites in the working tree — the code an injection was run against,
// committed or not — and is never cached, since the tool writes files during a run.
func (g *Git) DiskHash(sites []Site) (string, error) {
	texts := map[Site]string{}
	for _, s := range sites {
		start, end, err := g.DiskRange(s.File, s.Symbol)
		if err != nil {
			return "", err
		}
		src, err := os.ReadFile(g.abs(s.File))
		if err != nil {
			return "", &UnresolvedSiteError{Reason: err.Error()}
		}
		texts[s] = lines(string(src), start, end)
	}
	return fingerprint(texts), nil
}
