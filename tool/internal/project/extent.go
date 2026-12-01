// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.5.1, seq-alarm-freshness.md#1.5.2, seq-alarm-freshness.md#1.5.3 | R303, R304, R305, R306, R576
package project

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/zot/minispec/internal/minispecsdom"
	"github.com/zot/simple-dom/sdom"
	"github.com/zot/simple-dom/sdom/schema"
)

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.12 | R670
// declPass is the declaration reader for one language: its name, which a message gives as what
// was tried; the parse; simple-dom's declaration pass over it; and where a body lies when it is
// not a group opened after the name — an indent frame (Python), or the group the name sits
// inside (Lua's `local function g`, whose `function` opens before the name). A page's pass reads
// only the code embedded in it: scripts gives that code, one source per block (R673).
type declPass struct {
	lang       string
	parse      func(src string) (*sdom.Doc, *sdom.BracketContext)
	schema     func(*sdom.Doc, *sdom.BracketContext) error
	frames     bool
	nameInBody bool
	scripts    func(src string) []string
}

// bracketParse parses with a bracket table alone.
func bracketParse(l *sdom.BracketLang) func(string) (*sdom.Doc, *sdom.BracketContext) {
	return func(src string) (*sdom.Doc, *sdom.BracketContext) {
		bp := sdom.NewBracketParser(l)
		return sdom.Parse(src, 0, bp), bp.Context()
	}
}

// indentParse parses Python: line starts become scope, and the brackets inside them a context.
func indentParse(src string) (*sdom.Doc, *sdom.BracketContext) {
	ip := sdom.NewIndentParser(&sdom.LangPython)
	return sdom.Parse(src, 0, ip), ip.Brackets().Context()
}

// R670 — the pass is chosen by extension, and each one is simple-dom's.
var (
	goPass = declPass{lang: "Go", parse: bracketParse(&sdom.LangGo), schema: schema.Go}
	tsPass = declPass{lang: "TypeScript", parse: bracketParse(&sdom.LangTypeScript), schema: schema.TypeScript}
	shPass = declPass{lang: "Shell", parse: bracketParse(&sdom.LangShell), schema: schema.Shell}
	// R673 — a page is read through its inline scripts, each with the TypeScript pass.
	htmlPass = declPass{lang: "HTML inline-script", parse: tsPass.parse, schema: tsPass.schema, scripts: scriptBodies}

	declPasses = map[string]declPass{
		".go":   goPass,
		".lua":  {lang: "Lua", parse: bracketParse(&sdom.LangLua), schema: schema.Lua, nameInBody: true},
		".py":   {lang: "Python", parse: indentParse, schema: schema.Python, frames: true},
		".sh":   shPass,
		".bash": shPass,
		".ts":   tsPass,
		".mts":  tsPass,
		".cts":  tsPass,
		".js":   tsPass,
		".mjs":  tsPass,
		".cjs":  tsPass,
		".html": htmlPass,
	}
)

// CRC: crc-Git.md | R673
// scriptBodies is a page once per inline `<script>` block, with every byte outside that block's
// body blanked and newlines kept, so each parses where it stands and its lines are the page's.
// The page is read with the traceability reader's HTML table, so a `<script` inside a comment or
// a stylesheet is not a block.
func scriptBodies(src string) []string {
	bp := sdom.NewBracketParser(&minispecsdom.LangHTML)
	d := sdom.Parse(src, 0, bp)
	ctx := bp.Context()
	var bodies []string
	for _, n := range d.Nodes() {
		op, ok := n.(*sdom.Opener)
		if !ok || renderText(op) != "<script" {
			continue
		}
		cl := ctx.Closer(op)
		if cl == nil {
			continue
		}
		tag := op.Location().Offset() + len("<script")
		end := cl.Location().Offset()
		gt := strings.IndexByte(src[tag:end], '>')
		if gt < 0 {
			continue
		}
		bodies = append(bodies, blankOutside(src, tag+gt+1, end))
	}
	return bodies
}

// blankOutside is src with every byte outside [from, to) a space, except a newline.
func blankOutside(src string, from, to int) string {
	b := []byte(src)
	for i, c := range b {
		if (i < from || i >= to) && c != '\n' {
			b[i] = ' '
		}
	}
	return string(b)
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.12 | R671
// declPassFor is the pass a site's file is read with, or an UnreadableSiteError naming the
// extension no pass reads — asked before the file is, since the answer depends on its name alone.
func declPassFor(file string) (declPass, error) {
	ext := filepath.Ext(file)
	if p, ok := declPasses[ext]; ok {
		return p, nil
	}
	return declPass{}, &UnreadableSiteError{Ext: ext}
}

// unresolved is the error for a site the pass read and found no declaration for, naming the
// pass and the file (R672).
func (p declPass) unresolved(file, symbol string) error {
	return &UnresolvedSiteError{Reason: fmt.Sprintf("the %s declaration pass finds no %s in %s", p.lang, symbol, file)}
}

// siteExtent resolves an `**Inject:**` symbol to its 1-based line range with the file's
// declaration pass, and says how many declarations answered to the name.
//
// **This is the uncached form, for the working-tree copy**: the tool writes files during a run,
// so an index of that copy would go stale. HEAD's copy goes through `Git.headIndex` instead,
// parsed once however many sites name it (R576).
//
// **The reader computes the range; git is only asked when those lines changed.** Handing
// git a pattern asks it to *find* the symbol as well as bound it, and git bounds a
// declaration at the line before the next one — so its range carried the successor's doc
// comment and the trailing blank line, and the first bounded match could be a use or a
// comment rather than the declaration (gaps O10, O11, measured 2026-09-04).
//
// **The declaring line plus the groups that follow it.** A declaration is not a node in
// the dependency's DOM: the keyword and the name are narrow typed siblings with the
// receiver and parameter groups between them. So the extent starts at the keyword's line
// and runs through the line on which every bracket group opened inside it has closed —
// the group rule, under which `func f() {` is one start though its parens close mid-line.
//
// **No comment is in the range, and that is measured rather than reasoned.** The first
// repair drafted on old-sdom attached the declaration's own doc comment; run against the
// live corpus it turned three verified alarms stale, every one a traceability line
// rewritten inside the doc block. A comment is not the code an injection proves.
//
// `Type.Method` is matched on the receiver group's type, so three `Parse` methods on
// three types are three symbols; a bare name that two declarations answer to is counted,
// not guessed at, because the anchor would have been watching an arbitrary one of them.
func siteExtent(p declPass, src, symbol string) (start, end, count int) {
	return indexDecls(p, src).lookup(symbol)
}

// decl is one declaration: the type its receiver group names ("" for none) and its 1-based
// line range. Its name is the key it is filed under in a declIndex.
type decl struct {
	recv       string
	start, end int
}

// declIndex is every declaration in one source, by name.
type declIndex map[string][]decl

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.5.1 | R303, R305, R306, R576, R670, R673
// indexDecls parses src once with p and records every declaration, so any number of sites in
// the file are lookups rather than parses. A page is indexed block by block, in page order, so a
// name declared in two blocks answers twice and an unclosed brace stays in its own block.
func indexDecls(p declPass, src string) declIndex {
	if p.scripts == nil {
		return indexSource(p, src)
	}
	ix := declIndex{}
	for _, body := range p.scripts(src) {
		for name, dcs := range indexSource(p, body) {
			ix[name] = append(ix[name], dcs...)
		}
	}
	return ix
}

// indexSource is one source's declarations. A source the parse or the declaration pass refuses
// indexes nothing, and every lookup in it answers zero.
func indexSource(p declPass, src string) declIndex {
	d, ctx := p.parse(src)
	if err := p.schema(d, ctx); err != nil {
		return nil
	}
	ix := declIndex{}
	for i, n := range d.Nodes() {
		kw, ok := n.(*sdom.DeclarationType)
		if !ok {
			continue
		}
		names, err := ctx.DeclarationNames(kw)
		if err != nil {
			return nil
		}
		// R304 — only a func has a receiver group. Asking of a grouped const or var would
		// re-render the whole group once per member, and name its last word as a receiver.
		keyword, _ := kw.Render()
		for _, name := range names {
			text, _ := name.Render()
			recv := ""
			if keyword == "func" {
				recv = receiverType(d, ctx, i, name)
			}
			// R305 — a grouped declaration's member starts at its own line; a plain one
			// at its keyword's.
			from := kw.Location().Offset()
			if len(names) > 1 {
				from = name.Location().Offset()
			}
			end := groupEnd(d, ctx, d.IndexOf(name), d.Line(name.Location().Offset()))
			switch {
			case p.frames:
				end = frameEnd(d, ctx, i, end)
			case p.nameInBody:
				end = enclosingEnd(d, ctx, i, name, end)
			}
			ix[text] = append(ix[text], decl{recv: recv, start: d.Line(from), end: end})
		}
	}
	return ix
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#1.5.2 | R304, R307
// lookup is a site's line range and how many declarations answered to its name: the first
// match's range, and a count that is the caller's to refuse when it is not one.
func (ix declIndex) lookup(symbol string) (start, end, count int) {
	// R670 — a name recorded whole, as Lua's `M.f`, is that name before it is a `Type.Method`.
	if dcs := ix[symbol]; len(dcs) > 0 {
		return dcs[0].start, dcs[0].end, len(dcs)
	}
	typ, method, isMethod := strings.Cut(symbol, ".")
	want := symbol
	if isMethod {
		want = method
	}
	for _, dc := range ix[want] {
		// R304 — the receiver group sits between the keyword and the name; its type
		// is the last word of its text, star stripped.
		if isMethod && dc.recv != typ {
			continue
		}
		count++
		if count == 1 {
			start, end = dc.start, dc.end
		}
	}
	return start, end, count
}

// Declaration is one declaration as an `**Inject:**` site names it: `Type.Method` for a method,
// its 1-based line range, and how many declarations a site naming it would find.
type Declaration struct {
	Name  string `json:"name"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	Count int    `json:"count"`
}

// CRC: crc-Git.md | Seq: seq-alarm-freshness.md#6.4 | R674
// declarations is the index in line order under the names a site writes. Each is counted by the
// lookup a site naming it gets, so a count above one is the census's refusal, not a guess at it.
func (ix declIndex) declarations() []Declaration {
	var ds []Declaration
	for name, dcs := range ix {
		for _, dc := range dcs {
			site := name
			if dc.recv != "" {
				site = dc.recv + "." + name
			}
			_, _, n := ix.lookup(site)
			ds = append(ds, Declaration{Name: site, Start: dc.start, End: dc.end, Count: n})
		}
	}
	sort.Slice(ds, func(i, j int) bool {
		if ds[i].Start != ds[j].Start {
			return ds[i].Start < ds[j].Start
		}
		return ds[i].Name < ds[j].Name
	})
	return ds
}

// R304
// receiverType is the type named by the receiver group between the keyword at kw and the
// name, or "" when there is none: `(d *Doc)` and `(Doc)` both answer `Doc`, and a type
// parameter list is dropped.
func receiverType(d *sdom.Doc, ctx *sdom.BracketContext, kw int, name sdom.Node) string {
	nodes := d.Nodes()
	nameAt := d.IndexOf(name)
	for i := kw + 1; i < nameAt; i++ {
		op, ok := nodes[i].(*sdom.Opener)
		if !ok {
			continue
		}
		if text, _ := op.Render(); text != "(" {
			continue
		}
		inner := ctx.InnerText(op)
		if at := strings.IndexByte(inner, '['); at >= 0 {
			inner = inner[:at]
		}
		fields := strings.Fields(inner)
		if len(fields) == 0 {
			return ""
		}
		return strings.TrimPrefix(fields[len(fields)-1], "*")
	}
	return ""
}

// Seq: seq-alarm-freshness.md#1.5.2 | R305
// groupEnd walks forward from the name and returns the last line any bracket group
// opened within the extent closes on. A node that begins past the extent ends the walk,
// which is what keeps the successor's doc comment out.
func groupEnd(d *sdom.Doc, ctx *sdom.BracketContext, from, end int) int {
	nodes := d.Nodes()
	for i := from + 1; i < len(nodes); i++ {
		n := nodes[i]
		if d.Line(n.Location().Offset()) > end {
			break
		}
		op, ok := n.(*sdom.Opener)
		if !ok {
			continue
		}
		if cl := ctx.Closer(op); cl != nil {
			end = max(end, d.Line(cl.Location().Offset()))
		}
	}
	return end
}

// CRC: crc-Git.md | R670
// enclosingEnd extends a declaration whose body opens between its keyword and its name — Lua's
// `local function g` — through that body: the group enclosing the name, when it was opened at or
// after the keyword. A group opened before the keyword is the declaration's surroundings.
func enclosingEnd(d *sdom.Doc, ctx *sdom.BracketContext, kw int, name sdom.Node, end int) int {
	op := ctx.Enclosing(name)
	if op == nil || d.IndexOf(op) < kw {
		return end
	}
	if cl := ctx.Closer(op); cl != nil {
		end = max(end, d.Line(cl.Location().Offset()))
	}
	return end
}

// CRC: crc-Git.md | R670
// frameEnd extends a declaration in an indent language through its body, which is a frame and not
// a bracket group: the walk runs to the first line starting at or left of the declaration's own
// indentation and ends on the last line with code on it, so a trailing comment or blank line is
// not in the range (R306). Bracket depth is never a concern here — an indent is only read at
// depth 0, so a line inside parentheses or a string is not a line start.
func frameEnd(d *sdom.Doc, ctx *sdom.BracketContext, kw, end int) int {
	nodes := d.Nodes()
	own := 0
	for i := kw - 1; i >= 0; i-- {
		if _, ok := nodes[i].(*sdom.Indent); ok {
			own = indentWidth(renderText(nodes[i]))
			break
		}
	}
	for i := kw + 1; i < len(nodes); i++ {
		n := nodes[i]
		if _, ok := n.(*sdom.Indent); ok {
			if indentWidth(renderText(n)) <= own {
				break
			}
			continue
		}
		if op, ok := n.(*sdom.Opener); ok {
			if g := ctx.Language().GroupFor(renderText(op)); g != nil && g.Kind == "comment" {
				if cl := ctx.Closer(op); cl != nil {
					i = d.IndexOf(cl)
				}
				continue
			}
		}
		if code := strings.TrimRight(renderText(n), pythonSpace); code != "" {
			end = max(end, d.Line(n.Location().Offset()+len(code)-1))
		}
	}
	return end
}

// indentWidth is a line start's column, a tab taking the next multiple of eight as Python's does.
func indentWidth(ws string) int {
	col := 0
	for _, r := range ws {
		if r == '\t' {
			col += 8 - col%8
		} else {
			col++
		}
	}
	return col
}

// pythonSpace is the whitespace frameEnd trims from a node to find its last character of code.
const pythonSpace = " \t\n\r\f"

// renderText is a node's text, a render error giving whatever text came with it.
func renderText(n sdom.Node) string {
	s, _ := n.Render()
	return s
}
