# Skills page: mock-ups (refs #1418)

Design only: two static pages, nothing in the editor changes. Inline CSS and script, made-up ranks, no network request, no external font; they work offline from a file (the pictures are the files in `pictures/`, next to the pages). The colour tokens are the editor's own (`design/assets/tokens-fremen.css`, dark and Dayside). Query: `?theme=dark|light`, `?school=Trooper|Mentat|Planetologist|BeneGesserit|Swordmaster|Other`, `?bare=1` (hides the mock strip), `?q=text`; B also `?tree=0|1|2|-1` and `?fold=Trooper/0,Trooper/1`.

Direction (operator, 2026-12-02): a nice Skills area that does not mirror the game's diamond trees; user-friendly and polished. So both variants are lists with rank pips, not graphs.

| File | What it shows |
|---|---|
| `skills-a-columns.html` | **A, tree cards in columns.** The three trees of the school side by side (one column on a phone). Each card: collapsible header (name, learned count, points spent), Max and Reset for that tree, a progress bar and the skill list. Dense and scan-friendly: a whole school is on one screen at 1280 px. |
| `skills-b-focus.html` | **B, one tree at a time.** A segmented control (the three trees and All trees), a larger skill list for the chosen tree and a side summary (learned, points spent, points to max, locked, Max tree and Reset tree, the school's three trees as small meters). All trees shows one collapsible list per tree. On a phone the summary sits above the list. |

Shared by both: the Skill points panel (earned, spent, unspent; Set unspent points; the Pay for changes switch; Restore starter skills; Max all of the school; Max all skills of all schools; Reset all skills to rank 0 with the typed confirmation), a school picker (five schools and Other, with a picture), the school header (picture, name, lore line, learned and spent), a filter box with Show (All, Learned, Not learned, Locked), the trees, and the Abilities and Techniques rows (3 slots each).

## Per skill

Picture, name, type chip (Ability, Passive, Technique, Spice effect), a Top skill chip on the tree's top skill, a Locked chip with a padlock, rank pips (click a pip to set that rank, click the highest filled pip to lower by one; each pip is a button with its own name for a screen reader), the rank as text (2/3), and the cost of the next rank. A skill the catalog does not know shows "Rank unknown" and its points, as today.

## Sample data and where it comes from

* **Trooper is real:** its three trees in game order (Gunnery 9 skills, Suspensor Training 7, Tactical Tech 6), skill names, kinds, icons and the neighbours that unlock each skill come from the installed game (report of #1487, `skill-tree-mapping.json`); point costs per rank come from the catalog the editor already carries (`internal/skills/admin-skill-modules.json`). The top skill of each tree is the one the game gates with the tree's capstone key (it is the one the game draws at the top, checked against the in-game Trooper screenshot). Ranks, the unspent points, the earned total and the slot picks are made up.
* **Locked** is inferred: a skill shows as locked while none of the neighbours that unlock it is learned. The real page should read the lock from the game; the point is to show the state.
* **The other four schools** keep their real tree names and use placeholder skills ("Skill name N") and neutral picture placeholders. They show that every school has the same page.
* **Other** holds the seven skills the game keeps outside every tree (Healing Capsule, Stabilization Bomb, Healer Seeker, Remote Stabilization Mine, Gunsmith, Control Space and one whose game name is a placeholder), plus one skill the catalog does not know. Two of them come with the raw game text "LOC_Ability: " and one is named "XX_"; the mock strips the first and shows "Unnamed skill (game name XX_)" for the second. These seven have no picture here, so they show the placeholder.
* **Pictures:** the game has no picture for a tree (trees are text headers, so they are text here). The school picture is the Trooper portrait cropped to a square (`trooper-portrait-200.png`, 200 px) and the school's small navigation icon. The 22 skill icons are the game's own 80 px white glyphs, drawn on a dark tile (they are white on transparent). Twelve game textures are shared by several skills, so two skills of a tree can show the same glyph; the name and type chip tell them apart. The lore line is a placeholder: the game's own text is not copied. See `docs/art-notice.md` for the terms of the game art.

## Decisions to take (each has a recommended default)

1. **Locked skills stay editable** (recommended): Tau sets any skill's rank today and the mock keeps that, with the Locked chip as information. Alternative: block the pips on a locked skill.
2. **Not enough unspent points with Pay for changes on:** the mock refuses the change and says how many points are missing (recommended). Alternative: let the points go below zero. This is a behaviour the current page does not show.
3. **Per-tree Max and Reset apply at once and offer Undo** in the message line (recommended: the change is only queued anyway). Max for a school or for all schools, and Reset all, keep the question first, as today.
4. **Abilities and Techniques are display only.** Whether a slot can be set from here needs a write path that does not exist; the rows show sample picks.
5. **Name clean-up** for the Other bucket ("LOC_Ability: " prefix, "XX_" names) is a display rule in the mock, not a catalog change.
6. **Which variant:** A gives the whole school at a glance and is faster to scan; B gives bigger rows and a side summary and is better for planning one tree. The operator chooses; the build after that is display and grouping first, then the per-skill rank controls reuse the existing ones (no write change in the first step).

## Element matrix (every control of the page today stays reachable)

| Control today | A | B |
|---|---|---|
| Unspent points box and Set unspent points | Skill points panel | same |
| Pay for changes | switch in the panel | same |
| Restore starter skills | panel (hidden on Other) | same |
| Max all (school) and Max all skills of all schools | panel, with the question first | same |
| Reset all skills to rank 0 (N) | panel, typed confirmation | same |
| School rail | school picker (with picture) | same |
| "Other" group | last school button | same |
| Skill table: name, type, rank bar, points, Set rank | row: name, type chip, pips, rank text, next cost | larger row, same parts |
| Earned, spent, unspent numbers | panel | same |
| New: filter box and Show | above the trees | above the list |
| New: per-tree Max and Reset | card header | side summary |
| New: collapsible trees | card header; Expand all, Collapse all | All trees view; Expand all, Collapse all |

## Checks done on the mock

Both pages were opened headless at 1280 px and at 400 px, dark and light, and driven by a script (pips with Pay for changes off and on, the missing-points message, filter, collapse, per-tree Max and Undo, school switch, Other, Reset all with the typed confirmation); the text floor is 12 px for names and 11 px for everything else, targets are 32 px (44 px at phone widths), reduced motion and forced colours are handled in the CSS. The screenshots are not part of this change.
