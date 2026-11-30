# Update
**Requirements:** R4, R20-23, R62, R80-83, R103, R310, R311, R313-316, R324-326, R533-537, R547-549, R582, R584, R586, R589, R593, R597-599, R614, R615, R651

Atomic modifications to structured parts of design files.

## Knows
- project: loaded Project instance

## Does
- Check(file, entry): check a design.md manifest entry through `Design.SetMark`, rendered back through `parser.EditFile`; the file must be the design root's design.md, a gap ID is refused pointing at `resolve-gap`; reports whether the mark changed, writing nothing when it was already checked (R586, R651)
- NumberAlarms(paths): number every unnumbered alarm in the named test designs, all by
  default, through the reader's append-only `NumberAlarms`; reports what each document was
  assigned and refuses a document whose entry deviates, before any byte moves (R311, R313)
- ResolveGapEdit(gapID): ResolveGap as an edit, for `pending finish`'s all-or-nothing write (R589)
- NumberAlarms(names): each name resolved as the other alarm verbs resolve it — design-relative first, then a path that already exists — and refused naming that form when neither resolves (`testDocPath`, R593)
- AdoptFingerprints(names, git): every old record in the named test designs — all by default —
  is adopted when each site's last change is its recording commit or an ancestor of it and not
  dated after the pull; HEAD's fingerprint is written through the reader's `AdoptHashes`, one
  window per document; the rest come back named — moved (site, commit, day), not committed,
  cannot resolve (reason), unnumbered (counted) — and nothing else is written (R597-R599)
- SetPulled(key, body, now, hasher): write an alarm's `**Pulled:**` line through the reader —
  `now` from the system clock, the body from the caller's file — the old line folded after
  it (R314); the hasher fingerprints the sites' extents in the working tree for the
  `@alarm-hash:` line, and a site it cannot hash leaves no tag and is reported (R582)
- SetInject(key, sites, ranger): rewrite the sites and decide `void` by comparing the old
  sites' extents in HEAD with the new sites' on disk through a `Ranger`, so a rename or a
  disambiguation keeps the record and a move demotes it (R315)
- AddReq(section, texts): mint the next free `Rn` for each text, retired numbers counted, and
  append them through the requirements reader to the section addressed by heading text at any
  level, before its first sub-heading; unknown or ambiguous heading refused, a body writing its
  own label refused, nothing written on a refusal (R324, R325)
- AddGap, ResolveGap, ApproveGap, Retire: through the gaps and requirements readers' writes;
  minting stays here (`On`, `An`, `Tn` from what the reader returned), the refusals are the
  readers' (R82, R83, R80, R326)
- resolveAlarm(key): `<doc>#<n>` to a design-directory path and a number; anything else is
  refused by name (R310)
- Uncheck(file, entry): the same, unchecking (R586, R651)
- AddRef(crcFile, reqID): read the `Rn` argument and add it through the CRC card's own write,
  `minispecsdom.CRC.AddRef`, rendered back through `parser.EditFile`, so a refusal or a failed
  read-back writes nothing and an unchanged card is not written (R20, R533, R534, R614, R615)
- RemoveRef(crcFile, reqID): the same through `CRC.RemoveRef`; a ref the card lacks is refused
  naming the ref and the card, and the card is untouched (R21, R533, R535, R537, R615)
- editCRC(crcFile, write): the one door both verbs share — parse the card, apply the write,
  render (R614)
- AddGap(gapType, desc): add new gap with auto-numbered ID; A-typed and T-typed entries are written without a leading checkbox
- ResolveGap(gapID): mark gap as resolved (check its checkbox); refuses A and T types
- ApproveGap(gapID): convert existing gap to A type with next A-number, preserve description; written without checkbox
- Retire(oldReq, replacement, reason): rewrite the oldReq line in requirements.md to the strikethrough/Retired form AND append a new T-typed gap to design.md — both rendered and read back in memory before either file is written, the gap's file written first, and the Tn one past the highest T in either document (R547–R549); returns the assigned Tn AND the retired requirement's **Source:** spec(s), so the CLI can emit the supersede-at-source reminder
- MigrationComplete(name): move specs/migrations/<name>.md to specs/migrations/complete/<NNN>-<name>.md with the next zero-padded prefix; returns the new path

## Collaborators
- Project: to locate files
- Parser: to find line numbers and current state
- os: file writing and rename

## Sequences
- seq-update.md
