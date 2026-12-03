# Importing a Solido blueprint from a file: mirror the console

Date: 2026-12-02. Design note for #1348 (refs #475, #493). No code was written, no save was opened, nothing was posted or fetched. The console's code was read, read only.

Operator decision (2026-12-02): the import must do what the Dune Docker console does: the same file, the same meaning of an import, the same rows, the same refusals; the first build follows the
console's flow in three steps (section 3). So this note has one design, the console's, and a short list of the places where the editor has to differ and why.

Sources and tags. **[V]** verified in this repository's code or in a measured pair of game saves. **[C]** read in the console's code: `console/api/src/blueprints.js` (cited `bp.js:N`),
`blueprintSafety.js` (`safety.js:N`), `duneDb.js` and `server.js` (`duneDb.js:N`, `server.js:N`), `console/web/src/features/blueprints/BlueprintsPanel.tsx` (`ui:N`) and `docs/console/blueprints.md` (`doc:N`), from the
console's main branch at `ca3f4cd7` (v1.4.51); `bp.js` and `safety.js` are byte-identical to the older clone at `c73e6e64`. **[T]** only the game can answer.
The older research note is `docs/research/2026-10-28-base-export-import-from-console.md`.

## 1. Recommendation in one paragraph

**Mirror the console.** "Import a Solido blueprint" means: read the console's Solido file, put **one `BuildingBlueprint_CopyDevice` item in the character's backpack**, write the blueprint rows, and link the two.
It does **not** make a base backup. The editor already writes this shape today (Recycle base with the Solido box, `internal/ops/solido.go`), measured against a Solido the game itself made, so most of the writer exists.
New: the file reader and its hostile-file checks, the name and id rules, a route and a page. Estimate: engine M (about 400 lines of Go and 500 of tests, plus a small split of `applySolido`), route and page S to M.
The in-game result of an editor-written Solido is **not tried** (`docs/recycle-a-base.md:178-180`).

The research note's "no save holds a Solido" is out of date: the editor holds a measured **before and after pair** of game saves in which the game made a Solido of a Hagga base (2,141 pieces and 254 placeables
in, 2,133 and 251 out): `docs/recycle-a-base.md:150-161`, `docs/save-database.md:150, 1018`. (`save-database.md:2045` still calls the family "never seen with rows"; a docs fix for the build.)

## 2. Decided 2026-12-02

| # | Question | Decision |
|---|---|---|
| 1 | Placeable yaw column | The editor's **measured game rows**: file `ry` (yaw) goes to the column `transform_pitch`, file `rx` (pitch) to `transform_yaw` (D10). The in-game check can still flip it |
| 2 | `provides_stability` for a file without the field | The console's **39-name list**, with an entry in `internal/notices/THIRD-PARTY-NOTICES.md` (a **required deliverable of the build**, D9) |
| 3 | Claim types | Strip **only the console's two**, `Totem_Small_Placeable` and `Totem_Placeable`, compared case-insensitively after trimming (`safety.js:1-8`), with their pentashield rows. `TotemTemporary_Placeable` and any other `Totem*` type pass through, as in the console |
| 4 | Scope and shape of the first build | Follow the console's flow in **three steps** (section 3) |

## 3. The console's flow in three steps [C]

Plainly: **the console does not separate the three steps.** There is one operation, **import**, and it does all three in one database transaction.

| | Where | What the console does |
|---|---|---|
| API | `server.js:2081-2088` | The whole blueprint API is: list, export (one, bulk), import, delete, and a community install. **No route creates a blank Solido, and none assigns an item to an existing blueprint** |
| Import route | `server.js:7500-7525` | `POST /api/blueprints/import`: multipart `file` and `player_id` (a pawn id), 32 MiB cap, `JSON.parse`, calls `importBlueprint` |
| Community install | `server.js:7712-7730` | the same function, fed a catalog entry |
| One transaction | `bp.js:253` | `db.transaction(...)` around everything below |
| UI | `ui:209-300, 339-342` | one **Import** button; a capacity check for all files first (slots only, `ui:219-231`), one confirmation that says the player must relog, then one request per file, up to 10 files; a result with the safety adjustments |
| Delete | `bp.js:446-466` | removes the three child tables, the blueprint row and the item **together**; the UI says so (`ui:164`) |

Inside `importBlueprint`, the three steps are three statements in this order:

| Step | Statement (`bp.js`) | Rows written | Separate in the UI or API? |
|---|---|---|---|
| **1. Create the Solido replicator** | `295-301`, after the name (`254-269`), the backpack lookup (`272-277`) and the slot check (`279-288`), the position (`290-293`) | **one `items` row**: template `BuildingBlueprint_CopyDevice`, stack 1, quality 0, next position in the pawn's backpack, stats with `PlayerBlueprintId` = `!!bbp#0` and the name (`bp.js:52-55`) | **No.** There is no create-device route. The generic give-item can make a blank device (the catalog lists "Solido Replicator"), but the blueprint code never uses it |
| **2. Import the blueprint** | `303-308` (row), `313-323` (children) | **one `building_blueprints` row** (`item_id` = the new item, `player_id` = the pawn, map empty text), then `building_blueprint_instances`, `building_blueprint_placeables` (after the old-export repair, `109-124`), `building_blueprint_pentashields` | **No.** The file is read and checked first (`208-247`) and nothing is written before step 1 |
| **3. Assign the blueprint to the Solido** | `310-311` | **one `items` update**: the stats string is written again with the real blueprint id (`!!bbp#<id>`). The other half of the link, `building_blueprints.item_id`, is already set by the insert of step 2 | **No.** There is no assign route. The stats are rewritten only because the id is not known at step 1 |

So the operator's three steps are the console's three statements, but not three operations. A stop between them would leave a blank device whose stats name blueprint 0, or a blueprint with no item; the console avoids that
only by its transaction.

**How the editor exposes them: one guided flow, one Apply, three named steps. Not three buttons.** Reasons: (a) the console does not offer them apart; (b) the editor's rule is one edit per action, and a half state
(a device naming blueprint 0, or a blueprint row with no item) is a state the game might load; (c) the player gets exactly what the console gives. What the flow shows: the preview lists the three steps in order with their rows
("1. a new Solido replicator in your backpack, 2. the blueprint: N pieces, M placeables, K pentashields, 3. the replicator is linked to the blueprint, named X"), and so does the result. In the code the three steps are three
functions called in that order inside one `Mutate`, with one read-back at the end (`readBackSolido`). The generic Give and the recycle already cover "a blank replicator" and "a Solido of a base"; they are not new buttons of this feature.

## 4. The console's file and the rest of its import [C]

The file has no format name, no version, no owner. The import reads (`bp.js:208-247`): `name` (also `Name`, `blueprint_name`), `instances[]`, `placeables[]`, `pentashields[]`.

| Part | Fields the import reads |
|---|---|
| `instances[]` | `instance_id`, `building_type`, `x`, `y`, `z`, `rotation` (yaw), `provides_stability` (optional) (`bp.js:96-99`) |
| `placeables[]` | `placeable_id`, `building_type`, `x`, `y`, `z`, `rx`, `ry`, `rz` = pitch, yaw, roll (`bp.js:105`, comment `bp.js:102-103`; its own export `bp.js:381-393`) |
| `pentashields[]` | `placeable_id`, `scale[3]` smallint, the raw column values (`bp.js:193-205`); an entry with fewer than 3 numbers is skipped silently (`bp.js:196`) |

The file the console makes from a **standing base** (`duneDb.js:6459-6595`) has the same shape and extra top-level keys the import ignores: `base_id`, `name`, `base_type`, `owner_name`, `map`, `x`, `y`, `z` (the anchor),
`piece_count`, `placeable_count`. It has **no `provides_stability`**, writes placeables with `rx = rz = 0` and the yaw in `ry` (`duneDb.js:6573-6578`), and its positions are the world position minus the claim actor's
position with **no turn by the actor's yaw** (`duneDb.js:6507-6512, 6535-6548`). The strict reader must accept these extra keys by name.

The other rules of the import:

- **Online player**: a warning only (`bp.js:80-93`). **Name** (`bp.js:215-217`): `name`, `Name`, `blueprint_name`, the file name (without `.json`, `_` and `.` to spaces), the first piece's type, else "Imported Blueprint"; then `_`, `.`, `\`
  become spaces, trimmed, spaces collapsed. **No length limit.** Unique per player (`bp.js:254-269`): a trailing "(N)" is stripped, then "name", "name (2)", "name (3)" are tried against the blueprints whose `player_id` is the pawn.
- **Claim consoles** removed, with their pentashield rows (`bp.js:226-236`); nothing left after that and something was removed: refused "contains only a Sub-Fief claim console" (`bp.js:240-243`); nothing at all: refused (`bp.js:244`).
- **Backpack**: the pawn's first `inventories` row of type 0, by id, locked (`bp.js:272-277`); used slots (a count of items) at or above `max_item_count` (40 if null) refuse "Inventory full" (`bp.js:279-288`). **No volume check** (`doc:386-390`).
- **Pieces** (`bp.js:159-173`): transform `{x,y,z,rotation}`, `hologram` true, `health` 0, `provides_stability` = the file's value when present, else true when the type is in a list of 39 names (`bp.js:6-50, 97-98`).
- **Placeables** (`bp.js:176-190`): transform `{x,y,z,ry,rx,rz}`, `hologram` true. Old-export repair: when every placeable has `rx` and `ry` near zero and some `rz` is not, `rz` moves into `ry` (`bp.js:109-124, 317-319`).
- **Ids** (`bp.js:130-152`): non-negative integers only, otherwise filled; if any id is 0 **all are shifted by one**; a duplicate is an error; missing ids are filled from 1. A pentashield's placeable id goes through the same map
  (`bp.js:198`); an id not in the map is written as it is.
- **Numbers are not validated**: `x`, `y`, `z` and the rotations are pasted into an array literal as text (`bp.js:97, 105`).
- **Limits**: only the 32 MiB upload cap (`server.js:7502`); no count limit.

## 5. A Solido in the save: the measured game rows against the console's [V]

Schema: `docs/save-database.md:1000-1070`; `docs/evidence/single-player-schema-1-6-0-0.ddl.sql:81-123`. Rows the game wrote in the measured pair, and what `applySolido` writes to match
(`internal/ops/solido.go:483-557`, tested row by row by `solido_exact_test.go`):

| | The game's own Solido (measured) | The console's import | Same? |
|---|---|---|---|
| item stats | `FBuildingBlueprintItemStats` `[[],{"PlayerBlueprintId":"!!bbp#N","PlayerBaseBackupId":{}}]` | same, plus `BuildingBlueprintName` when a name exists (`bp.js:52-54`) | name key only the console's |
| `building_blueprints.player_id` | **null** (`solido_exact_test.go:207-208`) | **the pawn** (`bp.js:306`) | **differs** |
| `building_blueprint_map` | empty text (`solido.go:511`) | empty text | same |
| child rows | `hologram` 1 on every row, pieces `health` 0 | `hologram` true, `health` 0 | same |
| ids | pieces and placeables numbered **0 to n-1** | 0 shifted to 1, the rest kept, gaps filled | differs (labels only) |
| placeable angles | the yaw is in the column named **`transform_pitch`**, the pitch in `transform_yaw` (`save-database.md:1018`, `solido.go:520-523`) | file `ry` goes to array position 4 of 6 (named Yaw) | **conflict, see section 9** |
| origin | the base's **building actor**, turned by its yaw (`solido.go:23-24`) | a standing base's file: the claim actor's position, not turned | differs only for files made from a placed base |

Of the console's own candidates for its open crash report P34 (`doc:376-384`), the **hologram flag** and the **empty map** are exactly what the game itself wrote, so they are not the cause. What is left: types invalid on
the map, ids starting at 1, `player_id`, the name key, or the angle order.

## 6. What the editor refuses today, and why

| Place | What | Why |
|---|---|---|
| `internal/basefile/load.go:440-441` (Verify) | an `items` row with template `BuildingBlueprint_CopyDevice` in a base file: "its rows are not carried in a base file yet" | a stored Solido is an item **plus** four tables; `basefile.Tables` has no blueprint table (`basefile.go:93-117`), so the item would point at a blueprint that does not exist |
| `internal/basefile/console.go:69-80` | console file entries `bbp`, `BuildingBlueprintInstance`, `...Placeable`, `...Pentashield` | the same; the text "a save of this editor carries none yet" predates the measured pair and is stale |
| `internal/ops/baseexport.go:179-191`, `baseconsole.go:292-303` | export of a base whose storage holds a Solido | the export cannot carry the rows |
| `internal/basefile/refs.go:11` | knows `!!bbp#` but never remaps it | no blueprint ids in a base file |

These refuse the **base** file. A **Solido file** reaches none of them: it has no `entries[]` and no format name, so `basefile.Load` refuses it today as "not a base file". It needs its own reader. A Solido stored in a
chest travelling with a base file is a separate later step; this build does not touch these refusals.

## 7. The design: the console's flow, written in Go

Shape follows the base import (`internal/ops/baseimport.go:56-89`: load and verify, one `Mutate`, `dry` rolls back with a sentinel).

1. **Reader** (new package or a file in `internal/basefile`): strict parse of the console's JSON into plain structs, integer and float types; the whole file checked before anything is planned.
2. **Plan** in `internal/ops`: `PreviewSolidoImport` and `ImportSolido` build the rows once and run them through one writer; the preview is the real write rolled back, and it reports the three steps.
3. **Writer**: split `applySolido` (`solido.go:483-557`) into the three steps. Step 1 makes the item through `giveRowsInTx` (`ops.go:371`), always a **new** item (the console never fills a blank one; the recycle reuses a blank
   one first, `solido.go:396-410`) with stats naming `!!bbp#0`. Step 2 is `solido.go:511-535` taking `solidoRows` and the item. Step 3 is `withBlueprintStats` (`solido.go:460-479`, extended for the name key) and the
   update. The recycle calls the same step 2 and 3 code; `readBackSolido` (`solido.go:559-660`) reads every written row back as a digest.
4. **Route and page**: one preview call and one apply call (text in, hash back); a page with three labelled steps in the preview and the result (section 3).

Rows written, for one import (an import only adds):

| Step | Table | Rows | Source |
|---|---|---|---|
| 1 | `items` | 1 | new id from the game's `items_id_sequencer` through `giveRowsInTx`; backpack, stats as `bp.js:52-55` with `#0` |
| 2 | `building_blueprints` | 1 | id = `max(max(id), sqlite_sequence.seq) + 1`; `item_id` the new item; `player_id` the pawn; map empty text |
| 2 | `building_blueprint_instances` | one per piece | console id rule; `hologram` 1, `health` 0; yaw from `rotation`; stability per D9 |
| 2 | `building_blueprint_placeables` | one per placeable | console id rule; angles per D10; `hologram` 1 |
| 2 | `building_blueprint_pentashields` | one per entry | placeable id through the same map; scale as in the file |
| 3 | `items` | the step 1 row updated | stats with the real `!!bbp#<id>` and the name |

## 8. Where the editor has to differ from the console, and why

| # | Console | Editor | Why |
|---|---|---|---|
| D1 | Imports at once | **Preview first** (the real import rolled back; the three steps, counts and the final name shown), then Apply; Apply refuses if the file text changed since the preview (the kit route's hash, `internal/web/kits.go:137-160`) | the editor's rule for every import; the player carries what it writes |
| D2 | Piece and placeable ids kept, shifted by one if any is 0, gaps filled, duplicate refused | **The same rule** (ids are blueprint-local, nothing collides across saves). New: a pentashield naming a placeable not in the file **refuses the file** (the console writes the raw id), and ids are capped to a sane range. The **item id and the blueprint id are always new**, from the save's own counters | issue: "every id remapped"; the console's rule is mirrored where it cannot collide |
| D3 | Blueprint id from Postgres | `max(max(id), seq) + 1` read through the **guarded reader**, so a queued copy of the edit is put back only onto a file where the next number is the same (`solido.go:500-511`, test `solido_test.go:523`) | put-back safe |
| D4 | Loose JSON, numbers pasted into an array literal, no counts limited, 32 MiB | Text only (no path reaches the server), 16 MiB (`basefile.go:31-34`), one JSON object with nothing after it, unknown keys refused **except the console's known extra keys of section 4**, caps on every array (250,000 rows combined), every number finite and in range (positions, angles, scale 0 to `solidoMaxScale` 1000, `solido.go:51`), integer ids, plain text, the whole file refused on any failure and the row named | the issue's "hostile-file tests"; `bp.js:97, 105` shows what loose input does |
| D5 | Any `building_type` string is written | A type must be listed in the game's data: pieces in `catalog.PieceCost`, placeables in `catalog.PlaceableCost` (`internal/catalog/buildcosts.go:31-41`; read 2026-11-23, build 26592269: 752 piece types, 527 placeable types). Unknown refuses the file and names the type and the data build | the issue's "refuse anything the game's own data does not name". Cost: a patch that adds types refuses a good file until the data is refreshed |
| D6 | Name has no limit | Same sources and cleaning (`bp.js:215-217`); the upload's file name is sent by the page as plain text; **at most 80 characters, no control characters**; the same "(N)" rule, counted in the same transaction | the name is written into JSON in `items.stats` |
| D7 | Any player id | The target is the **save's only character**: the pawn for the item and for `player_id` (`player_state`, `o.player()`, `baseimport.go:64`); refused when there is none | single player |
| D8 | Writes while the server runs (a warning) | Only through the existing write gate (game closed or at the main menu, otherwise queued), after the usual backup, one edit | the editor's rule for every edit |
| D9 | `provides_stability`: the file's value, else the 39-name list (`bp.js:6-50`) | Same. **Required deliverable:** the list becomes a small data table in the repository **and** an entry in `internal/notices/THIRD-PARTY-NOTICES.md` (the console is MIT, RedBlink; the notice must say which table was taken and from which commit), with a test that the entry exists. Known weakness on both sides: 6 of the 39 names are not in the editor's piece data, and the data holds 87 foundation, pillar and column types, so a file without the field (every file the console makes from a standing base) gets a partial answer | no rule can be measured from a file; the measured rule needs `building_flags` |
| D10 | Placeable `ry` into array position 4 of 6 | `rx` pitch, `ry` yaw, `rz` roll keep their file meaning; **the yaw is written to the column the game's own rows use for it, `transform_pitch`**, and the pitch to `transform_yaw` (as `solido.go:520-523`) | decided 2026-12-02; the measured game rows (section 9, item 1) |
| D11 | Slot count only | The editor's give check: slot **and volume** (`solidoRoom`, `solido.go:442-458`). No room refuses by name and changes nothing; no fallback to the loadout | the editor never writes an item the game would refuse to hold |
| D12 | One or up to 10 files per click, one request each | **One file per Apply.** More than one file at a time is a later change | keeps the preview, the hash and the one edit simple |
| D13 | Writes the item's `#0` stats then updates them (step 1 and 3 as two statements) | The same two statements, in one transaction, and one read-back of the end state; the end state must have no `!!bbp#0` | put-back safe; a failed edit leaves the save as it was |

Everything else is mirrored: the item's stats string including the name key, `player_id` the pawn, empty map, `hologram` 1, `health` 0, the old-export yaw-in-`rz` repair (`bp.js:109-124`), the "only a claim console"
refusal, the two claim types, the name rules, the pieces' and placeables' transforms.

## 9. What the console's code settled, and what only the game can

**Settled by reading the console** (no longer unknown): the three steps are one operation (section 3); `player_id` is the pawn and the name key exists (`bp.js:306`, `52-54`); file yaw is `rotation` for pieces and `ry` for
placeables (`bp.js:105`, `duneDb.js:6573-6578`); `scale` is the raw column value, not times 10 (`bp.js:200-203`); the stability default (`bp.js:97-98`); the two claim types (`safety.js:1-8`); name rules (`bp.js:215-217, 254-269`);
the only limit is 32 MiB (`server.js:7502`); the id rule (`bp.js:130-152`); slot check without volume (`bp.js:279-288`).

**Decided but not proven, and the console's code cannot close it:**

1. **Which placeable column holds the yaw.** The console's sources disagree with each other: `bp.js:105` and `bp.js:390-392` (and `doc:382`, "Patch 1.5 ... `X,Y,Z,Yaw,Pitch,Roll`") put the yaw at the **first** rotation
   slot, while its own comment at `duneDb.js:6519-6521` says native Solido placeables store the yaw "in their **second** rotation slot (`ry`)". The editor's measured game rows put the yaw in the **second**
   (`transform_pitch`, 251 of 251 placeables within 0.01). Whether a Postgres array's position 4 and the save's fifth column are the same slot is not in the console. D10 follows the measurement. If the console's first
   reading holds, a file the console exports from a game-made Solido carries the yaw in `rx`. A wrong choice stands every imported placeable on its side.
2. Whether the **"P34" crash** has a cause the editor can avoid (section 5 rules out two candidates).
3. Whether an item **without** the name key, or a blueprint **with** `player_id` null, is what the game wants: both shapes exist (the game's and the console's). The console says the format was verified in the game for
   instances before v1.4.26 (`bp.js:94-96`), not for placeables or names.

**Only the game can answer (UAT):**

- **G1.** Does the backpack show the imported Solido, and does the game preview and place it (the recycle's Solido is also untried)?
- **G2.** Does `player_id` = pawn and the name key matter, in either direction? Does the game show the name?
- **G3.** Do placeables stand and face as in the file (the yaw column)? One placeable with `ry = 90` decides D10.
- **G4.** Ids from 1 (console) against 0 (game): does either change the preview?
- **G5.** A file from a standing base (anchor at the claim actor, no turn): where does the hologram sit, and is it turned wrongly when the original base was turned? Does a kept `TotemTemporary_Placeable` do any harm?
- **G6.** After one session, are the rows still there? A Deep Desert blueprint on another layout.

Nothing else about the game can be found offline: the editor's tests prove its rows equal the measured rows, not the game's reaction.

## 10. Still open for the operator

1. **In-game check before merge.** I import into a **throwaway copy** of a save, you load it, look in the backpack, preview and place the blueprint and tell me what you see (G1 to G3). Recommendation: **yes**, before merge,
   because the recycle's Solido is still untried and the two share the writer.
2. **New, from the three-step flow: one guided flow or three buttons?** The console has one operation (section 3). Recommendation: **one flow with three visible steps and one Apply.** Three buttons would let a half
   state exist in the save between presses.
3. **New: should step 1 reuse a blank replicator the character already holds?** The console always makes a new one; the editor's recycle reuses a blank one first. Recommendation: **always new, as the console does**
   (a held blank device may be one the player is saving; the import never touches an existing item).

## 11. Tests the build needs

- Reader: every field of the wrong type, an unknown key (and the console's known extra keys accepted), a second JSON value after the object, a number as a string, `NaN` and `Infinity`, an id repeated or negative,
  a pentashield naming a missing placeable or with fewer than 3 scales or a scale outside 0 to 1000, empty arrays, only a claim console, the two claim types in any letter case, a `TotemTemporary_Placeable` kept,
  size over the cap, nesting, a name with control characters or over 80, an old export (yaw in `rz`) repaired, a type the catalog does not list, a file without `provides_stability` getting the list's answer.
- Three steps: the preview names the three steps and their rows; the end state has the item linked both ways (`items.stats` and `building_blueprints.item_id`) and no `!!bbp#0`; a failure at any step leaves the save as it was.
- Writer: the rows written equal the plan (the digest of `readBackSolido`); a round trip (recycle with a Solido, make the file from its rows, import into a second save, compare by type and place to 0.01, as
  `solido_exact_test.go`); the stats string equals `bp.js:52-55`; no room refuses and changes nothing; names unique per player; two imports of one file give two items and two blueprints; an existing item or blueprint is never touched.
- Put-back: a queued import is dropped when the game made a blueprint meanwhile (the pattern of `solido_test.go:523`); foreign-key counts equal before and after; the preview leaves the save byte for byte unchanged; Apply refuses a changed file.
- Notice: a test that `THIRD-PARTY-NOTICES.md` has the entry for the stability list (as `internal/notices/notices_test.go` does for the other data).
- Hostile: written first for D4, D5 and D6, as for `basefile` (`internal/basefile/*_test.go`). An acceptance test on a real save gated by environment variables, like `solido_real_test.go`, skipped in CI.

## 12. Plan and size

| Step | What | Size |
|---|---|---|
| 1 | Split `applySolido` into the three steps; no behaviour change, existing tests stay green | S |
| 2 | Reader, checks, plan and import, preview, the tests of section 11, the **notice entry and data table of D9** | M |
| 3 | Route (`/api/solido/preview`, `/api/solido/import`, text in, hash back), the page with three labelled steps under Player > Bases or the Blueprints tab (#111), help text, a `docs/` page, the stale wording fixes of section 6 and `save-database.md:2045` | S to M |
| 4 | The in-game check (section 10, item 1), then a high-effort code review before merge (it is a write path) | operator |
| Later | Export a Solido from the save as the console's file; a Solido stored in a base file; several files at once | M each |

Repository facts are as of `origin/main` at `0cefa46d`.
