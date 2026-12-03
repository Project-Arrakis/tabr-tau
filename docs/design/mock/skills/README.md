# Skills page: mock-up (refs #1418)

Design only: one static page, nothing in the editor changes. Inline CSS and script, made-up ranks, no network request, no external font; it works offline from a file (the pictures are the files in `pictures/`, next to the page). The colour tokens are the editor's own (`design/assets/tokens-fremen.css`, dark and Dayside). Query: `?theme=dark|light`, `?school=Trooper|Mentat|Planetologist|BeneGesserit|Swordmaster|Other`, `?bare=1` (hides the mock strip), `?q=text`, `?fold=Trooper/1,Trooper/2`.

Direction (operator, 2026-12-02): a nice Skills area that does not mirror the game's diamond trees; user-friendly and polished. So the page is lists with rank pips, not graphs.

## One page, a hybrid (after the UX review)

The first round had two variants. The UX review recommended tree cards in columns (variant A) as the base, with three things from the one-tree-at-a-time variant (B), and the operator chose that hybrid. `skills-a-columns.html` is it; variant B is dropped (its file is gone, it stays in the history of this branch).

* **Tree cards in columns** (one column on a phone): each card has a heading with a collapse button, "N of M learned, P pts spent, Q pts to max", Max and Reset for that tree (hidden while the card is folded), a progress bar and the skill list.
* **Sticky balance bar** (from B): Unspent and the Pay for changes switch stay on screen while the list scrolls.
* **Points to max** in every card header (from B).
* **Phone:** only the first tree of a school is open at the start, and the bulk actions sit behind a "More actions" disclosure.

Also: the Skill points panel (earned, spent, unspent, Set unspent points), Restore starter skills, Max all (school, all schools), Reset all skills to rank 0 (N); the school picker as tabs (arrow keys, Home, End; five schools and Other); the school header (picture, name, lore line, learned and spent, a "Sample skills" chip on the four placeholder schools); a filter box with Show (All, Learned, Not learned, Locked), Expand all and Collapse all; the Abilities and Techniques rows (3 slots each).

## Per skill

Picture, name, type chip (Ability, Passive, Technique, Spice effect), a Top skill chip on the tree's top skill, a Locked chip with a padlock, and the rank control: **one radio group per skill** (rank 0 shown as a small "0" clear target, then one pip per rank). One tab stop per skill; Left/Down and Right/Up change the rank, Home sets 0, End sets the top rank; the radio that is current says so in its name. The rules are written on the page (a line under the filter row), not only in a tooltip. With Pay for changes on, each pip's name carries what a click costs or gives back, the row shows "Next N pts", and a pip you cannot afford is dimmed and marked `aria-disabled` before you click it. A skill the catalog does not know shows "Rank unknown" and its points, as today.

## Pay for changes (decisions 2 and 3 below)

* On: a rank change, a tree Max, a school Max and Max all take their points from the unspent points; Reset (tree, all) gives the points back. Max is refused with a message ("needs N points and M are unspent. Nothing changed.") when the points are short, and its button is marked `aria-disabled` with the missing amount up front. The cost is on the button (school and all-schools Max) and in the card header ("pts to max").
* Off: Max, Reset and rank changes set the skill only; the unspent points stay.
* Tree Max and Reset apply at once and offer Undo; school Max, Max all and Reset all ask first with a plain two-step confirmation (the typed phrase is dropped) and offer Undo afterwards. Focus moves to Undo after a bulk change.

## Sample data and where it comes from

* **Trooper is real:** its three trees in game order (Gunnery 9 skills, Suspensor Training 7, Tactical Tech 6), skill names, kinds, icons and the neighbours that unlock each skill come from the installed game (report of #1487, `skill-tree-mapping.json`); point costs per rank come from the catalog the editor already carries (`internal/skills/admin-skill-modules.json`). The top skill of each tree is the one the game gates with the tree's capstone key (the one the game draws at the top, checked against the in-game Trooper screenshot). Ranks, the unspent points, the earned total and the slot picks are made up.
* **Locked** is inferred in the mock: a skill shows as locked while none of the neighbours that unlock it is learned. The real page shows the Locked chip, the Locked filter and the legend only if it can read the lock from the game; otherwise they are dropped.
* **The other four schools** keep their real tree names and use placeholder skills ("Skill name N"), placeholder pictures and a "Sample skills" chip.
* **Other** holds the seven skills the game keeps outside every tree (Healing Capsule, Stabilization Bomb, Healer Seeker, Remote Stabilization Mine, Gunsmith, Control Space and one whose game name is a placeholder), plus one skill the catalog does not know. Gunsmith is a different skill from the one in Gunnery. Two of them come with the raw game text "LOC_Ability: " and one is named "XX_"; the mock strips the first and shows "Unnamed skill (game name XX_)" for the second. These have no picture here.
* **Pictures:** the game has no picture for a tree (trees are text headers). The school picture is the Trooper banner cropped to a square (`trooper-portrait-200.png`, source texture `T_UI_SkillTree_Trooper_D`) and the school's small navigation icon. The 22 skill icons are the game's own 80 px white glyphs on a dark tile. Twelve game textures are shared by several skills, so two skills can show the same glyph; the name and type chip tell them apart. The lore line is a placeholder: the game's own text is not copied. See `docs/art-notice.md` for the terms of the game art.

## Decisions (settled by the operator unless marked open)

1. **Variant:** the hybrid above.
2. **Max charges the points when Pay for changes is on, and refuses with a message if short; Reset refunds.**
3. **Pips are a radio group per skill** with a clear-to-0 target and arrow keys.
4. **Locked skills stay editable.** The lock is shown only if the real page reads it from the game.
5. **Reset all** is a plain two-step confirmation plus Undo.
6. **Phone:** first tree open, bulk actions behind a disclosure.
7. **Open:** Abilities and Techniques are display only (no write path exists); the "LOC_" and "XX_" name clean-up is a display rule, not a catalog change.

## Element matrix (every control of the page today stays reachable)

| Control today | Where it is |
|---|---|
| Unspent points box and Set unspent points | Skill points panel |
| Pay for changes | switch in the sticky balance bar |
| Restore starter skills | panel (hidden on Other); behind More actions on a phone |
| Max all (school) and Max all skills of all schools | panel, with the cost and a confirmation |
| Reset all skills to rank 0 (N) | panel, two-step confirmation and Undo |
| School rail | school tabs (with picture) |
| "Other" group | last school tab |
| Skill table: name, type, rank bar, points, Set rank | row: name, chips, rank radio group, rank text, next cost |
| Earned, spent, unspent numbers | panel |
| New: filter box, Show, no-result state with Clear filter | above the trees |
| New: per-tree Max and Reset | card header (hidden when folded) |
| New: collapsible trees | card heading button; Expand all, Collapse all; a filter opens trees that have matches |

## Checks done on the mock

The page was opened headless at 1280 px and at 400 px, dark and light, and driven by a script (radio groups and arrow keys, clear to 0, Pay for changes charging and refusing, dimmed pips, Max and Reset with Undo, filter, no-result state, folded trees opening on a match, school tabs, Other, Reset all). The text floor is 12 px for names and 11 px for everything else, targets are 32 px (44 px at phone widths), reduced motion and forced colours are handled in the CSS. The screenshots are not part of this change.
