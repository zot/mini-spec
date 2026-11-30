# Renumber
**Requirements:** R635-640, R664, R665

Renumbers the steps of one sequence diagram from a map of subtree roots and moves every reference
with them, in one all-or-nothing write. The splice is the sequence reader's; this card plans which
files change, refuses what is unsafe, and reports.

## Knows
- the repository root, the sequence file's path and its parsed `Seq`
- the roots as given, and the moves they make
- per file: the citations to rewrite (offset, old, new) and the bytes they were planned from
- the citations kept as history and those not found, the branch citations, the width changes

## Does
- a UI file (`ui-*.md`, `manifest-ui*.md`) is read through `ParseUI`, so only its headings and prose elements are spliced (R664); `calloutMoves` rewrites each callout naming a moving element through the same map, listed with the references as `callout`, its line's width change listed unabsorbed (R665)
- `Renumber(root, designDir, file, roots, dryRun)`: resolves the file in the design directory
  first, then as a path; `Moves` checks the roots before anything else (R635)
- classifies each citation of the file within a moving root: history in the done file or a carve
  `done/` folder, kept; a step the file lacks, not found; otherwise rewritten through `MapStepID`
  (R636, R637)
- `branchCitations`: every citation of a moving step in the lines other local branches and
  worktrees added since their merge base; any is a refusal, `BranchCitationsError`, unless
  `--dry-run` (R638)
- `spliceCitations(src, planned)`: refuses bytes other than those planned, splices from the end
  backward, and reads the file's citations back against the planned list (R636, R639)
- builds one `parser.FileEdit` per file, the sequence file first — citations spliced, then the
  reader's `Renumber` — and hands them to `EditFiles`, unless `--dry-run` (R639)
- `RenumberReport`: moves, rewritten, kept, not found, absorbed and unabsorbed widths, long
  lines, population read and unread, branch citations (R640)

## Constraints
- **The agent never writes the file**: only the reader's splice and the citation splice touch it
- **Every refusal precedes every write**, and every render reads back before the first write
- **History is never rewritten**; code outside comments is never touched

## Collaborators
- minispecsdom.Seq: `ParseSeq`, `Moves`, `Renumber`, `MapStepID`, `StepWithin`
- Query: `SeqCitations`, `SeqCitationsIn`, the population `query seq-refs` reads
- Git: `OtherBranches`, `OtherWorktrees`, `AddedSince`
- parser: `RenderFile` for the plan, `EditFiles` for the write, `SplitSeqRef`
- CLI: `update renumber`

## Sequences
- seq-renumber.md
