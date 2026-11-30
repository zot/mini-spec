# Sequence: renumbering a sequence diagram and every reference to it
**Requirements:** R630, R631, R632, R633, R634, R635, R636, R637, R638, R639, R640

```
CLI              Renumber                 Seq (minispecsdom)        Query / Git
 │ update renumber  │                           │                        │
 │─────────────────>│                           │                        │
```

1. `runRenumber(args)`: the sequence file, then a map or `--open <step>`, and `--dry-run`
   1.1. Resolve the repository root; find the file in the design directory, else as a path
2. `Renumber(root, designDir, file, mapText, open, dryRun)`
   2.1. Read the file and `ParseSeq` it
   2.2. The roots: `ParseStepMap(mapText)`, or `OpenMap(open)` — that step and its later
        siblings under its parent, up one by number or by letter
   2.3. `Moves(roots)`: refuse a source nothing is within, a source within another, a target the
        grammar refuses or of another depth, and two distinct steps on one ID; list every step
        moved, old and new, in ID order
   2.4. `SeqCitations(root)`: every citation in the population `query seq-refs` reads, each with
        its file, line, byte offset and text
        2.4.1. Code: each tracked file a language table reads, the citations in its comments'
               interiors, each offset from where the interior starts
        2.4.2. Markdown: each owned document whole, fenced or not
   2.5. Classify each citation of the file (matched by base name) with a fragment within a
        moving root
        2.5.1. In the done file or a carve `done/` folder → kept as history
        2.5.2. A fragment the file has no step for → not found, left
        2.5.3. Otherwise → rewritten to `MapStepID(fragment, roots)`
   2.6. The branch check: `AddedSince` for every other local branch and every other worktree,
        each against its merge base with the current branch; a citation there of a moving step
        is a refusal naming it — reported, not refused, under `--dry-run`
   2.7. The edits, one per file, the sequence file first
        2.7.1. The sequence file: its citations spliced, then `ParseSeq` of that and
               `Renumber(roots)`, which splices each moved ID, trades the padding, and reads
               itself back; its width changes kept for the report
        2.7.2. Every other file: refuse when its bytes are not those planned, splice its
               citations from the end backward, and read the citations back
   2.8. Under `--dry-run`, stop: the plan is the report
   2.9. `parser.EditFiles(edits...)`: every render and read-back first, then every write
3. The report: steps moved, references rewritten, kept and not found, the width lists, lines
   over 150 characters, what was read and could not be, and the branch citations
