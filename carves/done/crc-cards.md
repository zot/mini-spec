# Carve: CRC cards onto sdom

> **DRAFT (Daneel, 2026-11-29) — for Bill to edit before its first part is worked.**

The sub-carve for [sdom.md](../sdom.md) Item 4.3: the CRC cards (`design/crc-*.md`) are the last
design file kind the tool reads and writes with line regexes. `parser.ParseCRCCard` is a
104-line scanner that takes three things from a card — the `# Name` heading, the
`**Requirements:**` field and the `## Sequences` list — and never reads Knows, Does or
Collaborators at all. `update add-ref` and `remove-ref` rewrite the Requirements line with a
regex of their own in `internal/update/update.go`, and nothing reads the card back after the
write. Every other converted kind now parses once into `minispecsdom`, round-trips byte for
byte, and writes through its structure with a read-back.

**Provenance.** Reached 2026-11-29 as the root carve's next open part, Item 6 (this repository's
sdom carve), whose first open part is 4.3. Measured that day: three callers of
`parser.ParseCRCCard` (`internal/query/query.go` twice, `internal/validate/validate.go` once),
no CRC reader in `minispecsdom`, 36 cards in this repository and 94 in ark.

**Why now, beyond the order.** [micro-spec.md](../micro-spec.md)'s card verbs (`card new`,
`card ref`, `card map`) and its readers (`context`, `show`, `impact`) stand on a CRC reader;
built on the regex scanner, they would be built twice.

## Status

- [x] ~~**Item 1 — a `minispecsdom` CRC card: one parse, five sections as views.**~~ **LANDED (2026-11-29 — `#129`.)**
- [x] ~~**Item 2 — the readers move onto it.**~~ **LANDED (2026-11-29 — `#130`.)**
- [x] ~~**Item 3 — `add-ref` and `remove-ref` write through it, with a read-back.**~~ **LANDED (2026-11-29 — `#131`.)**

## Decisions

**DECIDED (Bill, 2026-11-29): 4.3 is a sub-carve**, under [sdom.md](../sdom.md)'s decision of
2026-09-18 that each file kind gets one as the conversion reaches it.

**DECIDED (Bill, 2026-11-29): the reader models all five sections** — Requirements, Knows, Does,
Collaborators and Sequences, beside the name — not only the three read today. They are views
over one parse, as [sdom.md](../sdom.md)'s Decisions require of every file.

**Ordering (Daneel, 2026-11-29), not yet Bill's.** Reader, then readers, then writers: each part
needs the one before it, and the writers last because they are the only part that changes a
file.

## Item 1

`minispecsdom.ParseCRC` (or the name that fits its siblings): the card as one document with the
name heading and the five sections as typed views, the Requirements field read through the
requirement-list grammar the rest of the tool uses. Held to the package's discipline: parse then
render reproduces every card byte for byte, run over the real corpus (this repository's 36 and
ark's 94) as well as fixtures; whatever the reader cannot place is reported as unread, never
dropped; and, as [sdom.md](../sdom.md) asks of Item 4, a fire alarm that applies the views in
several orders and asserts one DOM. Nothing calls it yet.

## Item 2

`query.go`'s two uses and `validate.go`'s one read cards through Item 1. `parser.ParseCRCCard`
becomes a file-path wrapper over it, as the other converted kinds' parsers did; whether the
wrappers retire is [sdom.md](../sdom.md) Item 7's question, not this carve's. Coverage and the
`Seq:` checks must report the same results before and after, measured on both repositories.
*Two known differences, from Item 1 (2026-11-29):* the regex reader merged **every**
`**Requirements:**` line into one list, where the new reader takes the first and reports a second
as unread — moot on today's corpus, where all 130 cards carry exactly one; and the regex reader
took the name from the first `# ` line even inside a code group. `Sequences` was kept to the old
rule on purpose, bullet line through its last `.md`, so it should not differ.

## Item 3

`AddRef` and `RemoveRef` edit the Requirements view through Item 1's model and read the card
back before writing, so a write the reader cannot read back is refused with nothing written —
the guard every other `minispecsdom` writer carries. The canonical form they write today stays.
