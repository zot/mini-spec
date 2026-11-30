# Sequence: Update Check

```
User -> CLI: minispec update check design.md crc-Store.md
CLI -> Project: Detect()
CLI -> Update: Check("design.md", "crc-Store.md")

Update -> Project: DesignMdPath(); the file argument must name it, or refuse naming the file
Update -> parser: EditFile(path, render)
parser -> DesignSdom: ParseDesign(src)
Update -> DesignSdom: SetMark("crc-Store.md", true)
DesignSdom -> DesignSdom: the entry in Artifacts() or Documentation(); none -> ErrNoManifestEntry (a gap ID: point at resolve-gap), two -> ErrAmbiguousManifestEntry
DesignSdom -> DesignSdom: already checked -> no change, nothing written
DesignSdom -> DesignSdom: replace the byte between the brackets; parse afresh; every entry as before but this one, now checked, or panic ReadBackError
parser -> parser: render; a ReadBackError is a refusal, an unchanged render is not written
parser -> os: temp file and rename
Update --> CLI: changed

CLI --> User: "Checked crc-Store.md in design.md"
```

# Sequence: Update Add-Ref

```
User -> CLI: minispec update add-ref crc-Store.md R5
CLI -> Update: AddRef(project, "crc-Store.md", "R5")

Update -> parser: EditFile(path, render)
parser -> CRCSdom: ParseCRC(src)
Update -> CRCSdom: AddRef(5)
CRCSdom -> CRCSdom: Requirements() -> "R7, R1, R6": refs {1, 6, 7}, leftover tokens
CRCSdom -> sdom: RequirementText({1, 5, 6, 7}) -> "R1, R5-7"
CRCSdom -> CRCSdom: setField("R1, R5-7" + leftover tokens): replace the field line, or insert beneath the name heading, or remove the line when empty
CRCSdom -> CRCSdom: parse afresh; the field reads as written and the name is unchanged, or panic ReadBackError
parser -> parser: render; a ReadBackError is a refusal, an unchanged render is not written
parser -> os: write the file
Update --> CLI: success

CLI --> User: "Added R5 to crc-Store.md"
```

# Sequence: Update Add-Gap

```
User -> CLI: minispec update add-gap R "R5 has no design coverage"
CLI -> Update: AddGap(project, "R", "R5 has no design coverage")

Update -> Parser: ParseGaps(design.md)
Parser --> Update: []Gap {R1 exists}

Update -> Update: next ID = R2
Update -> Update: find end of Gaps section
Update -> Update: insert "- [ ] R2: R5 has no design coverage"
Update -> os: WriteFile(path, modified)
Update --> CLI: success

CLI --> User: "Added R2: R5 has no design coverage"
```

# Sequence: Update Retire

```
User -> CLI: minispec update retire R12 R40 "ec-rekey reason"
CLI -> Update: Retire(project, "R12", "R40", "ec-rekey reason")

Update -> Parser: ParseRequirements(requirements.md)
Parser --> Update: []Requirement, find R12 (Sources: [specs/storage.md]) at line N
Update -> Parser: ParseGaps(design.md), retired markers in requirements.md -> next Tn (R549)
Update -> Parser: EditFiles(design.md, requirements.md)
  Parser: render both in memory — the Tn gap added, the R12 head rewritten — and read both
          back; any refusal or failed read-back returns with neither file written (R547)
  Parser -> os: write design.md's "- Tn: R12 retired by R40 (ec-rekey reason)" first,
          then requirements.md's "~~R12:~~ (Retired Tn — see R40) ..." (R548)
Update --> CLI: tn="Tn", sources=["specs/storage.md"]

CLI --> User (stdout): "Tn"
CLI --> User (stderr, unless --quiet): supersede-at-source reminder
            naming specs/storage.md (R12's **Source:**) + the completion test
```

## The alarm-field verbs

`update pulled`, `update inject` and `update number-alarms` read the test design through
the dependency's `TestDoc` reader, apply one of its writes, and render back through the
same atomic file write the carve adapter uses. The reader decides refusals — no such alarm,
a doubled field — before any byte moves and reads its own write back; what is decided here
is the `<doc>#<n>` name, the system-clock date, and `inject`'s `void`, which compares the old
sites resolved in HEAD against the new sites resolved on disk (R313, R314, R315, R316).

## `add-req` and the gap verbs

`add-req` reads `requirements.md` through the dependency's reader to mint — the maximum ID
ever assigned, retired ones counted — then appends every text through `Add` in one render,
the section addressed by heading text, refusals decided before any byte moves. `add-gap`,
`resolve-gap`, `approve-gap` and `retire` go the same way through the gaps reader, `retire`
touching both documents in one verb (R324, R325, R326).
