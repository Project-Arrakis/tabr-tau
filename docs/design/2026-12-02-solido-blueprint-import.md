# Importing a Solido blueprint from a file: mirror the console

Date: 2026-12-02. Design note for #1348 (refs #475, #493). No code was written, no save was opened, nothing was posted anywhere.

Operator decision (2026-12-02): the import must do what the Dune Docker console does: the same file, the same meaning of an import, the same rows, the same refusals. So this note has
one design, the console's, and a short list of the places where the editor has to differ and why. Evidence tags as in the research note: **[V]** verified in this repository's code or a
measured save pair, **[N]** taken from the research note `docs/research/2026-10-28-base-export-import-from-console.md` (which read the console's code; its line numbers are given as
"note:N" for the note and "console file:N" for the console's own file as the note cites it), **[T]** only the game can answer, **[?]** unclear, see section 7.

The console's code was **not** read for this note: the research note names no folder for it, and the rule for this task was to read it only if the note points there. Where the note is
not enough, section 7 names the console file and line to read, read only.

## 1. Recommendation in one paragraph

**Mirror the console.** "Import a Solido blueprint" means: read the console's Solido file, put **one `BuildingBlueprint_CopyDevice` item in the character's backpack** that carries
the blueprint, and write the four blueprint tables. It does **not** make a base backup. The editor already writes exactly this shape today (Recycle base with the Solido box,
`internal/ops/solido.go`), measured against a Solido the game itself made, so most of the writer exists; what is new is the file reader, its hostile-file checks, the id and name
handling and a route and button. Estimate: engine M (about 400 lines of Go and 500 of tests, plus a small split of `applySolido`), route and page S to M. Nothing in it can be proven
without the game: the in-game result of an editor-written Solido is **not tried** yet (`docs/recycle-a-base.md:178-180`).

A fact that changes the research note: the note says "no save holds a Solido" (note:168-170). That is out of date. The editor's docs hold a measured **before and after pair** of game
saves in which the game made a Solido of a Hagga base (2,141 pieces and 254 placeables in, 2,133 and 251 out): `docs/recycle-a-base.md:150-161`, `docs/save-database.md:150, 1018`.
The row shapes below are measured, not inferred. (`docs/save-database.md:2045` still lists the family as "never seen with rows"; that line is stale and is a docs fix to make with the build.)

## 2. What the console's Solido file is [N]

The file is the blueprint tables read back as JSON. It has **no format name, no version, no game version and no owner** (note:66-68). The import code is `importBlueprint` (note:46-60).

| Part | Fields |
|---|---|
| top level | `name` (the import also tries `Name`, `blueprint_name`, the upload's file name, the first piece type, else "Imported Blueprint": note:49-50) |
| `instances[]` (pieces) | `instance_id`, `building_type`, `x`, `y`, `z`, `rotation` (yaw), `provides_stability` (optional on import: absent means the console's built-in list of foundations, pillars and columns decides, note:56) |
| `placeables[]` | `placeable_id`, `building_type`, `x`, `y`, `z`, `rx`, `ry`, `rz` = pitch, yaw, roll (note:58-59); an older export put the yaw in `rz` and the console repairs that when every placeable has `rx = ry = 0` and some `rz <> 0` (note:59) |
| `pentashields[]` (only when any) | `placeable_id`, `scale[3]` small integers (note:60, 66-67) |

What an import does, in one transaction (note:46-60):

1. The target player must exist; an online player gets a warning, not a refusal.
2. The name is cleaned (`_`, `.`, `\` become spaces, spaces collapse), an existing "(N)" suffix is stripped, and the name is made unique **per player** by counting "(2)", "(3)". It is stored
   only in the item's stats.
3. **Claim consoles are removed** (`Totem_Small_Placeable`, `Totem_Placeable`) together with their pentashield rows; a blueprint that held only a claim console is refused. Reason given:
   restoring one as ordinary Solido content can create a second, malformed claim (note:62-64).
4. The backpack (`inventories` type 0) needs a free slot; the item goes at the next position (note:51).
5. One `items` row: template `BuildingBlueprint_CopyDevice`, stack 1, quality 0, stats with three records: an empty customization record, a blueprint record (`PlayerBlueprintId`
   = `!!bbp#<id>`, `BuildingBlueprintName`, empty `PlayerBaseBackupId`) and a durability record with `DecayedMaxDurability` 0. The id in the string is written as 0 and updated once the
   blueprint row exists (note:52-55).
6. One `building_blueprints` row: `item_id`, `player_id` = the pawn, `building_blueprint_map` = empty text.
7. `building_blueprint_instances`: id, type, place (x, y, z, yaw), `hologram` true, `provides_stability`, `health` 0. Ids are the file's, shifted by one if any is 0, gaps filled.
8. `building_blueprint_placeables`: id, type, six transform numbers, `hologram` true. `building_blueprint_pentashields`: the placeable's id (through the same id map) and three integers.

## 3. What a Solido looks like in the save [V]

Schema (same in all three layouts, `docs/save-database.md:1000-1070`; `docs/evidence/single-player-schema-1-6-0-0.ddl.sql:81-123`):

| Table | Columns that matter | Notes |
|---|---|---|
| `items` | `template_id` = `BuildingBlueprint_CopyDevice` (catalog name "Solido Replicator", `internal/catalog/items.json`), `stats` text JSON | the blueprint is **named only inside `stats`** |
| `building_blueprints` | `id` (AUTOINCREMENT, `id > 0`), `item_id` -> items (cascade, nullable), `player_id` -> actors (cascade), `building_blueprint_map` text | |
| `building_blueprint_instances` | PK (`building_blueprint_id`, `instance_id`), `building_type`, `transform_x/y/z/yaw`, `provides_stability`, `health`, `hologram` | |
| `building_blueprint_placeables` | PK (`building_blueprint_id`, `placeable_id`), `building_type`, `transform_x/y/z/yaw/pitch/roll`, `hologram` | **the game's labels are swapped:** `transform_pitch` holds the yaw and `transform_yaw` the pitch (`docs/save-database.md:1018`, `internal/ops/solido.go:520-523`) |
| `building_blueprint_pentashields` | PK (`building_blueprint_id`, `placeable_id`), `scale_x/y/z` | measured scale = the placeable's `m_PersistentScale` times 10 (`solido.go:161`) |

What the **game** wrote in the measured pair, and what `applySolido` writes to match (`internal/ops/solido.go:483-557`, tested by `solido_exact_test.go`):

- stats gain `"FBuildingBlueprintItemStats":[[],{"PlayerBlueprintId":"!!bbp#N","PlayerBaseBackupId":{}}]` after the item's two usual records (`withBlueprintStats`, `solido.go:460-479`).
  **No name key.** A blank device's stats are `{"FItemStackAndDurabilityStats":[[],{"DecayedMaxDurability":0.0}],"FCustomizationStats":[[],{}]}` (`solido.go:47`).
- `building_blueprints`: `player_id` **null**, `building_blueprint_map` **empty text** (`solido.go:511`; the check on the game's own row is `solido_exact_test.go:207-208`).
- every child row `hologram` 1, every piece `health` 0; ids number pieces and placeables 0 to n-1 with no gaps; positions are relative to the base's **building actor** (not the totem).
- the claim totem and doors are not in the game's Solido; the game also left out pieces whose `building_flags` has bit 4 (8 of 2,141; the meaning is unknown).
- the blueprint id comes from the table's own counter: `max(max(id), sqlite_sequence.seq) + 1` (`solido.go:500-511`).

Where the console and the measured game differ (two places, both small): `player_id` (console: the pawn; game: null) and the `BuildingBlueprintName` key (console writes it; the game's own
Solido has none). Both are open questions for the operator (section 8, Q1).

## 4. What the editor refuses today, and why

| Place | What | Why it says so |
|---|---|---|
| `internal/basefile/load.go:440-441` (Verify) | an `items` row whose template is `BuildingBlueprint_CopyDevice` in a base file: "its rows are not carried in a base file yet" | a stored Solido is an item **plus** four tables; the base file's table list has no blueprint table (`internal/basefile/basefile.go:93-117`), so the item alone would be a device whose `!!bbp#N` points at nothing |
| `internal/basefile/console.go:69-80` | console file entries of kind `bbp`, `BuildingBlueprintInstance`, `BuildingBlueprintPlaceable`, `BuildingBlueprintPentashield` | same reason; the message says "a save of this editor carries none yet", written before the measured pair was known (wording is now stale) |
| `internal/ops/baseexport.go:179-191` and `baseconsole.go:292-303` | export of a base whose storage holds a Solido | the export cannot carry the rows |
| `internal/basefile/refs.go:11` | knows the `!!bbp#` reference kind but nothing remaps it | no blueprint ids exist in the file |

These are refusals of the **base** file. A **Solido file** does not reach any of them: it is a different file (no `entries[]`, no format name), so today `basefile.Load` refuses it as "not a
base file". Reading it needs its own reader. Lifting the base-file refusals (a Solido stored in a chest travelling with a base) is a separate, later step: it needs the blueprint tables in
the base file and a `!!bbp#` remap in `items.stats`. It is not part of #1348's first build (Q2).

## 5. The design: the console's import, written in Go

New package-level pieces, all following the existing base import (`internal/ops/baseimport.go:56-89` for the shape: `Load` and `Verify`, one `Mutate`, `dry` rolls back with a sentinel):

1. **Reader** `internal/solidofile` (or a file in `internal/basefile`): strict parse of the console's JSON into plain Go structs with integer and float types, no maps keyed by file text.
2. **Plan** in `internal/ops`: `PreviewSolidoImport(data, name)` and `ImportSolido(data, name)` build the rows once and run them through the same writer; the preview is the real write rolled back.
3. **Writer**: reuse what `applySolido` already does, after one split. Today `applySolido` takes a `recyclePlan` whose rows come from a base; split the part that inserts the blueprint,
   its three child tables and the stats record (`solido.go:511-557`) into a function that takes `solidoRows` plus the item. Both callers (recycle and import) use it, and so does
   `readBackSolido` (`solido.go:559-660`), which reads every written row back as a digest. A Solido written by the import is therefore read back exactly as the recycle's is.
4. **Device**: a new `BuildingBlueprint_CopyDevice` item in the character's backpack through `giveRowsInTx` (`internal/ops/ops.go:371`) with the slot and volume checks of the editor's give
   (`solidoRoom`, `solido.go:442-458`), then the stats set to the blank device's and `withBlueprintStats` adds the record. The console **always makes a new item**; so does the import (it never fills
   a blank device the player holds, unlike the recycle, which reuses one first, `solido.go:396-410`).

Rows written, for one import (nothing else changes; an import only adds):

| Table | Rows | Source |
|---|---|---|
| `items` | 1 | new id from `items_id_sequencer` through `giveRowsInTx`; stats as in section 3 (plus the name key if Q1 says so) |
| `building_blueprints` | 1 | id = counter + 1; `item_id` the new item; `player_id` and map per Q1 |
| `building_blueprint_instances` | one per piece | ids renumbered 0 to n-1 in file order; `hologram` 1, `health` 0; yaw from `rotation` |
| `building_blueprint_placeables` | one per placeable | ids renumbered 0 to m-1; angles mapped per section 7 item 1; `hologram` 1 |
| `building_blueprint_pentashields` | one per entry | placeable id through the same map; three integer scales |

## 6. Where the editor has to differ from the console, and why

| # | Console | Editor | Why |
|---|---|---|---|
| D1 | Imports at once (an online player only gets a warning) | **Preview first** (the real import rolled back, counts and the new name shown), then Apply; Apply refuses if the file text changed since the preview (the kit route's hash, `internal/web/kits.go:137-160`) | the editor's own rule for every import (`docs/research/2026-10-28-base-export-import-from-console.md:249-250`); a Solido writes an item the player carries |
| D2 | Instance ids are the file's, shifted if any is 0, gaps filled | **Every id is renumbered** 0 to n-1 (the game's own numbering, measured), none kept; the placeable id in a pentashield row goes through the same map; a duplicate id in a file is refused | the issue says "every id remapped"; a duplicate would break the primary key and silently drop rows |
| D3 | The item id comes from Postgres; the blueprint id from its sequence | Item id from `items_id_sequencer` (`giveRowsInTx`); blueprint id = `max(max(id), seq) + 1`, read through the **guarded reader** inside the edit | the save's own counters; the guard hashes the value so a queued copy of the edit is put back only onto a file where the next number is the same (`solido.go:500-511`, test `solido_test.go:523`) |
| D4 | Any file size up to its upload cap (32 MiB), few structural checks reported | The editor's file rules: text only (no path reaches the server), 16 MiB (`internal/basefile/basefile.go:31-34`), one JSON object, unknown keys refused, row cap (a Solido of the measured base is about 2,400 rows; cap the three arrays at the base cap 250,000 combined), finite numbers within a sane range (positions, angles, scale up to `solidoMaxScale` 1000, `solido.go:51`), plain names, and **the whole file is refused** on any failure with the row named | the issue's "hostile-file tests"; the same stance as `Load` and `Verify` |
| D5 | Any `building_type` string is written | A `building_type` must be a name the game's own data lists: pieces in `catalog.PieceCost`, placeables in `catalog.PlaceableCost` (`internal/catalog/buildcosts.go:31-41`; data read 2026-11-23, build 26592269, 752 piece types and 527 placeable types, the claim consoles among them). An unknown type refuses the file | the issue's "refuse anything the game's own data does not name". Risk: a new patch adds types the editor's data lacks, and a good file is refused until the data is refreshed. The message says which type and which data build |
| D6 | Names from `name`, `Name`, `blueprint_name`, the upload's file name, the first piece type | Same list, but the file name is sent by the page as plain text (the server never sees a path), capped in length, control characters refused, and the editor's uniqueness count is read in the same transaction | no path ever reaches the server (`docs/research/2026-10-28-base-export-import-from-console.md:251`) |
| D7 | The target is any player given | The target is the **save's only character** (`player_state`; `o.player()`, `baseimport.go:63`); refused when there is none | single player; "act only on what is mine" |
| D8 | Writes with the server running (a warning) | Written only through the existing write gate: game at the main menu or closed; otherwise queued like every edit; a backup of the save is made first | the editor's one-edit-per-action rule (`internal/save/mutate.go`) |
| D9 | New item at the next backpack position, a free slot is the check | New item in the backpack through the editor's give: slot **and volume** check; if the backpack has no room the import **refuses by name and changes nothing** (it does not fall back to the loadout as the recycle does) | volume is checked by the editor's give everywhere (`giveupto.go:83`); refusing matches the console's "no free slot" refusal |
| D10 | Rows written one statement at a time | One `Mutate`, rows read back as a digest and compared with what was planned; a mismatch fails the whole edit (`readBackSolido`) | "one transaction, put-back safe" |
| D11 | `provides_stability` from the file, else the console's built-in list | From the file when present. When absent: **[?]** the editor has no list of its own; see section 7 item 3 | the editor has no measured rule for it from a file (the measured rule uses the base's `building_flags`, which a Solido file does not carry) |

Everything not in this table is mirrored: claim consoles stripped, the claim-only blueprint refused, the name made unique per player, `hologram` 1 and `health` 0, `player_id` and the
name key as Q1 settles, the old yaw-in-`rz` repair.

## 7. Unclear from the research note, and how to confirm it offline

All of these are answered by **reading the console's code on disk, read only, posting nothing upstream** (the console is MIT; the editor reimplements from behaviour, and any lifted table
gets a `internal/notices/THIRD-PARTY-NOTICES.md` entry first, note:32-36). The console's files are the ones the note cites: `console/api/src/blueprints.js`, `blueprintSafety.js`, `docs/console/blueprints.md`.

1. **The angle mapping of placeables.** The note says the file's `rx, ry, rz` are pitch, yaw, roll and that the console "writes `ry` first" (note:58) into a six-number array described as
   X, Y, Z, Yaw, Pitch, Roll (note:132). The editor's measurement says the **column `transform_pitch` holds the game's yaw** (`save-database.md:1018`, `solido.go:520-523`). These can be
   the same fact (the array order is not the column order) or a contradiction. Wrong here means every imported placeable lies on its side. Confirm: read `blueprints.js` 102-122 and
   175-191, and the console's test schema, and write the mapping as a test that builds a placeable from `ry = 90` and reads it back from a column.
2. **Is `rotation` of an instance a yaw in degrees, and are `x, y, z` the game's units?** (note:66-67 says yaw; the editor's measured pieces are `norm(yaw)` in (-180, 180], `convertSolido`, `solido.go:186-278`.)
   Confirm: `blueprints.js` 158-173 and an export of the console. Also whether the console treats a pentashield's `scale` as the raw column values (the editor measured times 10).
3. **The console's list for `provides_stability`** (note:56: foundations, pillars, columns; `blueprints.js` 6-46 and 93-100). Needed only for a file that omits the field. Alternative with no
   lifted data: refuse a file with no `provides_stability`, or write the file's value only. Confirm what the console's own export always writes (the note says it writes the column).
4. **Which claim types the console strips.** The note says `Totem_Small_Placeable` and `Totem_Placeable` (note:62); the data also holds `TotemTemporary_Placeable`. Confirm in
   `blueprintSafety.js` 1-18 whether the temporary one is stripped or kept; mirror what the console does and say so.
5. **The exact name rules and the stored key** (`blueprints.js` 215-217, 254-270, 52-55): maximum length, characters, how "(N)" is counted, key spelling `BuildingBlueprintName`.
6. **Limits** the console enforces on counts and sizes of a blueprint file (the note gives the 32 MiB upload cap only, `server.js:7487`): confirm to pick the editor's caps.
7. **What `P34` is** (previewing some imported blueprints crashes the game server; candidates: the hologram flag, the empty map, building types invalid on the target map: note:70-71,
   `docs/console/blueprints.md:376-384`). This decides how much of the console's own rows are safe to mirror. It cannot be settled offline from the console's code; see "only the game" below.

Only the game can answer (UAT, none is possible offline):

- **G1.** Does the backpack show the imported Solido, and does the game preview and place the blueprint (the recycle's Solido is also untried: `recycle-a-base.md:178-180`)? **[T]**
- **G2.** Does `player_id` = pawn (console) versus null (measured game) matter? Does the game show or need `BuildingBlueprintName`? **[T]**
- **G3.** Does an imported Solido placed in the world match the original (orientation, offset, the claim not duplicated)? The console's own file made from a placed base is relative to the
  **totem** (note:99-101), while the game's own Solido is relative to the **building actor** (`solido.go:23`); a file from the console's "export a base as a blueprint" may therefore place offset. **[T]**
- **G4.** Does the game load a save after an import and a normal session without a cleanup patch removing the rows (as for base backups, UAT 10 in the research note)? **[T]**
- **G5.** A Solido made for the Deep Desert on a map with a different layout. **[T]**

What can be found offline without the console's code: nothing about the game; the editor's own tests prove the writer's rows against the measured pair, not the game's reaction.

## 8. Questions for the operator (one at a time, in this order)

1. **Q1. Match the console exactly on the two small differences, or match the game's own Solido?** The console writes `player_id` = your character's pawn and puts the name in the item
   (`BuildingBlueprintName`); the game's own measured Solido has `player_id` empty and no name. **Recommendation: the console's way (pawn, with the name)**, since the rule is to mirror the console
   and a name is the only way the player tells two imports apart. If the game dislikes it, G2 will say so and it is a one-line switch.
2. **Q2. First build is the Solido file import only; a Solido stored in a base file (lifting the refusals in section 4) comes later?** Recommendation: yes. It needs the blueprint tables in the
   base file and a `!!bbp#` remap, and it is easier once the file import has been proven in the game.
3. **Q3. Is the editor allowed to refuse a file with a building type its data does not list (D5), with a message that names the type?** Recommendation: yes, as the issue says. The cost is a refused
   good file after a game patch until the cost data is refreshed.
4. **Q4. In-game check before merge.** The editor can write the Solido only with the game closed, so the check is yours: I import into a **throwaway copy** of a save, you load it, look in the
   backpack, preview and place it, and tell me what you see (G1, G2, G3). Recommendation: yes, before the PR is merged, because the recycle's Solido is still untried and the two share the writer.
5. **Q5 (only if the offline read in section 7 shows a difference).** Where the console's code and the editor's measured game rows disagree on a column, which wins? Recommendation: the game's
   measured rows for the columns, the console's for the file format.

## 9. Tests the build needs

- Reader: every field type wrong, unknown key, a second JSON value after the object, a number as a string, `NaN`/`Infinity`, an id repeated, a pentashield naming a placeable that is not in the
  file, a pentashield on a placeable that is not a Pentashield type, a scale above `solidoMaxScale` or negative, empty arrays, only a claim console, size over the cap, nesting, a name with
  control characters or over the length cap, an old export (yaw in `rz`) repaired, a type the catalog does not list, an item of the wrong kind.
- Writer: rows written equal the plan (the digest of `readBackSolido`); a file made by the editor's own recycle (round trip: recycle with a Solido, read the rows out, make a file, import
  into a second save, compare the rows by type and place with the same 0.01 tolerance as `solido_exact_test.go`); the stats string equals the game's shape; the new item has a slot and
  volume check; no room refuses and changes nothing; names made unique per player; two imports of one file give two items and two blueprints.
- Put-back: a queued import is dropped when the game made a blueprint meanwhile (the pattern of `solido_test.go:523`); foreign-key counts before and after equal; the preview leaves the save byte
  for byte unchanged; apply refuses a changed file after the preview.
- Hostile: tests written first for the whole of D4 and D5, as for `basefile` (`internal/basefile/*_test.go`).
- A real-save acceptance test gated by environment variables, like `solido_real_test.go`, skipped in CI.

## 10. Plan and size

| Step | What | Size |
|---|---|---|
| 1 | Offline reading of the console's code for section 7 items 1 to 6 (read only), written into this note | S |
| 2 | Split `applySolido` so the writer takes rows; no behaviour change, existing tests stay green | S |
| 3 | Reader, checks, plan and import, preview, tests of section 9 | M |
| 4 | Route (`/api/solido/preview`, `/api/solido/import`, text in, hash back), a button under Player > Bases or the Blueprints tab (#111), help text, `docs/` page | S to M |
| 5 | The in-game check (Q4), then a high-effort code review before merge (it is a write path) | operator |
| Later | Export a Solido from the save as the console's file (the other direction); Solido in a base file (Q2) | M each |

Facts about the repository used here are as of `origin/main` at `0cefa46d`.
