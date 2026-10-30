# Phase Subcommands

Phase-specific validation commands for post-phase checks in the mini-spec workflow.

## Purpose

After completing each workflow phase, run the corresponding phase command to validate that phase's outputs before proceeding. This catches issues early rather than at final validation.

## Commands

### minispec phase spec

Run after Spec Phase. Validates:
- At least one spec file exists in `specs/`
- Spec files have content (non-empty)

### minispec phase requirements

Run after Requirements Phase. Validates:
- requirements.md exists and is parseable
- All requirements have Rn format with unique numbering (no duplicates, no gaps; file order doesn't matter)
- Each Source field references an existing spec file (R41)
- Reports requirements found and their sources

### minispec phase design

Run after Design Phase. Validates:
- design.md exists with Artifacts section
- All design files (crc-*, seq-*, etc.) are listed in Artifacts
- CRC cards have Requirements field with valid Rn references
- All referenced Rn IDs exist in requirements.md
- Reports coverage (covered vs uncovered requirements)

### minispec phase implementation

Run after Implementation Phase. Validates:
- Code files listed in Artifacts exist
- Code files have traceability comments with a `CRC:` field, read through the harvest
- Traceability refs point to existing design files
- Reports artifact checkbox states

### minispec phase gaps

Run after Gaps Phase. Validates:
- Gaps section exists in design.md
- Gap IDs follow S/R/D/C/I/O/A + number format
- No duplicate gap IDs
- Reports open, resolved, and approved gaps separately

## Cost: a phase does only the work its own checks need

A phase runs the same validation `validate` does, so every finding is computed by one code path
and a phase can never disagree with `validate` about a fact. But it **skips the expensive stages
none of its checks consume**: the harvest of traceability comments from code runs only for
`phase implementation`, and the alarm census, which no phase reports, runs only under `validate`.
The cheap stages, which read the markdown documents, always run.

Measured on ark's corpus 2026-10-30: every phase cost what `validate` cost (about 43s), because
each ran the whole validation and kept its own categories; `phase requirements` spent 30% of its
time harvesting code and 24% in the census, for five checks that read neither.

`--timing` shows it: a stage a phase skips reports `skipped` (see [validate.md](validate.md)).

A skipped stage must never make a category read empty. For each phase, its report with the
stages skipped is identical to its report with everything run.

## Output

Each phase command shows findings relevant to that phase, with a focused subset of issues. Exit code 0 if no issues for that phase, 1 otherwise.

Example for `minispec phase requirements`:
```
requirements.md:
  found: R1, R2, R3, R4, R5
  sources: specs/overview.md (R1-R3), specs/auth.md (R4-R5)
  inferred: R2

phase: requirements OK
```

Example with issues:
```
requirements.md:
  found: R1, R2, R4
  sources: specs/overview.md (R1-R2, R4)

issues:
  - gap in numbering: R3 missing (have R1, R2, R4)
  - specs/missing.md: referenced as Source but file missing

phase: requirements FAILED
```
