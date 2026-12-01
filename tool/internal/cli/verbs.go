// CRC: crc-CLI.md | R675, R676
package cli

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/zot/minispec/internal/backup"
	"github.com/zot/minispec/internal/phase"
	"github.com/zot/minispec/internal/project"
	"github.com/zot/minispec/internal/query"
	"github.com/zot/minispec/internal/update"
)

// verb is one command or subcommand as both the dispatch and --help read it. Exactly one
// handler is set: repo answers at the repository root before any design root is resolved,
// design is handed the project. Either receives the whole args, the verb's own name first.
type verb struct {
	name     string
	synopsis string // its arguments, as --help prints them after the name
	summary  string
	repo     func(c *CLI, args []string) int
	design   func(c *CLI, p *project.Project, args []string) int
}

// verbGroup is one table of verbs: a command group, or the top-level commands (name "").
// keepOrder keeps the table's order in --help instead of sorting by name (R676).
type verbGroup struct {
	name      string
	title     string
	verbs     []verb
	keepOrder bool
}

// helpGroups is every table, in the order --help prints them.
var helpGroups = []*verbGroup{&commandVerbs, &queryVerbs, &updateVerbs, &pendingVerbs, &phaseVerbs}

func (g *verbGroup) find(name string) (verb, bool) {
	i := slices.IndexFunc(g.verbs, func(v verb) bool { return v.name == name })
	if i < 0 {
		return verb{}, false
	}
	return g.verbs[i], true
}

// listed is the group's verbs in help order: by name, unless the group keeps its own.
func (g *verbGroup) listed() []verb {
	vs := slices.Clone(g.verbs)
	if !g.keepOrder {
		slices.SortFunc(vs, func(a, b verb) int { return strings.Compare(a.name, b.name) })
	}
	return vs
}

func (g *verbGroup) names() string {
	var ns []string
	for _, v := range g.listed() {
		ns = append(ns, v.name)
	}
	return strings.Join(ns, ", ")
}

// CRC: crc-CLI.md | R675, R676
// dispatch runs the verb args[0] names from the group's table, or refuses it with the group's
// verbs named, so a refusal says what would have worked.
func (c *CLI) dispatch(g *verbGroup, args []string) int {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: minispec %s <subcommand>, one of: %s\n", g.name, g.names())
		return 1
	}
	v, ok := g.find(args[0])
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown %s subcommand: %s\nOne of: %s\n", g.name, args[0], g.names())
		return 1
	}
	if v.repo != nil {
		return v.repo(c, args)
	}
	p, err := c.getProject()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	return v.design(c, p, args)
}

// CRC: crc-CLI.md | R676
// formatGroup renders one table for --help: its title, then a line per verb in help order,
// name and arguments in one column and the summary after it.
func formatGroup(b *strings.Builder, g *verbGroup) {
	const widest = 30 // a longer label pushes its own summary right rather than every row's
	vs := g.listed()
	width := 0
	for _, v := range vs {
		if n := len(label(v)); n <= widest {
			width = max(width, n)
		}
	}
	fmt.Fprintf(b, "%s:\n", g.title)
	for _, v := range vs {
		fmt.Fprintf(b, "  %-*s  %s\n", width, label(v), v.summary)
	}
}

func label(v verb) string {
	return strings.TrimSpace(v.name + " " + v.synopsis)
}

// repo adapts a method on the arguments after the verb's name.
func repo(run func(c *CLI, args []string) int) func(*CLI, []string) int {
	return func(c *CLI, args []string) int { return run(c, args[1:]) }
}

// CRC: crc-CLI.md | R675
var commandVerbs = verbGroup{
	title: "Commands",
	verbs: []verb{
		{name: "check-version", summary: "Verify tool and skill versions match",
			repo: func(c *CLI, _ []string) int { return c.runCheckVersion() }},
		{name: "init", synopsis: "--track-<style> | carve <name>", summary: "Create the repository config (--track-none|-private-trajectory|-all), or scaffold a carve",
			repo: repo((*CLI).runInit)},
		{name: "pending", synopsis: "<subcommand>", summary: "Trajectory-item operations and the backup slot",
			repo: repo((*CLI).runPending)},
		{name: "phase", synopsis: "<phase-name>", summary: "Run phase-specific validation",
			repo: repo((*CLI).runPhase)},
		{name: "query", synopsis: "<subcommand>", summary: "Query design files",
			repo: repo((*CLI).runQuery)},
		{name: "update", synopsis: "<subcommand>", summary: "Update design files",
			repo: repo((*CLI).runUpdate)},
		{name: "validate", synopsis: "[trajectory]", summary: "Run structural validations; trajectory checks the queue files and carves against each other",
			repo: repo((*CLI).runValidate)},
	},
}

// CRC: crc-CLI.md | R675
var queryVerbs = verbGroup{
	name:  "query",
	title: "Query subcommands",
	verbs: []verb{
		{name: "alarms", synopsis: "[--unverified] [--brief]", summary: "Fire alarms with their freshness state; --unverified lists only what carries a decision (the count still covers every alarm); --brief prints the spawn prompt for a delegated re-pull",
			design: func(c *CLI, p *project.Project, args []string) int { return c.queryAlarms(p, args[1:]) }},
		{name: "artifacts", summary: "List artifacts with checkbox states",
			design: (*CLI).queryArtifacts},
		// CRC: crc-CLI.md | Seq: seq-carve-status.md#1 | R213
		// Carves are repository-scoped too, and this repository's two design roots sit below
		// the queue and the carves alike.
		{name: "carves", synopsis: "[--open]", summary: "Open and landed parts per carve, from the status block only; --open lists the open parts and stateless lines",
			repo: repo((*CLI).queryCarves)},
		{name: "comment-patterns", summary: "How to write a traceability comment per extension, closers included",
			design: (*CLI).queryCommentPatterns},
		{name: "config", summary: "Show effective settings with the file each came from",
			design: (*CLI).queryConfig},
		{name: "coverage", synopsis: "[Rn...]", summary: "Design files referencing each requirement, or only those named (ranges ok), ascending",
			design: (*CLI).queryCoverage},
		// CRC: crc-CLI.md | Seq: seq-alarm-freshness.md#6 | R674
		{name: "decls", synopsis: "<file>...", summary: "What an Inject site in each file can name: its declarations in line order",
			design: func(c *CLI, p *project.Project, args []string) int { return c.queryDecls(p, args[1:]) }},
		// CRC: crc-CLI.md | Seq: seq-alarm-freshness.md#5 | R600
		{name: "fingerprint", synopsis: "<hash>...", summary: "The commit each alarm fingerprint was proved against, and what has changed since",
			design: func(c *CLI, p *project.Project, args []string) int { return c.queryFingerprint(p, args[1:]) }},
		// CRC: crc-CLI.md | Seq: seq-query.md | R317, R321, R322, R323
		{name: "gaps", synopsis: "[RANGE...] [--open] [--closed]", summary: "List gap items",
			design: func(c *CLI, p *project.Project, args []string) int { return c.queryGaps(query.New(p), args[1:]) }},
		{name: "implementation", synopsis: "<Rn...|pattern> [--retired]", summary: "Where requirements are implemented: code file:line and comment per Rn; refs select by number, anything else is a regexp over requirement text",
			design: func(c *CLI, p *project.Project, args []string) int { return c.queryImplementation(query.New(p), args[1:]) }},
		{name: "links", synopsis: "[--all] [file...]", summary: "Every markdown link in the named documents, resolved and classified against git",
			repo: repo((*CLI).queryLinks)},
		{name: "migrations", summary: "List in-flight migration specs",
			design: (*CLI).queryMigrations},
		{name: "next-id", synopsis: "<item|gap|req>", summary: "Next free ID, with the files it counted",
			repo: (*CLI).queryNextID},
		{name: "orphan-designs", summary: "List CRC cards missing a Requirements field",
			design: (*CLI).queryOrphanDesigns},
		{name: "project", summary: "Show resolved paths (repo root, design root, design, src, specs)",
			design: (*CLI).queryProject},
		{name: "refs", synopsis: "[--to <path>] [file...]", summary: "Every link and doc.md#key pointer, one per line with its resolved path; --to lists what resolves to a path",
			repo: repo((*CLI).queryRefs)},
		{name: "requirements", summary: "List all requirements",
			design: (*CLI).queryRequirements},
		{name: "seq-refs", synopsis: "<seq-file>[#<step>]...", summary: "Every reference to a sequence step or UI layout element, and to every step beneath it",
			repo: repo((*CLI).querySeqRefs)},
		{name: "traceability", synopsis: "<file> | --all", summary: "Check a file, or every code file, for traceability comments",
			design: (*CLI).queryTraceability},
		{name: "uncovered", summary: "List requirements with no design coverage",
			design: (*CLI).queryUncovered},
		{name: "unindexed-specs", summary: "List specs not referenced in the root index (specs/index.md)",
			design: (*CLI).queryUnindexedSpecs},
	},
}

// CRC: crc-CLI.md | R189, R191, R196, R198
// queryNextID answers `next-id`. The class is required rather than defaulted: it selects the
// root as well as the count, so guessing it would answer a question nobody asked (R189).
//
// `item` answers before a design root is resolved. Item IDs are repository-scoped and live
// outside any design root, so demanding a project here made the command fail in exactly the
// layout it exists for — this repository, whose design roots are tool/ and example/ while the
// queue sits above both. Found by running it, not by review (R198).
func (c *CLI) queryNextID(args []string) int {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: minispec query next-id <item|gap|req>")
		return 1
	}
	if args[1] == "item" {
		return c.emitNextID(query.NextItemID())
	}
	p, err := c.getProject()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	return c.emitNextID(query.New(p).NextID(args[1]))
}

// CRC: crc-CLI.md | R675
var updateVerbs = verbGroup{
	name:  "update",
	title: "Update subcommands",
	verbs: []verb{
		{name: "add-gap", synopsis: "<type> <desc>", summary: "Add a new gap (type: S/R/D/C/I/O/A/T)",
			design: (*CLI).updateAddGap},
		{name: "add-ref", synopsis: "<crc> <Rn>", summary: "Add a requirement to a CRC card",
			design: (*CLI).updateAddRef},
		// CRC: crc-CLI.md | Seq: seq-update.md | R324
		{name: "add-req", synopsis: "--section <heading> (--req <text>... | --req-file <path>...)", summary: "Add requirements under a feature heading, each numbered next",
			design: func(c *CLI, p *project.Project, args []string) int { return c.runAddReq(update.New(p), args[1:]) }},
		{name: "adopt-fingerprints", synopsis: "[file...]", summary: "Give old pulled records HEAD's fingerprint where their code has not moved since the pull",
			design: (*CLI).updateAdoptFingerprints},
		{name: "approve-gap", synopsis: "<id>", summary: "Convert a gap to approved (A) type",
			design: (*CLI).updateApproveGap},
		{name: "check", synopsis: "<file> <item>", summary: "Check a checkbox",
			design: (*CLI).updateCheck},
		{name: "finished-carve", synopsis: "<carve>", summary: "Move a finished carve to done/, rewriting every link and pointer that resolves to it",
			repo: repo((*CLI).runFinishedCarve)},
		// CRC: crc-CLI.md | Seq: seq-update.md | R315
		{name: "inject", synopsis: "<doc>#<n> <file:symbol>...", summary: "Re-site a fire alarm, voiding its Pulled when the sites resolve to different code",
			design: func(c *CLI, p *project.Project, args []string) int { return c.runInject(update.New(p), p, args[1:]) }},
		{name: "migration-complete", synopsis: "<name>", summary: "Move a migration spec to complete/ with an NNN- prefix",
			design: (*CLI).updateMigrationComplete},
		{name: "number-alarms", synopsis: "[file...]", summary: "Number every fire alarm lacking an Alarm number; append-only, never renumbering",
			design: (*CLI).updateNumberAlarms},
		// CRC: crc-CLI.md | Seq: seq-update.md | R314
		{name: "pulled", synopsis: "<doc>#<n> --body-file <f>", summary: "Record a fire alarm as pulled today, with its fingerprint",
			design: func(c *CLI, p *project.Project, args []string) int { return c.runPulled(update.New(p), args[1:]) }},
		{name: "remove-ref", synopsis: "<crc> <Rn>", summary: "Remove a requirement from a CRC card",
			design: (*CLI).updateRemoveRef},
		{name: "renumber", synopsis: "<seq-file> (<map> | --open <step>) [--dry-run]", summary: "Renumber a sequence's steps and every reference to them",
			repo: repo((*CLI).runRenumber)},
		// CRC: crc-CLI.md | Seq: seq-links.md#3.1 | R489
		// Carves are repository-scoped, so the move repair answers before any design root is
		// resolved, like `query carves` and `query links`.
		{name: "repair-links", synopsis: "[file...]", summary: "Rewrite links a carve's move broke, where exactly one relocation resolves them",
			repo: repo((*CLI).runRepairLinks)},
		{name: "resolve-gap", synopsis: "<id>", summary: "Mark a gap as resolved (S/R/D/C/I/O only)",
			design: (*CLI).updateResolveGap},
		{name: "retire", synopsis: "<Rold> <Rnew|-> <reason>", summary: "Retire a requirement, append a Tn gap",
			design: (*CLI).updateRetire},
		{name: "uncheck", synopsis: "<file> <item>", summary: "Uncheck a checkbox",
			design: (*CLI).updateUncheck},
	},
}

// CRC: crc-CLI.md | R675
var pendingVerbs = verbGroup{
	name:  "pending",
	title: "Pending subcommands (the trajectory files at the repository root)",
	verbs: []verb{
		{name: "add-item", synopsis: "--from <doc>#<part>|<gap-id> --title-file F --status-file F [--skill S] [--next|--nth N|--after N|--last]", summary: "Mint a queue item linked to its part",
			repo: atRoot((*CLI).runAddItem)},
		// CRC: crc-CLI.md | Seq: seq-backup.md#4 | R335, R336
		{name: "changes", summary: "What has moved in the working tree since the last transition's anchor",
			repo: atRoot(func(c *CLI, root string, _ []string) int { return c.runChanges(root) })},
		// CRC: crc-CLI.md | Seq: seq-queue-item.md#4.6 | R484
		// Read-only: it writes a message, not a trajectory file, so it never enters the slot.
		{name: "commit-message", synopsis: "[--amend [--note-file F]] [--out F]", summary: "Compose the commit message for the done entries no commit names yet",
			repo: atRoot((*CLI).runCommitMessage)},
		{name: "finish", synopsis: "<N> [--body-file F] [--discharged-file F] (--resolve|--no-resolve)", summary: "Land an item: done entry, part checked, queue and current file cleared",
			repo: atRoot((*CLI).runFinish)},
		{name: "move", synopsis: "<N> (--next|--nth K|--after M|--last)", summary: "Move an item to a new place in the queue",
			repo: atRoot((*CLI).runMove)},
		{name: "replay", summary: "Redo what revert undid",
			repo: atRoot(func(c *CLI, root string, _ []string) int { return c.runSlot(root, "replay") })},
		{name: "revert", summary: "Undo the most recent trajectory change (one level)",
			repo: atRoot(func(c *CLI, root string, _ []string) int { return c.runSlot(root, "revert") })},
		{name: "start", synopsis: "<N> [--context-file F]", summary: "Make an item current",
			repo: atRoot((*CLI).runStart)},
	},
}

// atRoot adapts a pending verb, which works at the repository root on the arguments after its
// name. The link verbs report what they wrote rather than what the slot did (R282).
func atRoot(run func(c *CLI, repoRoot string, args []string) int) func(*CLI, []string) int {
	return func(c *CLI, args []string) int {
		repoRoot, err := project.RepoRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		return run(c, repoRoot, args[1:])
	}
}

// runSlot is revert or replay on the backup slot, then the state transition's crank handle.
func (c *CLI) runSlot(repoRoot, name string) int {
	slot := backup.New(repoRoot)
	op := slot.Revert
	if name == "replay" {
		op = slot.Replay
	}
	before, _, _ := slot.State()
	if err := op(); err != nil {
		// A refusal is the message, not a stack trace: drift names the files and where
		// their backups are, an illegal operation names the state and what it accepts.
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 1
	}
	after, _, _ := slot.State()
	c.crankPending(name, before, after, slot)
	return 0
}

// CRC: crc-CLI.md | R675, R676
// phaseVerbs keeps workflow order in --help: the phases are run in that order (Bill, 2026-12-01).
var phaseVerbs = verbGroup{
	name:      "phase",
	title:     "Phase subcommands",
	keepOrder: true,
	verbs: []verb{
		{name: "spec", summary: "Validate spec files exist", design: phaseStep((*phase.Phase).RunSpec)},
		{name: "requirements", summary: "Validate requirements.md format", design: phaseStep((*phase.Phase).RunRequirements)},
		{name: "design", summary: "Validate design files and coverage", design: phaseStep((*phase.Phase).RunDesign)},
		{name: "implementation", summary: "Validate code files and traceability", design: phaseStep((*phase.Phase).RunImplementation)},
		{name: "gaps", summary: "Validate gaps section", design: phaseStep((*phase.Phase).RunGaps)},
	},
}

// phaseStep runs one phase's validation and reports it, failing the run when it did not pass.
func phaseStep(run func(*phase.Phase) *phase.Result) func(*CLI, *project.Project, []string) int {
	return func(c *CLI, p *project.Project, _ []string) int {
		ph := phase.New(p)
		if c.Timing { // R580
			ph.Timing = os.Stderr
		}
		result := run(ph)
		if c.JSON {
			c.output(result)
		} else {
			fmt.Print(result.FormatText())
		}
		if !result.Passed {
			return 1
		}
		return 0
	}
}
