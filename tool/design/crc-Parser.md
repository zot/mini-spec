# Parser
**Requirements:** R5-8, R51-53, R61, R66, R71, R73-75, R77, R90, R91, R94-96, R178, R310, R312, R316, R326, R532, R536, R607, R613

Parses mini-spec design file formats into structured data.

## Knows
- Requirement: {ID, Text, Sources []string, Inferred bool, Retired bool, Line int}
- SourceLineIssue: {LineNum int, Line string}
- CRCCard: {Name, Requirements []string, Sequences []string, Path string}
- Artifact: {DesignFile, CodeFiles []CodeFile}
- CodeFile: {Path, Checked bool, Line int}
- Gap: {ID, Type, Description, Resolved bool, HasCheckbox bool, Line int}
- SeqRef: {File string, Fragment string} — Fragment is "" for file-only refs
- SeqDoc: `{Path string, Items map[string]int (id -> line), Ks []int, Trees map[int]*SeqNode}`
- SeqNode: `{ID string, Children []*SeqNode}`

## Does
- ParseTestDoc(path), ParseTestDocReport(path): the fire alarms a test design records, read
  through the dependency's `TestDoc` reader, with its unread list beside them; `Alarm` carries
  the entry's number, code files and line, `Key()` its `<doc>#<n>` name (R178, R310, R316)
- ParseRequirements(path): parse requirements.md -> []Requirement
  - Accepts strikethrough retired form `- **~~Rn:~~** (Retired Tk — see Rxxx) <text>`; sets Retired flag
  - Splits comma-separated paths on `**Source:**` line into Sources []string
- ScanSourceLineIssues(path): re-scan requirements.md for lines that look like Source markers but don't match the canonical `**Source:** ...` pattern -> []SourceLineIssue
- ParseCRCCard(path): a file-path wrapper over the sdom CRC card (crc-CRCSdom.md) -> CRCCard:
  the name, each field ref as an `Rn` followed by the field's non-refs, the field's line, the
  Sequences files; every reader of cards goes through it (R532, R613)
- RequirementsField(field): delegates to `minispecsdom.RequirementsField`, the reading's one home,
  shared with Update's rewrite: `R5, TBD, R10-12` is R5, R10–R12 and the token `TBD` (R532, R536)
- ParseArtifacts(path): parse design.md Artifacts section -> []Artifact
  - Supports inline format: `- [x] design.md → code.ts, code2.ts`
  - Skips subsection headers (`### CRC Cards`, etc.)
  - Parses comma-separated code files after `→`
  - Strips backticks from code file paths
- ParseGaps(path): parse design.md Gaps section -> []Gap (types: S/R/D/C/I/O/A/T)
  - Tn entries always have no checkbox; HasCheckbox=false
  - An entries: prefer no checkbox; legacy `- [ ] An` form still accepted with HasCheckbox=true
- ParseSeqDoc(path): scan a sequence-diagram file for dotted-number items (allowing lane characters `│ ├ └ ─ |` before the number); group IDs by first segment K; build per-K trees -> SeqDoc. The old grammar, with no insertion letters: R95 is retired for R617 and R618, which `SeqSdom` implements, and this reader moves onto it in `carves/seq-diagrams.md` Item 2

## Collaborators
- os: file reading
- regexp: pattern matching
- bufio: line-by-line scanning

## Sequences
- seq-parse.md
