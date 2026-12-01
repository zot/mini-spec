# Test Design: Alarm
**Source:** crc-Alarm.md

Every case runs `Assess` against a **fake Git** stating what changed and when, so no
repository is created and no `git` runs. The assessment is pure decision logic over
two inputs, which is what makes the whole state table cheap to pin.

## Test: each state is reachable, and only by its own shape
**Purpose:** validates the closed set — an alarm resolves to exactly one state, and
the four shapes that produce them are distinct
**Input:** an alarm with sites+pull and no change; with sites+pull and a later change;
with sites and no pull; with no sites
**Expected:** `verified`, `stale`, `unrecorded`, `unanchored` respectively
**Refs:** crc-Alarm.md — R185

## Test: a same-day change is verified, and the next day is stale
**Purpose:** validates R181 — the boundary this feature got wrong first. Same-day must
be *verified*: the normal workflow commits the fix, the test and the pull together, so
a freshly recorded alarm always shares a date with the code it proves. The inclusive
version marked two of ark's three verified alarms stale the day they were written, and
a check that fires on arrival is ignored
**Input:** an alarm pulled `2026-08-05` and one pulled `2026-08-04`, against a fake
reporting the site changed `2026-08-05`
**Expected:** `verified` and `stale` respectively
**Alarm:** 1
**Fire alarm:** make the comparison inclusive (`!when.Before(a.Pulled)`) — the literal
first version — and confirm the same-day case goes red while the later one stays green.
The two differ only in the boundary, which is the whole property
**Inject:** internal/alarm/alarm.go:assessOne
@alarm-hash: 92612bedd982dffe
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `assessOne`: with the comparison made inclusive, `same-day = "stale", want verified — an inclusive boundary fires on every fresh alarm`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#114` rewrote `assessOne`: with the comparison made inclusive, `same-day = "stale", want verified — an inclusive boundary fires on every fresh alarm`; restore byte-clean *Earlier —* 2026-09-06 — rang again after `assessOne` gained the ambiguous-site case (delegated `alarm-puller` in a worktree at `3931bcc`, evidence read by hand); pulled again by hand the same day after the simplification pass restructured `assessOne` for `#37`, same signature): `same-day = "stale", want verified — an inclusive boundary fires on every fresh alarm`; restore byte-clean. First pulled 2026-08-13, same signature
**Refs:** crc-Alarm.md — R181

## Test: a site git cannot resolve is reported, not skipped
**Purpose:** validates R182 — a missing symbol is the anchor rotting, and silence
there would be the tool declining to report its own mechanism failing
**Input:** an alarm whose site names a symbol the fake reports as unfindable
**Expected:** `unresolvable`, and the site is named
**Alarm:** 2
**Fire alarm:** treat the lookup error as "unchanged" and confirm the alarm reports
`verified` instead — the exact silent-pass this field exists to prevent
**Inject:** internal/alarm/alarm.go:assessOne
@alarm-hash: 92612bedd982dffe
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `assessOne`: with a lookup error skipped as unchanged, `unresolvable: state = "verified", want "unresolvable"`, and five other tests red; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#114` rewrote `assessOne`: with an unresolvable site skipped, `unresolvable: state = "verified", want "unresolvable"`; restore byte-clean *Earlier —* 2026-09-06 — rang again after `assessOne` gained the ambiguous-site case (delegated `alarm-puller` in a worktree at `3931bcc`, evidence read by hand); pulled again by hand the same day after the simplification pass restructured `assessOne` for `#37`, same signature): the puller's injection dropped the generic-error record and rang the masking test instead, so the case was re-run by hand with the `ErrUnresolvedSite` arm made a `continue`: `state = "verified", want unresolvable`; restore byte-clean both times. First pulled 2026-08-13
**Refs:** crc-Alarm.md — R182

## Test: a prescription's rotted anchor is unresolvable
**Purpose:** validates R309 — an anchored alarm with no `**Pulled:**` has its sites resolved before it reads `unrecorded`; a site naming nothing reads `unresolvable`, an intact one stays `unrecorded`, and with no git it stays `unrecorded` because nothing could be checked
**Input:** three prescriptions on `a.go:Foo` against a fake that reports the site unfindable, a fake that resolves it, and a fake with no repository
**Expected:** `unresolvable` naming the site; `unrecorded`; `unrecorded`
**Alarm:** 3
**Fire alarm:** restore the short-circuit — return `unrecorded` before resolving any site — and confirm the rotted case goes red
**Inject:** internal/alarm/alarm.go:assessOne
@alarm-hash: 92612bedd982dffe
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `assessOne`: with `unrecorded` returned before any site is resolved, `state = "unrecorded" site = ""; want unresolvable at a.go:Foo`, and the two new reason tests red; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#114` rewrote `assessOne`: with the prescription short-circuit restored, `state = "unrecorded" … want unresolvable at a.go:Foo`; restore byte-clean *Earlier —* 2026-09-06 — rang: `state = "unrecorded" site = ""; want unresolvable at a.go:Foo`; restore byte-clean by copy, and again the same day after the simplification pass rewrote the check as a switch, same signature
**Refs:** crc-Alarm.md, crc-Git.md — R309
**Code:** internal/alarm/alarm_test.go

## Test: no git yields `unchecked`, never `verified`
**Purpose:** validates R187 and R184 — a check that could not look must not return a
clean result
**Input:** an alarm with sites and a pull date; fake Git reporting no repository
**Expected:** `unchecked`; `unrecorded` and `unanchored` still resolve, needing no git
**Alarm:** 4
**Fire alarm:** return `verified` when git is absent and confirm this goes red
**Inject:** internal/alarm/alarm.go:assessOne
@alarm-hash: 92612bedd982dffe
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `assessOne`: with `verified` returned when git is absent, `with no git = "verified", want unchecked`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#114` rewrote `assessOne`: with no git returning verified, `unchecked: state = "verified", want "unchecked"`; restore byte-clean *Earlier —* 2026-09-06 — rang again after `assessOne` gained the ambiguous-site case (delegated `alarm-puller` in a worktree at `3931bcc`, evidence read by hand); pulled again by hand the same day after the simplification pass restructured `assessOne` for `#37`, same signature): `with no git = "verified", want unchecked`; restore byte-clean. First pulled 2026-08-13
**Refs:** crc-Alarm.md — R184, R187

## Test: the census counts every alarm exactly once
**Purpose:** the four counts must partition the input — a census that double-counts or
drops is worse than none, since it reads as a measurement
**Input:** a mixed set of all four states
**Expected:** the counts sum to the number of alarms
**Refs:** crc-Alarm.md — R185

## Test: `Voided` carries only the closable states
**Purpose:** validates R183 — `validate` reports stale and unresolvable and nothing
else. Unrecorded and unanchored stay non-zero for months while a project adopts the
convention, and a permanent non-zero line is the nag this project distinguishes from a
gripe you can discharge
**Input:** one alarm of each of the four states
**Expected:** two assessments, both closable
**Alarm:** 5
**Fire alarm:** widen the filter to everything that is not `verified` and confirm the
count assertion goes red at 4
**Inject:** internal/alarm/alarm.go:Voided
@alarm-hash: a29464c6586c8028
**Pulled:** 2026-08-13 — rang, restore byte-clean
**Refs:** crc-Alarm.md — R183

## Test: an uncheckable site does not mask a stale one
**Purpose:** validates R179 — a site git cannot answer for is remembered rather than
returned at once, because a finding you have is worth more than one you could not
reach. Only with nothing worse to report does the alarm read `unchecked`
**Input:** an alarm whose first site has no history and whose second is definitely
stale; and the same first site alone
**Expected:** `stale` for the pair, `unchecked` for the lone one
**Alarm:** 6
**Fire alarm:** return `Unchecked` on the first erroring site — the pre-fix
short-circuit — and confirm the pair reports `unchecked` instead of `stale`
**Inject:** internal/alarm/alarm.go:assessOne
@alarm-hash: 92612bedd982dffe
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `assessOne`: with `Unchecked` returned on the first erroring site, `state = "unchecked", want stale — an unanswerable first site hid a definite finding`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#114` rewrote `assessOne`: with the first erroring site returned at once, `state = "unchecked", want stale — an unanswerable first site hid a definite finding`; restore byte-clean *Earlier —* 2026-09-06 — rang again after `assessOne` gained the ambiguous-site case (delegated `alarm-puller` in a worktree at `3931bcc`, evidence read by hand); pulled again by hand the same day after the simplification pass restructured `assessOne` for `#37`, same signature): `state = "unchecked", want stale — an unanswerable first site hid a definite finding`; restore byte-clean. First pulled 2026-08-13
**Refs:** crc-Alarm.md — R179

## Test: `--unverified` narrows the list and leaves the census whole
**Purpose:** validates R199 — the filtered form must be the full census minus the
repetitions of *nothing to do here* and minus nothing else. A census filtered along with
its list answers *how many are wrong* and silently drops *out of how many*, which is the
`| tail -2` workaround this flag exists to replace, one level in
**Input:** assessments covering `verified`, `stale`, `unrecorded` and `unanchored`
**Expected:** the selection holds every state but `verified`; the counts computed for the
closing line still total the whole input
**Alarm:** 7
**Fire alarm:** pass `selected` to `alarmCensusLine` instead of `assessments`, and confirm
the total drops to the number of unverified alarms while the listing stays byte-identical —
the failure is invisible in the list, which is the point
**Inject:** internal/cli/cli.go:queryAlarms
@alarm-hash: 2102507ae4ae9a9c
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `queryAlarms`: with the selection passed to `alarmCensusLine`, `the census under --unverified does not cover the whole population`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `queryAlarms`: with `selected` passed to `alarmCensusLine`, `the census under --unverified does not cover the whole population`; restore byte-clean *Earlier —* 2026-09-07 — rang again after the listing gained the `<doc>#<n>` name for `#74`: `the census under --unverified does not cover the whole population`; restore byte-clean by copy. Previously 2026-09-04 — rang (pulled by a delegated `alarm-puller`, evidence read by hand, restore byte-clean): `TestUnverifiedNarrowsTheListNotTheCensus` reported `1 alarms: 1 unrecorded` over a population of 2 — the listing byte-identical, the total wrong. The puller had to move the census computation below the selection for the injection to compile, and said so
**Refs:** crc-Query.md — R199

## Test: the selection is applied before the output form is chosen
**Purpose:** validates R204 — filtering the text branch only renders everything under
`--json` while every markdown test stays green. `query gaps` met this exact silent ignore
one level in on `old-sdom` (its R326, R327 — not yet reclaimed here), so this is the same
defect guarded in a second place rather than a new one
**Input:** `query alarms --unverified --json` over a design holding verified and stale
alarms
**Expected:** the JSON array holds only the unverified assessments
**Alarm:** 8
**Fire alarm:** move the `--unverified` filter inside the text branch and confirm the JSON
case goes red while the text case stays green — one green branch beside one red is the
signature of this defect
**Inject:** internal/cli/cli.go:queryAlarms
@alarm-hash: 2102507ae4ae9a9c
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `queryAlarms`: with the JSON branch rendering every assessment, `--json rendered 2 assessments; want 1 — the selection was dropped on the JSON path`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#122` changed `queryAlarms`: with the JSON path emitting every assessment, `--json rendered 2 assessments; want 1 — the selection was dropped on the JSON path`; restore byte-clean *Earlier —* 2026-09-07 — rang again after the listing changed for `#74`, injected as the JSON path emitting every assessment: `--json rendered 2 assessments; want 1 — the selection was dropped on the JSON path`, the text case green; restore byte-clean by copy. Previously 2026-09-04 — rang (pulled by a delegated `alarm-puller`, evidence read by hand, restore byte-clean): `TestAlarmsJSONHonoursSelection` rendered 2 assessments where 1 was selected, and `TestBriefRidesOnTheAssessmentUnderJSON` likewise; the text branch stayed green — one green beside one red, as predicted. The puller left the brief branch unfiltered along with the JSON one and noted the choice
**Refs:** crc-CLI.md, crc-Query.md — R204

## Test: the census prints what the reader could not read
**Purpose:** validates R316 — a group never closed takes every later entry with it, so the census prints the reader's unread list beneath its count rather than reporting clean over alarms it never saw
**Input:** the alarm fixture with a third entry opening a code span it never closes and a fourth alarm entry after it
**Expected:** the fourth alarm is absent from the listing, and the output carries `note: 1 line(s) not read` naming the opener as never closed
**Refs:** crc-Query.md, crc-Parser.md — R316
**Code:** internal/cli/cli_alarms_test.go
**Alarm:** 12
**Fire alarm:** make `printUnread` return unconditionally and confirm the note disappears while the listing is byte-identical — the failure is invisible in the list, which is the point
**Inject:** internal/cli/cli.go:printUnread
@alarm-hash: 7641572b910113d9
**Pulled:** 2026-09-07 — rang: `the census did not say what the reader could not read`, the listing byte-identical; restore byte-clean by copy

## Test: a brief quotes the fire-alarm prose whole
**Purpose:** validates R200 — the prose *is* the injection, so a paraphrase or a first
line is a different injection. The parser already folds continuation lines into one body
(R178); this pins that the brief carries all of what it folded
**Input:** an assessment whose alarm prose spans three wrapped lines
**Expected:** every one of the three lines appears in the brief
**Alarm:** 9
**Fire alarm:** emit only the first line of `Prose` and confirm this goes red. The
truncated brief still reads as a complete, well-formed brief, which is why the assertion
is on the last line rather than on the shape
**Inject:** internal/alarm/brief.go:Brief
@alarm-hash: df248cdd42ee11cc
**Pulled:** 2026-09-04 — rang (pulled by a delegated `alarm-puller`, evidence read by hand, restore byte-clean): `TestBriefQuotesProseWhole` named the two dropped lines; every other test stayed green, since the truncated brief is well-formed
**Refs:** crc-Alarm.md — R200

## Test: a brief states an absent part rather than dropping its line
**Purpose:** validates R203 — an `unanchored` alarm has no sites and an unmapped document
has no test files. A missing line reads as an oversight in the generator; a stated absence
reads as what it is, and keeps the number of briefs equal to the number of selected alarms
**Input:** an `unanchored` assessment with no sites, and a `stale` one whose document the
Artifacts manifest maps to nothing
**Expected:** both briefs carry a *Sites:* and a *Tests:* line; each names its absence
**Alarm:** 10
**Fire alarm:** return the empty string when the list is empty, so the line collapses to a
bare label, and confirm this goes red. The brief that results is shorter and entirely
well-formed, so nothing but this assertion notices
**Inject:** internal/alarm/brief.go:sitesLine, internal/alarm/brief.go:filesLine
@alarm-hash: 3f33ab31bd0b177a
**Pulled:** 2026-09-04 — rang (pulled by a delegated `alarm-puller`, evidence read by hand, restore byte-clean): `TestBriefStatesAnAbsentPart` failed both assertions and `TestAlarmBriefsCoverEverySelectedAlarm` failed on the unmapped document — two suites red from one edit, both on the absence rather than the shape
**Refs:** crc-Alarm.md — R203

## Test: a brief names the design root relative to the repository root
**Purpose:** validates R200 — a delegated puller runs in its own git worktree, where this
checkout's absolute path resolves to nothing. An absolute path is not a cosmetic flaw
here: it sends the agent to the *original* tree, where its injection would corrupt the
working copy the worktree exists to protect
**Input:** a brief minted with a design root of `tool`
**Expected:** the brief names `tool`, and contains no path beginning with the filesystem
root
**Alarm:** 11
**Fire alarm:** return `p.RootPath` from `designRootRel` instead of the relative form, and
confirm this goes red
**Inject:** internal/cli/cli.go:designRootRel
@alarm-hash: e04ec5294561acfd
**Pulled:** 2026-09-04 — rang (pulled by a delegated `alarm-puller`, evidence read by hand, restore byte-clean): `TestBriefResolvesTestFilesThroughTheManifest` failed on the absolute `Design root:` line
**Refs:** crc-Query.md — R200

## Test: a brief carries the contract and no protocol
**Purpose:** validates R202 and R201 — *evidence, never a verdict* is the sentence that
decides whether delegating was worth doing, while the protocol is invariant and belongs to
the agent definition. And a brief that names a command invites the failure `SKILL.md`
names, an injection that breaks the build teaching nothing because the test never ran
**Input:** any assessment
**Expected:** the brief names the five things to return and says no verdict; it does not
contain a runnable test command
**Refs:** crc-Alarm.md — R201, R202

## Test: a fingerprint sees the same-day change
**Purpose:** R583
**Input:** a record pulled 2026-10-30 carrying `@alarm-hash: old`, with git dating the site's last change to that same day and HEAD hashing to `new`; a record whose fingerprint matches HEAD though git dates a change after the pull; a record whose sites cannot be hashed
**Expected:** stale on 2026-10-30; verified; and the day comparison's stale for the unhashable one
**Refs:** crc-Alarm.md, seq-alarm-freshness.md
**Code:** internal/alarm/alarm_test.go
**Alarm:** 13
**Fire alarm:** drop the fingerprint branch from `assessOne`, so every record is dated by day again. Red: `same-day change under a mismatched fingerprint = verified`, the blind spot this closes.
**Inject:** internal/alarm/alarm.go:assessOne
@alarm-hash: 92612bedd982dffe
**Pulled:** 2026-12-01 — rang, by hand after `#145` changed `assessOne`: with the fingerprint branch disabled, `same-day change under a mismatched fingerprint = verified (changed ""), want stale on 2026-10-30`; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after `#114` added the not-committed-yet case to `assessOne` — a same-day edit its first fingerprint caught as stale, which is the case this alarm guards: with the fingerprint branch disabled, `same-day change under a mismatched fingerprint = verified`, and the matching and uncommitted records misread too; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after simplification at `#114`: with the fingerprint branch disabled, `same-day change under a mismatched fingerprint = verified (changed ""), want stale on 2026-10-30`, and the matching record read stale; restore byte-clean

## Test: Assess saves the census cache once
**Purpose:** R596
**Input:** three alarms, two pulled and one not, assessed against a stub Git that counts census-cache saves
**Expected:** one save, after the verdicts
**Refs:** crc-Alarm.md
**Code:** internal/alarm/alarm_test.go
**Alarm:** 14
**Fire alarm:** drop the save from `Assess`, so a census never writes what it walked and every run pays the full cost. Red: `Assess saved the census cache 0 times, want 1`.
**Inject:** internal/alarm/alarm.go:Assess
@alarm-hash: b0609c2af354592c
**Pulled:** 2026-10-30 — rang, by hand after simplification at `#121`: with the save dropped from `Assess`, `Assess saved the census cache 0 times, want 1`; restore byte-clean

## Test: an unreadable site is its own state, and validate does not report it
**Purpose:** R671 — the tool could not look, which is neither a rotted anchor nor a clean result
**Input:** one alarm whose site `a.html:views` Git answers with an `UnreadableSiteError` for `.html`, assessed pulled and unpulled
**Expected:** `unreadable`, site `a.html:views`, reason `no declaration pass reads .html files`, both times; `Voided` returns nothing
**Refs:** crc-Alarm.md — R671
**Code:** internal/alarm/alarm_test.go
**Alarm:** 15
**Fire alarm:** read `ErrUnreadableSite` as unresolvable in `siteFailure`. Red: the state is `unresolvable` and `Voided` reports it.
**Inject:** internal/alarm/alarm.go:siteFailure
@alarm-hash: 93f099a8e1d74ad5
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#145`: with `ErrUnreadableSite` read as unresolvable, the state was `unresolvable` and `Voided` reported it, pulled and unpulled; restore byte-clean

## Test: an unresolvable site carries what was tried
**Purpose:** R672 — both surfaces print the reason Git gave rather than a message of their own
**Input:** one alarm whose site `a.ts:gone` Git answers with an `UnresolvedSiteError` naming the TypeScript pass, pulled and unpulled
**Expected:** `unresolvable`, site `a.ts:gone`, that reason, both times
**Refs:** crc-Alarm.md — R672
**Code:** internal/alarm/alarm_test.go
**Alarm:** 16
**Fire alarm:** drop the reason in `siteFailure`. Red: the reason is empty.
**Inject:** internal/alarm/alarm.go:siteFailure
@alarm-hash: 93f099a8e1d74ad5
**Pulled:** 2026-12-01 — rang, by hand after simplification at `#145`: with the reason dropped, `got "unresolvable" "a.ts:gone" ""`, pulled and unpulled; restore byte-clean
