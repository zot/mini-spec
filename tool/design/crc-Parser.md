# Parser
**Requirements:** R5, R6, R8, R51-53, R61, R66, R71, R73-75, R77, R90, R91, R94, R96, R178, R310, R312, R316, R326, R532, R536, R607, R613, R617, R618, R647, R648, R653

Parses mini-spec design file formats into structured data.

## Knows
- Requirement: {ID, Text, Sources []string, Inferred bool, Retired bool, Line int}
- SourceLineIssue: {LineNum int, Line string}
- CRCCard: {Name, Requirements []string, Sequences []string, Path string}
- Artifact: {DesignFile, Checked bool, Line int, CodeFiles []CodeFile} — the entry's own mark and line (R648)
- DesignDoc: {Artifacts, Documentation []Artifact, Gaps []Gap, Unread []minispecsdom.Unread} — one reading of design.md (R647)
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
- ReadDesign(path): reads and parses design.md once through `minispecsdom.ParseDesign`: the
  Artifacts and Documentation entries, the gaps, every view's unread lines (R647, R648)
- ParseArtifacts(path), ParseGaps(path), ParseGapsReport(path): readings of `ReadDesign`; the gap
  types are S/R/D/C/I/O/A/T, Tn and An without a checkbox (R647)
- ParseUIDoc(path): reads a UI file and parses it through `minispecsdom.ParseUI` (R653)
- ParseSeqDoc(path): a file-path wrapper over `minispecsdom.ParseSeq` -> SeqDoc: each step ID's first line, the duplicates, the first-segment numbers, the malformed IDs, and the reader's own gaps (R96, R617, R618)

## Collaborators
- os: file reading
- regexp: pattern matching
- bufio: line-by-line scanning

## Sequences
- seq-parse.md
