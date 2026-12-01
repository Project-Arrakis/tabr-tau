# Where the data in this folder comes from

| File | What it is | Source | Added |
|---|---|---|---|
| `items.json` | Template id, in-game name, category, source, required DLC (name and Steam id) and, for 99 resources, the group of each item | The item catalog of the Dune Awakening Docker console (RedBlink, MIT licence), `runtime/data/admin-items.json`; see `internal/notices/THIRD-PARTY-NOTICES.md` ("Item catalog") for the commits, the blobs and the licence text | #69, #122, #405, #495 |
| `stacks.json` | For 254 item template ids, the most of the item one inventory slot holds (`{"max": {"<template id>": n}}`) | The game's own item tables: the base item rows, `StackAndDurability.MaxStackSize`. Only items that stack are listed. 3 ids that two tables list with different stack sizes (`D_SeismicProbe`, `D_CompactSeismicProbe`, `D_LongRangeSeismicProbe`) are left out, not guessed | #240, 2026-10-22; made again #1334, 2026-12-01 |
| `volumes.json` | For 4,727 item template ids, the volume of one unit (`{"size": {"<template id>": n}}`; 1,971 are above 0, the rest are listed with no volume) | The game's own item tables: the base item rows of the 20 `DT_BaseItems_*` tables, `StaticData.ItemSize` (no row has an `ItemSizeOverride`). 17 ids that two tables list with different sizes (`D_Turret`, `Thumper`, `Stilltent`, `RespawnBeacon`, `D_Totem`, the seismic probes and thumpers, three Halloween 2026 clothing variants) are left out, not guessed | #357, 2026-10-24; made again #1334, 2026-12-01 |
| `customization_unlocks.json` | For 422 cosmetic item template ids, the customization ids that using the item unlocks (694 entries, 684 distinct ids) | The game's own item table `DT_ItemTableCustomizations`, `CustomizationItemStats.UnlockableCustomizations` | #216, 2026-10-20; made again #1334, 2026-12-01 |
| `buildcosts.json` | For 752 building piece types and 527 placeable types, what one unit costs to place (`{"pieces": {"<building type>": {"<item template id>": n}}, "placeables": {...}}`), and for the one map that has its own, the share of that cost a piece costs there (`"placementCostPercent": {"DeepDesert": 50}`) | The game's own building data tables: the type's row (`DT_BuildingData_*`, `DT_PlaceableData_*`) names a group and a tier, and the group table (`DT_BuildableGroupData_Building`, `DT_BuildableGroupData_Placeable`) gives `m_PlacementCosts` for that tier; the map's row in `DT_BuildableMapRegion` gives `m_PlacementCostMultiplier`. Game build `26592269`, read on 2026-11-23 | #1176, 2026-11-23 |

`stacks.json`, `volumes.json` and `customization_unlocks.json` contain only the game's identifiers and integers: no names, text, images or code. They are
read by `catalog.go` (`MaxStack`, `Volume`, `Unlocks`) and nothing else.

## buildcosts.json (#1176)

**What it is.** The placement cost of one building piece and of one placeable, by type, as the game's own tables list it: item template ids and whole numbers, nothing else (no
names, text, images or code). Recycle base (`internal/ops/recyclebase.go`) reads it through `buildcosts.go` (`PieceCost`, `PlaceableCost`) to give back
what a base cost. Nothing else reads it. `PlacementCostPercent` (the map multiplier below) is kept as data of the game's table, but the refund does not use it: the refund is the
full table cost on every map, the Deep Desert included (#1211).

**Source.** The game's own data tables of game build `26592269` (the installed game's Steam manifest, `appmanifest_1172710.acf`, read on 2026-11-23), all under
`DuneSandbox/Content/Dune/Systems/Building/Data/`:

| Table | What is taken |
|---|---|
| `BuildingData/DT_BuildingData_<Set>` (10 tables: Atreides, Blockout, Choam, Choam_Level2, Choam_Shelter, Harkonnen, MiniSets, Sardaukar, Smugglers, Watershippers) | The row name is `building_instances.building_type` of a save. `m_BuildableGroupType` and `m_BuildableTier` |
| `PlaceableData/DT_PlaceableData_Functional`, `_Functional_1510`, `_Functional_PolarCap`, `_Decoration` | The row name is `placeables.building_type`. The same two fields. `DT_PlaceableData_Vehicle` is not read: vehicles are not part of a base's recycle |
| `BuildableGroupData/DT_BuildableGroupData_Building`, `_Placeable` | `m_BuildableTierData[<tier>].m_PlacementCosts`: item id to amount |
| `DT_BuildableMapRegion` | Per map, `m_DefaultRegionData.m_DefaultModifiers.m_PlacementCostMultiplier`: 0.5 for `DeepDesert` (a piece costs half there), -1 (the game's default, the full cost) for `HaggaBasin` |

The rule is a two-step lookup: `cost(type) = group table[row.m_BuildableGroupType].tiers[row.m_BuildableTier].m_PlacementCosts`. No table of the game holds a recycle or refund
amount per piece.

**How it was extracted, and what is repeatable.** Two steps.

1. *Table dumps (a one-off extraction, not repeatable from this repository).* The tables were read from the installed game's content files, read-only, with a one-off reader:
   it wrote each table's raw bytes and its list of names, and a short script read the tagged properties of every row into one JSON file per table (a row name to its fields; a
   map property as a list of `{"key", "value"}` pairs). The usual table dumps of a content-file reader do not show these costs, because they are map properties that need the
   game's own property layout to read; that is why the rows were read from the raw bytes. Neither the reader nor the script is in this repository. To redo this step a person
   needs: the installed game (its `Content/Paks` folder), a reader of Unreal Engine 5.2 IoStore containers that can give a data table's raw export bytes and name map, and a
   reader of Unreal's tagged property format (name, type, size, value; `MapProperty`, `StructProperty`, `ArrayProperty`, `NameProperty`, `IntProperty`) to turn each row into
   JSON of the shape above. Nothing in the game is changed by reading its files.
2. *From the dumps to the file (repeatable).* `tools/buildcostsgen` reads the folder of dumps and writes the file; its comment gives the rule and the shape of the input:
   `go run ./tools/buildcostsgen -dumps <folder of dumps> -build 26592269 -read 2026-11-23 -out internal/catalog/buildcosts.json`. The same dumps give the same file, byte for byte.

**What the run left out.** One placeable type has a row and no cost in the tables (`Ladder_Placeable`: its tier is not in its group), and one test row (`MLS_TEST`) is listed
by two tables with different costs. Neither is in the file. A type that is not in the file is never treated as free: Recycle base refuses a base that holds one and names the type.

**How it was checked.** Every building piece type and every placeable type of two real single-player saves (72 and 69 types across four bases, among them a base of 2,141
pieces in 64 types and 254 placeables in 57 types) has an entry. The one base the game's own recycle was measured on (23 pieces, a totem, a door, a silo) costs Stone 242 and
ScrapMetal 75 by this file; the game returned Stone 125 and ScrapMetal 37, about half (`TestTheMeasuredBaseCostsWhatTheResearchFound`). 20 of the 41 item ids that appear as a
cost (deployables such as `Stilltent` and `Thumper`, which cost one of themselves) have no entry in `stacks.json`; a refund in such an item is a stack of one when the item
catalog knows the id and a refusal when it does not.

**Not checked.** That the game charges exactly these amounts when a piece is placed (the amounts are the table's; no placement was checked against an inventory in the game),
and how the game rounds half of an odd cost in the Deep Desert (the refund no longer halves anything, #1211, so this no longer affects Recycle base).

**Licence position.** As for the other files of this folder that come from the game's tables: identifiers and whole numbers only; the game and its data belong to Funcom and
this project is unofficial. The notice is in `internal/notices/THIRD-PARTY-NOTICES.md` ("Building costs").

**How `items.json` was refreshed (#405, 2026-10-25).** Copied from the console fork at commit `82548d72` (`runtime/data/admin-items.json`, git blob `ecffc834`; the fork had merged the upstream release v1.4.52 by then). The one item the earlier copy (fork commit `ca3f4cd7`, blob `2746a605`) lacked is `MTX_IxianTotem_Patent`, "Ixian Icon", a building set. Its id is also in the game's own item tables (it has a row in `volumes.json`), so it is an
item of the game and not only of the console. The ids and names, categories, sources and DLC names of the other 2,558 items were already the same as in the fork's file. What the refresh added
are two fields: `group` (`component`, `refined_resource` or `raw_resource`; 59, 21 and 19 items) and `requiredSteamDlc` (the Steam id 4857580 of the eight Filmic Archive items). Nothing in
the editor reads the two fields yet except `/api/catalog/items`, which sends them with the rest.

**How `items.json` was refreshed again (#495, 2026-10-29).** Copied from the console's release v1.4.54 of 2026-10-28 (upstream repository, commit `a9d50345`, "Add Halloween event building unlocks"; the release tag v1.4.54 is the next commit, `a31086df`, and both hold the same file, `runtime/data/admin-items.json`, git blob `739ecaef`). The Project-Arrakis fork had not merged that release yet, so the source is the upstream commit. The file lists 2,573 items, 2,566 different ids. Compared with the file of #405 by id, the refresh adds 7 items and removes none: the Halloween 2026 building sets `MTX_HalloweenEvent_Crucifixion_Patent` (Decussate Cross), `MTX_HalloweenEvent_Fleshtube_Patent` (Flesh Sculpting Displays), `MTX_HalloweenEvent_LightPole_Patent` (Jury-Rigged Light Stand), `MTX_HalloweenEvent_RadiationCrate_Patent` (Sealed Radiation Containment Chest), `MTX_HalloweenEvent_RottingCorpse_Patent` (Cadaverous Decorations), `MTX_HalloweenEvent_Skeleton_Patent` (Osseous Decorations) and `MTX_HalloweenEvent_VacumBodies_Patent` (Vacuum-Sealed Body Display), all `buildings` / `BuildingSets`. All seven ids have a row in `volumes.json`, so they are items of the game and not only of the console. The other 2,559 items are unchanged (same ids, names, categories, sources, DLC fields and groups); the rules above (first entry wins for the seven duplicated ids, no `stackSize` or `volume` from the console) were applied again and give the same entries as before. The editor's file now holds 2,566 items.

**Four Halloween 2026 cosmetics added by hand (refs #495).** The console's release v1.4.54 lists the Halloween 2026 building sets but not four cosmetics that the game's own cosmetic table (`DT_ItemTableCustomizations`, the same table `customization_unlocks.json` is read from) carries and that `customization_unlocks.json` already unlocks: `Halloween2026_Radsuit_Variant` ("Derelict Recovery Suit"), `Halloween2026_PlagueDoctorMask_Hood` ("Contagion Cowl"), `Halloween2026_PlagueDoctorMask_NoHood` ("Contagion Visor") and `Swatch_Halloween2026` ("Hot Zone"), all `customizations` / `Customizations`, appended at the end of the file. The names are the customization display names from the game's data; the name the inventory item itself shows in its tooltip was not checked and may differ. None is an `MTX_` id and none needs a DLC, so none is entitlement controlled; they fall in "Other cosmetics" and are unlocked one at a time by id. The catalog now holds 2,570 items (2,566 from the console's file plus these four) and 346 customizations.

**The seven ids the console lists twice** (`RespawnBeacon`, `Stilltent`, `Thumper`, `UniqueThumper`, `UniqueThumper_02`, `UniqueThumper_03`, `Stilltent_Unique_01`; once as a placeable and once as a
weapon): the rule is that the first entry in the console's file wins, and there the placeable comes first, so the item is a placeable with the placeable's name. For five of them both entries
give the same name. For `UniqueThumper_02` and `UniqueThumper_03` the weapon entries are named "Wormsong Echo" and "Song of Shai-Hulud" while the placeables are "Clapper Mk2" and "Clapper Mk3". Which of the
two names the game shows for those two cannot be told from the save or from the game's item tables (neither carries names), so the placeable names stay and the question is open.
The `stackSize` and `volume` the console carries were not taken: the game's own tables (`stacks.json`, `volumes.json`) are used for those.

**How `volumes.json` was checked.** Of the 106 items for which the Dune Docker console's item file (`runtime/data/admin-items.json`) carries a measured unit volume, 103
have exactly the value the game's table gives (for example Aluminum Ingot 0.7, Copper Ore 0.2, Mouse Corpse 5, fuel canisters 2 to 5). The other three
(`T2MuaddibComponent`, `T4ShieldWallComponent`, `ExperimentalWindTurbineComponent`) are 1.0 in the console file, which its own change log describes as a placeholder, and 0.1 in
the game's table, like the other components. The editor uses the game's table. The volume of an inventory is the sum of unit volume times stack size over its rows (a row's own
`volume_override`, which the game reads per unit, replaces the table value); that the sum equals the number the game shows is checked in the editor's tests against the rule, not
yet against the game on a live character.

**Game build of `volumes.json`.** The installed game's Steam manifest (`appmanifest_1172710.acf`, read on 2026-10-24) names build `26083551`, last updated on 2026-10-22 13:59
UTC, with the target build equal to the installed one; the tables were read from that build, with a read-only reader of the game's container files, on 2026-10-24.

**Game build of the other two files.** The installed game's Steam manifest (`appmanifest_1172710.acf`, read on 2026-10-22) names build `20502675`, last updated by
Steam on 2025-10-23 09:07 UTC, with the target build equal to the installed one. Both files were added after that date (2026-10-20 and
2026-10-22), and the game had no later update, so they were read from build `20502675`. The tables are read from the installed game's content
files, read-only; nothing in the game is changed by reading them.

**Made again for game 1.6.0.0 (#1334, 2026-12-01).** All three files were made again from the tables of Steam build `26983797` (the installed game's manifest, last updated
2026-12-01 12:01 UTC, target build equal to the installed one), read on 2026-12-01, read-only, with the trainer's `pakread dumpassets` (`DT_BaseItems|CDT_BaseItems` and
`DT_ItemTableCustomizations`) and `tools/itemtablesgen` of this repository (`go run ./tools/itemtablesgen -items <folder of the DT_BaseItems_* dumps> -customizations <the
DT_ItemTableCustomizations dump> -out internal/catalog`). The rule was checked first against the dumps of 2026-10-24: it gives `volumes.json` and `stacks.json` of that day byte for
byte (an id that two tables list with different values is left out of the file of that value; `stacks.json` lists only ids above 1). `customization_unlocks.json` takes every row of
the table that has at least one unlockable customization; it had no dump of its day to check against. Against the files of before, nothing was removed and no value of an existing id
changed except one customization (`MTX_Kirab_Buggy_Variant` now unlocks `MTX_Buggy_Kirab`, not `MTX_Buggy_HRC`): 517 item ids were added to `volumes.json` (4,210 to 4,727), 33 to
`stacks.json` (221 to 254) and 30 to `customization_unlocks.json` (392 to 422). The files carry all changes of the game since the earlier reads, not only those of 1.6.0.0: no dump
of the builds in between exists to tell them apart.

**Not recorded in the repository for the earlier reads** (so not stated here): the tool and the exact files used to read the tables, and any licence or terms-of-service
position on using them. The notice for these two files is in `internal/notices/THIRD-PARTY-NOTICES.md` ("Stack sizes and cosmetic unlock ids").
The game and its data belong to Funcom and this project is unofficial. Whoever refreshes either file should add the game build, the tool and the
files used to this table in the same pull request.

## place-names.json (#500)

| File | What it is | Source | Added |
|---|---|---|---|
| `internal/ops/place-names.json` | For 14 `LocationKey`s (32 upper-case hexadecimal digits), the name of the place the key stands for: a trading post (kind `tradepost`) or, for the three Deep Desert keys, a taxi service point (kind `taxi`) (`{"name", "kind", "alias"?, "derived"?}`) | The game's own tables: `DT_StaticLocationData` (the rows tagged `Exploration.POI.TradePost`: the row name is the key, `m_PackageName` names the map object the post belongs to) and `ST_Localization_Dialogue` (the ornithopter pilot's destination choices: the names a player sees) | #500, 2026-10-30 |

It is in `internal/ops` and not in this folder because only `internal/ops/places.go` reads it, to name the `TradingPost` markers of a save in Admin > Movement > Go to a place. The save does not carry the name of a place: a marker has the type `TradingPost` and a payload that starts with a `LocationKey`.

**What each name is.**

| Places (keys) | Map object in `DT_StaticLocationData` | Name | How the name was obtained |
|---|---|---|---|
| Pinnacle Station (3) | `CB_Arrakis_Generic_M_05_PinnacleStation_MarkerName` | Pinnacle Station Tradepost | **Read** from the game's text: the pilot's choice `DIALOGUE/DIALOGUE_OPTION_D6TNQ` ("Pinnacle Station Tradepost.") |
| Crossroads (2) | `CB_Arrakis_Generic_S_02_TP_Crossroads_MarkerName` | Crossroads Tradepost | **Read**: `DIALOGUE/DIALOGUE_OPTION_LFRWB` |
| Griffin's Reach (1) | `CB_Arrakis_Generic_S_14_TP_GriffinsReach_Gameplay` | Griffin's Reach Tradepost | **Read**: `DIALOGUE/DIALOGUE_OPTION_X4D2Y` |
| Mirzabah's Shadow (5) | `CB_Trading_Post_MirzabahsShadow_Gameplay` | The Anvil Tradepost; the filter also matches "Mirzabah's Shadow" | **Read**: `DIALOGUE/DIALOGUE_OPTION_WI65H`. That the Mirzabah's Shadow level is the post the game calls The Anvil is read from the game's data too: the marker of the key `2445CEFC...` (object `CB_Trading_Post_MirzabahsShadow_Gameplay`) names itself `WORLD_MAP_LOCATION_Survival_VermiliusGap_Tradingpost1` in its payload, and that entry of `ST_Localization_NPCs_World` reads "The Anvil"; the pilot's list has "The Anvil Tradepost" and no other fourth post |
| Deep Desert (3) | `DeepDesert_1_Travel` | Deep Desert Taxi Service (kind `taxi`) | **Derived** (`"derived": true`): the three rows carry the trading-post tag in `DT_StaticLocationData`, but they are the Deep Desert's Taxi Service points (#516: the Deep Desert has no trading posts, only taxis; #512 first named them "Deep Desert Tradepost", which was wrong). The game's text has no name for them that was found, so the editor names them by the map they are on and the kind is set by the tool's table. They are listed under Taxis, never under Trading posts, on the Deep Desert map only. No save checked holds a `TradingPost` marker with one of these keys, so the name has not been seen in practice |

The one row of the table named `TradingPost` (no map object) is the generic tag row, not a place, and is not in the file. Rows of the Mirzabah's Shadow object that do not carry the trading-post tag are not posts and are not in the file. Where several keys name one place (3 for Pinnacle Station, 5 for Mirzabah's Shadow, 2 for Crossroads, 3 for the Deep Desert), a save may hold more than one marker of it; each is listed, and the editor adds the first six digits of the key to the name only when two listed places of one heading would otherwise be called the same.

The names are the game's own short text for places (four place names), kept because a name is what the page has to show; the file holds nothing else of the game's text. The same three names (Griffin's Reach, Pinnacle Station, Crossroads) were also read from screenshots of the in-game pilot's list on 2026-10-30, which agree with the text. The pilot's text says "Crossroads Tradepost", while the map's own text for the same post is "The Crossroads Tradepost"; the editor uses the pilot's, as the operator's screenshot has it.

**How place-names.json is made.** `tools/placenamesgen` (`go run ./tools/placenamesgen -locations <DT_StaticLocationData dump> -dialogue <ST_Localization_Dialogue dump> -build <build> -read <date> -out internal/ops/place-names.json`; its comment states the rule and holds the table of map objects and text keys). It reads the two JSON dumps, in the shape any table dump has (a one-element array; `Rows` for the data table, `StringTable.KeysToEntries` for the text table). Every row that carries the tag `Exploration.POI.TradePost` and has a 32-digit row name is a trading-post key; the map object of its package name picks the name, and the kind (`tradepost`, or `taxi` for `DeepDesert_1_Travel`), from a short table in the tool; a trading-post row whose object is not in that table stops the tool with an error, so a new post in a later game build is never named by guess. Making the dumps takes a reader of the game's container files, which this repository does not contain. **Game build:** not recorded (the game as installed on 2026-10-30, read-only; the Steam manifest was not read); the file records the day (`read`). The same tool, run on the dumps of a later build, gives the file for that build. The names are kept complete by `TestEveryGameTradePostKeyHasAName` (#869): it holds the game table's 14 trading-post keys as a checked-in list (read 2026-11-16, no game files needed) and fails when one has no name in the file or the file and the list differ; a key a later build adds still shows as "Unnamed trading post".

## place-arrivals.json (#515)

| File | What it is | Source | Added |
|---|---|---|---|
| `internal/ops/place-arrivals.json` | For the four Hagga Basin trading posts (by the name in `place-names.json`) and the two hubs (Arrakeen, Harko Village; by map name), the game's own arrival point: `{"x", "y", "z", "observed"}` in game units, the axes of the save's `markers` table | The game's own level data: the destination placement the ornithopter pilot's trip uses for each place (the origin of the level block plus the offset of the destination, turned by the block's yaw) | #515, 2026-10-30 |

It is in `internal/ops` and not generated: `tools/placenamesgen` makes `place-names.json` from table dumps and cannot make these numbers, which come from level data, so they are kept in a second committed file that the tool does not write (the tool's reproducibility is not affected; its header says so). Only `internal/ops/places.go` reads it, to fill X, Y and Z of Admin > Movement > Go to a place for a named trading post or hub. A place with no entry (a base, a vehicle, a trading post whose key `place-names.json` does not have) keeps the position of its marker or of the base or vehicle itself; a Deep Desert taxi service point is at its standing position from `deep-desert-taxis.json` (#521). Since #521 the two hubs are listed from every map, each at its point here, and a move into a hub is accepted by the editor only to that point.

**How the points were derived.** For each place the point is the origin of its level block plus the destination offset of the trip, rotated by the block's yaw; the values are static in the game's data. **`observed`**: `true` means the computed point equals the destination of a trip seen in a single-player log (Pinnacle Station and The Anvil to 0.1 cm; Arrakeen and Harko Village exactly); `false` means the point is only computed and has not been seen in use (Griffin's Reach and Crossroads). The file is checked for shape by `TestPlaceArrivalsFileIsWellFormed` (6 places, finite numbers, an `observed` flag on each, every name a trading post of `place-names.json`, every trading post of that file covered) and the same test pins the six values. **Not checked in the game**: that a character put at a point stands on the ground; the operator's check (on a copy) is listed in the issue, and for Griffin's Reach and Crossroads it also says whether the point is ground or a roof.

The game build is not recorded (the game as installed on 2026-10-30, read-only); the file records the day (`read`). The pilot's other rules (fares, the post you stand in, tags) are not copied: the editor only uses the point.

## deep-desert-taxis.json (#521)

| File | What it is | Source | Added |
|---|---|---|---|
| `internal/ops/deep-desert-taxis.json` | For the three Deep Desert taxi service points (the keys of `place-names.json` whose kind is `taxi`): the grid cell the marker lies in, the marker's position, the standing position beside it, and an `observed` flag, in game units (the axes of the save's `markers` table); and the rectangle and sector count the cells are counted on | The game's own level data: the level `DeepDesert_1_Travel`, which holds the three Taxi Service markers (each carries the `LocationKey` of its table row as its `m_Guid`) and three static spawn locations, one beside each marker | #521, 2026-10-30 |

The file holds identifiers, names and numbers only. It is read by `internal/ops/place_taxis.go` and nothing else, to list the three points under Taxis in Admin > Movement > Go to a place whenever the chosen map is the Deep Desert, whether or not the save holds a marker for them.

**How it is made.** `tools/deepdeserttaxisgen` (`go run ./tools/deepdeserttaxisgen -level <dump of DeepDesert_1_Travel> -names internal/ops/place-names.json -read <date> -out internal/ops/deep-desert-taxis.json`; its header states the rule). It reads one JSON dump of the level (a JSON array of the package's objects) and `place-names.json`. A marker is an actor of the class `BP_AutoDiscoveredStaticMarkerActor_C` whose `m_Guid` (hyphens removed) is a taxi key; its position is the `RelativeLocation` of its root component (these actors have no parent, so it is a world position). The standing position is the first slot of the nearest spawn location (an actor of the class `BP_StaticSpawnLocation_C`, within 100 m, one per marker) added to that actor's root position, the slot turned by the actor's yaw. Numbers are rounded to one decimal. The tool stops with an error when a taxi key has no marker, two markers share a key or a spawn location, a marker has no spawn location beside it, or a point is not in row A. Making the dump takes a reader of the game's container files, which this repository does not contain; the tool reads only the JSON. **Game build:** not recorded (the game as installed on 2026-10-30); the file records the day (`read`).

**The grid and row A.** The Deep Desert grid is the one the editor draws its Deep Desert picture on (`internal/ops/livemap.go`, the rectangle of `liveMaps`, "DeepDesert"; `internal/web/static/maps/deep-desert.png`): nine sectors across (columns 1 to 9 along X, left to right) and nine down (rows I at the top to A at the bottom, that is A at the greatest Y). The level's three markers lie in cells A2, A5 and A8 of it, and each spawn location lies in the same cell as its marker; the tool refuses any other row. As a cross-check, the game's own world data for the Deep Desert in its main map (the world generator's size of 24,384 m on a side, nine sectors of about 2,709 m, and its origin offset of -512 m on both axes) describes a square of the same size as the editor's rectangle to within about 100 m, and with it the three markers fall in the same three cells. The game's full-screen map data gives the extents as plus and minus 12,192 m about the origin, which is a different reading of the frame (it would put only one of the three in the top row); the editor's rectangle, which the picture is drawn on and which the game's world generator agrees with, is the one used. That the bottom row of the picture is the in-game row A is the picture's labelling (and the operator's statement that the taxis are in row A, which is the row the markers fall in); the game's data read here does not name the rows. `TestDeepDesertTaxisFileIsWellFormed` checks the file (three keys, each of kind `taxi`, finite numbers, an `observed` flag, each in row A, the standing position in the marker's cell and within 100 m of it, the file's grid equal to `livemap.go`'s rectangle) and pins the values. Row A is static, so no layout is consulted.

**`observed`** is `false` on all three: nobody has stood at these points in the game yet. **Not checked in the game**: that a character put at a standing position stands on the ground, and that the point is the one beside the taxi; the operator's check (on a copy) is listed in the issue. The level also holds six overland arrival destinations (`Overland_to_DeepDesert1_*`) for trips into the Deep Desert; they are not used here.

## landsraad_fixed_places.go (the Landsraad board's fixed house places)

| File | What it is | Source | Added |
|---|---|---|---|
| `internal/ops/landsraad_fixed_places.go` | For each of the 25 Landsraad houses, where its representative stands: the save's map name, the world position in game units (the axes of the save's `markers` table) and, on the Hagga Basin, the area number; for Tseida a words field ("The Anvil Tradepost") because its position is the tradepost's | The game's fixed map places as shown by the reference map (https://dune.gaming.tools, read 2026-11-15). Checked against the 18 representatives that have a marker in a real save (position, map and area number agree to within 2 cm); Tseida's place from the public guides named in `internal/notices/THIRD-PARTY-NOTICES.md` (location facts only) | this change (refs #639) |

It is used only by `internal/ops/landsraad_locations.go`, for a house whose representative has no marker in the save; a marker in the save always wins. The file holds house names, map names and numbers only. Not checked in the game: that the position of The Anvil Tradepost is where Tseida's representative stands (the reference map has a control point of the house 700 cm from it, no representative).

## vehicles.json (#401, moved in #555)

The vehicle tables (`vehicles.json`) moved to the kit module as `kit/gamedata/vehicles/vehicles.json`, unchanged. Its source, build and the way `tools/vehiclegen` makes it are in `kit/PROVENANCE.md`; `vehicles.go` there reads it and `internal/ops/vehicle_spawn.go` writes a vehicle from it.

## decree-names.json (#608)

| File | What it is | Source | Added |
|---|---|---|---|
| `internal/ops/decree-names.json` | For the 11 Landsraad decree ids of a single-player save (`landsraad_decrees.decree_name`), the name the game shows and, for ten of them, its one-line effect (`{"name", "variant"?, "effect"?, "derived"?}`) | The game's own data table `DT_LandsraadDecrees`: the `Name` and `EffectText` columns (English text) of its 10 rows | #608, 2026-11-15 |

The save holds only the game's internal id of a decree, so the Landsraad tab used to show readable forms of the ids (`Experience Rate Increase`). The game's table names every decree: `ExperienceRateIncrease` is "Scholarly Collaboration", `RangedDamageIncreased` and `MeleeDamageIncreased` are both "In Honor of the Fallen" (the file adds `variant`, Ranged or Melee, and the editor shows it in brackets so the two can be told apart), `CraftingCostReduced` is "CHOAM Production Contract", `DropInventoryOnDefeatActive` is "The Right of Salvage", `RepairAndRefiningTimes` is "CHOAM Refining Contract", and the four `SpecialVendorActive_*` rows are "Exclusive Vehicle, Weapon, Armor and Tool Import Rights". The plain `SpecialVendorActive` row has no row in the game's table; its entry, "Special Vendor", is the editor's own wording and is marked `derived`, and the page says "name unconfirmed" beside it. The game's table also has a longer narrative text for each decree; it is not copied. The names were cross-checked against the community wiki's Landsraad page (awakening.wiki, read 2026-11-15; its licence is CC BY-NC-SA 4.0, so none of its text is copied): all ten names agree.

**Game build:** `26592269` (the installed game's Steam manifest `appmanifest_1172710.acf`, read on 2026-11-15, last updated on 2026-11-12, target build equal to the installed one); the table was read on 2026-11-15, read-only, from the installed game's content files. The tool and the exact files are not part of this repository (the same rule as for `place-names.json`). To refresh: read `DT_LandsraadDecrees` again after a game update, compare the row names with the keys of the file, and add any new row; a decree id the file does not have still shows (as a readable form of the id, marked "name unconfirmed"), and a test fails when a decree id of the test save has no entry.
