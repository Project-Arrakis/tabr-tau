# Findings register, 2026-12-04: delta audit L3 of the editor (tabr-tau)

Tracking issue: [#1504](https://github.com/Project-Arrakis/tabr-tau/issues/1504). Layer: **L3** (code review of the whole diff), under `docs/decisions/2026-11-14-audit-cadence-and-no-peer-review.md`. The register of the range before this one is `docs/audit/2026-12-02-delta-audit-register.md` (tracking #1386, four hats, head `fbc3e1ce`); its findings and the issues still open from it are not repeated here.

Base: `fbc3e1ce`. Range: `fbc3e1ce..b5c297ce` (main on 2026-12-04), 27 first-parent commits (#1416 and #1456 to #1502). 136 text files, about 21,200 lines added and 4,300 removed, and 2,140 picture files (1,976 of them renames to neutral names, #1474).

What the range holds, by risk:

| Class | Changes |
|---|---|
| 1 Write paths to the save | The layout guard for edits that add rows and its put-back (#1463: `internal/save/layoutguard.go`, `Mut.Exec`, `journal.go`); the Skills tab's requests (#1466: Max and Reset of one tree, Max with the points charged, a batch of ranks for Undo); the audit fixes #1464 and the fixes of #1430 to #1437 (heat and cold shape and zero, same augments are not written again, a research key held twice, stack size of ids that left the catalog, own-save path with a relative folder, the column read at load) |
| 2 Readers and server routes | The Sunstroke line of the summary (#1460), the Ice tile (#1488, #1495), the hidden catalog item (#1461), three new static files and two new picture folders in `internal/web/server.go`; no new request route |
| 3 Page | The Skills tab (#1466, #1485), the shared give-item picker (#1490), the shared search normaliser (#1462, #1501), the Skin studio slice 1 (#1484: `skin-boot.js`, `skin-studio.js`), the category rails (#1416), row and item picture fallbacks (#1496, #1497), the Config tab layout (#1502), the Augments card reveal (#1477) |
| 4 Pictures and documents | Neutral names for the shipped item and row pictures (#1474), skill pictures, the two hub pictures of the Saved map as the project's own renders (#1500), three design mocks, the register of 2026-12-02 |

## Method

The range was read as one diff, pictures left out, in the order of the table above, from eight angles:

- every hunk with the function around it (inverted conditions, off-by-one, a missing value, a swallowed error, zero read as nothing, the wrong variable);
- removed behaviour (every guard, check or test that went: where the rule holds now);
- the callers of every changed function;
- reuse, simplification, cost, symptom or cause, and the repository's own rules (`CLAUDE.md`, `docs/control-removal.md`, the public-text rule).

Every candidate was read again in the code at `b5c297ce` with its callers before it was filed, and compared with the register of 2026-12-02 and the open issues (#1424, #1437, #1446, #1450, #1451, #1455 among them), so nothing already filed is filed again. One finding (TAU-L3-2026-12-04-11) was confirmed with a probe test run on a separate test machine from a scratch commit that is not merged; the others are traced by reading and say so in their issues. The issue texts were run through `cmd/publictextcheck -items` before filing. Single-player only. **Nothing was fixed by this review.**

The finding numbers go on after R3-10 of `docs/audit/2026-11-16-delta-audit-L3-register.md`, with the prefix of this register: TAU-L3-2026-12-04-11 to -18.

## Result

| Severity | Count |
|---|---|
| Critical | 0 |
| High | 0 |
| Medium | 1 |
| Low | 7 |
| Total | 8 |

No finding loses the game's data through the editor's own actions or opens a path from outside the machine. The Medium finding is in the new layout guard: a statement typed in the database console and kept in the queue is put back onto a table layout the editor does not know when it starts with WITH or has a comment between its keywords, which is the write the guard was added to refuse.

## Findings

| Id | Severity | Kind | File and line | What is wrong | Issue |
|---|---|---|---|---|---|
| TAU-L3-2026-12-04-11 | MEDIUM | correctness (write path, put-back) | `internal/save/layoutguard.go:20`, `:29`, `:116`; `internal/save/journal.go:178`, `:779` | The guard finds an INSERT only in the plain form (`insert into`, `insert or X into`, `replace into`, white space between). The journal also keeps a statement that starts with WITH and one with a comment between the keywords; put back, they are not guarded and the row is written onto the unknown layout. Confirmed by a probe: four forms applied, the two plain forms refused. | [#1505](https://github.com/Project-Arrakis/tabr-tau/issues/1505) |
| TAU-L3-2026-12-04-12 | LOW | interaction (page over a write path) | `internal/web/static/app.js:1665`, `:1464`, `:205` | A Max that changes nothing (a second press, or a tree already at its highest rank) clears the Undo offer of the earlier action although the save still holds what that action set. | [#1506](https://github.com/Project-Arrakis/tabr-tau/issues/1506) |
| TAU-L3-2026-12-04-13 | LOW | removed control (process, documents) | `internal/web/static/app.js:4464-4471`, `:1456`; `docs/control-removal.md`; `docs/design/feature-inventory.md:183` | Reset all skills went from a typed phrase to a plain question with Undo (said in the changelog). The "replaced by" statement of the register and the document correction that `docs/control-removal.md` asks for are missing, and the Undo lives in the page only: it is gone after a reload. | [#1506](https://github.com/Project-Arrakis/tabr-tau/issues/1506) |
| TAU-L3-2026-12-04-14 | LOW | interaction (scope of a write) | `internal/web/static/app.js:1460`, `:1637`, `:1674`, `:4472-4477`; `internal/ops/reset_skills.go` (`inSkillScope`) | With the School keys card hidden, Max of a school, Max all and Reset all still change the six key rows of each school; the cost, the result count and the school header include them, and the sentence that said so is on the hidden card. After a reset no control sets one key back. | [#1506](https://github.com/Project-Arrakis/tabr-tau/issues/1506) |
| TAU-L3-2026-12-04-15 | LOW | wording (safety message) | `internal/save/schemanote.go:13`, `:121`; `internal/web/static/app.js:906` | The note about a save whose tables differ still says "You can keep editing" and points to the backups; since the guard, edits that add rows to those tables are refused with another sentence. The two disagree. | [#1507](https://github.com/Project-Arrakis/tabr-tau/issues/1507) |
| TAU-L3-2026-12-04-16 | LOW | correctness (page) | `internal/web/static/app.js:1556`; `internal/web/static/app.css:1038-1040` | The More actions of the Skill points card are folded when the card is drawn at 760 px or less; widened, the style sheet hides the only control that opens them, so the four actions cannot be reached until the card is drawn again. | [#1508](https://github.com/Project-Arrakis/tabr-tau/issues/1508) |
| TAU-L3-2026-12-04-17 | LOW | correctness (page, display) | `internal/web/static/app.js:260-262` and the lists that use it | A filter of punctuation only has an empty key and matches every row while the page counts it as a filter; the run-together match removes the border between fields joined by spaces. | [#1508](https://github.com/Project-Arrakis/tabr-tau/issues/1508) |
| TAU-L3-2026-12-04-18 | LOW | upkeep | `internal/web/static/app.css:352`, `:383-400`; `internal/web/static/app.js:1578-1592`; `internal/ops/skills.go:376-383`; `internal/ops/reset_skills.go:13`; `internal/skills/trees.go:112` | One style rule 18 times, counts made by changing a global, search keys made again for every row on every keystroke, one school check in three places, a stale comment. No wrong behaviour today. | [#1509](https://github.com/Project-Arrakis/tabr-tau/issues/1509) |

Labels: every finding issue has `audit`, a `severity:*`, one `cat:*` and a priority (`p2-next` for the Medium, `p3-later` for the Low ones). The findings are grouped: one issue for each group, five issues for eight findings.

### TAU-L3-2026-12-04-11, the evidence

The probe was a copy of `TestAConsoleStatementIsGuardedWhenItIsPutBackButNotWhenItIsTyped` with six statements. Each was typed through `Mut.ExecContext` with the journal on; the file was then replaced by one whose `items_id_sequencer` has one more column, and the journal was restored.

| Statement | Put back | Rows afterwards |
|---|---|---|
| `insert into items_id_sequencer(next_id) values (5)` | refused, conflict names the table | 0 |
| `replace into items_id_sequencer(next_id) values (5)` | refused, conflict names the table | 0 |
| `with v(n) as (select 5) insert into items_id_sequencer(next_id) select n from v` | applied | 1 |
| `insert /* c */ into items_id_sequencer(next_id) values (5)` | applied | 1 |
| `insert -- c` (line end) `into items_id_sequencer(next_id) values (5)` | applied | 1 |
| `insert or /* c */ replace into items_id_sequencer(next_id) values (5)` | applied | 1 |

Every INSERT of the editor's own code has the plain form, and `TestTheGuardAcceptsEveryProductionInsertTargetOfEveryKnownLayout` holds, so only a statement typed in the database console takes this path.

## Candidates not filed

Raised, checked, and left out because they are already tracked, documented or decided:

- Undo of a Max or Reset restores ranks and not the stored points: #1424 (item 2). The unused school icons of the rails: #1424 (item 1).
- An item the pickers hide (#1392) is still given when its id is typed in full: on purpose, the tests say so (`TestGiveItemStillWritesBloodMarksByIdAsBefore`, `web-tests/hidden-blood-marks-1392.test.mjs`).
- A statement typed in the database console is not guarded when it is typed: on purpose, documented in `layoutguard.go` and tested.
- An UPDATE or DELETE onto a table of an unknown layout is not guarded: on purpose, documented in `layoutguard.go` (they name the columns they use).
- `KnownLayoutForTests` and `tableHasColumnFor` are test seams in shipped files: the repository's convention (`RealOwnSaveCheckForTests`), and a test fails when production code calls the first.
- The earlier versions of the two hub pictures, made from a third party's map tiles, are gone from the current files but stay in the history of the repository: said in `docs/art-notice.md`; rewriting history is the owner's decision and was not asked for.
- The picture names of the design mock under `docs/design/mock/skills/`: #1446.

## Checked and found fine

**Layout guard (#1463), apart from finding -11.** Every INSERT of the editor's own code goes through `Mut.Exec` (the wrappers of `baseremove.go` and `ops.go` included); nothing writes rows through the transaction beside it except the JSON check's own temporary table. The layout read is hashed and kept with the edit once for each table; the put-back checks it before the INSERT runs and compares the hash, a journal of an earlier version gets the read when its INSERT runs, and the read is left out of the dependence between failed edits. A table the save does not have and a table no known layout has are not refused, as documented. The refusal is the read-only error, so a caller cannot take it for a conflict.

**Skills requests (#1466).** The batch of ranks checks every id against the catalog and every rank against its range before the edit; with the points charged, the raises that cannot be paid yet run after the lowerings, and a batch that is affordable as a whole cannot fail in the second pass (the unspent points only fall towards their final value). Max with the points charged refuses before the first write when they are short; its cost is what the per-skill write takes. A tree needs one of the five schools, a reset needs all schools or one tree, and the count the person confirmed is compared for the same scope. The page's counts for a tree, a school and all are the server's (known rows with points). Undo reads the skills again before it writes and is dropped by Discard, Reload, Restore and the page's own refresh.

**Audit fixes.** Heat and cold: the zero's type is decided by the statement on the file it writes, the shape read treats a whole number and a real as one kind, and a journal kept before the change still replays with its own statements. Augments: the skip needs the same ids in the same order with the same stored grade and rolls, never skips a removal from stats it could not read, and an edit that wrote nothing is not listed. Research: a key held twice is refused when any entry is one the editor does not act on, in both Unlock paths. Stack size: an id that left the catalog and still has a volume holds one again. Own save: a relative folder in the environment counts as the game's own tree (fails closed).

**Readers and routes.** No request route was added. The three new static files have fixed content types and the two new picture folders are listed from the build, never from the request. The Sunstroke flag is read from the JSON type, so text that reads "true" is not a flag.

**Page.** Skill, row and item picture file names come from fixed tables and are matched against a strict pattern (`sk-NNN`, twelve hex digits); ids are looked up as own keys only. The attribute name `catRail` writes with `raw` is one of three literals (the fix of #1451). The Skin reader (`skin-boot.js`, read in full) rebuilds a skin from known keys, sets only listed custom properties through the style object, checks every value a last time, and reads the browser's storage through the same reader; the content security policy is unchanged. Save text goes through the escaping template or `textContent`.

**Pictures.** 2,140 picture files in the range: 1,976 renames to content-hash names, 108 new (107 skill and school pictures, one glyph), 54 removed, 2 changed (the hub pictures, both smaller than before). Largest shipped picture folders: item pictures 5.5 MB in 1,239 files (largest 128 KB), row pictures 1.3 MB, skill pictures 0.6 MB. The art notice, the manifests and the third-party notices name the game's own textures or the project's own renders as the source of every one; no shipped file names a third party's pictures as a source, and the tests of `internal/web` pin those sentences.

## Not covered

- No test suite was run except the one probe; CI ran the suites on each merge. Nothing was tried in a browser or in the game: the page findings (-12, -13, -14, -16, -17) are traced from the script and the style sheet only.
- `skin-studio.js` (625 lines) was scanned for the places where text could become markup or leave the page (none found) and for its calls into the reader; it was not read line by line. The contrast rules of `skin-boot.js` were not compared with the palette generator they are the twin of.
- The tests added in the range (about 6,500 lines) were read only where a finding touched them. Whether the hygiene walk over the working folder should read tracked files only was not followed up.
- The three design mocks (`docs/design/mock/`), the picture manifests' entries and `scripts/neutral-picture-names.mjs` beyond one reading were not reviewed for more than provenance and file names.
- Whether the three layouts the guard knows match the tables of every save the game writes (a save the game migrated compared with one it made new) cannot be told from the repository; the guard fails closed when they do not.
- The open pull requests #1498 and #1499 were not merged when this review ended and are not part of it.
- The kit and design modules were not changed in the range and were not read.
