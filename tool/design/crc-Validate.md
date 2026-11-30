# Validate
**Requirements:** R3, R24-31, R40-43, R63-66, R68-70, R72, R76, R78, R84-86, R88, R90-93, R97, R100, R101, R179, R183, R184, R188, R327, R516, R557, R566, R573, R577, R578, R580, R620, R624, R625, R649, R650, R658, R662, R668

Runs structural validations and reports findings.

## Knows
- project: loaded Project instance
- findings: accumulated validation results
- issues: deduplicated list of problems, bucketed by category

## Does
- the bare top-level step report: every sequence file's `BareSteps()` with line and fix, through the run's one parse of the file (R668)
- the UI anchor check: every `UI:` item's file exists in `design/`, and its fragment is a step of the file's UI reader, read once per run through the same cache the UI numbering check uses (R662)
- validateUINumbering(): every `ui-*.md` and `manifest-ui*.md` read once through `parser.ParseUIDoc`; its gaps, duplicates, malformed IDs, unheaded elements and dangling callouts on one line per file (R658)
- Run(): execute all validations, return ValidationResult. With `Wants` set, the code harvest runs only when a wanted category is one it computes (`harvestCategories`) and the alarm census only when `VoidedAlarms` is wanted; the markdown stages always run (R577)
- Timing: a writer receiving one line per stage of Run, `skipped` for a stage not needed, then a total; nil writes nothing — `stageClock` (R580)
- Wants: the result categories the caller reports, by ValidationResult field name; nil wants all (R577)
- ValidateRequirements(): check format, unique numbering (no duplicates/gaps, order-independent)
- ValidateCRCCards(): check Requirements fields, valid Rn refs
- ValidateArtifacts(): check structure, file existence
- ValidateGaps(): check ID format (S/R/D/C/I/O/A/T), no duplicates, flag A/T entries that carry a checkbox
- approvedGapReqs(): extract Rn references (individual and ranges) from approved gap descriptions
- retiredReqs(): set of Rn IDs marked retired in requirements.md
- ValidateTraceability(): read the harvest over the Artifacts code files; a file with no
  comment carrying a CRC field is missing traceability, CRC/Seq refs must exist, inline Rn refs
  must exist in requirements.md; every file the harvest could not read joins the coverage
  note with its reason (R516)
- ValidateImplementationCoverage(): check every non-retired, non-approved requirement appears as inline Rn ref in at least one code file
- ValidateArtifactsCompleteness(): check all design files are listed in Artifacts
- ValidateSpecSources(): for each path in each Requirement's Sources list, classify as malformed (bad shape) or missing (clean but not on disk); also scan requirements.md for suspicious Source-like lines that don't match the canonical pattern
- SourceFixInstructions(): crank-handle block appended to validate output when Source diagnostics fire — the canonical format when values are malformed or suspicious, the three legitimate repairs (rename / merge / delete-and-retire) when a Source path is missing. Both sit under one `fix instructions:` header, and each half is emitted only when its own diagnostic fired
- ValidateCRCSequences(): check files in CRC Sequences sections exist
- ValidateSeqAnchors(): for each code file's Seq refs with a Fragment, read the referenced sequence file through `seqDoc` and verify the fragment resolves to a known step ID, lettered or not
- ValidateSeqNumbering(): for each numbered sequence file, check contiguity per parent, numbers and letters alike, a lettered run standing for its bare number (R620), and intra-file ID uniqueness; unnumbered files are skipped for those checks. Every sequence file, numbered or not, has its malformed IDs reported, a doubled letter naming its two ways out (R624)
- seqDoc(path): the run's one parse of a sequence file, shared by the anchor and numbering checks however many references cite it (R625)
- checkReaderAgreement(): reads design.md through the run's one reading (`Query.Design`), naming
  every view's unread lines (R649, R650); the second opinion over the gaps section, requirements.md and every
  test design — an independent line scan against the reader's entries, IDs for the first two
  and entry counts for the third, findings listed first, consecutive IDs collapsed to ranges;
  the readers' unread lines as a coverage note naming each `file:line` with the reader's
  reason, at most 20 then how many more, `--json` every one (R327, R573)
- checkDelimiters(): run [Delimiters](crc-Delimiters.md) over every markdown file under
  `specs/` and `design/`, recursively, parsed by a reader or not (R557). Each refusal is an
  issue, under its own `markdown delimiters:` heading ahead of every other issue, since a
  misread line is a likely explanation for them; the block report capped at 20 (R566)
- FormatText(): emit issues-only output with Rn ranges, deduplicated; on success a single `phase: validate OK` line

## Collaborators
- Project: to locate files
- Parser: to parse and extract data
- Query: to compute coverage for reporting
- Delimiters: the delimiter rule over each markdown file
- os: to check file existence

## Sequences
- seq-validate.md

## Notes
Output is issues-only and machine-greppable. AIs that need to inspect parsed state use the `query` subcommands.
