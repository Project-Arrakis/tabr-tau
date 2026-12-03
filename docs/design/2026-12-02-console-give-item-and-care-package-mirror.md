# Mirroring the console's Give Items and Care Package (#1390)

Design note, 2026-12-02. Docs only: no code, no save access. Related: #1388 (category icons), #1389 (item pictures), #1392 (Give currency), #417 (care package, closed), #1148, #1126.

Two sides are compared. **Console** means the Dune Docker console at its current main (ca618636, read only): `ItemCatalog.tsx` is `console/web/src/components/common/ItemCatalog.tsx`, `CharacterAdminUI.tsx` is `console/web/src/features/players/CharacterAdminUI.tsx`, `CarePackagePanel.tsx` and `CarePackageGrantHistory.tsx` are in `console/web/src/features/carePackage/`, `carePackage.ts` is `console/web/src/api/carePackage.ts`. **Editor** means `internal/web/static/app.js` (`app.js` below) unless a path is given.

## Recommendation

1. Build one item picker and use it in both places. The picker is the part the console shares (`ItemCatalogSelector`, `ItemCatalog.tsx:40-122`, used by `CharacterAdminUI.tsx:1446` and `CarePackagePanel.tsx:356`). The editor has the same idea one level down: both its rows already share `itemPicker` (`app.js:294`) and the augment rows (`AUG_ROWS`, `app.js:339`).
2. Make the new picker a drop-in for the box the editor has now. The box keeps its id (`gt`, `kitItem`), so `pickedItemId` (`app.js:300`), `needItem` (`app.js:307`), the change handler (`app.js:4138-4142`), `showGiveAugments` (`app.js:321`) and `restoreAugBlocks` (`app.js:340`) do not change. A card click writes the item into that box and sends the same change event. That keeps the Give write path, the augment block, the queue and the kit apply byte for byte as they are. Only the way an item is chosen changes.
3. Keep the editor's own augment block (decided 2026-12-02). Mirror the picker, the Selected Item row and the wording only.
4. Drop everything that is multiplayer or server-side: auto-grant rules, the Care Package on/off switch, grant to an online player, the whisper message, the grant history with retry. The editor edits one save; its write log already records each edit.
5. Pictures arrive with #1389. Build the picker first with a picture hook that answers "none", so every card shows the no-picture tile; the table lands later with no change to the component.
6. Ice goes in the Give currency drop-down (#1392), not as a second button beside the picker.

Total: six slices (four for the picker, one for pictures, one for #1392), four of them UI only. The high write-path review is needed for slice 4 (the care package row, because it changes how a kit line is built) and slice 6 (#1392 deletes a write handler). Details below.

## The console's Give Items card

Where: Player > Character, a collapsible card "Give Items" (`CharacterAdminUI.tsx:1446`), above Inventory.

| Part | Console | Editor today |
|---|---|---|
| Card | Collapsible toggle, header "Give Items" (`CharacterAdminUI.tsx:1446`) | Card "Give item", always open (`app.js:1095`) |
| Item choice | `ItemCatalogSelector`: a scrolling panel of picture cards (`ItemCatalog.tsx:88-116`) | One text box with a browser drop-down of names (`itemPicker`, `app.js:294`; box `gt`, wide) |
| Category | "Choose Category" drop-down; `All Categories (2739)`, then each category with its count, in name order, title-cased (`ItemCatalog.tsx:61-66`, `:75-79`). Changing it clears the selection (`:76`) | None. The catalog has a category on every entry but `loadCatalog` keeps only id, name and kind (`app.js:253-275`) |
| Filter | "Filter loaded item catalog" box; matches name, id, category and source, case-insensitive (`ItemCatalog.tsx:67-70`, `:81`) | The box itself; the browser matches name or id |
| View | Grid or list toggle, grid first (`:45`, `:82-85`) | None |
| Grid card | Picture left, bold name (cut with an ellipsis), small line "id - Category", "Unfinished Name" flag, "Requires <DLC>" line (`:102-114`) | None |
| List row | Table: Preview, Item Name, Item ID, Category, Source (`:89-101`) | None |
| No picture | `image-unavailable.png` tile ("IMAGE UNAVAILABLE") when the file fails to load (`CatalogItemThumb`, `:284-294`) | None |
| Order | Named items first, "unfinished" names last, then by name, then id (`:71`) | Catalog order (by name) |
| Selected item | A panel with a large picture and name, id, category, source, requires (`:117-120`) | The name in the box |
| Selected Item row | Label "Selected Item", Quantity, Grade 0-5 (`ItemGradeSelect`, `:330-338`), Augments multi-select and Aug. Grade when the item takes augments, buttons "Give Item" and "Add Item" (`CharacterAdminUI.tsx:1446`). Both buttons are disabled until an item is picked | One row: picker, Qty, Grade, Give, Add to queue; Augments block under it (`app.js:1095-1097`) |
| Queue | Table: Preview, Item Name, Item ID, Quantity, Grade, Augments, Aug. Grade, Actions (edit in place, remove); the main button becomes "Give Package" (`CharacterAdminUI.tsx:1447-1449`, edit `:395-401`) | Tags "2 x Name (grade 3) + augments" with x, buttons "Give queued items" and "Clear" (`app.js:1098`); stored in the browser (`loadQueue` `app.js:541`, `keepQueue` `app.js:558`) |
| Delivery note | "Grade 0 items ... use the live grant path and require the player to be online ... database grants; relog" (`CharacterAdminUI.tsx:1446`, rules `:72`, `:403-441`) | Own note: "Pick an item by its in-game name ..." (`app.js:1099`) |
| Typed ids | Not possible in the grid; the filter only narrows | Any valid template id can be typed, and ids already in the save but not in the catalog are listed (`EXTRA_IDS`, `app.js:248`, `pickedItemId` `:300`) |

Two facts that shape the design. The editor's catalog entry already has the console's shape (`internal/catalog/catalog.go:58-66`: id, name, category, source, required DLC, group), and `/api/catalog/items` already sends all of it (`internal/web/server.go:727`), so no server change is needed for the picker. And the console renders every card at once (`ItemCatalog.tsx:102`), about 2,700 of them; the editor redraws its whole page after most actions, so a picker built the same way would be slow and would lose its state.

## The console's Care Package

Where: its own panel, "Care Package" (`CarePackagePanel.tsx:320`), with a Create tab and a Configure tab (`:330-345`).

| Part | Console | Editor today |
|---|---|---|
| Package list | One drop-down "Select Package" plus "Delete Package" (`:343-344`); one active package | A table of kits with Apply, Edit, Duplicate, Export, Delete; New kit; import and export files; up to 20 kits (`kitsCard`, `app.js:994-1010`; limits `internal/kits/kits.go:24-34`) |
| Create | "New Package Name" + "Add Package" (`:339-340`, `addCarePackage` `:168`) | "New kit" opens the editor (`kitEditor`, `app.js:1011`) |
| Name | "Package Name" box (`:346`) | "Name" box, with a tip about the allowed characters (`app.js:1014`) |
| XP | "Grant [n] XP" (`:347-351`) | XP and Skill points boxes (`app.js:1021`) |
| Message | "Send Message": a private whisper after the grant (`:352`) | None |
| Item rows | A toggle "Select Items" holding the same `ItemCatalogSelector`, then "Selected Item", Quantity, "Add Item" (`:353-367`). Note: "Care Package items are granted as live-safe Grade 0 rewards. Use Give Items for graded or augmented gear" (`:365`). Grade and augments are dropped on save (`:292`, `:305`; `carePackage.ts:9` allows the fields) | A box "Add an item" with the same picker, Qty, Grade, "Add to kit", augment block under it (`app.js:1015-1016`). Grade and augments are kept per line and applied (`kitAddLine` `app.js:3645`, `ApplyKit` `internal/ops/kit.go:32`) |
| Item table | Preview, Item Name, Item ID, Quantity (edit in place), Actions (`:369-377`) | Item, Quantity (editable), Grade, Augments, Remove (`app.js:1017-1020`) |
| Raw text | "Developer raw package item textarea" (`:378`) and "Raw Care Package JSON" (`:515`) | Kit file export and import (`kitDownload`, `kitImport`, `app.js:1032-1050`); the file is checked first |
| Save | "Save Package" asks first (`:380-396`) | "Save kit" (`app.js:1022`); kits live in the editor's own settings, not in a save |
| On/off | "Care Package" switch (`:324-328`) | None needed |
| Auto grant | Tab with rules: package, "First Online" or "Last Seen", check interval, eligibility list (`:407-441`, `:421-425`) | None (single player) |
| Manual grant | Tab: package, an online player, "Grant Package" (`:442-474`) | "Apply" on a kit: a dry run lists what would be given and what would not fit, then asks; one edit, backup, queued while a world is loaded (`kitApply`, `app.js:3744-3762`) |
| History | "Grant History" table with Completed, Player, Package, Result, Details, Retry and Clear (`:487-495`; `CarePackageGrantHistory.tsx:40`, `:96`) | None. A second apply in one session asks with that said (`kitApplied`, `app.js:981`) |

## Comparison table

Size: S under a day, M one to two days, L more. Risk: UI = display and input only; WRITE = touches what Give or Apply sends or the code that applies it.

| # | Element | Decision | Reason | Size | Risk |
|---|---|---|---|---|---|
| 1 | Category drop-down with counts | Mirror | Operator's list; the data is there. Counts are ours, from our catalog (2,972 entries, 13 categories incl. `placeables`), so they will not equal the console's 2,739 | S | UI |
| 2 | Filter box | Mirror | Same fields (name, id, category, source); keep the typed template id working (see 14) | S | UI |
| 3 | Grid / list toggle | Mirror | Operator's list; grid first | S | UI |
| 4 | Picture cards: picture, bold name, "id - Category" line | Mirror | Operator's list | M | UI |
| 5 | "No picture" tile | Mirror | Same behaviour as the console's `image-unavailable.png`; our own wording "No picture" and a tile drawn in CSS, so no extra file | S | UI |
| 6 | Unfinished-name flag and sort-last | Mirror | The editor has no such field today; only add it if the catalog gets one. Until then skip | S | UI |
| 7 | "Requires <DLC>" line | Mirror | `requiredDlc` is already in the entry | S | UI |
| 8 | Selected item panel (large picture, details) | Keep ours, smaller | A one-line summary (picture, name, id, category) inside the picker is enough; the console's panel is a key-value grid | S | UI |
| 9 | Selected Item row: Quantity, Grade 0-5, Give Item, Add Item | Mirror the layout and words | Operator's list. Buttons stay disabled until an item is picked (the editor now answers with a message instead). Same ids (`gq`, `gg`, `give`, `queueAdd`), same requests | S | UI |
| 10 | Augment block, "Grade of added augments", Slot 1-3 | Keep ours | Operator decision 2026-12-02. Attaches under the Selected Item row exactly as now (`gaug`, `kitAug`) | none | none |
| 11 | Console's Augments multi-select and "Aug. Grade" in the row | Drop | Replaced by ours (10) | none | none |
| 12 | Queue as a table with pictures and in-place edit; "Give Package" | Mirror, later | Same data as `giveQueue` (`app.js:371`); the entries and the request (`/api/player/give-items`, `app.js:3763`) do not change | M | UI |
| 13 | Console's delivery note (live grant vs database grant, relog) | Drop; keep ours | The editor has no live grant path. Our note says what is true: written to the save at once after a backup at the main menu, queued while a world is loaded | S | UI |
| 14 | Typed template ids and ids only in the save | Keep ours | The grid cannot show an id the catalog lacks. The filter box stays an input: an exact id or label picks it, as `pickedItemId` does now; ids from the save are listed under "In your save" | S | UI |
| 15 | Collapsible card | Keep ours | The editor's cards are not collapsible; one picker panel per card, open | none | none |
| 16 | Package list as a drop-down | Keep ours | The kit table with Apply, Edit, Duplicate, Export, Delete is richer and already built | none | none |
| 17 | Care package item rows use the shared picker | Mirror | Operator's goal: one picker | M | WRITE (the line is built by `kitAddLine`) |
| 18 | Care package lines are Grade 0 only | Keep ours | The kit keeps grade and augments per line (#417); dropping them would remove a feature and change `ApplyKit` | none | none |
| 19 | Care package message (whisper) | Drop | No chat or other player in single player | none | none |
| 20 | Care Package on/off switch | Drop | Nothing runs by itself | none | none |
| 21 | Auto-grant rules, interval, eligibility | Drop | Multiplayer / server | none | none |
| 22 | Manual grant to an online player | Drop | Ours is Apply to the character in this save | none | none |
| 23 | Grant history, retry, clear | Drop | The write log records each apply; a second apply asks. A history list would need new stored state for no single-player use | none | none |
| 24 | Raw JSON and raw item textarea | Drop | The kit file import and export are the editor's version, and are checked | none | none |
| 25 | Give XP, Give Intel, Faction reputation | Keep ours | Already on Overview (`app.js:1061`, `:3628`, `:3630`, `:3770`); no picker involved | none | none |
| 26 | Give Currency drop-down | Mirror in #1392 | Solari, House credit, Ice in one drop-down. The editor already has a wallet drop-down (`curSel`, `app.js:1059`; `currency` `app.js:3629`; `/api/player/currency` takes 0 or 1, `internal/ops/rewards.go:127-130`) | S | UI for Solari and House credit; Ice is WRITE-adjacent (below) |
| 27 | Give Ice quick reward (Red-Blink#356) | Mirror through 26 | Ice is the item `ProcessedIce` with a stack of 5,000 (`internal/catalog/stacks.json`), not a wallet currency. The drop-down sends the existing give request (`/api/player/give`, `give` `app.js:3764`), so the stack split, slot and volume checks are the ones Give item already has. No new write code. A separate button beside the picker would be a second way to do the same | S | UI, existing give path |
| 28 | "Solari in backpack" row | Keep ours | Item stacks, a different thing from the wallet (#1392 keeps it) | none | none |
| 29 | Item pictures | #1389 | Table template id to file; the picker only asks `pictureFor(id)` | M | UI |
| 30 | Category icons (rail) | #1388 | Not part of the console's picker; not used here | none | none |

## Shared picker design

One component, `itemBrowser`, in `app.js` beside `itemPicker`. `itemPicker` stays as it is for its other three callers (the cargo hold, the base container boxes, `app.js:2061`, `:2125`, `:3587`); only Give item and the kit row switch. It is plain DOM built once per use, the same style as the rest of the file; no new dependency, no framework.

**Props** (one options object):

| Prop | Meaning |
|---|---|
| `id` | The id of the input that holds the chosen item: `gt` for Give item, `kitItem` for the kit row. Today's id, so nothing that reads the box changes |
| `cat` | The catalog list from `loadCatalog` (now with `category`, `source`, `requiredDlc` kept per entry) |
| `wide` | As now (`pick-wide`) |
| `onPick` | Optional. Default: send a `change` event on the input, which reaches `showGiveAugments` through the existing handler |
| `pictureFor` | `(id) => url or ''`. Default `() => ''` until #1389; `''` draws the no-picture tile |
| `max` | Cards drawn at once (default 120), with a "Show more" button |

**State** is kept in a small module object keyed by `id` (category, filter text, view, how many cards are shown, scroll position). The page redraws after most actions (#1148 hit this for the augment block), so the component draws itself again from that object and puts the state back; the chosen item is the input's value, which the redraw code already keeps. This is the same method `restoreAugBlocks` uses. The category and view stay for the session; nothing is stored in the save.

**Behaviour:**
- Filter and category narrow `cat.list`; counts come from the whole catalog (not from the filter), as the console's do. "All Categories (n)" first; names are title-cased (for example "Schematics (684)"). The existing "(schematic)" and "(item)" label rule (`pickerLabel`, `app.js:252`) still decides what a card is called when two entries share a name, so the existing picker tests still describe the behaviour.
- Cards use `loading="lazy"` and `decoding="async"` (as the research pictures do, `app.js:1379`) and at most `max` are in the page, so a redraw never builds 2,700 nodes.
- A card is a button with `aria-pressed`; arrow keys move between cards; Enter picks. The filter box is a labelled input; Escape clears it. The grid and list switch are two pressed-state buttons, as the console's.
- A click on the chosen card picks nothing new (the console un-picks; here the box would empty and the augment block go with it, so a second click does nothing and "Clear" is a small link).
- Typing an exact template id or label in the filter box and pressing Enter picks it, as typing in the box does today (`pickedItemId`). Ids that exist in the save but not in the catalog are listed in a group "In your save" (`EXTRA_IDS`).
- The no-picture tile is drawn by CSS (a dark tile with the words "No picture"), so a missing file never shows a broken image; `onerror` swaps to it.

**Where the augment block attaches.** Unchanged: under the Selected Item row, in the div the page already draws (`gaug`, `kitAug`), filled by `showGiveAugments` after the change event. The picker does not know about augments.

**Used by:** Give item (`app.js:1095`) and the kit editor's "Add an item" (`app.js:1015`). Both put the Selected Item row (Quantity, Grade, buttons) under the picker; only the button names differ ("Give Item" and "Add Item" in Give; "Add Item" in the kit, as the console's Care Package row has it).

**One give flow.** Both screens already end in the same place: Give uses `/api/player/give` and `/api/player/give-items` (`app.js:3763-3768`), a kit apply calls `giveLinesInTx` inside `ApplyKit` (`internal/ops/kit.go:66`). The design does not merge the two requests; it keeps one function that turns a picker row into a line (`{ template_id, quantity, quality, augments, grade }`), used by `give`, `queueAdd` and `kitAddLine`, so the three cannot drift. This is the only part that touches code that builds what is written, and it moves no field.

## Slices, in order

Each slice is a separate branch and pull request, with the full test run and the existing give, queue and kit tests unchanged. The checks below are in addition to those.

| Slice | What | Tests | Risk and review |
|---|---|---|---|
| 1 | The catalog keeps `category`, `source`, `requiredDlc` per entry in `loadCatalog` (`app.js:253-275`). No screen changes. | A web test with a small catalog: the counts per category sum to the total; a table of the 13 current categories against `items.json` (so a new category in a refresh is noticed) | UI only |
| 2 | `itemBrowser` for Give item: category with counts, filter, grid and list, cards, no-picture tile, Selected Item panel, Show more. The Selected Item row (item 9) with the console's layout and words. Request and ids unchanged | New `web-tests/item-browser.test.mjs`: counts, filter (name, id, category), toggle, pick sends the change event and the augment block follows (as `give-augments-layout-1136`), redraw keeps category, filter and the item (as `give-error-keeps-form-1148`), typed id still gives, an id only in the save is listed, schematic and item with one name stay two cards (`give-picker-kind`), no-picture tile on a failing image, keyboard and a11y (`a11y.test.mjs`), at most `max` cards in the page. The old picker tests still pass | UI only; the high review is not needed, but the review reads that `give` and `queueAdd` still send the same body |
| 3 | The queue as a table with the picture, grade, augments and in-place edit; "Give Package" when it holds items | Queue tests (`queue-give-lines-1149`, `partialgive`) unchanged; new test for edit in place, remove, and that the body of `queueGive` is identical | UI only, same request |
| 4 | The care package item row uses `itemBrowser` (id `kitItem`); the shared line builder replaces the three copies | `carepackage.test.mjs` unchanged and green; a test that a line built from Give item and from the kit row for the same item is equal; the kit file import and export test unchanged | **WRITE: high review.** It touches `kitAddLine` and the line shape that `ApplyKit` reads. Go tests (`internal/kits`, `internal/ops/kit_test.go`) must pass with no edit; the put-back and gate tests are untouched |
| 5 | Pictures (#1389): the `pictureFor` table, category-aware placeholder, art manifest and notice | Tests of #1389 (hash proof, every item has a picture or a listed reason); one picker test that a mapped id shows its file | UI only |
| 6 | Give currency (#1392): drop-down Solari, House credit, Ice; Blood Marks removed | Per #1392; Ice test: the request sent is the give request for `ProcessedIce`, with the quantity split by the existing stack rule | **WRITE: high review**: it deletes a write handler (`/api/player/blood-marks`, the one-writer test, the gate and known-writer lists) and sends Ice through `give`. Not part of this design's picker work; listed because the operator asked for the pair |

Slices 1 to 4 do not wait for #1388 or #1389. Slice 5 needs #1389 merged or its local table. Slice 6 is independent and can go first or last.

## What the high write-path review checks

- Slice 4: a kit line built by the shared builder is field-for-field what `kitAddLine` built (`item`, `quantity`, `grade`, `augments`, `augmentGrade`); the saved kit file and the stored settings read back unchanged; `ApplyKit` and its dry run give the same answer for an old kit.
- Slice 6: nothing else called the removed route; the gate list and the docs agree; Ice goes through `give` only; the Solari and House credit calls are unchanged.
- Slices 2 and 3 only need the normal review, with one read of `give`, `queueAdd` and `queueGive` to confirm the requests are the same.

## Open questions for the operator

Ordered. Recommendation first in each.

1. **Pictures before or with the picker?** Recommendation: build slices 1 to 4 now with the no-picture tile everywhere, and let #1389 fill the pictures in slice 5. The picker is usable without pictures (names, ids and categories), and it does not wait for the 2,700 files and the hash proof. Alternative: hold the picker until #1389 lands.
2. **Ice and Solari quick buttons.** Recommendation: no extra button beside the picker; Ice comes with the Give currency drop-down (#1392), and "Solari in backpack" stays as it is. The console's Give Ice (Red-Blink#356) and a drop-down entry are the same thing, and a second control would be a second way to do one job. Alternative: add a "5,000 Ice" quick button next to Give item too.
3. **Care package rows: keep grade and augments?** Recommendation: yes, keep ours (the console drops them for a multiplayer reason: live-safe Grade 0 grants). Only the picker and the Selected Item row are mirrored; the kit lines stay as they are, and the console's note "Use Give Items for graded or augmented gear" is not copied.
4. **Queue as a table (slice 3).** Recommendation: yes, a table with a picture, because kit lines already are one and it makes the two screens read alike. It is a separate slice, so it can be dropped without touching the rest. Alternative: keep the tags.
5. **Category names.** Recommendation: use our catalog's categories as they are (13, including Placeables, and Buildings at 281 against the console's 3), with counts from our catalog; do not try to match the console's counts, since a different catalog gives different numbers. Alternative: regroup our entries to the console's 12 names, which needs a rule for where building sets and placeables go and a second table to keep current.
