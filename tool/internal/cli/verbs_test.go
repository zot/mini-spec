// CRC: crc-CLI.md | R675, R676
package cli

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// helpSections reads the printed help back into each group's verb names, in printed order.
func helpSections(t *testing.T) map[string][]string {
	t.Helper()
	out := captureStdout(t, func() { (&CLI{}).printUsage() })
	sections := map[string][]string{}
	title := ""
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasSuffix(line, ":") && !strings.HasPrefix(line, " "):
			title = strings.TrimSuffix(line, ":")
		case strings.HasPrefix(line, "  ") && title != "":
			sections[title] = append(sections[title], strings.Fields(line)[0])
		case line == "":
			title = ""
		}
	}
	return sections
}

// everyGroup is every command group, listed here rather than read from helpGroups: a group left
// out of the help must not leave the test's list with it.
var everyGroup = []*verbGroup{&commandVerbs, &queryVerbs, &updateVerbs, &pendingVerbs, &phaseVerbs}

// R675 — the help is read from the tables, so every verb any group dispatches is listed under
// its group, and nothing else is.
func TestHelpListsEveryVerbOfEveryGroup(t *testing.T) {
	sections := helpSections(t)
	for _, g := range everyGroup {
		var want []string
		for _, v := range g.verbs {
			want = append(want, v.name)
		}
		got := slices.Clone(sections[g.title])
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s:\n got %v\nwant %v", g.title, got, want)
		}
	}
}

// R676 — each group is listed by name, but phase, which keeps workflow order.
func TestHelpSortsEachGroupButPhase(t *testing.T) {
	sections := helpSections(t)
	for _, g := range everyGroup {
		if g.keepOrder {
			continue
		}
		if got := sections[g.title]; !slices.IsSorted(got) {
			t.Errorf("%s is not alphabetical: %v", g.title, got)
		}
	}
	want := []string{"spec", "requirements", "design", "implementation", "gaps"}
	if got := sections[phaseVerbs.title]; !slices.Equal(got, want) {
		t.Errorf("phase:\n got %v\nwant %v, workflow order", got, want)
	}
}

// R675 — exactly one handler per verb, so the dispatch never reaches a nil one.
func TestEveryVerbHasOneHandler(t *testing.T) {
	for _, g := range everyGroup {
		for _, v := range g.verbs {
			if (v.repo == nil) == (v.design == nil) {
				t.Errorf("%s %s: repo set %v, design set %v; want exactly one", g.name, v.name, v.repo != nil, v.design != nil)
			}
		}
	}
}

// R676 — a subcommand the group lacks is refused with the group's verbs named.
func TestAnUnknownSubcommandNamesTheGroupsVerbs(t *testing.T) {
	code := 0
	errOut := capture(t, &os.Stderr, func() { code = (&CLI{}).runUpdate([]string{"frob"}) })
	if code != 1 {
		t.Errorf("exit %d for an unknown subcommand; want 1", code)
	}
	if !strings.Contains(errOut, "Unknown update subcommand: frob\nOne of: "+updateVerbs.names()) {
		t.Errorf("refusal does not name the group's verbs:\n%s", errOut)
	}
}

// R676 — the printer sorts, whatever order a table is written in: the real tables happen to be
// written sorted, so only an unsorted one shows the sort is the printer's. keepOrder keeps it.
func TestFormatGroupSortsUnlessItKeepsOrder(t *testing.T) {
	for _, keep := range []bool{false, true} {
		g := &verbGroup{title: "T", keepOrder: keep, verbs: []verb{{name: "b"}, {name: "a"}, {name: "c"}}}
		var b strings.Builder
		formatGroup(&b, g)
		var got []string
		for _, line := range strings.Split(strings.TrimSpace(b.String()), "\n")[1:] {
			got = append(got, strings.Fields(line)[0])
		}
		want := []string{"a", "b", "c"}
		if keep {
			want = []string{"b", "a", "c"}
		}
		if !slices.Equal(got, want) {
			t.Errorf("keepOrder %v: got %v, want %v", keep, got, want)
		}
	}
}
