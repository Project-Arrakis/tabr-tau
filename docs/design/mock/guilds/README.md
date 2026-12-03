# Guilds page: mock-ups (refs #1423)

Design only: two static pages, nothing in the editor changes. Inline CSS and script, invented sample data, no network request, no external font, no picture; both work offline from a file. The colour tokens are the editor's own (`design/assets/tokens-fremen.css`, dark and Dayside), the layout follows `docs/design/mock/skills/`. Query: `?theme=dark|light`, `?state=guild|large|sparse|count|none`, `?bare=1` (hides the mock strip), `?q=text`, `?rank=leader|officer|member|nr`, `?status=on|off|unk`, `?sort=rank|name|status|seen|fac`. The strip at the top of each page switches look, sample data and variant.

Direction (operator, 2026-12-02): a better design than the game's Guilds tab, purpose-built and friendly, not a copy of it; Tau is single player, but the same design is to be reused by the Dune Docker Console and the Imperium portal. So the page is a pure view over a small, mostly optional data shape, with no host-specific parts.

## What both variants show

* **Guild header:** name, faction or House (placeholder shield, the House picture comes later), description (three lines, Show more), members n of 32 as a meter (with free places), and a rank mix.
* **Members:** name, faction mark and name, rank chip (icon and word, never colour alone), online status (dot shape and word) and last seen (relative, the exact UTC time in the tooltip). The player's own row or card is marked "You".
* **Filter and sort:** search by name, status (All, Online, Offline, Not reported when some are missing), a sort box; variant A also filters by rank and sorts by clicking a column header. A live count says "Showing 2 of 7"; an empty result says so and offers Clear filters.
* **Read only:** a note on every state; no Invite, Promote, Demote, Remove, Disband, Edit or Rename button. Those are the game's actions (see below).
* **Phone (400 px):** one column, 44 px targets; the table rows of A become two-line rows, the side card of B stacks above the groups.
* **Keyboard and screen reader:** native buttons, inputs and a select; segmented filters are `aria-pressed` buttons; A is an ARIA table with `aria-sort` on the sorted header and its header buttons; B's rank groups are disclosure buttons (`aria-expanded`, `aria-controls`); the member meter is `role="meter"` with a text value; the count is a polite live region; focus returns to the control you used after a re-sort or fold. Text floor 12 px for names, 11 px for everything else; reduced motion and forced colours are handled.

## The two variants

* **A, table-like list** (`guilds-a-table.html`): a banner with the guild at a glance (crest, name, House, meter, description, four tiles: online now, leaders, officers, members), the filters, then one sortable list: Member, Rank, Faction, Status, Last seen. Best for a big guild (32) and for comparing members.
* **B, cards grouped by rank** (`guilds-b-cards.html`): a sticky guild card on the left (crest, name, House, big meter, rank-mix bar with legend, online count, description) and, on the right, folding sections Leader, Officers, Members, each a grid of member cards. Best for reading the guild's shape at a glance; sorting inside each rank (Last seen, Name, Faction).

## Sample data states (the strip's Data switch)

| State | What it shows | Real source |
|---|---|---|
| Guild | 7 members, all fields | Console: guild and members routes joined with the player's online status |
| Full guild (32) | the meter at its limit ("The guild is full.") and a long list | Console |
| Fields not reported | a missing rank, status, faction and description each shown as "not reported", never as Member or Offline | Imperium private portal (names and a numeric role only) |
| Count and own rank only | member count and your own rank, no names, no limit | Imperium hosted portal (decided rule: count and own role only) |
| No guild | "Single player has no guilds", plus a card for your own character | Tau single player (no guild in a save; #115) |

Every field except the guild name is optional, because the three hosts report different things. The data check (kept outside the repository) found that a single-player save has no guild, member or rank table (only the Landsraad's simulated guilds, an identifier each); the Console has name, faction, description, member count, and per member a name and a numeric role (100 Leader, 50 Officer, otherwise Member), while online status and last login exist in the same database but its members route does not send them; the Imperium portal keeps names and a role only, and its hosted form keeps a count and the viewer's own role.

## Not in the design

Invite player, promote, demote, remove, disband, edit and rename are the game's guild actions. None is in the mock: a single-player save has no guilds to change, and every multiplayer write is denied by project policy. If the Console ever adds them to its own page, they would be a separate decision, not part of this view.

## Placeholders and sample data

The House picture is a hatched shield placeholder (the game textures cleared for Tau are not extracted for this mock). Every name is invented ("Sample Guild", "Member 1" to "Member 32"); House names are the public game names; no player name from any screenshot is used. Times are fixed against 2 Dec 2026 12:00 UTC so the page always looks the same.

## Open questions for the operator

1. Where does the first build land: Tau, the Console or the Imperium portal? (Tau has nothing real to show but the empty state and its own character.)
2. In Tau single player, show the "No guild" page, or hide the tab? The simulated Landsraad guilds could be listed, but they carry only an identifier.
3. Should the Console's members route also send online status and last seen, so the page can show them there? (The data is in its database; the route is the Console's, so that is a change for that project.)
4. Faction per member: shown in both variants (the game shows it). Keep it, or drop it as noise when everybody has the guild's faction?
5. Pick A or B, or a mix (for example B's side card above A's list).
