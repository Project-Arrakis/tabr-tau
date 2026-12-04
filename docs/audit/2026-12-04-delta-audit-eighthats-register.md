# Findings register, 2026-12-04: eight-hat delta audit of the editor (tabr-tau)

Tracking issue: [#1510](https://github.com/Project-Arrakis/tabr-tau/issues/1510). Layer: **eight hats**, run on the same range as the L3 review of the same day ([#1504](https://github.com/Project-Arrakis/tabr-tau/issues/1504), `docs/audit/2026-12-04-delta-audit-L3-register.md`), and consolidated with it here. Single player only. Format and id scheme of `2026-12-02-delta-audit-register.md`. The register of the range before this one is `docs/audit/2026-12-02-delta-audit-register.md` (tracking #1386); its findings and the issues still open from it are not repeated, except where a fix of it is incomplete (the finding then says so).

Base: `fbc3e1ce`. Head: `b5c297ce` (main on 2026-12-04). Range: `fbc3e1ce..b5c297ce`, 27 first-parent commits, every one a squash-merged pull request (#1416 and #1456 to #1502): 136 text files, about +21,200 / -4,300 lines, and 2,140 picture files (pictures skipped by the hats except for registration and notices).

## Method

Eight hats read the range one after the other, each with its own lens and each read-only on a fetched copy of `origin/main`. Nothing was run against a real save, a real `Game.ini` or the game, and no window was opened. No hat edited the repository. Nothing in this register is fixed by the audit.

| Hat | Lens | What it ran |
|---|---|---|
| 1 Security | STRIDE over the added code, public text of commits and pull requests, supply chain | read only; no tests |
| 2 QA | tests of the write paths and gates, regression risk, flaky or skipped tests | mutation probes on scratch copies (`git archive`, one commit per mutant) through the test server: layout guard (4 statement forms: none refused), hash compare (killed), augment no-op skip (survived, equivalent), relative `LOCALAPPDATA` (killed) |
| 3 Principal Software Architect | structure, patterns, shared logic, coupling, blast radius | read only, `git show` and `git diff`; no tests |
| 4 DBA | save integrity, layouts, hashed reads, journal, browser storage | read only; `./internal/save/...` and `./internal/ops/...` run on the test server: all pass |
| 5 GRC | governance, notices, art and provenance, decisions, labels, CHANGELOG | read only; pull-request reviews and comments read from GitHub |
| 6 Cloud Security | what reaches outside the machine or the CI cloud: workflows, settings, supply chain | read only; repository settings read with the GitHub API |
| 7 Network | listener, routes, CSP, outbound requests | read only; neither program started |
| 8 UI | task completion, honest states, keyboard, destructive actions, text floors, breakpoints | static reading; no browser, no tests |

The L3 review (code review of the whole diff, one probe run) is the ninth source; its register is `docs/audit/2026-12-04-delta-audit-L3-register.md` and its five findings that a hat also found (TAU-L3-2026-12-04-11 to -15) are merged below. The three that no hat found (-16, -17, -18) stay in that register (see "Carried, not refiled").

Consolidation rules: a defect reported by several hats or by the L3 review is one finding that lists every source; the highest severity any source gave is kept; every hat finding appears in exactly one consolidated finding (the source map below lists all of them); the finding text names the part each source reported. Findings that concern only the private sister repository are not listed here. One finding concerns both repositories (TAU-8H-2026-12-04-03).

Ids: `TAU-8H-2026-12-04-nn`, in order of severity. Issues: a finding that was already tracked got a comment on the open issue (the issue is named in the Issue column); the other findings were filed in groups, one issue for each theme.

## Result

29 consolidated findings from 39 hat findings and 5 L3 findings (44 source reports; one more hat entry, CLD-03, records that no cloud surface changed and is no finding).

| Severity | Count |
|---|---|
| Critical | 0 |
| High | 3 (TAU-8H-2026-12-04-01, -02, -03) |
| Medium | 9 (-04 to -12) |
| Low | 15 (-13 to -27) |
| Info | 2 (-28, -29) |
| Total | 29 |

No finding loses the game's data through the editor's own actions on its normal paths, and none opens a path from outside the machine. The three High findings are about public text, the recorded basis of the shipped art and the review controls of the risk acceptance, not about the save. The Medium findings with the highest risk are the layout guard (it does not see statement forms and tables its header says it covers, and the independent probe applied four of four forms onto a layout the editor does not know) and the Skills tab (writes on every arrow press, a Reset without the two-press rule, an Undo that is neither guarded on the server nor exact). Five findings need a decision of the project owner (label `needs-operator`): -01, -02, -03, -10 and -29.

| Id | Issue | Severity | Category | Priority | Status | What |
|---|---|---|---|---|---|---|
| TAU-8H-2026-12-04-01 | [#1511](https://github.com/Project-Arrakis/tabr-tau/issues/1511) | High | privacy (public GitHub text) | p1-now | open, needs operator decision | Public issue and pull request text of 2026-12-03 carried a Windows profile path with the real account name, and the name and operations of a private test server; redacted on 2026-12-04, the earlier revisions stay in the edit history, and no check read this class of text |
| TAU-8H-2026-12-04-02 | [#1512](https://github.com/Project-Arrakis/tabr-tau/issues/1512) | High | governance (licence) | p1-now | open, needs operator decision | The decision to ship the game's art in the public repository exists only as a sentence in `docs/art-notice.md` (lines 17, 21, 23, 25); its stated basis has not happened, and no record names the owner, scope, accepted risk, takedown steps or revisit triggers; the range added two more art sets |
| TAU-8H-2026-12-04-03 | [#1513](https://github.com/Project-Arrakis/tabr-tau/issues/1513) | High | governance (process) | p1-now | open, needs operator decision; also filed in the private sister repository | The compensating controls of the no-peer-review risk acceptance are not operated: 27 of 27 pull requests lack the template sections, the five save-write-path pull requests show no review verdict, and no regression ledger exists |
| TAU-8H-2026-12-04-04 | [#1505](https://github.com/Project-Arrakis/tabr-tau/issues/1505), [#615](https://github.com/Project-Arrakis/tabr-tau/issues/615) | Medium | write path (layout guard) | p2-next | open (carried #615, extended) | The layout guard of #1463 finds written tables with a regex on the statement text and checks only the columns of the table named: WITH-led and comment-led INSERTs are put back unguarded (probe: 4 of 4 forms applied onto a layout the editor does not know), companion tables the game fills beside a row are not seen, known layouts are a union per table, the list of production targets is kept by hand, and the header claims more than the guard does |
| TAU-8H-2026-12-04-05 | [#1514](https://github.com/Project-Arrakis/tabr-tau/issues/1514), [#1506](https://github.com/Project-Arrakis/tabr-tau/issues/1506) | Medium | UI over a write path (Skills) | p2-next | open (carried #1506, extended) | Skills tab: rank keys write on every arrow press and key repeat, Reset skips the two-press rule and Reset all lost its typed phrase, Undo is dropped too early and too late, is not guarded on the server (no compare-and-set, trees addressed by position) and is not exact for points between two ladder steps, and the hidden key rows are still changed by the bulk actions |
| TAU-8H-2026-12-04-06 | [#1439](https://github.com/Project-Arrakis/tabr-tau/issues/1439) | Medium | privacy (public GitHub text) | p2-next | open (carried #1439, scope widened) | TAU-D02-202 is fixed only in the tree: 14 public issue and pull-request texts (7 open issues, 7 merged pull requests) still name the private game-file tool, and the new hygiene digest cannot see them |
| TAU-8H-2026-12-04-07 | [#1515](https://github.com/Project-Arrakis/tabr-tau/issues/1515) | Medium | design module drift | p2-next | open | Skin studio keeps a hand copy of the design tokens (`STD_TOK`, `BASE_T`, `BASE_S`) and of the contrast rules (Go and JavaScript twin); no test compares either pair, and the preview always shows Fremen |
| TAU-8H-2026-12-04-08 | [#1515](https://github.com/Project-Arrakis/tabr-tau/issues/1515) | Medium | UI (touch target) | p2-next | open | A skin's density writes `--hit` as an inline style and beats the 44 px floor of the coarse-pointer rule; four of the six presets drop touch targets to 28 or 38 px |
| TAU-8H-2026-12-04-09 | [#1518](https://github.com/Project-Arrakis/tabr-tau/issues/1518), [#1507](https://github.com/Project-Arrakis/tabr-tau/issues/1507) | Medium | documentation (write gate) | p2-next | open (carried #1507, extended) | `README.md:129` and the in-app note still say you can keep editing on an unknown layout, which is no longer true for edits that add rows; `SECURITY.md` lacks the layout guard and the skin import as untrusted input |
| TAU-8H-2026-12-04-10 | [#1520](https://github.com/Project-Arrakis/tabr-tau/issues/1520) | Medium | licence (history) | p2-next | open, needs operator decision | The history keeps the earlier third-party hub tiles (2026-11-19 to 2026-12-04); no record explains the ship decision, its reversal or whether the copy in history is an accepted residual |
| TAU-8H-2026-12-04-11 | [#1521](https://github.com/Project-Arrakis/tabr-tau/issues/1521) | Medium | governance (audit trail) | p2-next | open | About 22 findings of the 2026-12-02 register were fixed and tested, but their issues are open, still parked, and the register reads as all open |
| TAU-8H-2026-12-04-12 | [#1519](https://github.com/Project-Arrakis/tabr-tau/issues/1519) | Medium | licence, documentation | p2-next | open | The catalog notice and PROVENANCE say the #1367 edits are the only hand edits; #1475 changed two names by hand, and the guard test pins the count but not the list |
| TAU-8H-2026-12-04-13 | [#1518](https://github.com/Project-Arrakis/tabr-tau/issues/1518) | Low | documentation | p3-later | open | CHANGELOG has two Unreleased entries for the one Ice tile ("Ice carried", "Ice in backpack"); the first describes behaviour the code no longer has |
| TAU-8H-2026-12-04-14 | [#1509](https://github.com/Project-Arrakis/tabr-tau/issues/1509) | Low | structure | p3-later | open (comment on #1509) | `app.js` grew by 37 KB and 63 top-level declarations; the Skills tab is inline while the Skin studio has its own files |
| TAU-8H-2026-12-04-15 | [#1516](https://github.com/Project-Arrakis/tabr-tau/issues/1516) | Low | design | p3-later | open | Three layers recolour the page by specificity with no written order, and skins live in localStorage only |
| TAU-8H-2026-12-04-16 | [#1509](https://github.com/Project-Arrakis/tabr-tau/issues/1509) | Low | structure (test hook) | p3-later | open (comment on #1509) | `KnownLayoutForTests` widens the write guard from a production file; only a test pins that production code never calls it |
| TAU-8H-2026-12-04-17 | [#1509](https://github.com/Project-Arrakis/tabr-tau/issues/1509) | Low | structure | p3-later | open (comment on #1509) | The research "buyable" rule is written twice (Go constants and SQL literals) |
| TAU-8H-2026-12-04-18 | [#1516](https://github.com/Project-Arrakis/tabr-tau/issues/1516) | Low | data loss (browser storage) | p3-later | open | Saved skin profiles are deleted, not set aside, when they do not parse, are over the cap or have another version |
| TAU-8H-2026-12-04-19 | [#1517](https://github.com/Project-Arrakis/tabr-tau/issues/1517) | Low | accessibility | p3-later | open | The Skills filter re-announces its two live regions on every keystroke (the class of #1450) |
| TAU-8H-2026-12-04-20 | [#1516](https://github.com/Project-Arrakis/tabr-tau/issues/1516) | Low | UI (dead end) | p3-later | open | Skin studio has three tabs that say "Later slice. Nothing here works yet." |
| TAU-8H-2026-12-04-21 | [#1516](https://github.com/Project-Arrakis/tabr-tau/issues/1516) | Low | UI (consistency) | p3-later | open | Skills and Skin studio use their own breakpoints, not 720, 900 and 1100 px |
| TAU-8H-2026-12-04-22 | [#1517](https://github.com/Project-Arrakis/tabr-tau/issues/1517) | Low | accessibility | p3-later | open | The Sunstroke caveat is available only as a hover title |
| TAU-8H-2026-12-04-23 | [#1519](https://github.com/Project-Arrakis/tabr-tau/issues/1519) | Low | provenance | p3-later | open | `skill-trees.json` sits under the console heading and names no build or generator; skill and hub renders do not say their tool is not public |
| TAU-8H-2026-12-04-24 | [#1519](https://github.com/Project-Arrakis/tabr-tau/issues/1519) | Low | provenance | p3-later | open | "No data of the earlier third-party source" overclaims: the hub frames were fitted to that source's picture; the replacement is not traced to its own issue |
| TAU-8H-2026-12-04-25 | [#1520](https://github.com/Project-Arrakis/tabr-tau/issues/1520) | Low | licence | p3-later | open | Ten school icons from the console are shipped with no use |
| TAU-8H-2026-12-04-26 | [#1518](https://github.com/Project-Arrakis/tabr-tau/issues/1518) | Low | documentation | p3-later | open | The README licence paragraph omits the category glyph; its test covers only item and row pictures |
| TAU-8H-2026-12-04-27 | [#1519](https://github.com/Project-Arrakis/tabr-tau/issues/1519) | Low | public text | p3-later | open | A public design mock records another product's multiplayer privacy rule |
| TAU-8H-2026-12-04-28 | [#1517](https://github.com/Project-Arrakis/tabr-tau/issues/1517) | Info | UI robustness | p3-later | open | A row picture that fails to load does not try the item picture |
| TAU-8H-2026-12-04-29 | [#1520](https://github.com/Project-Arrakis/tabr-tau/issues/1520) | Info | licence (wording) | p3-later | open, needs operator decision | The public notices name a third-party app in the form of a denial, and tests pin the wording |

Labels: every issue has `audit`, a `severity:*`, one `cat:*` and a priority (High `p1-now`, Medium `p2-next`, Low and Info `p3-later`; no Info label exists, so Info issues carry `severity:low`). The five decision findings also carry `needs-operator`; the label `needs-decision` does not exist in this repository.

The issue of each finding (or the comment on the existing issue) holds the failure scenario, the evidence and the proposed fix.

## Source map

Every hat finding and every L3 finding of the range, with the consolidated finding it went into. Hat ids are those of the eight reports (SEC security, QA, ARC architect, DBA, GRC, CLD cloud security, NET network, UI).

| Source | Consolidated finding |
|---|---|
| SEC-01 | TAU-8H-2026-12-04-01 |
| SEC-02 | TAU-8H-2026-12-04-06 |
| SEC-03 | TAU-8H-2026-12-04-04 |
| SEC-05 | TAU-8H-2026-12-04-29 |
| QA-01 | TAU-8H-2026-12-04-04 |
| QA-07 | TAU-8H-2026-12-04-13 |
| QA-08 | TAU-8H-2026-12-04-05 |
| ARC-05 | TAU-8H-2026-12-04-07 |
| ARC-06 | TAU-8H-2026-12-04-05 |
| ARC-07 | TAU-8H-2026-12-04-04 |
| ARC-08 | TAU-8H-2026-12-04-14 |
| ARC-09 | TAU-8H-2026-12-04-15 |
| ARC-10 | TAU-8H-2026-12-04-16 |
| ARC-11 | TAU-8H-2026-12-04-17 |
| DBA-01 | TAU-8H-2026-12-04-04 |
| DBA-02 | TAU-8H-2026-12-04-04 |
| DBA-07 | TAU-8H-2026-12-04-18 |
| DBA-08 | TAU-8H-2026-12-04-04 |
| GRC-01 | TAU-8H-2026-12-04-02 |
| GRC-02 | TAU-8H-2026-12-04-03 |
| GRC-03 | TAU-8H-2026-12-04-09 |
| GRC-04 | TAU-8H-2026-12-04-10 |
| GRC-05 | TAU-8H-2026-12-04-11 |
| GRC-06 | TAU-8H-2026-12-04-12 |
| GRC-10 | TAU-8H-2026-12-04-23 |
| GRC-11 | TAU-8H-2026-12-04-24 |
| GRC-12 | TAU-8H-2026-12-04-25 |
| GRC-13 | TAU-8H-2026-12-04-26 |
| GRC-14 | TAU-8H-2026-12-04-13 |
| GRC-15 | TAU-8H-2026-12-04-27 |
| UI-01 | TAU-8H-2026-12-04-08 |
| UI-02 | TAU-8H-2026-12-04-05 |
| UI-03 | TAU-8H-2026-12-04-05 |
| UI-04 | TAU-8H-2026-12-04-19 |
| UI-05 | TAU-8H-2026-12-04-20 |
| UI-06 | TAU-8H-2026-12-04-21 |
| UI-07 | TAU-8H-2026-12-04-22 |
| UI-08 | TAU-8H-2026-12-04-05 |
| UI-10 | TAU-8H-2026-12-04-28 |
| TAU-L3-2026-12-04-11 | TAU-8H-2026-12-04-04 |
| TAU-L3-2026-12-04-12 | TAU-8H-2026-12-04-05 |
| TAU-L3-2026-12-04-13 | TAU-8H-2026-12-04-05 |
| TAU-L3-2026-12-04-14 | TAU-8H-2026-12-04-05 |
| TAU-L3-2026-12-04-15 | TAU-8H-2026-12-04-09 |
| CLD-03 | no finding (Info; records that no cloud surface changed, see "Checked and found fine") |

## Carried, not refiled

- **L3 findings that no hat repeated:** TAU-L3-2026-12-04-16 and -17 ([#1508](https://github.com/Project-Arrakis/tabr-tau/issues/1508)) and -18 ([#1509](https://github.com/Project-Arrakis/tabr-tau/issues/1509), which also received three Low findings of this register as comments). Counted in the L3 register, not here.
- **Earlier registers:** TAU-D02-1 to -8 and -101 to -307 (issues #1427 to #1455) are unchanged except where a finding above says otherwise; their closure is TAU-8H-2026-12-04-11. D5-1 (#615) is carried and extended by TAU-8H-2026-12-04-04.
- **Considered and left out by the hats:** `KnownLayoutForTests` and `tableHasColumnFor` as test seams in shipped files (TAU-8H-2026-12-04-16 is the part about the first one); a statement typed in the database console is not guarded when typed (on purpose); an UPDATE or DELETE onto a table of an unknown layout is not guarded (on purpose); the item the pickers hide is still given when its id is typed in full (on purpose).

## Checked and found fine

Write paths and layout:
- **Layout guard (#1463), apart from -04.** It runs inside the edit's transaction before the INSERT; its read is hashed and kept with the edit; the put-back checks it again and compares the hash (a mutation of the compare is caught by a test); an old journal without a layout read is guarded; the read is left out of the dependence sets, so unrelated queued inserts do not conflict; names are compared in lower case; a schema that cannot load refuses every INSERT; a table the save does not have, or no known layout has, is not refused, as documented; triggers and views stay covered by `fingerprint` at load. `KnownLayoutForTests` is test-only and a test pins that.
- **Skills requests (#1466).** The batch of ranks takes at most 200 ids, each in the catalog, each rank inside its module's range, all checked before anything is written, in one `Mutate` (one transaction, one backup, one journal entry); with the points charged it is refused whole when they do not cover it, and the raises that wait for points run after the lowerings and cannot fail in the second pass; tree and school scope come from `skillScope` (one of five playable schools, the tree number range-checked); module ids reach the SQL JSON paths only after catalog validation. Every new or changed write goes through `Save.Mutate`.
- **Audit fixes of the 2026-12-02 register.** Heat and cold (the zero's type is chosen inside the statement; integer and real are one kind in the shape read), augments (the same list writes nothing; removal from unreadable stats still writes), research (a key held twice must be buyable throughout), stack size of removed ids, the relative `LOCALAPPDATA` (fails closed; the mutation is caught) and the column read failure at load (`tableHasColumnFor`) all hold. Hidden catalog items are one filter in the shared picker; the give path still accepts the id.
- **No new route.** The three new static files and the two picture folders are in the build's fixed lists; paths never come from the request.

Page and public text:
- **Page code.** The Skills page, give picker, config table and rails render through the escaping template; `raw()` is used only for fixed SVG, `<wbr>` and one of three literal attribute names; picture `src` values come from build-time tables matched against strict patterns.
- **Skin studio.** Input is capped at 16 KB and parsed in a try; unknown keys, including `__proto__`, `constructor` and `prototype`, are rejected; values reach the page only through `style.setProperty` on a frozen allowlist and must pass a filter that refuses `url(`, `javascript`, `expression` and the characters `;{}<>\/@`; the studio's DOM is built with a helper that sets text only. A skin cannot make the browser fetch anything, and the content security policy (`default-src 'none'; img-src 'self'; connect-src 'self'; font-src 'self'`) would stop it if it could. No external font, request, `sendBeacon`, `WebSocket` or `@import` was added; a test pins that. Fourteen contrast checks gate a skin; text scale only goes up.
- **Skills page structure.** `tablist`, roving tabindex, `aria-expanded` and `aria-controls` on the fold buttons, full pip names, pip targets of 32 px (44 px under a coarse pointer), forced-colours rules; the text floor of 12 px for names and 11 px for other text is met.
- **Public text in the tree and in pull requests.** No profile path, private host, private tool name or token in the added lines, the three new design mocks, the 27 commit messages or the 27 pull-request bodies; no co-author or "generated with" line; the new hygiene digest for the private tool's name is present. (The public GitHub text outside the tree is the subject of -01 and -06.)
- **Pictures and notices.** 2,140 picture files: 1,976 renames to content-hash names, 108 new, 54 removed, 2 changed. The 107 skill and school pictures match the README and notice count and are registered in `map.json` and the manifest; the fixes of the 2026-12-02 register that touch notices (#1440, #1441, #1443 to #1446) are present in the text.

Cloud, network and process:
- **No cloud surface changed:** nothing under `.github/`, `kit/`, `design/`, `go.mod`, `go.sum` or `web-tests/package*.json`; every action is pinned by SHA; `main` is protected with 11 checks, admins enforced and linear history; secret scanning and push protection are on; no self-hosted runner; no release other than the two module tags. `internal/save/netguard_test.go` still fails the build on outbound code.
- **Network:** bind and port unchanged (`127.0.0.1:8090` with fallback); `server.go` changes only add the three assets and two folders; the content security policy is unchanged and pinned by tests; no outbound request was added.
- **Tests:** `./internal/save/...` and `./internal/ops/...` at `b5c297ce` pass on the test server; the QA hat found no new `t.Skip`, environment dependence, `.only` or sleep-based wait in the new tests.

## Not covered

- Nothing was run in the game, in a browser, against a real save or against a running editor; the 1.6 behaviours and the page findings are traced from the code and the style sheets only.
- The contrast of the hard-coded category-rail colours and of the light row-picture plate against a custom skin's panel was not measured; the Config table's layout between 1101 and 1279 px was checked by arithmetic, not rendered.
- Pictures were checked by count, name, registration and notice, not looked at one by one.
- Whether the three layouts the guard knows match every save the game writes (migrated against newly made) cannot be told from the repository; the guard fails closed when they do not.
- The hats did not mutate the Windows-only code; the editor's own Windows code was read only where a finding touched it.
- The open pull requests #1498 and #1499 were not merged when the review ended and are not part of it.
