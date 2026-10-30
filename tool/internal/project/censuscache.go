// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.5.5 | R595, R596
package project

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// CensusCacheName is the census's cached history walks, in the backup directory beside the
// tool's other machine-local files, so it needs no ignore line of its own. R596
const CensusCacheName = "census-cache.md"

const neverChanged = "never"

// cacheEntry is one site's cached walk: the hash of its extent in HEAD, and the day git said
// that code last changed, or neverChanged.
type cacheEntry struct {
	hash, day string
}

// censusCache is loaded once per invocation. An empty path means there is no `.minispec/` at the
// top level, and nothing is read, kept or written.
type censusCache struct {
	path, top string
	entries   map[string]cacheEntry
	dirty     bool
}

// cache loads the census cache on first use.
func (g *Git) cache() *censusCache {
	if g.census != nil {
		return g.census
	}
	c := &censusCache{entries: map[string]cacheEntry{}}
	g.census = c
	out, err := g.run("rev-parse", "--show-toplevel")
	if err != nil {
		return c
	}
	top := strings.TrimSpace(out)
	if info, err := os.Stat(filepath.Join(top, ConfigDirName)); err != nil || !info.IsDir() {
		return c
	}
	c.top = top
	c.path = filepath.Join(top, ConfigDirName, BackupDirName, CensusCacheName)
	src, _ := os.ReadFile(c.path)
	for _, line := range strings.Split(string(src), "\n") {
		if key, e, ok := parseCacheLine(line); ok {
			c.entries[key] = e
		}
	}
	return c
}

// parseCacheLine reads "- `<site>` <hash> <day>"; anything else is not a line of the cache.
func parseCacheLine(line string) (string, cacheEntry, bool) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(line), "- `")
	if !ok {
		return "", cacheEntry{}, false
	}
	key, rest, ok := strings.Cut(rest, "` ")
	if !ok {
		return "", cacheEntry{}, false
	}
	fields := strings.Fields(rest)
	if len(fields) != 2 {
		return "", cacheEntry{}, false
	}
	return key, cacheEntry{fields[0], fields[1]}, true
}

// siteKey names a site by its repository-relative path, so design roots sharing a repository
// cannot collide. R595
func (c *censusCache) siteKey(g *Git, file, symbol string) (string, bool) {
	if c.path == "" {
		return "", false
	}
	rel, err := filepath.Rel(c.top, g.abs(file))
	if err != nil {
		return "", false
	}
	return filepath.ToSlash(rel) + ":" + symbol, true
}

// extentHash is the hash a cache line is keyed by: the site's lines in HEAD's copy.
func (g *Git) extentHash(file string, start, end int) string {
	head, _ := g.headFile(file)
	sum := sha256.Sum256([]byte(lines(head, start, end)))
	return hex.EncodeToString(sum[:])[:16]
}

// cachedChange answers a site from the cache when its code in HEAD hashes as the line says. R595
func (g *Git) cachedChange(file, symbol string, start, end int) (time.Time, bool) {
	c := g.cache()
	key, ok := c.siteKey(g, file, symbol)
	if !ok {
		return time.Time{}, false
	}
	e, ok := c.entries[key]
	if !ok || e.hash != g.extentHash(file, start, end) {
		return time.Time{}, false
	}
	if e.day == neverChanged {
		return time.Time{}, true
	}
	when, err := time.Parse("2006-01-02", e.day)
	return when, err == nil
}

// recordChange replaces a site's line with a walk git answered; only a changed line dirties it.
func (g *Git) recordChange(file, symbol string, start, end int, when time.Time) {
	c := g.cache()
	key, ok := c.siteKey(g, file, symbol)
	if !ok {
		return
	}
	e := cacheEntry{g.extentHash(file, start, end), neverChanged}
	if !when.IsZero() {
		e.day = when.Format("2006-01-02")
	}
	if c.entries[key] != e {
		c.entries[key] = e
		c.dirty = true
	}
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.11 | R596
// SaveCensusCache writes the cache once, after assessing, only when a line changed, through a
// temporary file renamed into place so an interrupted run leaves the old cache whole.
func (g *Git) SaveCensusCache() error {
	c := g.census
	if c == nil || !c.dirty || c.path == "" {
		return nil
	}
	var b strings.Builder
	b.WriteString("# Census cache\n\nMachine-local: each alarm site's last change, keyed by a hash of its code in HEAD. Safe to delete.\n\n")
	for _, k := range slices.Sorted(maps.Keys(c.entries)) {
		e := c.entries[k]
		b.WriteString("- `" + k + "` " + e.hash + " " + e.day + "\n")
	}
	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, CensusCacheName+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(b.String()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil { // CreateTemp's 0600, unlike its neighbours
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), c.path); err != nil {
		return err
	}
	c.dirty = false
	return nil
}
