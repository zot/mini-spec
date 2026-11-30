# Test Design: UISdom
**Source:** crc-UISdom.md

## Test: every real UI file round-trips and reports nothing
**Purpose:** R653, R655
**Input:** every `ui-*.md` and `manifest-ui*.md` under `~/work`, one and two levels down, when present (44 on 2026-11-30)
**Expected:** each renders byte for byte as read; none has a duplicate, a numbering gap, a malformed ID, an unheaded element or a dangling callout; the only steps read are HollowWorld `manifest-ui.md`'s three numbered component headings, `1` to `3`, and every numbered prose line is a single segment and so prose
**Refs:** crc-UISdom.md
**Code:** internal/minispecsdom/ui_test.go
**Alarm:** 1
**Fire alarm:** read single-segment prose lines as steps, as a sequence diagram does. Red: HollowWorld's restarting `1.` lists come back as steps, with duplicates in five files.
**Inject:** internal/minispecsdom/seq.go:Seq.readLine
@alarm-hash: 684ce577bc0b708e
**Pulled:** 2026-11-30 — rang, by hand after simplification at #139: with single-segment prose read as steps in UI mode, HollowWorld's restarting lists came back as duplicates in ui-adventure-view.md, ui-create-world-modal.md, ui-join-session-modal.md and more; restore byte-clean

## Test: layouts, elements, labels and callouts read as the format says
**Purpose:** R654, R655, R656
**Input:** a fixture after hollow-table's register: `### 1. The register`, a drawing holding a label `│ 1.2 total │` and callouts `← 1.2` and `← 1.9`, then `1.1`, `1.2`, `- 1.3`, `1.5` beneath it; an ordinary `1.` / `2.` list under a plain heading; `### 2. The Ledger` with `2.1`; and an element `3.1` under no numbered heading
**Expected:** steps `1`, `1.1`, `1.2`, `1.3`, `1.5`, `2`, `2.1`, `3.1`, the label and the ordinary list not among them; no duplicates; gap `1.4`; unheaded `3.1`; and `Renumber` of `1.5=1.4` reads back in UI mode
**Refs:** crc-UISdom.md
**Code:** internal/minispecsdom/ui_test.go
**Alarm:** 2
**Fire alarm:** let a fenced line be a step in UI mode. Red: the drawing's `│ 1.2 total │` is read as a second `1.2`, a duplicate.
**Inject:** internal/minispecsdom/seq.go:Seq.readLine
@alarm-hash: 684ce577bc0b708e
**Pulled:** 2026-11-30 — rang, by hand after simplification at #139: with a fenced line allowed as a step in UI mode, the drawing's 1.2 label read as a second 1.2, a duplicate; restore byte-clean

## Test: a callout naming no step is dangling
**Purpose:** R657
**Input:** the same fixture
**Expected:** callouts `1.2` and `1.9`, each with its line; dangling `1.9` alone
**Refs:** crc-UISdom.md
**Code:** internal/minispecsdom/ui_test.go
**Alarm:** 3
**Fire alarm:** resolve a callout by its layout number alone. Red: `1.9` resolves through layout `1` and is not reported, though the list has no `1.9`.
**Inject:** internal/minispecsdom/ui.go:UI.Dangling
@alarm-hash: d78d4a91b7bf3c80
**Pulled:** 2026-11-30 — rang, by hand after simplification at #139: with a callout resolved by its layout number alone, 1.9 resolved through layout 1 and nothing was dangling; restore byte-clean
