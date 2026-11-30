# Test Design: DesignSdom
**Source:** crc-DesignSdom.md

## Test: every real design.md round-trips and its entries read as written
**Purpose:** R641, R643, R644
**Input:** this repository's `tool/design/design.md`, and ark's when `~/work/ark/design` exists
**Expected:** each renders byte for byte as read; the Artifacts entries are exactly the lines an independent copy of the old inline regex matches, file, code files and line alike, and every entry's checkbox is its line's mark — the 10 arrowless entries here included, `seq-alarm-freshness.md` unchecked; neither manifest has an unread line
**Refs:** crc-DesignSdom.md
**Code:** internal/minispecsdom/design_test.go
**Alarm:** 1
**Fire alarm:** record the mark only when code files follow the arrow, as the line scanner did. Red: every arrowless entry reads unchecked, so `seq-init.md` disagrees with its `[x]`.
**Inject:** internal/minispecsdom/design.go:readEntry
@alarm-hash: 4091b6468d858530
**Pulled:** 2026-11-30 — rang, by hand after simplification at #136: with the mark recorded only when code files follow the arrow, seq-init.md read unchecked against its [x]; restore byte-clean

## Test: the manifest grammar reads entries, groups and unread lines
**Purpose:** R643, R645
**Input:** a fixture whose Artifacts section holds an entry with backticked code files, one with plain ones, one with no arrow, a `###` group, a fence holding `- [x] fake.md → x.go`, a legacy nested pair `- crc-Old.md` and `  - [x] old.go`, and a prose line; and a Documentation section with `- [x] docs/a.md`
**Expected:** three Artifacts entries with their code files trimmed of backticks and spaces, the last two in the group; no entry for the fenced line; unread: the nested pair and the prose line, each with its line; one Documentation entry with no code files
**Refs:** crc-DesignSdom.md
**Code:** internal/minispecsdom/design_test.go
**Alarm:** 2
**Fire alarm:** read lines inside a code group as entries too. Red: `fake.md` is an entry.
**Inject:** internal/minispecsdom/design.go:Manifest.scan
@alarm-hash: 2ea56140daa793e0
**Pulled:** 2026-11-30 — rang, by hand after simplification at #136: with lines inside a code group read as entries, fake.md became an entry and the fence lines were unread; restore byte-clean

## Test: the views agree in every order and subset
**Purpose:** R642, R645
**Input:** a fixture with Gaps, Artifacts and Documentation sections and one unread line in each manifest; each of the six orders of the three views, and each single view, on a fresh parse, then `Unread()`
**Expected:** the same render, the same entries and gaps, and the same `Unread()` every time, the unread lines of all three views in it whichever were asked for first
**Refs:** crc-DesignSdom.md
**Code:** internal/minispecsdom/design_test.go
**Alarm:** 3
**Fire alarm:** let `Unread()` gather only the views already asked for. Red: after `Gaps()` alone, the manifests' unread lines are missing — the order-dependence the sdom carve requires an alarm for.
**Inject:** internal/minispecsdom/design.go:Design.Unread
@alarm-hash: 7dd4867a481fbb39
**Pulled:** 2026-11-30 — rang, by hand after simplification at #136: with Unread gathering only the views already asked for, a single view's order lost the other two views' unread lines; restore byte-clean

## Test: a write through the Gaps view is one every view reads
**Purpose:** R642, R646
**Input:** a fixture whose Gaps section comes before its Artifacts section; `Artifacts()` asked for, then `Gaps().Add("O9", "x")`, then `Artifacts()` again; and `ParseGaps(src)` beside `ParseDesign(src).Gaps()`
**Expected:** after the write every entry's line is one later and the render holds the new gap; the two Gaps readings have the same items
**Refs:** crc-DesignSdom.md, crc-Gaps.md
**Code:** internal/minispecsdom/design_test.go
**Alarm:** 4
**Fire alarm:** return a manifest's cached scan whatever the generation. Red: the entries keep their old lines after the write.
**Inject:** internal/minispecsdom/design.go:Design.manifestView
@alarm-hash: e803ccf563c8d681
**Pulled:** 2026-11-30 — rang, by hand after simplification at #136: with a manifest's cached scan returned whatever the generation, crc-A.md stayed at line 9 after the gap write, want 10; restore byte-clean

## Test: setting a mark changes one byte and reads itself back
**Purpose:** R652
**Input:** a fixture with an Intent section holding a fenced `- [ ] crc-A.md → a.go`, an Artifacts section with `- [ ] crc-A.md → a.go` and `- [x] seq-a.md`, and a Documentation section with `- [ ] docs/a.md`; `SetMark("crc-A.md", true)`, `SetMark("seq-a.md", true)`, `SetMark("docs/a.md", true)`, `SetMark("nothing.md", true)`; and a second fixture listing `crc-B.md` twice
**Expected:** the first and third each change exactly one byte, the one between that entry's brackets, the fenced line untouched; the second reports no change and the render is the source; `nothing.md` is `ErrNoManifestEntry`; `crc-B.md` is `ErrAmbiguousManifestEntry`, and nothing changes
**Refs:** crc-DesignSdom.md
**Code:** internal/minispecsdom/design_test.go
**Alarm:** 5
**Fire alarm:** write the mark onto the manifests' first entry, whichever was asked for. Red: setting `docs/a.md` checks `crc-A.md` instead, and the read-back finds the wrong entry changed and panics with a `ReadBackError`. (A mark written one byte late never reaches the read-back: the base refuses to split its Checkbox node.)
**Inject:** internal/minispecsdom/design.go:Design.SetMark
@alarm-hash: cae67ed03084eea1
**Pulled:** 2026-11-30 — rang, by hand after simplification at #138: on the second injection: with the mark written onto the manifests' first entry, setting docs/a.md checked crc-A.md and the read-back panicked naming both; the first injection, a mark one byte late, failed earlier on the base's refusal to split a Checkbox node and never reached the read-back; restore byte-clean
