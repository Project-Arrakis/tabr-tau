# Importing a Solido blueprint from a file: mirror the console

Date: 2026-12-02. Design note for #1348 (refs #475, #493). No code was written, no save was opened, nothing was posted or fetched. The console's code was read, read only.

Operator decision (2026-12-02): the import must do what the Dune Docker console does: the same file, the same meaning of an import, the same rows, the same refusals. So this note has
one design, the console's, and a short list of the places where the editor has to differ and why.

Sources and tags. **[V]** verified in this repository's code or in a measured pair of game saves. **[C]** read in the console's code: `console/api/src/blueprints.js` (cited `bp.js:N`),
`blueprintSafety.js` (`safety.js:N`), `duneDb.js` and `server.js` (`duneDb.js:N`, `server.js:N`) and `docs/console/blueprints.md` (`doc:N`), from the console's main branch at `ca3f4cd7`
(v1.4.51); `bp.js` and `safety.js` are byte-identical to the older clone at `c73e6e64`. **[T]** only the game can answer. The older research note is `docs/research/2026-10-28-base-export-import-from-console.md`.

## 1. Recommendation in one paragraph

**Mirror the console.** "Import a Solido blueprint" means: read the console's Solido file, put **one `BuildingBlueprint_CopyDevice` item in the character's backpack** that carries the
blueprint, and write the four blueprint tables. It does **not** make a base backup. The editor already writes this shape today (Recycle base with the Solido box, `internal/ops/solido.go`),
measured against a Solido the game itself made, so most of the writer exists. New: the file reader and its hostile-file checks, the name and id rules, a route and a button. Estimate: engine M
(about 400 lines of Go and 500 of tests, plus a small split of `applySolido`), route and page S to M. The in-game result of an editor-written Solido is **not tried** (`docs/recycle-a-base.md:178-180`).

The research note's "no save holds a Solido" is out of date: the editor holds a measured **before and after pair** of game saves in which the game made a Solido of a Hagga base (2,141 pieces
and 254 placeables in, 2,133 and 251 out): `docs/recycle-a-base.md:150-161`, `docs/save-database.md:150, 1018`. (`save-database.md:2045` still calls the family "never seen with rows"; a docs fix for the build.)

## 2. The console's file and import [C]

**The file** has no format name, no version, no owner. The import reads (`bp.js:208-247`): `name` (also `Name`, `blueprint_name`), `instances[]`, `placeables[]`, `pentashields[]`.

| Part | Fields the import reads |
|---|---|
| `instances[]` | `instance_id`, `building_type`, `x`, `y`, `z`, `rotation` (yaw), `provides_stability` (optional) (`bp.js:96-99`) |
| `placeables[]` | `placeable_id`, `building_type`, `x`, `y`, `z`, `rx`, `ry`, `rz` = pitch, yaw, roll (`bp.js:105`, comment `bp.js:102-103`; the file's own export, `bp.js:381-393`) |
| `pentashields[]` | `placeable_id`, `scale[3]` smallint, the raw column values (`bp.js:193-205`); an entry with fewer than 3 numbers is skipped silently (`bp.js:196`) |

The file the console makes from a **standing base** (`duneDb.js:6459-6595`) is the same shape with extra top-level keys the import ignores: `base_id`, `name`, `base_type`, `owner_name`, `map`,
`x`, `y`, `z` (the anchor), `piece_count`, `placeable_count`. It has **no `provides_stability`**, writes placeables with `rx = rz = 0` and the yaw in `ry` (`duneDb.js:6573-6578`), and its positions are the
world position minus the claim actor's position with **no turn by the actor's yaw** (`duneDb.js:6507-6512, 6535-6548`). The strict reader must accept these extra keys by name.

**The import** (`bp.js:208-345`), in one database transaction (`bp.js:253`):

1. Route (`server.js:7500-7525`): the target is the form field `player_id` (a pawn id); size cap 32 MiB; `JSON.parse`; at least one non-empty array. The upload's file name is passed on for the name.
2. An online player gets a warning, never a refusal (`bp.js:80-93`).
3. **Name** (`bp.js:215-217`): `name`, `Name`, `blueprint_name`, the file name (without `.json`, `_` and `.` to spaces), the first piece's type, else "Imported Blueprint"; then `_`, `.`, `\` become spaces,
   trimmed, spaces collapsed. **No length limit, no check of other characters.** Unique per player (`bp.js:254-269`): a trailing "(N)" is stripped, then "name", "name (2)", "name (3)" are tried against
   the blueprints whose `player_id` is the pawn. The name lives only in the item's stats.
4. **Claim consoles are removed** (`safety.js:1-8`): exactly `Totem_Small_Placeable` and `Totem_Placeable`, compared case-insensitively after trim. Their pentashield rows go too (`bp.js:226-236`). Nothing left
   after that and something was removed: refused "contains only a Sub-Fief claim console" (`bp.js:240-243`); nothing at all: refused (`bp.js:244`). **`TotemTemporary_Placeable` is not stripped.**
5. **The item** goes in the pawn's first `inventories` row of type 0, ordered by id, locked (`bp.js:272-277`). Used slots (a count of items) at or above `max_item_count` (40 if null) refuses "Inventory full" (`bp.js:279-288`). **No volume check**
   (`doc:386-390`). Position = highest position + 1 (`bp.js:290-293`). The row: stack 1, quality 0, template `BuildingBlueprint_CopyDevice` (`bp.js:295-301`).
6. **Item stats** (`bp.js:52-55`): `{"FCustomizationStats":[[],{}],"FBuildingBlueprintItemStats":[[],{"PlayerBlueprintId":"!!bbp#N","BuildingBlueprintName":"<name>","PlayerBaseBackupId":{}}],"FItemStackAndDurabilityStats":[[],{"DecayedMaxDurability":0.0}]}`.
   Written first with `#0`, updated once the blueprint row has its id (`bp.js:300, 310-311`).
7. **Blueprint row**: `item_id` the item, `player_id` = **the pawn**, `building_blueprint_map` = empty text (`bp.js:303-308`).
8. **Pieces** (`bp.js:159-173`): transform `{x,y,z,rotation}`, `hologram` true, `health` 0, `provides_stability` = the file's value when present, else true when the type is in a list of 39 names (`bp.js:6-50, 97-98`).
9. **Placeables** (`bp.js:176-190`): transform `{x,y,z,ry,rx,rz}` (`bp.js:105`), `hologram` true. First an old-export repair: when every placeable has `rx` and `ry` near zero and some `rz` is not, `rz` is moved into `ry` (`bp.js:109-124, 317-319`).
10. **Ids** (`bp.js:130-152`): non-negative integers only, otherwise filled; if any id is 0, **all are shifted by one**; a duplicate id is an error; missing ids are filled from 1 up. A pentashield's placeable id goes through the same map (`bp.js:198`), and an id that is not in the map is written as it is.
11. **Numbers are not validated**: `x`, `y`, `z` and the rotations are pasted into an array literal as text (`bp.js:97, 105`). A bad value fails the cast or, worse, shapes the array.

## 3. A Solido in the save: the measured game rows against the console's [V]

Schema: `docs/save-database.md:1000-1070`; `docs/evidence/single-player-schema-1-6-0-0.ddl.sql:81-123`. Rows the game wrote in the measured pair, and what `applySolido` writes to match
(`internal/ops/solido.go:483-557`, tested row by row by `solido_exact_test.go`):

| | The game's own Solido (measured) | The console's import | Same? |
|---|---|---|---|
| item | `BuildingBlueprint_CopyDevice`, stats gain `FBuildingBlueprintItemStats` `[[],{"PlayerBlueprintId":"!!bbp#N","PlayerBaseBackupId":{}}]` | same, plus `BuildingBlueprintName` (only when a name exists, `bp.js:52-54`) | name key only the console's |
| `building_blueprints.player_id` | **null** (`solido_exact_test.go:207-208`) | **the pawn** (`bp.js:306`) | **differs** |
| `building_blueprint_map` | empty text (`solido.go:511`) | empty text | same |
| child rows | `hologram` 1 on every row, pieces `health` 0 | `hologram` true, `health` 0 | same |
| ids | pieces and placeables numbered **0 to n-1**, no gaps | 0 shifted to 1, the rest kept, gaps filled from 1 | differs (ids are only labels, see 6/D2) |
| placeable angles | the yaw is in the column named **`transform_pitch`**, the pitch in `transform_yaw` (`save-database.md:1018`, `solido.go:520-523`) | file `ry` goes to array position 4 of 6 (named Yaw) | **conflict, see section 7** |
| origin | the base's **building actor**, turned by its yaw (`solido.go:23-24`) | a standing base's file: the claim actor's position, not turned | differs only for files made from a placed base |

Of the console's own candidates for its open crash report P34 (`doc:376-384`), the **hologram flag** and the **empty map** are exactly what the game itself wrote, so they are not the cause. What is left:
types invalid on the map, ids starting at 1, `player_id`, the name key, or the angle order.

## 4. What the editor refuses today, and why

| Place | What | Why |
|---|---|---|
| `internal/basefile/load.go:440-441` (Verify) | an `items` row with template `BuildingBlueprint_CopyDevice` in a base file: "its rows are not carried in a base file yet" | a stored Solido is an item **plus** four tables; `basefile.Tables` has no blueprint table (`basefile.go:93-117`), so the item would point at a blueprint that does not exist |
| `internal/basefile/console.go:69-80` | console file entries `bbp`, `BuildingBlueprintInstance`, `...Placeable`, `...Pentashield` | the same; the text "a save of this editor carries none yet" predates the measured pair and is stale |
| `internal/ops/baseexport.go:179-191`, `baseconsole.go:292-303` | export of a base whose storage holds a Solido | the export cannot carry the rows |
| `internal/basefile/refs.go:11` | knows `!!bbp#` but never remaps it | no blueprint ids in a base file |

These refuse the **base** file. A **Solido file** reaches none of them: it has no `entries[]` and no format name, so `basefile.Load` refuses it today as "not a base file". It needs its own reader.
A Solido stored in a chest travelling with a base file is a later step (Q4).

## 5. The design: the console's import, written in Go

Shape follows the base import (`internal/ops/baseimport.go:56-89`: load and verify, one `Mutate`, `dry` rolls back with a sentinel).

1. **Reader** (new package or a file in `internal/basefile`): strict parse of the console's JSON into plain structs, integer and float types.
2. **Plan** in `internal/ops`: `PreviewSolidoImport` and `ImportSolido` build the rows once and run them through one writer; the preview is the real write rolled back.
3. **Writer**: split `applySolido` (`solido.go:483-557`) so the part that inserts the blueprint row, the three child tables and the stats record (`solido.go:511-535`) takes `solidoRows` and an item. The recycle and the import
   both call it, and both use `readBackSolido` (`solido.go:559-660`), which reads every written row back as a digest.
4. **Device**: always a **new** item in the backpack (the console never fills a blank one; the recycle reuses a blank one first, `solido.go:396-410`), made by `giveRowsInTx` (`ops.go:371`) with the stats string of
   section 2 item 6.

Rows written, for one import (an import only adds):

| Table | Rows | Source |
|---|---|---|
| `items` | 1 | new id from the game's `items_id_sequencer` through `giveRowsInTx`; stats as section 2 item 6 |
| `building_blueprints` | 1 | id = `max(max(id), sqlite_sequence.seq) + 1`; `item_id` the item; `player_id` the pawn; map empty text |
| `building_blueprint_instances` | one per piece | console id rule; `hologram` 1, `health` 0; yaw from `rotation`; stability per D9 |
| `building_blueprint_placeables` | one per placeable | console id rule; angles per D10; `hologram` 1 |
| `building_blueprint_pentashields` | one per entry | placeable id through the same map; scale as in the file |

## 6. Where the editor has to differ from the console, and why

| # | Console | Editor | Why |
|---|---|---|---|
| D1 | Imports at once | **Preview first** (the real import rolled back, counts and the final name shown), then Apply; Apply refuses if the file text changed since the preview (the kit route's hash, `internal/web/kits.go:137-160`) | the editor's rule for every import; the player carries what it writes |
| D2 | Piece and placeable ids kept, shifted by one if any is 0, gaps filled, duplicate refused | **The same rule** (ids are blueprint-local, so nothing collides across saves). New in the editor: a pentashield that names a placeable not in the file **refuses the file** (the console writes the raw id), and ids are capped to a sane range. The **item id and the blueprint id are always new**, from the save's own counters | issue: "every id remapped"; the console's rule is mirrored where it cannot collide |
| D3 | Blueprint id from Postgres | `max(max(id), seq) + 1` read through the **guarded reader**, so a queued copy of the edit is put back only onto a file where the next number is the same (`solido.go:500-511`, test `solido_test.go:523`) | put-back safe |
| D4 | JSON parsed loosely, numbers pasted into an array literal, no counts limited, 32 MiB | Text only (no path reaches the server), 16 MiB (`basefile.go:31-34`), one JSON object with nothing after it, unknown keys refused **except the console's known extra keys of section 2**, caps on every array (250,000 rows combined), every number finite and in range (positions, angles, scale 0 to `solidoMaxScale` 1000, `solido.go:51`), integer ids, plain text, the whole file refused on any failure and the row named | the issue's "hostile-file tests"; `bp.js:97, 105` shows what loose input does |
| D5 | Any `building_type` string is written | A type must be listed in the game's data: pieces in `catalog.PieceCost`, placeables in `catalog.PlaceableCost` (`internal/catalog/buildcosts.go:31-41`; read 2026-11-23, build 26592269: 752 piece types, 527 placeable types). Unknown refuses the file and names the type and the data build | the issue's "refuse anything the game's own data does not name". Cost: a patch that adds types refuses a good file until the data is refreshed |
| D6 | Name has no limit | Same sources and cleaning (`bp.js:215-217`); the upload's file name is sent by the page as plain text; **at most 80 characters, no control characters**, the same "(N)" rule, counted inside the same transaction | a name is written into JSON in `items.stats` |
| D7 | Any player id | The target is the **save's only character**: the pawn for the item and for `player_id` (`player_state`, `o.player()`, `baseimport.go:64`); refused when there is none | single player |
| D8 | Writes while the server runs (a warning) | Only through the existing write gate (game closed or at the main menu, otherwise queued), after the usual backup, one edit | the editor's rule for every edit |
| D9 | `provides_stability`: the file's value, else the 39-name list (`bp.js:6-50`) | Same. The list becomes a small data table with an entry in `THIRD-PARTY-NOTICES.md` (Q2). Known weakness, both sides: 6 of its 39 names are not in the editor's piece data, and the data holds 87 foundation, pillar and column types, so a file without the field (every file the console makes from a standing base) gets a partial answer | no rule can be measured from a file; the measured rule needs `building_flags` |
| D10 | Placeable `ry` into array position 4 of 6 | `rx` pitch, `ry` yaw, `rz` roll keep their file meaning; **the yaw is written to the column the game's own rows use for it, `transform_pitch`**, and the pitch to `transform_yaw` (as `solido.go:520-523`) | the measured game rows (section 7, item 1); one in-game check decides (Q1) |
| D11 | Strips two claim types | **Also strips every type whose name starts with `Totem`** (as `convertSolido` does, `solido.go:243`), so `TotemTemporary_Placeable` goes too, with its pentashield rows | a hostile file; a claim-like object inside a Solido is the console's own stated danger (`safety.js`, `doc:146-169`); Q3 |
| D12 | Slot count only | The editor's give check: slot **and volume** (`solidoRoom`, `solido.go:442-458`). No room refuses by name and changes nothing; no fallback to the loadout | the editor never writes an item the game would refuse to hold |

Everything else is mirrored: the item's stats string including the name key, `player_id` the pawn, empty map, `hologram` 1, `health` 0, the old-export yaw-in-`rz` repair (`bp.js:109-124`), the "only a claim
console" refusal, the name rules, the pieces' and placeables' transforms.

## 7. What the console's code settled, and what only the game can

**Settled by reading the console** (no longer unknown):

- `player_id` is the pawn and the name key exists: `bp.js:306`, `bp.js:52-54`. Both mirrored; the measured game row has neither (section 3), which only the game can judge (G2).
- File yaw: `rotation` for pieces; `ry` for placeables, `rx` pitch, `rz` roll (`bp.js:105`, `duneDb.js:6573-6578` writes a real yaw into `ry`).
- Pentashield `scale` is the raw column value, not times 10 (`bp.js:200-203`).
- `provides_stability` default: the 39-name list, only when the field is absent (`bp.js:97-98`).
- Claim types stripped: two names, case-insensitive; `TotemTemporary_Placeable` is not (`safety.js:1-8`).
- Name sources, cleaning, uniqueness: `bp.js:215-217, 254-269`; no length limit.
- Limits: only the 32 MiB upload cap (`server.js:7502`); no count limit, no number validation.
- Ids: the shift rule and duplicate refusal (`bp.js:130-152`). Slot check without volume (`bp.js:279-288`).

**Still open, and the console's code cannot close them:**

1. **Which placeable column holds the yaw** (the mapping in D10). The console's sources disagree with each other: `bp.js:105` and `bp.js:390-392` (and `doc:382`, "Patch 1.5 ... `X,Y,Z,Yaw,Pitch,Roll`") put the yaw at
   the **first** rotation slot, while its own comment at `duneDb.js:6519-6521` says native Solido placeables store the yaw "in their **second** rotation slot (`ry`)". The editor's measured game rows put the yaw in
   the **second** (`transform_pitch`, 251 of 251 placeables within 0.01). Whether a Postgres array's position 4 and the save's fifth column are the same slot is not in the console. If the console's first reading is right
   for a save, files from a console export of a game-made Solido would carry the yaw in `rx`. D10 follows the measurement. A wrong choice stands every imported placeable on its side. Needs G3.
2. Whether the **"P34" crash** has a cause the editor can avoid: the console lists candidates (`doc:376-384`); two are ruled out (section 3).
3. Whether an item **without** the name key, or a blueprint **with** `player_id` null, is what the game wants: both shapes exist (the game's and the console's). The console says the format was verified in the game for instances
   before v1.4.26 (`bp.js:94-96`), not for placeables or names.

**Only the game can answer (UAT):**

- **G1.** Does the backpack show the imported Solido, and does the game preview and place it (the recycle's Solido is also untried, `recycle-a-base.md:178-180`)?
- **G2.** Does `player_id` = pawn and the name key matter, in either direction? Does the game show the name?
- **G3.** Do placeables stand and face as in the file (the yaw column)? One placeable with `ry = 90` and a known base decides D10.
- **G4.** Ids from 1 (console) against 0 (game): does either change the preview?
- **G5.** A file from a standing base (anchor at the claim actor, no turn): where does the hologram sit, and is it turned wrongly when the original base was turned?
- **G6.** After one session, are the rows still there (as UAT 10 of the research note for base backups)? A Deep Desert blueprint on another layout.

Nothing else about the game can be found offline: the editor's tests prove its rows equal the measured rows, not the game's reaction.

## 8. Questions for the operator (one at a time, in this order)

1. **Q1. Placeable yaw: follow the editor's measured game rows (D10) or the console's array order?** Recommendation: the measured rows, because they are the game's own and match 251 of 251 placeables; the in-game check
   (Q5) then decides, and flipping is a two-line change with its test.
2. **Q2. A file without `provides_stability` (every file the console makes from a standing base): use the console's 39-name list, with a notice entry in `THIRD-PARTY-NOTICES.md`?** Recommendation: yes, mirror it. The other
   choice, refusing such files, would refuse nearly every placed-base file.
3. **Q3. Strip every type that starts with `Totem` (D11) although the console strips only two?** Recommendation: yes; it is a hostile-file rule and a claim-like object is the console's own stated danger.
4. **Q4. First build: the Solido file import only; a Solido stored in a base file (lifting the refusals in section 4) later?** Recommendation: yes. It needs the blueprint tables in the base file and a `!!bbp#` remap.
5. **Q5. In-game check before merge:** I import into a **throwaway copy** of a save, you load it, look in the backpack, preview and place the blueprint and tell me what you see (G1 to G3). Recommendation: yes, before merge,
   because the recycle's Solido is still untried and the two share the writer.

## 9. Tests the build needs

- Reader: every field of the wrong type, an unknown key (and the console's known extra keys accepted), a second JSON value after the object, a number as a string, `NaN` and `Infinity`, an id repeated or negative,
  a pentashield naming a missing placeable or fewer than 3 scales or a scale outside 0 to 1000, empty arrays, only a claim console, a `Totem*` type among others, size over the cap, nesting, a name with control
  characters or over 80, an old export (yaw in `rz`) repaired, a type the catalog does not list.
- Writer: the rows written equal the plan (the digest of `readBackSolido`); a round trip (recycle with a Solido, make the file from its rows, import into a second save, compare by type and place to 0.01, as `solido_exact_test.go`);
  the stats string equals section 2 item 6; no room refuses and changes nothing; names unique per player; two imports of one file give two items and two blueprints; an import never touches an existing blueprint.
- Put-back: a queued import is dropped when the game made a blueprint meanwhile (the pattern of `solido_test.go:523`); foreign-key counts equal before and after; the preview leaves the save byte for byte unchanged;
  Apply refuses a changed file.
- Hostile: written first for D4, D5 and D6, as for `basefile` (`internal/basefile/*_test.go`).
- An acceptance test on a real save gated by environment variables, like `solido_real_test.go`, skipped in CI.

## 10. Plan and size

| Step | What | Size |
|---|---|---|
| 1 | Split `applySolido` so the writer takes rows; no behaviour change, existing tests stay green | S |
| 2 | Reader, checks, plan and import, preview, the tests of section 9, the notice entry (Q2) | M |
| 3 | Route (`/api/solido/preview`, `/api/solido/import`, text in, hash back), a button under Player > Bases or the Blueprints tab (#111), help text, a `docs/` page, the stale wording fixes | S to M |
| 4 | The in-game check (Q5), then a high-effort code review before merge (it is a write path) | operator |
| Later | Export a Solido from the save as the console's file; Solido in a base file (Q4) | M each |

Repository facts are as of `origin/main` at `0cefa46d`.
