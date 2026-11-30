// CRC: crc-Parser.md
package parser

// Requirement represents a single requirement from requirements.md
type Requirement struct {
	ID       string // e.g., "R1"
	Text     string
	Sources  []string // spec file paths (R90: comma-separated list supported)
	Inferred bool
	Retired  bool // R77: marked with strikethrough/Retired prefix
	// RetiredBy is the Tn a retired requirement's marker names, empty when live. R549
	RetiredBy string
	Line      int
}

// SourceLineIssue is a near-miss Source-like line found in requirements.md
// that does not match the canonical `**Source:** ...` pattern. R91
type SourceLineIssue struct {
	LineNum int
	Line    string
}

// CRCCard represents a parsed CRC card
type CRCCard struct {
	Name         string
	Requirements []string // e.g., ["R1", "R3", "R7"]
	Sequences    []string // e.g., ["seq-login.md", "seq-auth.md"]
	Path         string
	ReqLine      int // line number of Requirements field
}

// Artifact represents a design file with its associated code files
type Artifact struct {
	DesignFile string
	Checked    bool // the entry's own mark, with or without code files (R648)
	Line       int
	CodeFiles  []CodeFile
}

// CodeFile represents a code file listed in Artifacts
type CodeFile struct {
	Path    string
	Checked bool
	Line    int
}

// Gap represents an item in the Gaps section
type Gap struct {
	ID          string // e.g., "D1", "R2", "S1", "T3"
	Type        string // S, R, D, C, I, O, A, T
	Description string
	Resolved    bool // checkbox state when HasCheckbox=true; ignored otherwise
	HasCheckbox bool // R74, R75: A/T entries should not have checkboxes
	Line        int
}
