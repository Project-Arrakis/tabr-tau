# Findings register, 2026-11-30: delta audit L2 of the editor (tabr-tau)

Tracking issue: [#1283](https://github.com/Project-Arrakis/tabr-tau/issues/1283). Layer: **L2** (implementation audit through the eight hats), under `docs/decisions/2026-11-14-audit-cadence-and-no-peer-review.md`. Format and id scheme of `2026-11-16-delta-audit-L2-register.md` (#809); ids continue from R2-06.

Base: `981af62` (the head of the 2026-11-16 L2 range). Range: `981af62..03c67e7` (main on 2026-11-30), 178 first-parent commits. The first part, `981af62..0eb4812` (145 commits), was read by the 2026-11-25 delta register (`2026-11-25-delta-audit-register.md`, #1224, findings D-01 to D-06); it is not read again line by line here, but its fixes and open findings were checked for regressions and for interactions with the later code. The second part, `0eb4812..03c67e7`, is 33 merged pull requests (#1217 to #1281), 135 files, about 7,500 lines added and 700 removed, and is read in full below.

## Pull requests and risk

Risk classes: **High** writes to a save or a file outside the repository, or changes the live-save gate or a CI control; **Medium** changes what a write targets or a guard on the page; **Low** page text, layout, reads; **docs** documents only.

| PR | What | Risk |
|---|---|---|
| #1220 | Box scan: a base named DD-n is not a box; preflight shows the box warnings | Medium |
| #1217 | layout-roll clears the Deep Desert markers (#1216) | High (save write) |
| #1226 | CI: race test limit 40 minutes, go job 80 | Low (CI) |
| #1224 | Delta audit register 2026-11-25 | docs |
| #1223 | layout-roll vet: set a layout for vetting, record pass or fail (#1222) | High (Game.ini write) |
| #1228 | Prune old layout-roll and manual backups, keep the newest 8 (#1227, D-05) | High (file removal) |
| #1237 | Player > Admin: remove the Repair card | Low |
| #1239 | Safety texts where the click is (#1238) | Low |
| #1241 | Player > Vehicles: a row opens its details, one list, one cargo line | Low |
| #1247 | Vehicles: durability against the full value a repair uses (#1243) | Low |
| #1246 | Three leftover confirm and tooltip texts (#1240) | Low |
| #1244 | Docs: layout roll known limitation (#1242) | docs |
| #1250 | layout-roll: lock layout-roll.json itself (#1201) | High (state file) |
| #1252 | Move Reserve: one volume rule for the plan and the read-back | High (save write) |
| #1254 | layout-roll: never go on without the locks; vet takes the record lock (#1209) | High (locks) |
| #1255 | Recycle base refuses a non-empty Reserve by default; journal version 3 (#1208) | High (save write, journal) |
| #1258 | Stored vehicle texts (#1257) | Low |
| #1259 | Docs: evidence for items removed by the entitlement check (#801) | docs |
| #1260 | Automatic pass writes at the main menu with the game open (#499) | High (gate) |
| #1248 | Bump actions/setup-go 7.0.0 to 7.1.0 | Low (CI) |
| #1264 | Texts no longer say a write waits for the game to close (#1261) | Low |
| #1265 | Landsraad: "Will be refused" for two lines on one track only with a mission with experience (#1245) | Medium |
| #1267 | Bump modernc.org/sqlite to 1.63.0, notices | Medium (dependency) |
| #1263 | Move Reserve: free volume of a box over its limit, plan slack at the edge (#1251, #1253) | High (save write) |
| #1266 | The countdown's automatic pass reads the save file again first (#1262) | High (save write) |
| #1271 | Repair every base: base backups named in texts; test guards #815 (#851) | Low |
| #1272 | Landsraad raises refused after dropped notes: status and banner (#835) | Medium |
| #1273 | Player > Bases: an inventory group keeps the list's offset (#862) | Low |
| #1278 | Automatic pass: an empty flush says nothing is waiting (#866, #1270) | Medium |
| #1274 | Remaining save-write texts that said it waits for the game to close (#1268) | Low |
| #1277 | An empty flush gives the route answer no outcome (#826) | Medium |
| #1276 | Journal of another version: "may already be in the file", notes handed over (#1256) | High (journal, notes) |
| #1281 | Pass-only queue status: the overview test reads the gate (#857) | Low (test) |

Totals: 11 High, 6 Medium, 13 Low, 3 docs. Open and read, not merged, so not in the range: #1282 (keep-alive watch through a restore and through Flush's steps before the write, #860).

## Method

`git log --first-parent 0eb4812..03c67e7` and the diff of each pull request were read at `03c67e7`, with the callers of every changed write path: `internal/save` (`journal_version.go`, `journal.go` restore and incomplete paths, `notes.go`, `flush.go`, `save.go` commit, `DiscardIfClean`, `Restore`, `durable.go` gate, `spsession.go`, `gameproc.go`, `filetime.go`, `lock.go`, `prunetagged.go`, `backupnow.go`), `internal/web/server.go` and `launchpass.go` (the pass at launch, its countdown, its retries, Run the automatic pass now, the empty flush, `outcomeOfFlush`), `internal/ops` (Move Reserve and `giveupto.go` volume rules, Recycle base options, Landsraad grant preview, paid record, take-back and board read, `ddmarkers.go`, vehicle details), `internal/layoutroll` (`markers.go`, the lock order of `roll.go` and `vet.go`, the Game.ini write of `vet`), `cmd/tabr-tau` (`movereserve.go`, `main.go` help), the page code (`app.js`: banner, status, outcomes, Landsraad grant, vehicles) and the workflows. The decision record `docs/decisions/2026-11-27-menu-is-writable-for-every-write.md` was taken as settled: the main menu is writable for every write, and no finding here asks a write to wait for the game process. Open issues were searched before filing. Everything was traced by reading; no test suite was run and nothing was tried in the game or a browser. Single-player only. **Nothing was fixed by this audit.**

## Result

| Severity | Count |
|---|---|
| Critical | 0 |
| High | 0 |
| Medium | 1 |
| Low | 3 |
| Total | 4 |

No finding loses the game's data or opens a path from outside the machine. The medium finding is a public-text rule breach that the automated check cannot catch.

## Findings

| Id | Severity | Hat | File and line | What is wrong | Issue |
|---|---|---|---|---|---|
| R2-07 | MEDIUM | privacy and public text | `internal/layoutroll/vet.go:603`; `docs/help/deep-desert-layout-roll.md:44`, `:54`; `CHANGELOG.md:59`; `internal/layoutroll/vet_test.go:68` | The third check printed by `layout-roll vet N`, its help and its changelog entry name a tool that is not public. The public-text check allows the word because it is also a game word. | [#1284](https://github.com/Project-Arrakis/tabr-tau/issues/1284) |
| R2-08 | LOW | correctness, UI text | `internal/web/static/app.js:695`; `internal/ops/landsraad.go:217`, `:231-233`; `internal/ops/landsraad_takeback.go:326-327`, `:347-350` | The banner added by #1272 says a tier removal still goes through after notes were dropped. The board read still previews the take-back the record vouches for; the write vouches for nothing. Unfill chosen is refused as a conflict on every retry, and a tier removal is written but keeps the rewards the question said it takes back (D-03 of 2026-11-25, now contradicted by a page text). | [#1285](https://github.com/Project-Arrakis/tabr-tau/issues/1285) |
| R2-09 | LOW | write path (rule), docs | `cmd/tabr-tau/movereserve.go:29`, `:70-73`; `cmd/tabr-tau/main.go:54`; `docs/recycle-a-base.md:124` | A real `move-reserve` run refuses while any game process exists ("Close the game and run this again"), against the main-menu rule of #499. The write already goes through the gate. A fix must keep the save observed for the quiet period first. | [#1286](https://github.com/Project-Arrakis/tabr-tau/issues/1286) |
| R2-10 | LOW | docs | `docs/back-up-and-remove-a-base.md:15`; `docs/recycle-a-base.md:44`, `:106`; `docs/help/deep-desert-layout-roll.md:100`; comments in `internal/ops/movereserve.go:35`, `baseimport.go:48`, `kit.go:16`, `internal/web/basebackups.go:54`, `server.go` (about `:812-830`) | Guides still say an edit is queued, or the write path refuses, "while the game runs"; one page contradicts its own step 1. Other places than #1261 and #1268. | [#1287](https://github.com/Project-Arrakis/tabr-tau/issues/1287) |

## Hat coverage

| Hat | Covered | Findings |
|---|---|---|
| Security | New SQL (`ddmarkers.go`: constant statements only; box scan: placeholders; recycle options), new routes and answers (`pruned` names only), page sinks (new banner and vehicle rows go through the escaping `html` template), lock files, workflow pins | none |
| Privacy and public text | Added lines of docs, help, CHANGELOG, README, program output, tests and commit messages of the range: names of non-public tools, personal paths, account ids, AI attribution | R2-07 |
| Write-path safety | Journal version 3 and another version's journal (#1255, #1276), notes with `Again`, the countdown's re-read (#1266), the gate as one rule (#1260), Move Reserve volume (#1252, #1263), Recycle base options (#1255), marker clearing (#1217), backup pruning (#1228), locks (#1250, #1254), `move-reserve` | R2-09 |
| Correctness | Empty flush (#1277, #1278), `outcomeOfFlush`, the Landsraad grant preview (#1265) against `grantRaise`, the dropped-notes state (#1272) against the take-back, vehicle durability against the repair rule | R2-08 |
| Concurrency and races | `DiscardIfClean` under `flushMu` and `mu` before the pass; the empty flush when another flush wrote the pass's edit; `keepWatching` with the one gate (takes none of the save's locks); lock order save then record in `vet`; #1282 (open) watch start and stop around `commit` and `Restore` | none |
| Error handling | Countdown re-read failure (waits, names the reason through `ShortError`), pruning errors (logged, never fail the backup), marker write not confirmed (file compared, read back afresh) | none |
| Tests and CI | Tests named by the decision record exist; tests of each write-path pull request read against their claims where a finding touched them; CI on `41bdd3c8` green, `03c67e7` running when read; action pins (setup-go 7.1.0 by SHA); every commit of the range came from a merged pull request | none |
| Docs and CHANGELOG | CHANGELOG entries of the range against the code, README, SECURITY.md, the decision record, the live-save gate design note, the guides | R2-10 (and the docs parts of R2-08, R2-09) |

## Checked and found fine

**One gate for every write (#1260).** `UnattendedStateFor`, `GateState`, `CheckGameNowFor`, `gateFor` and `onlyPassEditsLocked` are gone with no caller left; `Save.gate`, `Flush`, `commit`, `installBlob`, the status, the overview, Check again, the retries and the countdown all ask `GameStateFor`. Every check inside the gate is unchanged. The decision record, README, SECURITY.md and the gate's design note say the same, and the tests the record names exist.

**The countdown's re-read (#1266).** Only the unguarded pass at launch reads again; `DiscardIfClean` refuses while anything is queued or held and does not drop a write that could not be read back (the unverified write keeps the queue dirty). A read that fails arms the wait without writing; Cancel and the retry generation are unchanged. The read does not clear the notice of a journal set aside at start.

**Empty flush (#1277, #1278).** `Flush` returns a zero time only when nothing was pending; every other path sets it. The route answer then carries no outcome and the page falls back to its status poll; the pass says nothing is waiting.

**Journal of another version (#1255, #1276).** Version 3 sets aside every version-2 queue, so a recycle queued before #1202 cannot be put back. A version-2 journal whose write landed hands over the notes of the written edits (marked `Again`) and lists only the rest; one that cannot tell says "may already be in the file". Notes that arrive with `Again` merge without replacing, and the paid ground is still held to the reward rows the save shows (`trustedPaid`), so a raise whose write did not land is not under-paid. The incomplete-mark path reads notes of versions 2 and 3.

**Move Reserve (#1252, #1263).** The plan's slack (0.9 of the read back's) never accepts what the read back refuses; a box over its limit takes no stack with a volume; the phrases for free volume never show a negative number. A base totem named DD-n is not a box.

**Recycle base (#1255).** The zero value of `RecycleOptions` refuses a Reserve that holds stacks; only the layout roll sets `AllowNonEmptyReserve`. A queued recycle is put back only when its reads (including the Reserve count) hash the same on the newer file.

**Landsraad (#1265, #1272).** The page's `track_problem` rule matches `grantRaise` (refused only when a mission with experience is written). `notesDropped` is in the state the page polls.

**Backups (#1228, D-05).** `pruneTagged` touches only regular files whose whole name is this save's backup of that one kind, keeps the newest 8 and the one just taken, removes nothing younger than 7 days by name or file time, never follows a link, and never fails the backup.

**Layout roll (#1217, #1223, #1250, #1254).** The marker statements are constants and touch the Deep Desert only, with counts read back inside the edit and from the written file; an intent note is written before the save. Strict locks refuse when no lock file can be made; `vet` takes the save lock then the record lock and reads `Game.ini` only after both. The roll is switched off by the operator; the code was read as it stands.

**CI and dependencies (#1226, #1248, #1267).** Actions stay pinned by SHA; the job limit stays at twice the per-binary limit; the notices name the new SQLite module version; no other module moved.

**Open pull request #1282.** The watch is started after Flush's gate and stopped just before `commit` starts its own; `Restore` defers it under its locks; `gate()` takes none of the save's locks. No finding.

## Observations, not filed

- `docs/research/2026-11-25-removed-items-entitlement.md` (#1259) lists the SHA-256 and the time-stamped names of four backups of a private save. A hash says nothing about the content and the page was published on purpose; it is noted because the 2026-11-25 register listed save hashes among what public text should not carry.
- `outcomeOfFlush` answers "queued" for a flush that put the queue back and found nothing left to write (`Saved` false, `Queued` 0). Reaching it needs a put-back whose edits all change nothing; not seen in practice.
- `docs/roadmap.md:53-54` still ranks #499 (closed) as open work. The roadmap is a dated snapshot.
- Of the 2026-11-25 findings: D-05 is fixed by #1228; D-02 is now said in the refusal and the banner (#1272); D-01, D-04 and D-06 are unchanged; D-03 is filed as R2-08 because a page text now contradicts it.

## Not covered

- `981af62..0eb4812` beyond regressions and interactions: the Command Center display code and its web tests of that range were not read again (the 2026-11-25 register covers them).
- `internal/layoutroll/vet.go` was read for its locks, its refusals and its `Game.ini` write, not line by line; `scripts/layout-roll-task.ps1` was not read.
- No Go, race or web test was run, nothing was run in a browser or in the game; CI ran the tests on each merge.
- L3 (the whole-diff review) is a separate layer and is not part of this register.
