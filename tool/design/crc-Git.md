# Git
**Requirements:** R151, R164-168, R180, R182, R184, R236-238, R303-309, R315, R335, R483, R488, R492, R530, R576, R582, R583, R594-598, R600, R601, R628, R629, R638, R670-674

Answers questions about the version-controlled working tree by invoking the `git`
command line. Every question it answers is a **computed property** — there is
nothing here to store and therefore nothing to go stale.

Deliberately the only place in the tool that knows a version-control system exists.
Isolating it is what makes `Track`'s consistency check testable without a real
repository: a fake `Git` states the world the check is being run against.

## Knows
- workDir: the repository root every query is asked relative to
- available: whether a usable `git` and a work tree were found — resolved once, since
  a tree either is git-managed or is not for the whole of one invocation

## Does
- TrackedFiles(): every file the index holds that the disk still has as a file — a symlink to a directory or a submodule is not one — fixtures under `testdata/` left out (R628)
- OtherBranches() / OtherWorktrees(): every local branch but the one checked out, and every worktree but this one, for what a reference query names as out of its reach (R629)
- AddedSince(): for every other local branch the lines it added since its merge base with HEAD, and for every other worktree the lines its files added since that merge base, untracked files whole; each line with its branch or worktree, file and number (R638)
- IsRepo(): report whether workDir is inside a git working tree. False is a legitimate
  answer, not an error — a project with no version control is a supported shape
- Ignored(paths): report, per path, whether git would ignore it. Takes a list because
  the whole question costs one invocation, and `Track` always asks about several paths
  at once. **Returns an error where no ignore state can be determined** — a tree
  managed by another version-control system reaches this, and is told so
- Tracked(path): report whether a path is known to the index — the question behind the
  `.minispec/config.toml` preference
- LastChanged(file, symbol): report when a named **function** last changed. Asked of
  the function rather than the file because a file-level answer marks every alarm in a
  busy file stale and so discriminates nothing. Six outcomes stay apart — no work tree,
  no history for the path, a file no declaration pass reads, a tracked file whose symbol the
  parse cannot find, a symbol declared more than once, and a function that exists and has
  never changed. Only the last is a clean result (R180, R182, R184, R307, R671)
- NamedItems(): every queue ID a message on HEAD's history names on a **naming line** — a
  line of its own, `Items #N, #M.` or `Also lands #N.`, the lines `pending commit-message`
  writes. A `#N` anywhere else is a mention: a planning commit writes the number of an item
  not yet worked, and reading it as a landing hides that item and every one finished before
  it (R530)
- SiteResolves(file, symbol): whether a site names exactly one declaration in HEAD's copy of
  the file, with LastChanged's failures kept apart and none of its history walk — what the
  census asks of a prescription (R309)
- declPassFor(file): the declaration pass a site's file is read with, chosen by extension —
  `.go` Go, `.lua` Lua, `.py` Python (an indent parse), `.sh`/`.bash` Shell, `.ts`/`.mts`/`.cts`/
  `.js`/`.mjs`/`.cjs` TypeScript, `.html` that pass over each inline script — each simple-dom's
  parser and schema pass with the language's name; none for any other extension, which every site-resolving path reports as
  `UnreadableSiteError` naming it before reading the file (R670, R671)
- indexDecls(pass, src): every declaration in a source from one parse and that pass — name,
  receiver type (Go's `func` only), and the declaring line through the line its groups close on,
  no comment (R303, R305, R306, R576, R670). Where the body is not a group opened after the name,
  the pass says where it is: Python's is its indent frame, ending on the last line with code
  before a line no deeper than the declaration (`frameEnd`); Lua's `local function g` opens it
  before the name, so the group enclosing the name is the body (`enclosingEnd`) (R670). A page is
  indexed block by block and merged in page order, so a name in two blocks answers twice (R673)
- scriptBodies(src): a page once per inline `<script>` block, every byte outside that block's body
  a space and newlines kept, so the TypeScript pass reads each block where it stands and its lines
  and fingerprint are the page's; the blocks are found with `minispecsdom.LangHTML`, so a `<script`
  in a comment is none, and an unclosed brace stays in its own block (R673)
- lookup(symbol): a site's 1-based line range and how many declarations answered to the
  name; a name recorded whole — Lua's `M.f` — matches first, then `Type.Method` filters on the
  receiver type, and a bare name takes every declaration of it (R304, R307, R670)
- declarations(): the index in line order under the names a site writes — `Type.Method` for a
  method — each counted by `lookup` of that name, so a count is the one a site naming it gets (R674)
- DiskDeclarations(file): the working-tree copy's declarations and the name of the pass that read
  them, the file resolved as a site's is; a file no pass reads is `UnreadableSiteError`, one that
  cannot be read its read error (R674)
- siteExtent(pass, src, symbol): `indexDecls(pass, src).lookup(symbol)` — the uncached form, for
  the working-tree copy, which the tool may write during a run (R576)
- UnresolvedSiteError: a site no declaration answers, naming the language's pass and the file;
  it is `ErrUnresolvedSite`, as is a failed `git log -L`, whose error names that command rather
  than the declaration pass. Neither says *git cannot resolve* of a query git was never asked (R672)
- headFile(file): the file as committed at HEAD, `git show HEAD:./file`, cached per file
  for one invocation; ranges come from these bytes and never the working tree's, because
  `-L <start>,<end>` resolves against HEAD (R308)
- HeadHash(sites) / DiskHash(sites): fingerprint the sites' extents — HEAD's copy through the
  index for the census, the working tree uncached for a pull — each site hashed alone and the
  root over them in file-then-declaration order (`fingerprint`, `Site`) (R582, R583)
- PrefetchLastChanged(sites): resolve every site's range on the calling goroutine, run the `git log -L` walks on a pool as wide as the machine (`logRange`, which touches no Git state), and cache them for LastChanged; Tracked answers once per file (R594)
- censusCache / SaveCensusCache(): the census's history walks kept across runs in
  `.minispec/backup/census-cache.md` under the git top level, one line per site keyed by the
  repository-relative site and a hash of its extent in HEAD's copy; a hit answers LastChanged and
  is skipped by the prefetch, a successful walk replaces the line, errors are never kept; loaded
  once per invocation, written once after assessing, atomically and only when dirty; no
  `.minispec/` at the top level means no cache (R595, R596)
- LastChangeCommits(sites): each site's newest commit over its extent in HEAD — hash and day —
  walked on the prefetch's pool and never from the census cache, which keeps only days (R597)
- IsAncestor(a, b): whether commit a is b or an ancestor of it, `git merge-base --is-ancestor`,
  each pair asked once per invocation (R597)
- RecordingCommits(doc): one `git blame --porcelain` of a test design's working-tree copy — each
  line's commit, empty for a line not yet committed (R598)
- FingerprintHistory(records): the batched walk — one `git log --name-only` over the union of the
  records' files, one `git cat-file --batch` process (`revReader`) for every `<commit>:./<file>`
  copy, each blob's declarations indexed once; per record, the sites hashed at each commit that
  touched its files, newest first, to the newest match; the newer commits whose hash changed, and
  whether HEAD or the working tree matches (R600, R601)
- headIndex(file): HEAD's copy indexed once per file per invocation, so every site in the file
  is a lookup; only HEAD, which nothing writes, so the index cannot go stale (R576)
- ChangesSinceSnapshot(): what has moved since the anchor — a tree of the working tree now,
  built the anchor's way, diffed against the anchor's tree into M, A and D; reads and builds
  objects, alters nothing; `ErrNoSnapshot` with no anchor (R335)
- Snapshot(): the **worktree anchor** — a tree written from a scratch index (`GIT_INDEX_FILE`),
  committed with HEAD as first parent when there is one, and pointed at by `refs/minispec/snapshot`
  in one `update-ref`. Untracked contents in, ignored paths out, the real index and working tree
  untouched — three properties that are structural rather than rules to keep. Reference, never
  undo. `ErrNoGit` outside a repository, which the slot treats as "skip", not "fail" (R236,
  R237, R238)

**Unavailability is an error, not a boolean.** A "cannot determine" flag beside a map
of falses invites a caller to read the map first and the flag never; an error cannot be
mistaken for "none of these are ignored". This is the project's standing rule — report
absence as error, never as silence — applied at the one seam where the tool asks a
question it may be unable to ask.

**What it deliberately cannot do.** No staging, no commits, no resets, no branch
state. The tool reads git and never drives it. Editing `.gitignore` is not excluded
by that rule and does not live here anyway — it is an ordinary file edit, owned by
`Init`.

**Why the CLI rather than a library.** Supporting a second version-control system, or
linking one in, means knowing how to *operate* it — a large surface for checks this
small. Shelling out gets tracked and ignored status for free and stays correct as git
changes. The cost is stated rather than hidden: a non-git project gets no ignore
checking and is told so.

## Collaborators
- os/exec: to invoke `git`
- simple-dom `sdom` and `sdom/schema`: the parses and declaration passes the extent is computed over
- minispecsdom `LangHTML`: the page table that finds a page's inline scripts (R673)
- Track: the caller that turns these facts into a verdict
- Init: asks whether git is present before writing ignore lines

## Sequences
- seq-bootstrap.md
