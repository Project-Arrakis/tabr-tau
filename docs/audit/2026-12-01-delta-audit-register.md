# Delta audit register, 2026-12-01: the editor (tabr-tau)

Tracking issue: [#1323](https://github.com/Project-Arrakis/tabr-tau/issues/1323). Layer L2 (correctness, security and privacy). Single player only.

Baseline: `b2f7a4e0`, the head that `docs/audit/2026-11-30-delta.md` read (that register was merged as `e05d90ce`, pull request #1319). Head: `origin/main` at `f6c9f714`. `git log --first-parent b2f7a4e0..f6c9f714` lists 6 commits: five changes and the register itself. `b2f7a4e0` (#1303, Unlock all listed) was read by the earlier register with no finding and was read again here.

Method: reading the diff of every commit in full, with the code it calls at the head, and runs in a detached worktree of `f6c9f714`. Nothing was run against a real save, a real `Game.ini` or the game, and no window was opened. What was run is listed under "What was run". Nothing is fixed by an audit.

## Result

1 finding, Low (documentation). No write path in the range lacks a guard: the one write path that changed (#1166, the `Game.ini` edit of the layout roll) writes less than before. No public-text leak was found: the added lines and the commit messages of the range were searched for reserved names, profile paths and account ids, and none was there.

| Id | Issue | Severity | Category | Priority | Status | What |
|---|---|---|---|---|---|---|
| TAU-D01-1 | [#1324](https://github.com/Project-Arrakis/tabr-tau/issues/1324) | Low | documentation | p3-later | open | `internal/notices/THIRD-PARTY-NOTICES.md:456` (the notices embedded in the program) and `README.md:224` still say that the map has 62 marker pictures copied from the console. The folder holds 98: the 36 added by #1307 and #1314 are the game's own interface textures, read from the installed game's files, and only `docs/art-notice.md` and the art manifest say so. |

## Commits read

| Commit | What | Risk | Notes |
|---|---|---|---|
| `f6c9f714` | layout roll: `Game.ini` must have the layout line; the built-in copy is never written (#1166, pull request #1321) | High (the `Game.ini` write) | See "The refusals of #1166". No finding. |
| `b75a094c` | Live map: each vehicle marker gets the picture of its kind (#1318) | Low | The map answer carries `kind`, a short key from the vehicle catalog, and still never the class. See "The vehicle kind". No finding. It fixes TAU-D30-1 of the earlier register (#1318, open until it is checked in the game). |
| `39ff70a9` | Live map hub maps: a picture and the game's name for every marker type (#1314) | Low (art records) | 32 pictures. See "The art records". Finding TAU-D01-1. |
| `9b270dd7` | Live map: pictures for the base totem, landmark, House Tseida control point and radiation hazard (#1307) | Low (art records) | 4 pictures. Finding TAU-D01-1. |
| `b50f3520` | Live map: the helper points are named and hidden, Agave Seed is a plant, Brittle Bush has its picture (#1313) | Low | Page only. The names are fixed tables looked up with `Object.hasOwn`; the helper layer starts hidden and its rows stay in the table. No finding. |
| `b2f7a4e0` | Customizations: Unlock all listed, `ids` argument (#1303) | High (save write) | Read again: the list is 1 to 1000 strings of the template id shape, an unknown id refuses the whole request inside the edit, and the edit goes through the same `Mutate`, gate and journal. No finding, as before. |
| `e05d90ce` | Docs: the earlier register | docs | |

## The refusals of #1166

`SetIndex` no longer adds the line: a text without it is `errNoLine`, and the built-in copy (`worldlayouts-line.txt`) is only counted (`knownLayouts`), for `vet list`.

- **A roll and `--set N`** (`Roll`, `internal/layoutroll/roll.go`): the refusal comes after the two locks and the reading of `Game.ini` and of the record, and before the vetted list, the weekly guard, the game check, the save check, the backup and the write. A run that holds the save's lock records it in the state file (`saveRun`); a run without a save writes one line to `layout-roll.log`; a dry run writes nothing. The error wraps `errNoLine` and starts with "not changed: ".
- **`vet N`** (`VetSet`, `vet.go`): refused after the locks and before the count of layouts, the game check, the backup and the write.
- **A `Game.ini` that does not exist** reads as an empty text, so it is refused the same way and is not created.
- **`vet list`** still works and says that a roll and `vet N` refuse until the line is there.
- If either early refusal were lost, `SetIndex` would still refuse (a second layer), but the roll would then return the bare error with no record in the state file, and `vet N` an error that does not wrap `errNoLine`; the tests see both (mutations below).

The help page (`docs/help/deep-desert-layout-roll.md`, "The line in Game.ini"), the embedded notices (the entry of `worldlayouts-line.txt`) and the CHANGELOG entry say what the code does. Two branches are now dead and harmless: `if existed` before the backup in `Roll` and in `VetSet` is always true, because a missing file is refused earlier (#1322 already lists them). Not filed.

## The vehicle kind

`vehicleKindKey` (`internal/ops/places.go`) gives the catalog's class key in lower case for a blueprint the vehicle catalog lists, `assaultornithopter`, `sandcrawler`, `treadwheel`, `buggy` or `sandbike` when the blueprint name holds one of them, and `""` for anything else (also for a class that is missing: `shortClass(nil)` is `<nil>`). The page looks the key up with `Object.hasOwn` in its fixed table and draws the Sandbike for a key it does not know; a key such as `__proto__` is tested. The class is still deleted from the answer.

Considered and not filed: an ornithopter blueprint that the catalog does not list and that is not the assault one gets `""`, so the Sandbike picture, although the page has a plain `ornithopter` picture. Every ornithopter the game has today is in the catalog or is the assault one, and the label under the marker is right in any case.

## The art records

For each of the 36 pictures added under `internal/web/static/maps/icons/` a script compared the file with `docs/design/landsraad-command-center/art-manifest.json` (`markerIcons`, 4 entries; `hubMarkerIcons`, 32 entries) and with `docs/art-notice.md`: the byte count, the SHA-256 and the size in pixels of every file are the manifest's, every file is named in the notice, no added file is missing from the manifest and no manifest entry is missing a file, every marker type of the manifest maps to its file in `LM_ICONS`, and every file has its rule in `app.css`. The two clinics share one file, as the notice says. `TestMarkerIconsMatchTheArtManifestAndTheNotice` and `TestEveryLiveMapIconNamedByThePageIsEmbeddedAndStyled` pin the same. #1318 adds no picture.

What was not brought along is the older text in the embedded notices and the README: TAU-D01-1.

## Mutations

Each line was changed in the worktree, the named tests were run, and the file was put back with `git checkout`.

| Mutation | Result |
|---|---|
| `vehicleKindKey`: an unknown class gives `sandbike` instead of nothing | caught |
| `vehicleKindKey`: `assaultornithopter` taken off the list of names | caught |
| `LiveMap`: `kind` not set; `class` not deleted | caught, both |
| `Roll`: the early refusal for a missing line removed | caught (the state file and the log line) |
| `Roll`: the refusal no longer recorded in the state file | caught |
| `VetSet`: the early refusal removed | caught |
| page: the helper layer not hidden at first; the helper group rule removed | caught, both |
| page: every vehicle gets the Sandbike; the page reads `class` instead of `kind` | caught, both |
| page: the hub names table not used | caught |

## What was run

- `go test -p=2 -count=1` (GOWORK=off, at Idle priority) of `./internal/layoutroll`, `./cmd/tabr-tau`, `./internal/ops`, `./internal/web` and `./internal/notices` at `f6c9f714`: all pass.
- `node --test` of the four web tests of the range (`livemap-hub-icons-1314`, `livemap-icons-1307`, `livemap-labels-1313`, `livemap-vehicle-pictures-1318`): 12 tests pass (with the UI fixtures made by `TestDumpUIFixtures`).
- The 12 mutations above (7 of Go code, 5 of the page): all caught.
- The script that compares the 36 added pictures with the manifest, the notice, the page's table and the stylesheet.
- A search of the added lines and the commit messages of the range for reserved names, profile paths and account ids.

## Not covered

- Nothing was run in the game or in a browser: the pictures were not looked at on the map, and the layout roll was not run on a real `Game.ini`.
- `scripts\layout-roll-task.ps1` (the weekly task) was not read again; it did not change in the range.
- Whether the game itself ever drops the layout line from `Game.ini` was not measured (#1322 asks for that check).
