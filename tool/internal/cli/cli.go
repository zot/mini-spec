// CRC: crc-CLI.md | R79, R80, R81, R82, R83, R89
package cli

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/zot/minispec/internal/alarm"
	"github.com/zot/minispec/internal/minispecsdom"
	"github.com/zot/minispec/internal/parser"
	"github.com/zot/minispec/internal/phase"
	"github.com/zot/minispec/internal/project"
	"github.com/zot/minispec/internal/query"
	"github.com/zot/minispec/internal/update"
	"github.com/zot/minispec/internal/validate"
)

// Version is set at build time via -ldflags
var Version = "dev"

// CLI handles command-line interface
type CLI struct {
	DesignDir string
	SrcDir    string
	Quiet     bool
	JSON      bool
	// Timing asks validate and phase for one stderr line per stage. R580
	Timing bool
}

// Run parses arguments and executes the appropriate command
func (c *CLI) Run(args []string) int {
	// Handle --version early (before other parsing)
	for _, arg := range args {
		if arg == "--version" || arg == "-v" {
			fmt.Printf("minispec %s\n", Version)
			return 0
		}
	}

	if len(args) < 1 {
		c.printUsage()
		return 1
	}

	// R581 — --timing is lifted out wherever it appears. Global flags are read only before the
	// subcommand, and one written after it is dropped without a word; a timing request that did
	// nothing would hide the very cost it was asked to show.
	args, c.Timing = liftFlag(args, "--timing")

	// Parse global flags
	fs := flag.NewFlagSet("minispec", flag.ContinueOnError)
	fs.StringVar(&c.DesignDir, "design-dir", "", "Override design directory")
	fs.StringVar(&c.SrcDir, "src-dir", "", "Override source directory")
	fs.BoolVar(&c.Quiet, "quiet", false, "Minimal output")
	fs.BoolVar(&c.JSON, "json", false, "Output as JSON")

	// Find command position (first non-flag arg)
	cmdIdx := 0
	for i, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			cmdIdx = i
			break
		}
	}

	// Parse flags before command
	if cmdIdx > 0 {
		if err := fs.Parse(args[:cmdIdx]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
	}

	cmd := args[cmdIdx]
	cmdArgs := args[cmdIdx+1:]

	// An unrecognised command is reported as such before the bootstrap gate runs: a
	// typo deserves "unknown command", not "this isn't a minispec project".
	if !knownCommands[cmd] {
		return c.unknownCommand(cmd)
	}

	// CRC: crc-CLI.md | Seq: seq-bootstrap.md#1 | R152, R154
	// Nothing beyond a version report runs until the repository has a configuration and
	// a track value that agrees with what git reports.
	if code, stop := c.gate(cmd); stop {
		return code
	}

	switch cmd {
	case "init":
		return c.runInit(cmdArgs)
	case "check-version":
		return c.runCheckVersion()
	case "query":
		return c.runQuery(cmdArgs)
	case "update":
		return c.runUpdate(cmdArgs)
	case "validate":
		return c.runValidate(cmdArgs)
	case "phase":
		return c.runPhase(cmdArgs)
	case "pending":
		return c.runPending(cmdArgs)
	case "help", "-h", "--help":
		c.printUsage()
		return 0
	default:
		// Unreachable while knownCommands and this switch agree, which
		// TestKnownCommandsCoversEveryDispatchedCommand is what keeps true.
		return c.unknownCommand(cmd)
	}
}

// unknownCommand reports a command the dispatcher does not accept. Shared by the
// pre-gate check and the dispatch switch so the two cannot drift into wording the same
// refusal differently.
func (c *CLI) unknownCommand(cmd string) int {
	fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
	c.printUsage()
	return 1
}

func (c *CLI) printUsage() {
	fmt.Printf("minispec %s - structural operations on mini-spec design files\n", Version)
	fmt.Println(`
Usage: minispec [flags] <command> [args]

Commands:
  init --track-<style>  Create the repository config (--track-none|-private-trajectory|-all)
  check-version         Verify tool and skill versions match
  query <subcommand>    Query design files
  update <subcommand>   Update design files
  validate              Run structural validations
  validate trajectory   Check the queue files and carves against each other
  phase <phase-name>    Run phase-specific validation
  pending <subcommand>  Trajectory-item operations and the backup slot

Query subcommands:
  project               Show resolved paths (repo root, design root, design, src, specs)
  config                Show effective settings with the file each came from
  requirements          List all requirements
  coverage [Rn...]      Design files referencing each requirement, or only those named (ranges ok), ascending
  uncovered             List requirements with no design coverage
  orphan-designs        List CRC cards missing Requirements field
  artifacts             List artifacts with checkbox states
  gaps                  List gap items
  migrations            List in-flight migration specs
  unindexed-specs       List specs not referenced in the root index (specs/index.md)
  alarms [--unverified] [--brief]  Fire alarms with their freshness state; --unverified lists only what carries a decision (the count still covers every alarm); --brief prints the spawn prompt for a delegated re-pull
  carves [--open]       Open and landed parts per carve, from the status block only; --open lists the open parts and stateless lines
  next-id <class>       Next free ID for item|gap|req, with the files it counted
  traceability <file>   Check file for traceability comments
  traceability --all    Check all code files
  implementation <Rn...|pattern> [--retired]  Where requirements are implemented: code file:line and comment per Rn; refs select by number, anything else is a regexp over requirement text
  comment-patterns      How to write a traceability comment per extension, closers included

Update subcommands:
  check <file> <item>           Check a checkbox
  uncheck <file> <item>         Uncheck a checkbox
  add-ref <crc> <Rn>            Add requirement to CRC card
  remove-ref <crc> <Rn>         Remove requirement from CRC card
  add-gap <type> <desc>         Add new gap (type: S/R/D/C/I/O/A/T)
  resolve-gap <id>              Mark gap as resolved (S/R/D/C/I/O only)
  approve-gap <id>              Convert gap to approved (A) type
  retire <Rold> <Rnew|-> <reason>  Retire a requirement, append a Tn gap
  migration-complete <name>     Move migration spec to complete/ with NNN- prefix

Pending subcommands (the trajectory files at the repository root):
  add-item <title> --from <doc>#<part>|<gap-id> --status <text> [--skill S] [--next-action T] [--next|--nth N|--after N|--last]
  start <N> [--context T|--context-file F]
  finish <N> [--body T|--body-file F] [--discharged T|--discharged-file F] (--resolve|--no-resolve)
  revert                Undo the most recent trajectory change (one level)
  replay                Redo what revert undid

Phase subcommands:
  spec                  Validate spec files exist
  requirements          Validate requirements.md format
  design                Validate design files and coverage
  implementation        Validate code files and traceability
  gaps                  Validate gaps section

Init flags:
  --track-none                 No version control
  --track-private-trajectory   Git; trajectory files ignored
  --track-all                  Git; trajectory files tracked
  --repair                     Reconcile an existing config and .gitignore

Flags:
  --design-dir PATH    Override design directory
  --src-dir PATH       Override source directory
  --quiet              Minimal output
  --json               Output as JSON
  --version            Display version and exit`)
}

func (c *CLI) runCheckVersion() int {
	// Directories that may own a `.claude/`, in precedence order. The layout beneath
	// each one is identical, so it is spelled out once at the point of use below.
	var bases []string

	// CRC: crc-CLI.md | R117
	// `.claude/` is repository-scoped, so the lookup anchors at the repository root
	// rather than the current directory. Anchoring at cwd meant that running from
	// anywhere below the top found no local .claude/ and fell silently through to the
	// user-level skill — while still printing a verdict. Measured on a project that
	// vendors its own copy of the skill to pin a version: from a subdirectory the
	// check reported "ok" against the user-level skill and ignored the pin entirely.
	if root, err := project.RepoRoot(); err == nil {
		bases = append(bases, root)
	}

	// User-level
	if home, err := os.UserHomeDir(); err == nil {
		bases = append(bases, home)
	}

	for _, base := range bases {
		path := filepath.Join(base, ".claude", "skills", "mini-spec", "README.md")
		ver, err := readSkillVersion(path)
		if err != nil {
			continue
		}
		if ver == Version {
			fmt.Printf("ok: tool and skill both at %s\n", Version)
			return 0
		}
		fmt.Fprintf(os.Stderr, "version mismatch: tool=%s skill=%s (%s)\n", Version, ver, path)
		return 1
	}

	fmt.Fprintln(os.Stderr, "skill README.md not found in .claude/skills/mini-spec/")
	return 1
}

func readSkillVersion(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if ver, ok := strings.CutPrefix(line, "Version:"); ok {
			return strings.TrimSpace(ver), nil
		}
	}
	// Distinguish "read failed" from "read fine, no Version line". Without this a
	// mid-scan I/O error reports absence, and the caller moves on to the next
	// candidate as though this one had simply been silent. R117
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("no Version line found")
}

func (c *CLI) getProject() (*project.Project, error) {
	p, err := project.Detect()
	if err != nil {
		return nil, err
	}

	// Apply overrides
	if c.DesignDir != "" {
		p.DesignDir = c.DesignDir
	}
	if c.SrcDir != "" {
		p.SrcDir = c.SrcDir
	}

	return p, nil
}

func (c *CLI) output(data any) {
	if c.JSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(data)
	} else {
		fmt.Println(data)
	}
}

func (c *CLI) runQuery(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: minispec query <subcommand>")
		return 1
	}

	// CRC: crc-CLI.md | R191, R198
	// The one subcommand that must answer before a design root is resolved. Item IDs are
	// repository-scoped and live outside any design root, so demanding a project here
	// made the command fail in exactly the layout it exists for — this repository, whose
	// design roots are tool/ and example/ while the queue sits above both. Found by
	// running it, not by review.
	if len(args) > 1 && args[0] == "next-id" && args[1] == "item" {
		return c.emitNextID(query.NextItemID())
	}
	// CRC: crc-CLI.md | Seq: seq-carve-status.md#1 | R213
	// Carves are repository-scoped too, and this repository's two design roots sit below
	// the queue and the carves alike.
	if args[0] == "carves" {
		return c.queryCarves(args[1:])
	}
	if args[0] == "links" {
		return c.queryLinks(args[1:])
	}
	if args[0] == "refs" {
		return c.queryRefs(args[1:])
	}
	if args[0] == "seq-refs" {
		return c.querySeqRefs(args[1:])
	}

	p, err := c.getProject()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	q := query.New(p)
	subcmd := args[0]

	switch subcmd {
	// CRC: crc-CLI.md | R89, R115, R116
	case "project":
		repoRoot, repoErr := project.RepoRoot()
		info := map[string]string{
			"root":   p.RootPath,
			"design": p.DesignDir,
			"src":    p.SrcDir,
			"specs":  p.SpecsDir(),
		}
		if repoErr == nil {
			info["repo_root"] = repoRoot
		}
		if c.JSON {
			c.output(info)
		} else {
			// The same-directory case is stated rather than printed twice unlabeled:
			// the two roots coincide in most projects, which is exactly why the
			// distinction stayed invisible for so long. R116
			switch {
			case repoErr != nil:
				fmt.Printf("repo root:   (not found: %v)\n", repoErr)
			case repoRoot == p.RootPath:
				fmt.Printf("repo root:   %s (same as design root)\n", repoRoot)
			default:
				fmt.Printf("repo root:   %s\n", repoRoot)
			}
			fmt.Printf("design root: %s\n", p.RootPath)
			fmt.Printf("design:      %s\n", p.DesignDir)
			fmt.Printf("src:         %s\n", p.SrcDir)
			fmt.Printf("specs:       %s\n", p.SpecsDir())
		}

	// CRC: crc-CLI.md | R129
	case "config":
		settings := p.EffectiveSettings()
		if c.JSON {
			c.output(settings)
		} else {
			width := 0
			for _, s := range settings {
				width = max(width, len(s.Name))
			}
			for _, s := range settings {
				fmt.Printf("%-*s  %-26s  %s\n", width, s.Name, s.Value, s.Origin)
			}
		}

	case "requirements":
		reqs, err := q.Requirements()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if c.JSON {
			c.output(reqs)
		} else {
			for _, r := range reqs {
				inferred := ""
				if r.Inferred {
					inferred = " (inferred)"
				}
				fmt.Printf("%s: %s%s\n", r.ID, r.Text, inferred)
			}
		}

	case "coverage":
		// CRC: crc-CLI.md | R538, R539
		ids, err := query.CoverageIDs(args[1:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		cov, err := q.Coverage()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		entries := query.SelectCoverage(cov.Coverage, ids)
		if c.JSON {
			c.output(entries)
		} else {
			for _, e := range entries {
				switch {
				case e.Unknown:
					fmt.Printf("%s: no such requirement\n", e.ID)
				case len(e.Files) == 0:
					fmt.Printf("%s: (none)\n", e.ID)
				default:
					fmt.Printf("%s: %s\n", e.ID, strings.Join(e.Files, ", "))
				}
			}
		}

	case "uncovered":
		uncovered, err := q.Uncovered()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if c.JSON {
			c.output(uncovered)
		} else {
			for _, id := range uncovered {
				fmt.Println(id)
			}
		}

	case "orphan-designs":
		orphans, err := q.OrphanDesigns()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if c.JSON {
			c.output(orphans)
		} else {
			for _, path := range orphans {
				fmt.Println(path)
			}
		}

	case "artifacts":
		artifacts, err := q.Artifacts()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if c.JSON {
			c.output(artifacts)
		} else {
			// CRC: crc-CLI.md | R648 — an entry with no code files shows its own mark
			box := func(checked bool) string {
				if checked {
					return "x"
				}
				return " "
			}
			for _, art := range artifacts {
				fmt.Println(art.DesignFile)
				if len(art.CodeFiles) == 0 {
					fmt.Printf("  [%s] (no code files)\n", box(art.Checked))
				}
				for _, cf := range art.CodeFiles {
					fmt.Printf("  [%s] %s\n", box(cf.Checked), cf.Path)
				}
			}
		}

	case "gaps":
		// CRC: crc-CLI.md | Seq: seq-query.md | R317, R321, R322, R323
		return c.queryGaps(q, args[1:])

	case "migrations":
		migs, err := q.Migrations()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if c.JSON {
			c.output(migs)
		} else {
			for _, m := range migs {
				fmt.Println(m)
			}
		}

	case "alarms":
		return c.queryAlarms(p, args[1:])

	case "fingerprint":
		// CRC: crc-CLI.md | Seq: seq-alarm-freshness.md#5 | R600
		return c.queryFingerprint(p, args[1:])

	case "decls":
		// CRC: crc-CLI.md | Seq: seq-alarm-freshness.md#6 | R674
		return c.queryDecls(p, args[1:])

	case "unindexed-specs":
		specs, err := q.UnindexedSpecs()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if c.JSON {
			c.output(specs)
		} else {
			for _, s := range specs {
				fmt.Println(s)
			}
		}

	// CRC: crc-CLI.md | R189, R196
	case "next-id":
		// The class is required rather than defaulted: it selects the root as well as
		// the count, so guessing it would answer a question nobody asked. R189
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: minispec query next-id <item|gap|req>")
			return 1
		}
		return c.emitNextID(q.NextID(args[1]))

	case "traceability":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: minispec query traceability <file> or --all")
			return 1
		}
		if args[1] == "--all" {
			h, err := q.TraceabilityAll()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return 1
			}
			if c.JSON {
				c.output(h)
			} else {
				for _, fh := range h.Files {
					crc, seq, ui := traceFields(fh)
					if len(crc) > 0 {
						fmt.Printf("%s: CRC=%s", fh.Path, strings.Join(crc, ","))
						if len(seq) > 0 {
							fmt.Printf(" Seq=%s", strings.Join(seq, ","))
						}
						if len(ui) > 0 {
							fmt.Printf(" UI=%s", strings.Join(ui, ","))
						}
						fmt.Println()
					} else {
						fmt.Printf("%s: (missing)\n", fh.Path)
					}
				}
				for _, u := range h.Unread {
					fmt.Printf("%s: (not read: %s)\n", u.Where(), u.Reason)
				}
			}
		} else {
			fh, unread, err := q.Traceability(args[1])
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return 1
			}
			if c.JSON {
				c.output(map[string]any{"file": fh, "unread": unread})
			} else {
				crc, seq, ui := traceFields(fh)
				if len(crc) > 0 {
					fmt.Printf("CRC: %s\n", strings.Join(crc, ", "))
				}
				if len(seq) > 0 {
					fmt.Printf("Seq: %s\n", strings.Join(seq, ", "))
				}
				if len(ui) > 0 {
					fmt.Printf("UI: %s\n", strings.Join(ui, ", "))
				}
				if unread != nil {
					fmt.Printf("(not read: %s)\n", unread.Reason)
				} else if len(crc) == 0 && len(seq) == 0 && len(ui) == 0 {
					fmt.Println("(no traceability comments found)")
				}
			}
		}

	case "implementation":
		return c.queryImplementation(q, args[1:])

	case "comment-patterns":
		forms, err := q.CommentForms()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if c.JSON {
			c.output(forms)
		} else {
			printCommentForms(forms)
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown query subcommand: %s\n", subcmd)
		return 1
	}

	return 0
}

func (c *CLI) runUpdate(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: minispec update <subcommand>")
		return 1
	}

	// CRC: crc-CLI.md | Seq: seq-links.md#3.1 | R489
	// Carves are repository-scoped, so the move repair answers before any design root is
	// resolved, like `query carves` and `query links`.
	if args[0] == "repair-links" {
		return c.runRepairLinks(args[1:])
	}
	if args[0] == "finished-carve" {
		return c.runFinishedCarve(args[1:])
	}
	if args[0] == "renumber" {
		return c.runRenumber(args[1:])
	}

	p, err := c.getProject()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	u := update.New(p)
	subcmd := args[0]

	switch subcmd {
	case "check":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: minispec update check <file> <item>")
			return 1
		}
		changed, err := u.Check(args[1], args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if !c.Quiet { // R586 — report the file system, not the intent
			if changed {
				fmt.Printf("Checked %s in %s\n", args[2], args[1])
			} else {
				fmt.Printf("%s in %s was already checked; nothing written\n", args[2], args[1])
			}
		}

	case "uncheck":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: minispec update uncheck <file> <item>")
			return 1
		}
		changed, err := u.Uncheck(args[1], args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if !c.Quiet { // R586 — report the file system, not the intent
			if changed {
				fmt.Printf("Unchecked %s in %s\n", args[2], args[1])
			} else {
				fmt.Printf("%s in %s was already unchecked; nothing written\n", args[2], args[1])
			}
		}

	case "add-ref":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: minispec update add-ref <crc-file> <Rn>")
			return 1
		}
		if err := u.AddRef(args[1], args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if !c.Quiet {
			fmt.Printf("Added %s to %s\n", args[2], args[1])
		}

	case "remove-ref":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: minispec update remove-ref <crc-file> <Rn>")
			return 1
		}
		if err := u.RemoveRef(args[1], args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if !c.Quiet {
			fmt.Printf("Removed %s from %s\n", args[2], args[1])
		}

	case "add-gap":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: minispec update add-gap <type> <description>")
			return 1
		}
		gapType := strings.ToUpper(args[1])
		if !parser.IsGapType(gapType) {
			fmt.Fprintf(os.Stderr, "Gap type must be one of: %s\n", strings.Join(parser.GapTypes, ", "))
			return 1
		}
		desc := strings.Join(args[2:], " ")
		if refuseDelimiters(prose{"description", desc}) { // R572
			return 1
		}
		id, err := u.AddGap(gapType, desc)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if !c.Quiet {
			fmt.Printf("Added %s: %s\n", id, desc)
		}

	case "resolve-gap":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: minispec update resolve-gap <id>")
			return 1
		}
		if err := u.ResolveGap(args[1]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if !c.Quiet {
			fmt.Printf("Resolved %s\n", args[1])
		}

	case "approve-gap":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: minispec update approve-gap <id>")
			return 1
		}
		newID, err := u.ApproveGap(args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if !c.Quiet {
			fmt.Printf("Approved %s -> %s\n", args[1], newID)
		}

	case "retire":
		if len(args) < 4 {
			fmt.Fprintln(os.Stderr, "Usage: minispec update retire <Rold> <Rnew|-> <reason>")
			return 1
		}
		reason := strings.Join(args[3:], " ")
		// CRC: crc-Update.md, crc-CLI.md | Seq: seq-update.md | R80, R103, R331
		if refuseDelimiters(prose{"reason", reason}) { // R572
			return 1
		}
		tn, sources, err := u.Retire(args[1], args[2], reason)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		// R331 — a minted value is a report, not a return value: a sentence on stdout like
		// every other update verb, --json for a caller that reads it back.
		if c.JSON {
			c.output(map[string]any{"retired": args[1], "retired_by": tn, "replacement": args[2], "sources": sources})
		} else if !c.Quiet {
			clause := "no replacement"
			if args[2] != "-" && args[2] != "" {
				clause = "see " + args[2]
			}
			fmt.Printf("Retired %s as %s (%s)\n", args[1], tn, clause)
		}
		if !c.Quiet {
			fmt.Fprint(os.Stderr, retireReminder(args[1], sources))
		}

	case "add-req":
		// CRC: crc-CLI.md | Seq: seq-update.md | R324
		return c.runAddReq(u, args[1:])

	case "pulled":
		// CRC: crc-CLI.md | Seq: seq-update.md | R314
		return c.runPulled(u, args[1:])

	case "inject":
		// CRC: crc-CLI.md | Seq: seq-update.md | R315
		return c.runInject(u, p, args[1:])

	case "adopt-fingerprints":
		// CRC: crc-CLI.md | Seq: seq-alarm-freshness.md#4.7 | R597, R599
		docs, err := u.AdoptFingerprints(args[1:], project.NewGit(p.RootPath))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Print(formatAdopted(docs))

	case "number-alarms":
		// CRC: crc-CLI.md | Seq: seq-update.md | R313
		docs, err := u.NumberAlarms(args[1:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		for _, d := range docs {
			if len(d.Assigned) == 0 {
				fmt.Printf("%s: nothing to number\n", filepath.Base(d.Path))
				continue
			}
			nums := make([]string, len(d.Assigned))
			for i, n := range d.Assigned {
				nums[i] = strconv.Itoa(n)
			}
			fmt.Printf("%s: assigned %s\n", filepath.Base(d.Path), strings.Join(nums, ", "))
		}

	case "migration-complete":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: minispec update migration-complete <name>")
			return 1
		}
		newPath, err := u.MigrationComplete(args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		// R331
		if c.JSON {
			c.output(map[string]any{"migration": args[1], "path": newPath})
		} else if !c.Quiet {
			fmt.Printf("Completed migration %s: %s\n", args[1], newPath)
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown update subcommand: %s\n", subcmd)
		return 1
	}

	return 0
}

// retireReminder builds the supersede-at-source reminder printed to stderr
// after a retirement: striking out an Rn does not remove the spec/design prose
// that described its old behavior, and that stale prose can lead a future agent
// to revert the change. It names the retired requirement's **Source:** spec(s)
// so the originating prose is one pointer away.
// CRC: crc-CLI.md | Seq: seq-update.md | R103
func retireReminder(oldReq string, sources []string) string {
	specLine := "(no **Source:** recorded — locate its originating spec by hand)"
	if len(sources) > 0 {
		specLine = strings.Join(sources, ", ") + "  (" + oldReq + "'s **Source:**)"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "⚠ supersede at the source: %s is retired, but directives describing its\n", oldReq)
	b.WriteString("  old behavior remain and can lead a future agent to revert the change.\n")
	b.WriteString("  Reconcile every place the old behavior is still described:\n")
	fmt.Fprintf(&b, "    • originating spec prose: %s\n", specLine)
	fmt.Fprintf(&b, "    • design prose: grep design/ for %s and the old names; fix CRC bullets\n", oldReq)
	b.WriteString("      and seq steps that still describe the old state\n")
	b.WriteString("  Completion test: could an agent reading only specs + design be led to undo\n")
	b.WriteString("  this change? If yes, a trap remains.\n")
	return b.String()
}

func (c *CLI) runValidate(args []string) int {
	// CRC: crc-CLI.md | Seq: seq-validate-trajectory.md#1.1 | R285
	// Repository-scoped, and dispatched before any design root is resolved: a repository
	// may hold several design roots — this one holds tool/ and example/ — so the trajectory
	// layer above them is a subcommand rather than a section.
	if len(args) > 0 && args[0] == "trajectory" {
		return c.runValidateTrajectory()
	}
	p, err := c.getProject()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	v := validate.New(p)
	if c.Timing { // R580
		v.Timing = os.Stderr
	}
	result, err := v.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	if c.JSON {
		c.output(result)
	} else {
		fmt.Print(result.FormatText())
	}

	if result.HasIssues() {
		return 1
	}
	return 0
}

// CRC: crc-CLI.md | Seq: seq-validate-trajectory.md#1.4 | R285, R299
// runValidateTrajectory checks the queue files and carves against each other.
func (c *CLI) runValidateTrajectory() int {
	repoRoot, err := project.RepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	issues, err := validate.RunTrajectory(repoRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if c.JSON {
		c.output(issues)
	} else {
		fmt.Print(issues.FormatText())
	}
	if issues.HasIssues() {
		return 1
	}
	return 0
}

func (c *CLI) runPhase(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: minispec phase <spec|requirements|design|implementation|gaps>")
		return 1
	}

	p, err := c.getProject()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	ph := phase.New(p)
	if c.Timing { // R580
		ph.Timing = os.Stderr
	}
	phaseName := args[0]

	var result *phase.Result

	switch phaseName {
	case "spec":
		result = ph.RunSpec()
	case "requirements":
		result = ph.RunRequirements()
	case "design":
		result = ph.RunDesign()
	case "implementation":
		result = ph.RunImplementation()
	case "gaps":
		result = ph.RunGaps()
	default:
		fmt.Fprintf(os.Stderr, "Unknown phase: %s\n", phaseName)
		fmt.Fprintln(os.Stderr, "Valid phases: spec, requirements, design, implementation, gaps")
		return 1
	}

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

// CRC: crc-Query.md | Seq: seq-alarm-freshness.md#2.4 | R185, R186, R187
// queryAlarms prints the census of recorded fault injections.
//
// Asked rather than emitted. `validate` reports only the closable states; the two that
// stay non-zero for months while a project adopts the convention live here, where
// looking at them is a decision rather than a line you learn to scroll past.
func (c *CLI) queryAlarms(p *project.Project, args []string) int {
	unverified, brief, err := c.parseAlarmArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	docs, err := filepath.Glob(filepath.Join(p.DesignDir, "test-*.md"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	var alarms []parser.Alarm
	var unread []string
	for _, d := range docs {
		found, left, ferr := parser.ParseTestDocReport(d)
		if ferr != nil {
			fmt.Fprintf(os.Stderr, "Error: %s: %v\n", d, ferr)
			return 1
		}
		alarms = append(alarms, found...)
		// R316 — what the reader could not read is printed, never dropped: a group never
		// closed takes every later entry with it, and a census silent about that reports
		// clean over alarms it never saw. Measured 2026-09-07 on this repository: a stray
		// backslash before a backtick hid four alarms and a numbering run for a day.
		for _, u := range left {
			unread = append(unread, fmt.Sprintf("%s L%d: %s", filepath.Base(d), u.Line, u.Text))
		}
	}
	assessments := alarm.Assess(alarms, project.NewGit(p.RootPath))

	// R199 — the census is computed over the **whole** population, before the selection
	// narrows the list, and printed whichever way the list was filtered. A count filtered
	// along with its list answers *how many are wrong* and silently drops *out of how many*.
	census := alarmCensusLine(assessments)

	// R199, R204 — the selection precedes the output form. Filtering inside the text branch
	// renders everything under `--json` while every markdown test stays green, which is O28's
	// silent ignore one level in — the same defect `query gaps` already met.
	selected := query.SelectAlarms(assessments, unverified)

	if brief {
		artifacts, aerr := parser.ParseArtifacts(p.DesignMdPath())
		if aerr != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", aerr)
			return 1
		}
		briefs := query.AlarmBriefs(selected, designRootRel(p), artifacts)
		if c.JSON {
			c.output(briefs)
			return 0
		}
		for _, b := range briefs {
			fmt.Println(b.Brief)
		}
		fmt.Print(census)
		return 0
	}

	if c.JSON {
		c.output(selected)
		return 0
	}
	lastDoc := ""
	for _, a := range selected {
		if a.Alarm.Doc != lastDoc {
			lastDoc = a.Alarm.Doc
			fmt.Printf("%s:\n", lastDoc)
		}
		// R186 — the label says the repository does not record a verification. It does
		// not say the injection was never run, because the documents cannot answer that
		// and a tool asserting the stronger claim would be manufacturing a finding.
		detail := ""
		switch a.State {
		case alarm.Stale:
			detail = fmt.Sprintf(" — pulled %s, %s changed %s",
				a.Alarm.Pulled.Format("2006-01-02"), a.Site, a.Changed)
		case alarm.Unresolvable, alarm.Unreadable:
			// R672 — the reason says what was tried, and never blames git for a query it
			// did not run.
			detail = fmt.Sprintf(" — %s: %s", a.Site, a.Reason)
		case alarm.Unrecorded:
			detail = " — no verification recorded (not a claim it was never run)"
		case alarm.Unanchored:
			detail = " — no Inject:, so nothing can check it"
		}
		// R310, R312 — an alarm is named `<doc>#<n>`; one with no number is unmigrated and
		// says so with its repair, never numbered by position.
		name := a.Alarm.Test
		if a.Alarm.Numbered() {
			name = fmt.Sprintf("#%d %s", a.Alarm.ID, a.Alarm.Test)
		} else {
			detail += " (unnumbered — run update number-alarms)"
		}
		fmt.Printf("  %-13s %s%s\n", a.State, name, detail)
	}

	fmt.Print(census)
	// R602 — old records are counted beneath the census, with the verb that upgrades them.
	if n := query.Unfingerprinted(alarms); n > 0 {
		fmt.Printf("%d pulled record(s) carry no fingerprint, so a same-day change cannot be seen: `minispec update adopt-fingerprints` fingerprints those whose code has not moved since the pull was committed and names the rest for a re-pull\n", n)
	}
	printUnread(unread)
	return 0
}

// CRC: crc-CLI.md | Seq: seq-alarm-freshness.md#5 | R600, R601
// queryFingerprint names, for each fingerprint given, the commit its code was proved against and
// what has changed since, in one batched walk.
func (c *CLI) queryFingerprint(p *project.Project, hashes []string) int {
	if len(hashes) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: minispec query fingerprint <hash>...")
		return 1
	}
	docs, err := filepath.Glob(filepath.Join(p.DesignDir, "test-*.md"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	var alarms []parser.Alarm
	for _, d := range docs {
		found, err := parser.ParseTestDoc(d)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %s: %v\n", d, err)
			return 1
		}
		alarms = append(alarms, found...)
	}
	found, recs := query.FingerprintRecords(hashes, alarms)
	var answers []project.FingerprintAnswer
	if len(recs) > 0 {
		if answers, err = project.NewGit(p.RootPath).FingerprintHistory(recs); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
	}
	results := query.FingerprintReport(hashes, found, answers)
	if c.JSON {
		c.output(results)
		return 0
	}
	fmt.Print(query.FormatFingerprints(results))
	return 0
}

// CRC: crc-CLI.md | Seq: seq-alarm-freshness.md#6.1, seq-alarm-freshness.md#6.5 | R674
// queryDecls lists each file's working-tree declarations as a site there can name them. A file
// that cannot be read is reported in its place and the rest still listed; the exit is then 1.
func (c *CLI) queryDecls(p *project.Project, files []string) int {
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: minispec query decls <file>...")
		return 1
	}
	g := project.NewGit(p.RootPath)
	code := 0
	results := make([]query.DeclsResult, len(files))
	for i, f := range files {
		lang, ds, err := g.DiskDeclarations(f)
		results[i] = query.DeclsResult{File: f, Pass: lang, Decls: ds}
		if err != nil {
			results[i].Error = err.Error()
			code = 1
		}
	}
	if c.JSON {
		c.output(results)
	} else {
		fmt.Print(query.FormatDecls(results))
	}
	return code
}

// CRC: crc-CLI.md | Seq: seq-alarm-freshness.md#4.7 | R599
// formatAdopted reports adoption per document: what was adopted, then what was not and why.
func formatAdopted(docs []update.AdoptedDoc) string {
	var b strings.Builder
	nums := func(ns []int) string {
		s := make([]string, len(ns))
		for i, n := range ns {
			s[i] = "#" + strconv.Itoa(n)
		}
		return strings.Join(s, ", ")
	}
	for _, d := range docs {
		if len(d.Adopted)+len(d.Moved)+len(d.NotCommitted)+len(d.Unresolved)+d.Unnumbered == 0 {
			continue
		}
		name := filepath.Base(d.Path)
		fmt.Fprintf(&b, "%s:\n", name)
		if len(d.Adopted) > 0 {
			fmt.Fprintf(&b, "  adopted        %s\n", nums(d.Adopted))
		}
		for _, m := range d.Moved {
			fmt.Fprintf(&b, "  moved          #%d — %s changed in %s on %s, after the pull was recorded: re-pull it\n", m.Alarm, m.Site, m.Commit, m.Day)
		}
		if len(d.NotCommitted) > 0 {
			fmt.Fprintf(&b, "  not committed  %s — the Pulled line is newer than HEAD; commit it, then adopt\n", nums(d.NotCommitted))
		}
		for _, m := range d.Unresolved {
			site := ""
			if m.Site != "" {
				site = " " + m.Site + ":"
			}
			fmt.Fprintf(&b, "  cannot resolve #%d —%s %s\n", m.Alarm, site, m.Reason)
		}
		if d.Unnumbered > 0 {
			fmt.Fprintf(&b, "  unnumbered     %d record(s) skipped — run `minispec update number-alarms %s` first\n", d.Unnumbered, name)
		}
	}
	if b.Len() == 0 {
		return "no old records: every pulled record carries a fingerprint\n"
	}
	return b.String()
}

// R316
// printUnread is the census's coverage note: what the test-document reader could not read.
func printUnread(unread []string) {
	if len(unread) == 0 {
		return
	}
	fmt.Printf("note: %d line(s) not read — an entry-like line outside the shape, or a group never\n      closed, which takes the rest of its file with it; the census is blind to what they hold:\n", len(unread))
	for _, u := range unread {
		fmt.Printf("      %s\n", u)
	}
}

// CRC: crc-CLI.md | Seq: seq-update.md | R314
// runPulled records an alarm as pulled: `update pulled <doc>#<n> --body-file <f>`.
func (c *CLI) runPulled(u *update.Update, args []string) int {
	fs := flag.NewFlagSet("pulled", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	bodyFile := fs.String("body-file", "", "what happened, read from a file byte for byte")
	rest, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	if len(rest) != 1 || *bodyFile == "" {
		fmt.Fprintln(os.Stderr, "Usage: minispec update pulled <doc>#<n> --body-file <file>")
		return 1
	}
	body, err := os.ReadFile(*bodyFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if refuseDelimiters(prose{"--body-file", string(body)}) { // R572
		return 1
	}
	now := time.Now()
	hash, why, err := u.SetPulled(rest[0], string(body), now, project.NewGit(u.Project.RootPath))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	fmt.Printf("Pulled %s, %s\n", rest[0], now.Format("2006-01-02"))
	// R582 — say whether the record carries a fingerprint, since without one the census can
	// see a change only on a later day.
	if hash != "" {
		fmt.Printf("  fingerprint %s\n", hash)
	} else if why != nil {
		fmt.Printf("  no fingerprint (%v): the census dates this record by day\n", why)
	}
	return 0
}

// CRC: crc-CLI.md | Seq: seq-renumber.md#1 | R635, R640
// runRenumber: `update renumber <seq-file> (<map> | --open <step>) [--dry-run]`, answered at the
// repository root, the file found in the design directory first. Exit 1 on any refusal.
func (c *CLI) runRenumber(args []string) int {
	fs := flag.NewFlagSet("renumber", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	asJSON := fs.Bool("json", false, "machine-readable output")
	open := fs.String("open", "", "open a gap at this step: it and its later siblings move up by one")
	dryRun := fs.Bool("dry-run", false, "print the plan and write nothing")
	rest, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	wantArgs := 2 // the file and the map
	if *open != "" {
		wantArgs = 1 // the file; --open makes the map
	}
	if len(rest) != wantArgs {
		fmt.Fprintln(os.Stderr, "Usage: minispec update renumber <seq-file> (<from>=<to>[,...] | --open <step>) [--dry-run]")
		return 1
	}
	c.JSON = c.JSON || *asJSON
	p, err := c.getProject()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	repoRoot, err := project.RepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	mapText := ""
	if *open == "" {
		mapText = rest[1]
	}
	rep, err := update.New(p).Renumber(repoRoot, rest[0], mapText, *open, *dryRun)
	if rep != nil {
		if c.JSON {
			c.output(rep)
		} else {
			printRenumber(os.Stdout, rep)
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

// CRC: crc-CLI.md | Seq: seq-renumber.md#3 | R640
// printRenumber is the plan as baby food: the moves, each reference, the width lists, what was
// read, and what was or would be written.
func printRenumber(w io.Writer, r *update.RenumberReport) {
	verb := "written"
	if r.DryRun {
		verb = "would write (dry run)"
	}
	fmt.Fprintf(w, "%s — %d steps move\n", r.File, len(r.Moves))
	for _, m := range r.Moves {
		fmt.Fprintf(w, "  %s → %s\n", m.From, m.To)
	}
	fmt.Fprintf(w, "references rewritten: %d\n", len(r.Rewritten))
	for _, m := range r.Rewritten {
		fmt.Fprintf(w, "  %s:%d  %s → %s\n", m.File, m.Line, m.Old, m.New)
	}
	fmt.Fprintf(w, "kept as history: %d\n", len(r.Kept))
	for _, m := range r.Kept {
		fmt.Fprintf(w, "  %s:%d  %s\n", m.File, m.Line, m.Old)
	}
	fmt.Fprintf(w, "not found in the file, left: %d\n", len(r.NotFound))
	for _, m := range r.NotFound {
		fmt.Fprintf(w, "  %s:%d  %s\n", m.File, m.Line, m.Old)
	}
	for _, l := range []struct {
		title string
		lines []minispecsdom.WidthChange
	}{
		{"width changes not absorbed — judge each", r.Unabsorbed},
		{"width changes absorbed in padding — the ID now sits a column off its neighbors'", r.Absorbed},
		{fmt.Sprintf("lines now longer than %d characters", update.MaxLineWidth), r.Long},
	} {
		fmt.Fprintf(w, "%s: %d\n", l.title, len(l.lines))
		for _, c := range l.lines {
			where := "prose"
			if c.InFence {
				where = "fence"
			}
			fmt.Fprintf(w, "  %s:%d (%s)\n    - %s\n    + %s\n", r.File, c.Line, where, c.Old, c.New)
		}
	}
	if len(r.Branches) > 0 {
		fmt.Fprintf(w, "citations added on other branches or worktrees, which refuse the renumber: %d\n", len(r.Branches))
		for _, b := range r.Branches {
			fmt.Fprintf(w, "  %s: %s:%d  %s\n", b.Where, b.File, b.Line, b.Text)
		}
	}
	fmt.Fprintf(w, "read: %d tracked code files a language table reads, %d markdown documents; other branches and worktrees checked for added citations\n", r.CodeFiles, r.Documents)
	for _, u := range r.Unread {
		fmt.Fprintf(w, "not read: %s\n", u)
	}
	fmt.Fprintf(w, "%s: %d files %s\n", verb, len(r.Written), strings.Join(r.Written, ", "))
}

// CRC: crc-CLI.md | Seq: seq-links.md#4.6 | R469, R475
// runFinishedCarve: `update finished-carve <carve>`, answered before any design root is
// resolved, like the other carve verbs. The path is relative to the working directory.
func (c *CLI) runFinishedCarve(args []string) int {
	fs := flag.NewFlagSet("finished-carve", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	asJSON := fs.Bool("json", false, "machine-readable output")
	rest, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	if len(rest) != 1 {
		fmt.Fprintln(os.Stderr, "Usage: minispec update finished-carve <carve>")
		return 1
	}
	c.JSON = c.JSON || *asJSON
	repoRoot, err := project.RepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	carve := rest[0]
	if !filepath.IsAbs(carve) {
		carve, _ = filepath.Abs(carve)
	}
	report, err := update.FinishCarve(repoRoot, carve)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if c.JSON {
		c.output(report)
	} else {
		printFinish(os.Stdout, report)
	}
	return 0
}

// CRC: crc-CLI.md | Seq: seq-links.md#4.6 | R475
// printFinish renders the move, each rewrite, each link left, and the closing count.
func printFinish(w io.Writer, r *update.FinishReport) {
	fmt.Fprintf(w, "moved %s → %s\n", r.From, r.To)
	for _, c := range r.Considered {
		if c.Outcome == update.Rewritten {
			fmt.Fprintf(w, "%s:%d  %s → %s  rewritten\n", c.File, c.Line, c.Old, c.New)
		} else {
			fmt.Fprintf(w, "%s:%d  %s  left: does not resolve\n", c.File, c.Line, c.Old)
		}
	}
	fmt.Fprintln(w, r.Summary())
}

// CRC: crc-CLI.md | Seq: seq-links.md#3.6 | R489, R467, R468
// runRepairLinks: `update repair-links [file...]`. Named files are relative to the working
// directory; the repair resolves relative paths against the repository root. Exit 1 when any
// considered link was left, so the run itself says whether the documents are clean.
func (c *CLI) runRepairLinks(args []string) int {
	fs := flag.NewFlagSet("repair-links", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	asJSON := fs.Bool("json", false, "machine-readable output")
	files, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	c.JSON = c.JSON || *asJSON
	repoRoot, err := project.RepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	for i, f := range files {
		if !filepath.IsAbs(f) {
			files[i], _ = filepath.Abs(f)
		}
	}
	report, err := update.RepairLinks(repoRoot, files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if c.JSON {
		c.output(report)
	} else {
		printRepair(os.Stdout, report)
	}
	if report.Unrepaired() {
		return 1
	}
	return 0
}

// CRC: crc-CLI.md | Seq: seq-links.md#3.6 | R467
// printRepair renders every link considered and the closing count.
func printRepair(w io.Writer, r *update.RepairReport) {
	for _, c := range r.Considered {
		if c.Outcome == update.Rewritten {
			fmt.Fprintf(w, "%s:%d  %s → %s  rewritten\n", c.File, c.Line, c.Old, c.New)
		} else {
			fmt.Fprintf(w, "%s:%d  %s  left: %s\n", c.File, c.Line, c.Old, c.Outcome)
		}
	}
	fmt.Fprintln(w, r.Summary())
}

// CRC: crc-CLI.md | Seq: seq-update.md | R315
// runInject re-sites an alarm: `update inject <doc>#<n> <file:symbol>...`, comma- or
// space-separated. Reports whether the record was voided.
func (c *CLI) runInject(u *update.Update, p *project.Project, args []string) int {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: minispec update inject <doc>#<n> <file:symbol>[, ...]")
		return 1
	}
	var sites []parser.AlarmSite
	for _, raw := range strings.Split(strings.Join(args[1:], ","), ",") {
		raw = strings.TrimSpace(strings.Trim(strings.TrimSpace(raw), "`"))
		if raw == "" {
			continue
		}
		file, symbol, ok := strings.Cut(raw, ":")
		file, symbol = strings.TrimSpace(file), strings.TrimSpace(symbol)
		if !ok || file == "" || symbol == "" {
			fmt.Fprintf(os.Stderr, "Error: a site is <file>:<symbol>, not %q\n", raw)
			return 1
		}
		sites = append(sites, parser.AlarmSite{File: file, Symbol: symbol})
	}
	cleared, err := u.SetInject(args[0], sites, project.NewGit(p.RootPath))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if cleared {
		fmt.Printf("Re-sited %s; the record earned at the old sites is history now — the alarm is unrecorded until pulled here\n", args[0])
	} else {
		fmt.Printf("Re-sited %s; the record stands\n", args[0])
	}
	return 0
}

// CRC: crc-Query.md | Seq: seq-alarm-freshness.md#2.5 | R185, R199
// alarmCensusLine renders the closing count, always over the whole population.
//
// Separated from the listing so that `--unverified` cannot narrow it by accident: the one
// call site that could filter it is the one that computes it, and it takes the full slice.
func alarmCensusLine(assessments []alarm.Assessment) string {
	census := alarm.Census(assessments)
	parts := make([]string, 0, len(alarm.CensusOrder))
	for _, st := range alarm.CensusOrder {
		if census[st] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", census[st], st))
		}
	}
	return fmt.Sprintf("\n%d alarms: %s\n", len(assessments), strings.Join(parts, ", "))
}

// CRC: crc-Query.md | Seq: seq-alarm-freshness.md#3.1 | R200
// designRootRel expresses the design root as a path relative to the repository root.
//
// A delegated puller runs in its own git worktree, where this checkout's absolute path
// resolves to nothing — or worse, resolves to the very tree the worktree exists to protect,
// so an injection would land in the working copy. When the repository root cannot be
// resolved at all the answer is the empty string, which the brief states as unknown rather
// than papering over with an absolute path or a confident `.`.
func designRootRel(p *project.Project) string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	repo, err := project.RepoRootFrom(p.RootPath, home)
	if err != nil {
		return ""
	}
	rel, err := filepath.Rel(repo, p.RootPath)
	if err != nil || escapesRoot(rel) {
		return ""
	}
	return rel
}

// CRC: crc-CLI.md | R200
// escapesRoot reports whether a relative path climbs out of the directory it is relative to.
//
// The obvious `strings.HasPrefix(rel, "..")` also fires on a path whose first component
// merely *begins* with two dots — `..foo/design` is a legitimate descendant — and answering
// "unknown" there would tell a puller nothing can be located when everything can. Absurd as
// the input is, the wrong answer is silent and the right test is one line.
func escapesRoot(rel string) bool {
	return rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// parseFlagsAnywhere parses fs from args and returns the positional arguments, **wherever the
// flags sit among them**.
//
// Go's flag package stops at the first non-flag argument. So
// `add-item --from x "a title" --skill mini-spec` silently folded `--skill mini-spec` into the
// title — measured 2026-08-18, in the exact order the command's own usage line advertises, and
// the corrupted title then rode into the done entry on completion.
//
// **The same trap had already been found and fixed in `finish` an hour earlier**, by lifting
// its item number out before parsing, and the fix was not carried across. That is this
// project's own recorded lesson arriving inside the session that recorded it: knowing the
// failure mode is not a substitute for a mechanism that holds it. Lifting positionals out one
// at a time and re-parsing the remainder makes the caller's ordering irrelevant for every verb
// at once, which is why this is shared rather than repeated.
func parseFlagsAnywhere(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return positional, nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}

// CRC: crc-CLI.md | R199, R204
// parseAlarmArgs reads `query alarms`'s own flags.
//
// Subcommand flags rather than global ones, for the reason `query gaps` records: a global
// flag written after the subcommand is silently dropped (O28). `--json` is accepted here
// too, so `query alarms --brief --json` is not rejected as unknown by a flag set that owns
// the tail — the same accommodation, and the same admission that O28's general repair is
// still owed.
func (c *CLI) parseAlarmArgs(args []string) (unverified, brief bool, err error) {
	fs := flag.NewFlagSet("alarms", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	unv := fs.Bool("unverified", false, "only alarms whose state carries a decision")
	br := fs.Bool("brief", false, "print the spawn prompt for a delegated re-pull")
	asJSON := fs.Bool("json", false, "machine-readable output")
	rest, perr := parseFlagsAnywhere(fs, args)
	if perr != nil {
		return false, false, perr
	}
	if len(rest) > 0 {
		return false, false, fmt.Errorf("unexpected argument %q; usage: minispec query alarms [--unverified] [--brief]", rest[0])
	}
	c.JSON = c.JSON || *asJSON
	return *unv, *br, nil
}

// CRC: crc-CLI.md | R191, R196, R198
// emitNextID reports one next-ID answer, in whichever form the flags asked for.
//
// Shared by the repository-scoped early dispatch and the design-scoped subcommand case
// so the two cannot drift into presenting the same answer differently — the same reason
// unknownCommand is shared. The (result, error) pair is taken straight from the call so
// neither site can forget half of it.
func (c *CLI) emitNextID(res *query.NextIDResult, err error) int {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if c.JSON {
		c.output(res)
	} else {
		c.printNextID(res)
	}
	return 0
}

// CRC: crc-CLI.md | R196, R197
// printNextID writes the markdown form: the answer, then the evidence behind it.
//
// The sources are not decoration. A number alone cannot be checked -- a regex that
// matched nothing and a genuinely empty queue both answer 1 -- so the per-file counts
// are what let a reader tell a correct answer from a broken parser. R197
func (c *CLI) printNextID(res *query.NextIDResult) {
	if res.ByType != nil {
		fmt.Printf("next free %s IDs: %s\n", res.Class, strings.Join(gapIDList(res), ", "))
	} else {
		fmt.Printf("next free %s ID: %s\n", res.Class, res.Next)
	}
	// The evidence block is introduced rather than merely indented: in the gap form the
	// per-type answers and the source lines would otherwise share a margin and read as
	// one list. Width 16 fits `requirements.md`, the longest name any class reports.
	fmt.Println("read:")
	for _, s := range res.Sources {
		if !s.Present {
			fmt.Printf("  %-16s not found\n", s.Name)
			continue
		}
		fmt.Printf("  %-16s %d\n", s.Name, s.Count)
	}
}

// gapIDList renders the per-type gap answers in the canonical order.
func gapIDList(res *query.NextIDResult) []string {
	out := make([]string, 0, len(parser.GapTypes))
	for _, t := range parser.GapTypes {
		out = append(out, res.ByType[t])
	}
	return out
}

// CRC: crc-CLI.md | Seq: seq-query.md | R317, R321, R322, R323
// queryGaps prints design.md's Gaps section, narrowed to the IDs the RANGE arguments name
// and the checkbox states the flags ask for.
func (c *CLI) queryGaps(q *query.Query, args []string) int {
	fs := flag.NewFlagSet("gaps", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	open := fs.Bool("open", false, "only gaps whose checkbox is unchecked")
	closed := fs.Bool("closed", false, "only gaps whose checkbox is checked")
	asJSON := fs.Bool("json", false, "machine-readable output")
	rest, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	c.JSON = c.JSON || *asJSON
	ids, err := query.ExpandGapRefs(rest)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	gaps, err := q.Gaps()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	sel := query.GapSelection{IDs: ids, Open: *open, Closed: *closed}
	selected, err := query.SelectGaps(gaps, sel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	// R323 — the selection precedes the output form, so --json renders exactly the set
	// the arguments selected.
	if c.JSON {
		c.output(selected)
		return 0
	}
	if len(selected) == 0 {
		fmt.Printf("no %s\n", sel.Describe(rest))
		return 0
	}
	for _, g := range selected {
		if !g.HasCheckbox {
			fmt.Printf("    %s: %s\n", g.ID, g.Description)
			continue
		}
		mark := " "
		if g.Resolved {
			mark = "x"
		}
		fmt.Printf("[%s] %s: %s\n", mark, g.ID, g.Description)
	}
	return 0
}

// CRC: crc-CLI.md | Seq: seq-query.md | R502, R503, R504, R505, R507, R531
// queryImplementation prints where each selected requirement is implemented: number mode the
// locations only, text mode each requirement's line first, and "no impl refs" for one with
// none, so absence is stated rather than shown as empty output.
func (c *CLI) queryImplementation(q *query.Query, args []string) int {
	fs := flag.NewFlagSet("implementation", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	retired := fs.Bool("retired", false, "text mode: include retired requirements")
	asJSON := fs.Bool("json", false, "machine-readable output")
	rest, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	c.JSON = c.JSON || *asJSON
	sel, err := query.ClassifyImplArgs(rest, *retired)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	res, err := q.Implementation(sel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if c.JSON {
		c.output(res)
		return 0
	}
	if len(res.Entries) == 0 {
		fmt.Printf("no requirements match %s\n", rest[0])
	}
	for _, e := range res.Entries {
		head := e.ID
		if e.Text != "" {
			head += ": " + e.Text
		}
		if e.Retired {
			head += " (retired)"
		}
		fmt.Println(head)
		switch {
		case e.Unknown: // R531
			fmt.Println("  no such requirement")
		case len(e.Locations) == 0:
			fmt.Println("  no impl refs")
		}
		for _, l := range e.Locations {
			fmt.Printf("  %s:%d  %s\n", l.Path, l.Line, l.Comment)
		}
	}
	for _, u := range res.Unread {
		fmt.Printf("not read: %s: %s\n", u.Where(), u.Reason)
	}
	return 0
}

// CRC: crc-CLI.md | Seq: seq-carve-status.md#1 | R207, R213, R214, R215
// queryCarves is the cross-document census over carves/ and .carves/ at the repository root.
func (c *CLI) queryCarves(args []string) int {
	fs := flag.NewFlagSet("carves", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	open := fs.Bool("open", false, "list each carve's open parts, stateless lines and unread lines")
	asJSON := fs.Bool("json", false, "machine-readable output")
	rest, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	if len(rest) > 0 {
		fmt.Fprintf(os.Stderr, "Error: unexpected argument %q; usage: minispec query carves [--open]\n", rest[0])
		return 1
	}
	c.JSON = c.JSON || *asJSON
	repoRoot, err := project.RepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	scan, err := parser.ScanCarves(repoRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if c.JSON {
		c.output(carveReport(&scan, *open))
	} else {
		printCarves(os.Stdout, &scan, *open)
	}
	return 0
}

// CRC: crc-CLI.md | Seq: seq-links.md#5.4 | R495, R496
// queryRefs: `query refs [--to <path>] [file...]`, the inventory; answered before any design
// root is resolved, like the other reference verbs.
func (c *CLI) queryRefs(args []string) int {
	fs := flag.NewFlagSet("refs", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	to := fs.String("to", "", "list every reference that resolves to this path")
	asJSON := fs.Bool("json", false, "machine-readable output")
	files, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	c.JSON = c.JSON || *asJSON
	repoRoot, err := project.RepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	for i, f := range files {
		files[i], _ = filepath.Abs(f)
	}
	target := *to
	if target != "" {
		abs, _ := filepath.Abs(target)
		if rel, err := filepath.Rel(repoRoot, abs); err == nil {
			target = filepath.ToSlash(rel)
		}
	}
	refs, err := query.Refs(repoRoot, files, target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if c.JSON {
		c.output(refs)
	} else {
		fmt.Print(query.FormatRefs(refs))
	}
	return 0
}

// CRC: crc-CLI.md | R627, R629
// querySeqRefs: `query seq-refs <seq-file>[#<step>]...`, every reference to the steps asked
// and the steps within them, code from the design root's harvest, documents from the repository.
func (c *CLI) querySeqRefs(args []string) int {
	fs := flag.NewFlagSet("seq-refs", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	asJSON := fs.Bool("json", false, "machine-readable output")
	asked, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	if len(asked) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: minispec query seq-refs <seq-file>[#<step>]...")
		return 1
	}
	c.JSON = c.JSON || *asJSON
	p, err := c.getProject()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	repoRoot, err := project.RepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	rep, err := query.New(p).SeqRefs(repoRoot, asked)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if c.JSON {
		c.output(rep)
	} else {
		fmt.Print(query.FormatSeqRefs(rep))
	}
	return 0
}

// CRC: crc-CLI.md | Seq: seq-links.md#2.5 | R488, R458, R461
// queryLinks answers before any design root is resolved, like carves: the population is
// repository-scoped. Exit 1 when any link is an error, so the query can stand in for the
// validate wiring until it lands.
func (c *CLI) queryLinks(args []string) int {
	fs := flag.NewFlagSet("links", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	all := fs.Bool("all", false, "list every link, not only those carrying a decision")
	asJSON := fs.Bool("json", false, "machine-readable output")
	files, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	c.JSON = c.JSON || *asJSON
	repoRoot, err := project.RepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	// A named file is relative to the working directory; CheckLinks resolves a relative
	// path against the repository root, so make it absolute first.
	for i, f := range files {
		if !filepath.IsAbs(f) {
			files[i], _ = filepath.Abs(f)
		}
	}
	report, err := query.CheckLinks(repoRoot, files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if c.JSON {
		c.output(report)
	} else {
		printLinks(os.Stdout, report, *all)
	}
	if report.Errors() {
		return 1
	}
	return 0
}

// CRC: crc-CLI.md | Seq: seq-links.md#2.5 | R458
// printLinks renders one line per link carrying a decision — every link under all — and
// the closing count.
func printLinks(w io.Writer, r *query.LinkReport, all bool) {
	for _, l := range r.Links {
		if !all && !l.Class.Decided() {
			continue
		}
		mark := ""
		switch {
		case l.Class.IsError():
			mark = "  error"
		case l.Class.IsWarning():
			mark = "  warning"
		}
		fmt.Fprintf(w, "%s:%d  %s  %s%s\n", l.File, l.Line, l.Link, l.Class, mark)
	}
	fmt.Fprintln(w, r.Summary())
}

// CRC: crc-CLI.md | Seq: seq-carve-status.md#1.4 | R207, R211, R212, R216, R217, R218
// printCarves renders one line per carve, the listed rows beneath it, and the census.
func printCarves(w io.Writer, scan *parser.CarveScan, open bool) {
	width := 0
	for _, cv := range scan.Carves {
		width = max(width, len(cv.Path))
	}
	for _, cv := range scan.Carves {
		// R211 — a document with no status block prints that rather than counts, and prints
		// at all rather than being dropped.
		if !cv.HasStatus {
			fmt.Fprintf(w, "%-*s  no status block\n", width, cv.Path)
			continue
		}
		fmt.Fprintf(w, "%-*s  %3d open  %3d landed", width, cv.Path, cv.Open(), cv.Landed())
		if n := cv.NonConforming(); n > 0 {
			fmt.Fprintf(w, "  %d non-conforming", n)
		}
		if n := len(cv.Stateless); n > 0 {
			fmt.Fprintf(w, "  %d stateless", n) // R217 — the word names the line
		}
		if n := len(cv.Unread); n > 0 {
			fmt.Fprintf(w, "  %d unread", n) // R301
		}
		fmt.Fprintln(w)
		for _, p := range cv.Parts {
			if !listed(p, open) {
				continue
			}
			fmt.Fprintf(w, "  %-9s %-11s %s\n", partKeyLabel(p), queueLabel(p), p.Title())
			printDeviations(w, p.Deviations())
		}
		// R216 — a clean stateless line lists under --open; one carrying a deviation lists
		// always, since a defect behind a flag is hidden exactly when nobody looks again.
		for _, d := range cv.Stateless {
			if !listedStateless(d, open) {
				continue
			}
			fmt.Fprintf(w, "  %-11s L%-8d %s: %s\n", "(stateless)", d.Line, d.Reason, ellipsis(d.Text, 58))
			printDeviations(w, d.Deviations)
		}
		// R301 — what the reader could not read lists under --open, like a clean stateless
		// line: the count on the carve's line is always there, and it is the count that says
		// the rest of the file may be missing from every number above it.
		if open {
			for _, u := range cv.Unread {
				fmt.Fprintf(w, "  %-11s L%-8d %s\n", "(unread)", u.Line, u.Text)
			}
		}
	}
	fmt.Fprintln(w, carveCensus(scan))
}

// listed decides whether a part appears under its carve: any deviation lists it, and --open
// lists the open ones. One rule rather than two, so a non-conforming open part appears once. R212
func listed(p parser.Part, open bool) bool {
	return !p.Conforms() || (open && p.State() == parser.PartOpen)
}

// listedStateless is the same rule for a status-block line with no checkbox, so the text and
// JSON forms cannot drift apart on which lines they show. R216
func listedStateless(s parser.Stateless, open bool) bool {
	return len(s.Deviations) > 0 || open
}

func printDeviations(w io.Writer, devs []minispecsdom.Deviation) {
	for _, d := range devs {
		fmt.Fprintf(w, "      %s: %s\n", d.Rule, d.Target)
	}
}

func partKeyLabel(p parser.Part) string {
	if !p.Keyed() {
		return "(unkeyed)"
	}
	return p.Key()
}

func queueLabel(p parser.Part) string {
	if id := p.QueueID(); id != 0 {
		return fmt.Sprintf("#%d", id)
	}
	return "not queued"
}

func ellipsis(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// carveCensus states every count, zeros included — a zero is evidence the check ran. R218
func carveCensus(scan *parser.CarveScan) string {
	return fmt.Sprintf("%s: %d open, %d landed, %d stateless, %d non-conforming, %d unread; %s with no status block",
		countLabel(scan.WithStatus(), "carve"), scan.Open(), scan.Landed(), scan.Stateless(),
		scan.NonConforming(), scan.Unread(), countLabel(scan.NoStatus(), "document"))
}

func countLabel(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// carveJSON resolves the counts, which the markdown form computes, into fields. R215
type carveJSON struct {
	Path           string                `json:"path"`
	HasStatus      bool                  `json:"has_status"`
	Open           int                   `json:"open"`
	Landed         int                   `json:"landed"`
	Unkeyed        int                   `json:"unkeyed"`
	NonConforming  int                   `json:"non_conforming"`
	Stateless      int                   `json:"stateless"`
	StatelessLines []parser.Stateless    `json:"stateless_lines,omitempty"`
	Unread         int                   `json:"unread"`
	UnreadLines    []minispecsdom.Unread `json:"unread_lines,omitempty"`
	Parts          []parser.Part         `json:"parts,omitempty"`
}

type carveReportJSON struct {
	Dirs   []parser.CarveDir `json:"dirs"`
	Carves []carveJSON       `json:"carves"`
	Census struct {
		Carves        int `json:"carves"`
		Open          int `json:"open"`
		Landed        int `json:"landed"`
		Unkeyed       int `json:"unkeyed"`
		NonConforming int `json:"non_conforming"`
		Stateless     int `json:"stateless"`
		Unread        int `json:"unread"`
		NoStatus      int `json:"no_status"`
	} `json:"census"`
}

func carveReport(scan *parser.CarveScan, open bool) carveReportJSON {
	rep := carveReportJSON{Dirs: scan.Dirs}
	for _, cv := range scan.Carves {
		entry := carveJSON{
			Path:          cv.Path,
			HasStatus:     cv.HasStatus,
			Open:          cv.Open(),
			Landed:        cv.Landed(),
			Unkeyed:       cv.Unkeyed(),
			NonConforming: cv.NonConforming(),
			Stateless:     len(cv.Stateless),
			Unread:        len(cv.Unread),
		}
		if open {
			entry.UnreadLines = cv.Unread
		}
		for _, d := range cv.Stateless {
			if listedStateless(d, open) {
				entry.StatelessLines = append(entry.StatelessLines, d)
			}
		}
		for _, p := range cv.Parts {
			if listed(p, open) {
				entry.Parts = append(entry.Parts, p)
			}
		}
		rep.Carves = append(rep.Carves, entry)
	}
	rep.Census.Carves = scan.WithStatus()
	rep.Census.Open = scan.Open()
	rep.Census.Landed = scan.Landed()
	rep.Census.Unread = scan.Unread()
	rep.Census.Unkeyed = scan.Unkeyed()
	rep.Census.NonConforming = scan.NonConforming()
	rep.Census.Stateless = scan.Stateless()
	rep.Census.NoStatus = scan.NoStatus()
	return rep
}

// repeated collects a flag given several times, in order.
type repeated []string

func (r *repeated) String() string     { return strings.Join(*r, ", ") }
func (r *repeated) Set(v string) error { *r = append(*r, v); return nil }

// CRC: crc-CLI.md | Seq: seq-update.md | R324
// runAddReq mints and appends requirements: `update add-req --section <heading> --req <text>...`
// or `--req-file <path>...`, never both — the two are separate repeated flags and nothing
// preserves their interleaved order, which is exactly what assigns the numbers.
func (c *CLI) runAddReq(u *update.Update, args []string) int {
	fs := flag.NewFlagSet("add-req", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	section := fs.String("section", "", "the heading to append under, with or without `Feature: `")
	var reqs, files repeated
	fs.Var(&reqs, "req", "a requirement's text (repeatable)")
	fs.Var(&files, "req-file", "a requirement's text read from a file byte for byte (repeatable)")
	rest, err := parseFlagsAnywhere(fs, args)
	if err != nil {
		return 1
	}
	if len(rest) > 0 || *section == "" || (len(reqs) == 0 && len(files) == 0) {
		fmt.Fprintln(os.Stderr, "Usage: minispec update add-req --section <heading> (--req <text>... | --req-file <path>...)")
		return 1
	}
	if len(reqs) > 0 && len(files) > 0 {
		fmt.Fprintln(os.Stderr, "Error: --req and --req-file may not be mixed; their interleaved order is what assigns the numbers, and nothing preserves it")
		return 1
	}
	texts := []string(reqs)
	for _, f := range files {
		body, rerr := os.ReadFile(f)
		if rerr != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", rerr)
			return 1
		}
		texts = append(texts, string(body))
	}
	// R572 — every requirement is checked before any is minted, so a batch is written whole or not at all.
	payloads := make([]prose, len(texts))
	for i, text := range texts {
		slot := fmt.Sprintf("--req #%d", i+1)
		if len(files) > 0 {
			slot = "--req-file " + files[i]
		}
		payloads[i] = prose{slot, text}
	}
	if refuseDelimiters(payloads...) {
		return 1
	}
	ids, err := u.AddReq(*section, texts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	// R331
	minted := ids[0]
	if len(ids) > 1 {
		minted = ids[0] + "-" + ids[len(ids)-1]
	}
	if c.JSON {
		c.output(map[string]any{"section": *section, "ids": ids, "range": minted})
	} else if !c.Quiet {
		fmt.Printf("Added %s to %q\n", minted, *section)
	}
	return 0
}

// traceFields gathers a file's CRC, Seq and UI items across its comments, in order.
func traceFields(fh parser.FileHarvest) (crc, seq, ui []string) {
	for _, cm := range fh.Comments {
		crc = append(crc, cm.CRC...)
		seq = append(seq, cm.Seq...)
		ui = append(ui, cm.UI...) // R661
	}
	return crc, seq, ui
}

// CRC: crc-CLI.md | R518
// printCommentForms shows how to write a traceability comment in each extension and what
// else is read, warning wherever the written form needs a closer: an unclosed block comment
// swallows the code after it, and the closer is what gets forgotten.
func printCommentForms(forms []query.CommentFormsEntry) {
	fmt.Println("How to write a traceability comment, per extension:")
	var closers []string
	for _, f := range forms {
		written := strings.TrimRight(f.Write.Open, " ") + " CRC: …"
		if f.Write.Close != "" {
			written += " " + strings.TrimLeft(f.Write.Close, " ")
			closers = append(closers, f.Extension)
		}
		var reads []string
		for _, r := range f.Reads {
			if r.Close != "" {
				reads = append(reads, r.Open+" … "+r.Close)
			} else {
				reads = append(reads, r.Open)
			}
		}
		fmt.Printf("  %-6s %-22s reads: %s\n", f.Extension, written, strings.Join(reads, ", "))
	}
	if len(closers) > 0 {
		fmt.Println()
		fmt.Printf("WARNING: %s write a block comment, so every traceability comment there\n", strings.Join(closers, ", "))
		fmt.Println("MUST end with its closer. An unclosed comment silently swallows all subsequent code.")
	}
}

// CRC: crc-CLI.md | R581
// liftFlag removes every occurrence of a boolean flag from args, wherever it sits, and reports
// whether there was one.
func liftFlag(args []string, name string) ([]string, bool) {
	kept := make([]string, 0, len(args))
	found := false
	for _, a := range args {
		if a == name {
			found = true
			continue
		}
		kept = append(kept, a)
	}
	return kept, found
}
