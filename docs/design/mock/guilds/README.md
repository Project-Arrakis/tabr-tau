# Guilds page: mock-up (refs #1423)

Design only: one static page (`guilds.html`), nothing in the editor changes. Inline CSS and script, invented sample data, no network request, no external font, no picture; it works offline from a file. The colour tokens are the editor's own (`design/assets/tokens-fremen.css`, dark and Dayside), the layout follows `docs/design/mock/skills/`. Query: `?theme=dark|light`, `?state=guild|large|sparse|count|none`, `?host=tau|console|imperium`, `?bare=1` (hides the mock strip), `?q=text`, `?rank=leader|officer|member|nr`, `?status=on|off|unk`, `?sort=rank|name|status|seen|fac`. The strip at the top switches look, sample data and host.

Direction (operator, 2026-12-02): a better design than the game's Guilds tab, purpose-built and friendly, not a copy of it; Tau is single player, but the same design is to be reused by the Dune Docker Console and the Imperium portal.

## History

The first round had two variants: A (a table-like list) and B (cards grouped by rank). The UX review recommended a hybrid, and this page is it: B's guild card (sticky at the side on a wide screen, a compact summary on a phone) with A's sortable, filterable table as the member list. Both earlier files are gone; they stay in the history of this branch. The review's blocking bug (folding sections that did not fold) disappears with the sections: the table is the list, and rank is the default sort.

## The page

* **Guild card:** crest (placeholder shield), name (two lines at most, full name in the tooltip), House, members n of 32 as a meter with free places, online now, a rank mix bar with legend (wide screens), and the description with Show more. Show more appears only when the text is really cut off (measured, and re-measured on resize).
* **Member table:** Member, Rank, Faction, Status, Last seen. Rank chips carry an icon and a word; status carries a dot shape and a word; the player's own row is marked "You". Click a header to sort and click again to reverse (the arrow, `aria-sort` and a hidden "leader first / newest first" text say which way). Names are wrapped in `<bdi>`, bidi control characters are stripped, a blank name reads "Unnamed member".
* **Filters:** search, Rank and Status (each with a visible label and counts), and a polite live count that is debounced (about 400 ms) and sits outside any heading. Empty result: a message and Clear filters.
* **Phone (400 px):** the card is a compact summary (name, House, "7 of 32" with the meter on one line, online count, description cut to two lines); filters sit behind one "Filter and sort" button with a badge; rows are two lines; Sort by (with direction in the wording) and Reverse appear as controls. The table header row stays in the accessibility tree (visually hidden, its buttons out of the tab order) while rows are stacked. The first member starts at about 550 px with the mock's own bar and heading above it (it was 833 px before).
* **Wide table:** the table stacks into rows whenever its own box is narrower than its columns need (measured with a ResizeObserver), so nothing is clipped at tablet widths; the card sticks, capped to the viewport height with its own scroll.
* **Targets** are 32 px high on a wide pointer-driven screen and 44 px on touch or under 600 px.
* **Forced colors:** pressed filters, the sorted header, the "You" row, the rank bar and its legend swatches, the meter and the status dots have a border or outline cue.
* **Read only:** no Invite, Promote, Demote, Remove, Disband, Edit or Rename button anywhere.

## Host configuration (the page names no host)

The copy and rules that depend on where the page runs come from a small host object in the mock (`HOSTS`), selectable in the strip. The page itself never says "Console", "portal" or "game".

| Host | Read-only note | Empty state | Names of other players | Member fields it never sends |
|---|---|---|---|---|
| Tau | view-only; guilds are changed in the game | "No guild: single player has no guilds" and a card for your own character (name, House, last played) | open | none (the sample stands in for what a save could one day show) |
| Console | view-only; changes are made in the Console's guilds panel | "This player is not in a guild." | open | status, last seen (its members route does not send them today) |
| Imperium (private) | view-only; the portal never changes a guild | "This character is not in a guild, or this copy has no guild data." | **closed by default**: "Member list (7): names of other players" | status, last seen |

A field a host never sends is left out: its column and filter disappear and the card says once what is missing ("Not sent by this host: faction, description."). A field that is only partly missing shows a quiet dash with hidden "not reported" text, never "Member" or "Offline". The Faction column is also left out when every member has the guild's own House.

## Sample data (the strip's Data switch)

| State | What it shows | Real source |
|---|---|---|
| Guild | 7 members, all fields, two other Houses | a guild with full data |
| Full guild (32) | the meter at its limit, 32 rows, every member of the guild's House (Faction column omitted) | |
| Fields missing | some ranks, statuses and factions absent, no description | a host that reports little |
| Count and own rank only | the card with the count and your rank, one inline note, no list | the hosted portal (decided rule: a count and the viewer's own role only) |
| No guild | host-supplied empty text | single player, or a character with no guild |

The data check (kept outside the repository) found that a single-player save has no guild, member or rank table (only the Landsraad's simulated guilds, an identifier each); the Console has guild name, House, description, member count and per member a name and a numeric role (100 Leader, 50 Officer, otherwise Member), with online status and last login in its database but not in the members route; the Imperium portal keeps names and a role only, and its hosted form keeps a count and the viewer's own role.

## Not in the design

Invite player, promote, demote, remove, disband, edit and rename are the game's guild actions. None is in the mock: a single-player save has no guilds to change, and every multiplayer write is denied by project policy.

## Placeholders and sample data

The House picture is a hatched shield placeholder (the game textures cleared for Tau are not extracted for this mock). Every name is invented ("Sample Guild", "Member 1" to "Member 32"); House names are the public game names; no player name from any screenshot is used. Times are fixed against 2 Dec 2026 12:00 UTC so the page always looks the same.

## Operator-level questions: recommended, awaiting operator

1. **Variant:** the hybrid on this page (guild card plus sortable table).
2. **Imperium private portal:** names of other players closed by default, as in that portal today. Tau and the Console show the list open.
3. **Hosted portal:** shows the count and your own rank only (what the page does in the "Count and own rank only" state).
4. **Faction per member:** hidden when every member has the guild's House, shown when they differ.
5. **Default sort:** rank first (leaders at the top); "who is around" is one click on Status or Last seen.
6. **Single player:** show the Guilds tab with "No guild" and your own character card, rather than hiding the tab.
7. **First build lands in Tau.**
8. **Targets:** 32 px high on a wide pointer screen is acceptable only because they are 44 px on touch and under 600 px.
9. **Console route sending online status and last seen:** a request for that project to decide, not ours to make; until then the Console host sample has no Status or Last seen columns.
