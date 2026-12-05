// Package ops implements the player, base, vehicle, vendor and Landsraad
// operations. It is modelled on console/api/src/duneDb.js from
// dune-awakening-selfhost-docker, translated from Postgres stored procedures to
// plain SQL against the single-player SQLite save.
package ops

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/augments"
	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/kit/schema"
)

// SQLite JSONB encodings used by journey state columns.
var (
	jsonTrue     = []byte{0x01} // true
	jsonEmptyObj = []byte{0x0c} // {}
)

const solariTemplate = "SolarisCoin"

var (
	templateRe = regexp.MustCompile(`^[A-Za-z0-9_.\-]{1,128}$`)
	// ampTemplateRe is the shape of a template id that holds a literal "&" (the game spells three Building Sets that way, #1346): the same characters as templateRe, with one or more
	// single "&" between them, so never first, never last and never two in a row. The shape alone is not enough to write such an id; validTemplateID also asks the catalog.
	ampTemplateRe = regexp.MustCompile(`^[A-Za-z0-9_.\-]+(?:&[A-Za-z0-9_.\-]+)+$`)
	nodeRe        = regexp.MustCompile(`^[A-Za-z0-9_.\-]{1,200}$`)
	identRe       = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// Ops bundles operations over one save.
type Ops struct {
	S *save.Save
	// Paid is the editor's own record of the Landsraad ground it paid (landsraad_paid.go); nil keeps none, as in a test that does not look at it.
	Paid *PaidLedger
	// Layout says which Deep Desert layout the game is set to load, and whether that is known (#1551); nil, as in a test that does not look at it, is not known. The Saved map picks its Deep Desert picture by it.
	Layout func() (int, bool)
}

// Args is a decoded JSON request body.
type Args map[string]any

func (a Args) Str(k string) string {
	switch v := a[k].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

// Float reads a finite number. A request can spell NaN or Inf as text ("NaN", "Inf", "1e999"), which strconv accepts, and a
// non-finite number stored in a REAL column breaks every view that reads it back (SEC-2 of the 2026-10-15 audit).
func (a Args) Float(k string) (float64, error) {
	var f float64
	switch v := a[k].(type) {
	case float64:
		f = v
	case string:
		var err error
		if f, err = strconv.ParseFloat(strings.TrimSpace(v), 64); err != nil {
			return 0, apierr.Newf(apierr.ErrBadArgument, "%s must be a number", k)
		}
	default:
		return 0, apierr.Newf(apierr.ErrBadArgument, "%s must be a number", k)
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, apierr.Newf(apierr.ErrBadArgument, "%s must be an ordinary number, not NaN or infinity", k)
	}
	return f, nil
}

// maxExactInt is the largest integer a JSON number carries exactly (2^53). A larger id would address a different row than
// the one typed, and a conversion of a huge float to int64 does not fail, it wraps (SEC-3).
const maxExactInt = 1 << 53

// Int reads a whole number that is exactly representable. A fraction, or a magnitude above 2^53, is refused instead of
// being truncated or wrapped to some other value.
func (a Args) Int(k string) (int64, error) {
	f, err := a.Float(k)
	if err != nil {
		return 0, err
	}
	if f != math.Trunc(f) {
		return 0, apierr.Newf(apierr.ErrBadArgument, "%s must be a whole number", k)
	}
	if f < -maxExactInt || f > maxExactInt {
		return 0, apierr.Newf(apierr.ErrBadArgument, "%s is too large", k)
	}
	return int64(f), nil
}

func (a Args) IntRange(k string, lo, hi int64) (int64, error) {
	n, err := a.Int(k)
	if err != nil {
		return 0, err
	}
	if n < lo || n > hi {
		return 0, apierr.Newf(apierr.ErrBadArgument, "%s out of range (%d..%d)", k, lo, hi)
	}
	return n, nil
}

func (a Args) Bool(k string, def bool) bool {
	if b, ok := a[k].(bool); ok {
		return b
	}
	return def
}

type player struct {
	Controller, Pawn, Account int64
	Name                      string
}

// player finds the character. The pawn is the actor the game itself links from player_state (player_pawn_id); only a
// save where that link is empty falls back to the account's first PlayerCharacter actor (issue #33). The controller is
// player_state.id, which equals player_controller_id on every save checked.
// errNoPlayer is the answer of player() for a save that has no player_state row, told apart from a failed read or an unusable row (D1-9, #611).
var errNoPlayer = errors.New("no player found in this save")

func (o *Ops) player() (player, error) {
	r, err := o.S.One(`select ps.id controller, ps.account_id account, ps.character_name name,
		coalesce((select a.id from actors a where a.id=ps.player_pawn_id),
			(select a.id from actors a where a.owner_account_id=ps.account_id and a.class like '%PlayerCharacter%' order by a.id limit 1),0) pawn
		from player_state ps order by ps.id limit 1`)
	if err != nil {
		return player{}, err
	}
	if r == nil {
		return player{}, errNoPlayer
	}
	// the save is data from outside: a column the game declares NOT NULL can hold anything in a file built by hand
	ctl, ok1 := r["controller"].(int64)
	acc, ok2 := r["account"].(int64)
	pawn, ok3 := r["pawn"].(int64)
	if !ok1 || !ok2 || !ok3 {
		return player{}, errors.New("the player's record in this save has no usable id")
	}
	return player{Controller: ctl, Account: acc, Pawn: pawn, Name: fmt.Sprint(r["name"])}, nil
}

// ---------------------------------------------------------------- overview

// State is the small, cheap status the UI polls: no table scans, only what the header and the save pane need.
func (o *Ops) State() (any, error) {
	g := save.GameStateFor(o.S.Path, false) // the rule every write has, so the page and the write agree (#499, #819)
	dirty, pending := o.S.QueueState()
	return map[string]any{
		"path": o.S.Path, "dirty": dirty, "pending": pending,
		"live":        save.IsGamesOwnSave(o.S.Path), // false: not the game's own save (a copy); the page says so in the header, the title and the banner
		"gameRunning": len(g.Processes) > 0, "gameProcesses": g.Processes, "gameCheckError": g.CheckError,
		"saveBlocked": g.Blocked, "blockReason": g.Reason, "blockDetail": g.Detail, "gameMode": g.Mode,
		"readOnly": o.S.WriteBlocked(), "schemaNote": o.S.SchemaNote(), "changedOnDisk": o.S.ChangedOnDisk(), "locationUnconfirmed": g.NeedsConfirm,
		"restored": o.S.Restored(), "journalOff": o.S.JournalOff(), "writeLogProblem": o.S.WriteLogProblem(), "notesProblem": o.S.NotesProblem(), "notesDropped": o.S.NotesDropped(), "recordNotice": o.Paid.Notice(),
		"lastWrite": o.S.LastFlush(), "held": o.S.Held(),
	}, nil
}

func (o *Ops) Overview() (any, error) {
	tabs, err := o.S.Query(`select name from sqlite_master where type='table' and name not like 'sqlite_%' order by name`)
	if err != nil {
		return nil, err
	}
	counts := map[string]any{}
	for _, t := range tabs {
		n := t["name"].(string)
		if !identRe.MatchString(n) { // a save-controlled name is never spliced into SQL text
			continue
		}
		r, _ := o.S.One(`select count(*) c from "` + n + `"`)
		counts[n] = r["c"]
	}
	p, _ := o.player()
	g := save.GameStateFor(o.S.Path, false)
	dirty, pending := o.S.QueueState()
	return map[string]any{
		"path": o.S.Path, "dirty": dirty, "pending": pending, "tables": counts,
		"player": p.Name, "gameRunning": len(g.Processes) > 0, "gameProcesses": g.Processes, "saveBlocked": g.Blocked, "blockReason": g.Reason, "blockDetail": g.Detail,
		"gameMode": g.Mode, "readOnly": o.S.WriteBlocked(),
	}, nil
}

// ---------------------------------------------------------------- player

func (o *Ops) Player() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	out := map[string]any{"controllerId": p.Controller, "pawnId": p.Pawn, "accountId": p.Account, "name": p.Name}
	out["account"], _ = o.S.One(`select funcom_id, platform_name, platform_id from accounts where id=?`, p.Account)
	out["state"], _ = o.S.One(`select online_status, life_state, last_login_time, character_state from player_state where id=?`, p.Controller)
	// the character's place is read the way every action reads it (#699): the controller's map, the body's position when the three actors agree; "parked" says when they do not
	if here, err := readCharacterPlace(o.S.One, p, true); err == nil {
		if a, ok := here.answer(); ok {
			out["actor"] = a
		}
	}
	if out["actor"] == nil { // the save does not say where the character is: the body's row, as before
		out["actor"], _ = o.S.One(`select map, location_x x, location_y y, location_z z, dimension_index from actors where id=?`, p.Pawn)
	}
	out["respawns"], _ = o.S.Query(`select "group", locator_name, locator_actor_id, map, last_used_timestamp from player_respawn_locations where character_id=?`, p.Controller)
	out["solari"] = o.solari(p)
	journeyTotals, _ := o.S.One(`select count(*) total, sum(complete_condition_state=?) done from journey_story_node where character_id=?`, jsonTrue, p.Controller)
	out["journey"] = journeyTotals
	return out, nil
}

func (o *Ops) solari(p player) int64 {
	r, _ := o.S.One(`select coalesce(sum(i.stack_size),0) n from items i join inventories v on v.id=i.inventory_id
		where v.actor_id=? and i.template_id=?`, p.Pawn, solariTemplate)
	if r == nil {
		return 0
	}
	n, _ := r["n"].(int64)
	return n
}

func ok() map[string]any { return map[string]any{"ok": true} }

// run is a one-statement edit through the single write path. It returns the rows the statement affected.
func (o *Ops) run(desc, q string, args ...any) (int64, error) {
	var n int64
	_, err := o.S.Mutate(desc, func(m *save.Mut) error {
		res, err := m.Exec(q, args...)
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		return nil
	})
	return n, err
}

// ---------------------------------------------------------------- inventory

// The player's carried inventories the console shows, and its names for them (console playerAdminUtils.ts): the backpack, the worn
// character gear, the loadout (weapons and tools) and the unique-gear schematics. The character's other inventories (emotes,
// contract items, machine slots, ...) are not part of this view; the Database tab shows them.
var invTypeNames = map[int64]string{0: "Backpack", 1: "Character", 15: "Loadout", 30: "Unique schematics"}

// augmentsOf lists the augments applied to an item (its FAugmentedItemStats), each with the quality it was applied at.
func augmentsOf(stats string) []map[string]any {
	var m map[string][]json.RawMessage
	if json.Unmarshal([]byte(stats), &m) != nil {
		return nil
	}
	pair := m["FAugmentedItemStats"]
	if len(pair) < 2 {
		return nil
	}
	var d struct {
		Applied []struct {
			Name string `json:"Name"`
		} `json:"AppliedAugments"`
		Qualities []float64 `json:"AppliedAugmentQualities"`
	}
	if json.Unmarshal(pair[1], &d) != nil {
		return nil
	}
	var out []map[string]any
	for i, a := range d.Applied {
		e := map[string]any{"name": a.Name}
		if i < len(d.Qualities) {
			e["quality"] = d.Qualities[i]
		}
		out = append(out, e)
	}
	return out
}

func durability(stats string) (cur, max any) {
	var m map[string][]json.RawMessage
	if json.Unmarshal([]byte(stats), &m) != nil {
		return nil, nil
	}
	pair := m["FItemStackAndDurabilityStats"]
	if len(pair) < 2 {
		return nil, nil
	}
	var d map[string]any
	if json.Unmarshal(pair[1], &d) != nil {
		return nil, nil
	}
	return d["CurrentDurability"], d["MaxDurability"]
}

func (o *Ops) Inventory() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	items, err := o.S.Query(`select i.id, i.template_id, i.stack_size, i.quality_level, i.position_index, i.inventory_id,
		v.inventory_type, i.stats from items i join inventories v on v.id=i.inventory_id
		where v.actor_id=? and v.inventory_type in (0, 1, 15, 30) order by v.inventory_type, i.position_index`, p.Pawn)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		t, _ := it["inventory_type"].(int64)
		n, found := invTypeNames[t]
		if !found {
			n = fmt.Sprintf("Type %d", t)
		}
		it["inventory_name"] = n
		it["durability"], it["max_durability"] = durability(fmt.Sprint(it["stats"]))
		it["augments"] = augmentsOf(fmt.Sprint(it["stats"]))
		it["aug_limit"] = fitOf(fmt.Sprint(it["template_id"])).Limit
		it["fill"] = fillOf(fmt.Sprint(it["template_id"]), fmt.Sprint(it["stats"]))
		if c, ok := catalog.Cold(fmt.Sprint(it["template_id"])); ok { // read-only: what the game's tables say the piece does against the cold (game 1.6.0.0)
			it["cold"] = map[string]any{"protection": c.Protection, "mitigation": c.Mitigation}
		}
		delete(it, "stats")
	}
	invs, _ := o.S.Query(`select id, inventory_type, max_item_count, max_item_volume from inventories where actor_id=? and inventory_type in (0, 1, 15, 30) order by id`, p.Pawn)
	tmpl, _ := o.S.Query(`select distinct template_id from items order by 1`)
	names := []any{}
	for _, t := range tmpl {
		names = append(names, t["template_id"])
	}
	return map[string]any{"items": items, "inventories": invs, "templates": names}, nil
}

// giveInTx inserts an item into inventoryID, using the next free slot and the
// game's own id sequencer.
// maxAugmentGrade is the best grade of an augment item.
const maxAugmentGrade = 5

// grantGrade is the grade an item is written at. An augment item with no grade chosen gets the best one (5, with every stat roll at its
// best), so a plain Give of one is the strongest version; a grade that was chosen is kept.
func grantGrade(template string, q int64) int64 {
	if q < 1 && augments.IsStandalone(template) {
		return maxAugmentGrade
	}
	return q
}

// maxGiveStacks is the most separate stacks (rows) one give creates. An item that holds one per slot given in the hundreds of thousands would insert that many rows into a
// container with no slot limit, under the one lock of the save, and make a save the game would be slow to load; no inventory the game builds has room for more than a few hundred.
const maxGiveStacks = 1000

var (
	errInventoryFull = errors.New("inventory is full")
	errNotEnoughRoom = errors.New("not enough room")
)

// giveInTx inserts one stack of qty into inventoryID, in the next free slot, with an id from the game's own sequencer.
func giveInTx(m *save.Mut, inventoryID int64, template string, qty, quality int64) (int64, error) {
	ids, err := giveRowsInTx(m, inventoryID, template, []int64{qty}, quality)
	if err != nil {
		return 0, err
	}
	return ids[0], nil
}

// giveRowsInTx inserts one stack per entry of sizes into inventoryID: each in the next free slot, in order, with consecutive ids from the game's own sequencer. What it needs
// from the save (the inventory's limit, its used slots, the stats to copy, the next id) is read once, so the work grows with the number of rows and not with the number of rows
// times the items already in the inventory. It is all or nothing with the caller's transaction: errInventoryFull when there is no free slot at all, errNotEnoughRoom when there
// are some but fewer than sizes needs.
func giveRowsInTx(m *save.Mut, inventoryID int64, template string, sizes []int64, quality int64) ([]int64, error) {
	// The sink: every row a give adds is inserted here, whatever asked for it (Give item, a queue, a care package, a storage, a vehicle's cargo). An id with a literal "&" is written only when it is one of
	// the catalog's own (#1346). The callers check the id too; this check is in the one function that holds the INSERT, so no caller can walk around it.
	if strings.Contains(template, "&") && !validTemplateID(template) {
		return nil, apierr.Newf(apierr.ErrBadArgument, "invalid template id %q: pick an item from the list", template)
	}
	rows, err := m.Query(`select id, coalesce(max_item_count,0) cap from inventories where id=?`, inventoryID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apierr.New(apierr.ErrNotFound, "inventory not found")
	}
	capacity, ok := rows[0]["cap"].(int64)
	if !ok {
		return nil, errors.New("the inventory's size in this save is not a number")
	}
	used := map[int64]bool{}
	pos, err := m.Query(`select position_index p from items where inventory_id=?`, inventoryID)
	if err != nil { // the used slots decide where the new stacks go: a read that failed is not "no slot is used"
		return nil, err
	}
	for _, r := range pos {
		if p, ok := r["p"].(int64); ok {
			used[p] = true
		}
	}
	if capacity > 0 {
		free := capacity - int64(len(used))
		if free <= 0 {
			return nil, errInventoryFull
		}
		if int64(len(sizes)) > free {
			return nil, errNotEnoughRoom
		}
	}
	quality = grantGrade(template, quality)
	stats := `{"FCustomizationStats":[[],{}],"FItemStackAndDurabilityStats":[[],{}]}`
	if catalog.Category(template) == "resources" { // what the game writes for a resource (#258): a durability record of only a decayed maximum of 0
		stats = `{"FCustomizationStats":[[],{}],"FItemStackAndDurabilityStats":[[],{"DecayedMaxDurability":0.0}]}`
	}
	k, err := m.Query(`select stats from items where template_id=? and stats is not null order by id limit 1`, template)
	if err != nil {
		return nil, err
	}
	if len(k) > 0 {
		stats = fmt.Sprint(k[0]["stats"])
		if plain, err := augments.Stats(stats, nil); err == nil { // the copied item's augments are its own, not the new item's
			stats = plain
		}
	}
	if augments.IsStandalone(template) { // perfect stat rolls, not the ones of the item copied above
		var err error
		if stats, err = augments.StandaloneStats(stats, template); err != nil {
			return nil, err
		}
	}
	var next, maxID int64
	seq, err := m.Query(`select next_id from items_id_sequencer`)
	if err != nil {
		return nil, err
	}
	mx, err := m.Query(`select coalesce(max(id),0) m from items`)
	if err != nil || len(mx) == 0 {
		return nil, errors.New("could not read the item id counter")
	}
	maxID, ok = mx[0]["m"].(int64)
	if !ok {
		return nil, errors.New("could not read the item id counter")
	}
	next = maxID + 1
	last := int64(len(sizes)) // the sequencer is left pointing after the last id used
	if len(seq) > 0 {
		// a counter that holds no number (a save built by hand) is rebuilt from the highest id, and written back as a number below
		if n, isNum := seq[0]["next_id"].(int64); isNum && n > next {
			next = n
		}
		if _, err := m.Exec(`update items_id_sequencer set next_id=?`, next+last); err != nil {
			return nil, err
		}
	} else if _, err := m.Exec(`insert into items_id_sequencer(next_id) values(?)`, next+last); err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(sizes))
	var slot int64
	for i, qty := range sizes {
		for used[slot] {
			slot++
		}
		used[slot] = true
		id := next + int64(i)
		if _, err := m.Exec(`insert into items(id, inventory_id, stack_size, position_index, template_id, is_new, acquisition_time, stats, quality_level)
			values(?,?,?,?,?,1,cast(strftime('%s','now') as integer),?,?)`, id, inventoryID, qty, slot, template, stats, quality); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// knownTemplate says whether an item template id is one the editor may give: it is in the item catalog or already appears on an item
// in this save (ids the catalog lacks, such as new game items). Anything else is a typo or a name that is not an id, and an unknown
// template written into a save is something the game may refuse to load (UX-02 of the 2026-10-15 audit: typing "Spice" gave an item
// no game has).
func (o *Ops) knownTemplate(id string) bool {
	if _, ok := catalog.Name(id); ok {
		return true
	}
	r, err := o.S.One(`select 1 x from items where template_id=? limit 1`, id)
	return err == nil && r != nil
}

// validTemplateID says whether id is spelled like a template id the editor may write. The plain pattern is letters, digits and _ . - (1 to 128). An id with a literal "&" is accepted
// only when it has the shape of ampTemplateRe and is an id the item catalog lists (the three Building Sets whose ids the game spells with "&"): a typed "&" never widens what is
// written beyond the catalog's own ids. Whitespace, quotes, slashes, angle brackets, semicolons and control characters are in neither pattern.
func validTemplateID(id string) bool {
	if templateRe.MatchString(id) {
		return true
	}
	if len(id) > 128 || !ampTemplateRe.MatchString(id) {
		return false
	}
	_, listed := catalog.Name(id)
	return listed
}

func (o *Ops) requireKnownTemplate(id string) error {
	if !validTemplateID(id) {
		return apierr.Newf(apierr.ErrBadArgument, "invalid template id %q: pick an item from the list", id)
	}
	if !o.knownTemplate(id) {
		return apierr.Newf(apierr.ErrBadArgument, "%q is not an item the editor knows (not in the item catalog and not in this save): pick an item from the list", id)
	}
	return nil
}

func (o *Ops) giveArgs(a Args) (inv int64, tmpl string, qty, q int64, err error) {
	tmpl = a.Str("template_id")
	if err = o.requireKnownTemplate(tmpl); err != nil {
		return 0, "", 0, 0, err
	}
	if qty, err = a.IntRange("quantity", 1, 1_000_000); err != nil {
		return
	}
	q = 0
	if _, has := a["quality"]; has && a.Str("quality") != "" {
		if q, err = a.IntRange("quality", 0, 5); err != nil {
			return
		}
	}
	return a.mustInt("inventory_id"), tmpl, qty, q, nil
}

func (a Args) mustInt(k string) int64 { n, _ := a.Int(k); return n }

// GiveItem adds an item to the player's backpack (or the given inventory).
func (o *Ops) GiveItem(a Args) (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	inv, tmpl, qty, q, err := o.giveArgs(a)
	if err != nil {
		return nil, err
	}
	if inv == 0 {
		r, _ := o.S.One(`select id from inventories where actor_id=? and inventory_type=0 order by id limit 1`, p.Pawn)
		if r == nil {
			return nil, apierr.New(apierr.ErrNotFound, "player backpack not found")
		}
		var ok bool
		if inv, ok = r["id"].(int64); !ok {
			return nil, apierr.New(apierr.ErrNotFound, "player backpack not found")
		}
	} else if r, _ := o.S.One(`select 1 x from inventories where id=? and actor_id=?`, inv, p.Pawn); r == nil {
		return nil, apierr.New(apierr.ErrBadArgument, "that inventory does not belong to the player")
	}
	what := o.inventoryNoun(inv)
	var out giveOutcome
	suffix := fmt.Sprintf("(grade %d)", grantGrade(tmpl, q))
	if _, err := o.S.Mutate(fmt.Sprintf("Give %s x %s %s", commas(qty), itemLabel(tmpl), suffix), func(m *save.Mut) (e error) {
		if out, e = giveUpToInTx(m, inv, tmpl, qty, q); e != nil {
			return e
		}
		if out.Given == 0 {
			return refuseNothingFits(out, what)
		}
		m.Desc = giveWords(out, tmpl, suffix)
		return nil
	}); err != nil {
		return nil, err
	}
	return giveAnswer(out, what), nil
}

// inventoryNoun names an inventory of the player's in the words of a message: the backpack, or the inventory.
func (o *Ops) inventoryNoun(inv int64) string {
	if r, _ := o.S.One(`select 1 x from inventories where id=? and inventory_type=0`, inv); r != nil {
		return "the backpack"
	}
	return "the inventory"
}

// maxGiveBatch caps one Give Items queue; the console's queue is a handful of lines, and a typo cannot flood the backpack.
const maxGiveBatch = 50

// giveLine is one line of a Give Items queue (and of a care package kit): an item, how many, its grade, and the augments to put on each stack made, at augment grade grade.
type giveLine struct {
	tmpl   string
	qty, q int64
	aug    []string
	grade  int
}

// giveLinesInTx gives the lines to inventory inv in order, inside the caller's edit, each as much as fits (giveUpToInTx) with its augments applied to the stacks it made. It returns the ids
// of the rows added, the units asked for and given, and one result per line (what was asked, given and why not more). It returns an error only for a fault, never for a lack of room: the
// caller decides what a short result means. A later line sees the slots and the volume the earlier lines used.
func giveLinesInTx(m *save.Mut, inv int64, lines []giveLine) (ids []int64, req, got int64, results []map[string]any, err error) {
	for i, l := range lines {
		out, e := giveUpToInTx(m, inv, l.tmpl, l.qty, l.q)
		if e != nil {
			return nil, 0, 0, nil, fmt.Errorf("item %d (%s): %w", i+1, l.tmpl, e)
		}
		for _, id := range out.IDs {
			if len(l.aug) > 0 {
				if _, _, e := setAugmentsTx(m, id, l.aug, l.grade); e != nil {
					return nil, 0, 0, nil, fmt.Errorf("item %d (%s): %w", i+1, l.tmpl, e)
				}
			}
			ids = append(ids, id)
		}
		req += out.Requested
		got += out.Given
		results = append(results, map[string]any{"template_id": l.tmpl, "requested": out.Requested, "given": out.Given, "reason": out.reason("the backpack"), "limit": out.Limit, "volumeNote": out.VolumeNote})
	}
	return ids, req, got, results, nil
}

// GiveItems gives a queue of items to the player's backpack in one edit, all or nothing: args "items" is a list of
// {template_id, quantity, quality}. It is one edit, so it is written (or queued) as one.
func (o *Ops) GiveItems(a Args) (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	list, _ := a["items"].([]any)
	if len(list) == 0 {
		return nil, apierr.New(apierr.ErrBadArgument, "the queue is empty")
	}
	if len(list) > maxGiveBatch {
		return nil, apierr.Newf(apierr.ErrBadArgument, "at most %d items at a time", maxGiveBatch)
	}
	lines := make([]giveLine, 0, len(list))
	for i, e := range list {
		m, ok := e.(map[string]any)
		if !ok {
			return nil, apierr.Newf(apierr.ErrBadArgument, "item %d is not an object", i+1)
		}
		_, tmpl, qty, q, err := o.giveArgs(Args(m))
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i+1, err)
		}
		ids, err := augmentIDs(Args(m))
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i+1, err)
		}
		grade, err := augmentGrade(Args(m))
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i+1, err)
		}
		if err := checkAugments(tmpl, ids); err != nil {
			return nil, fmt.Errorf("item %d: %w", i+1, err)
		}
		lines = append(lines, giveLine{tmpl, qty, q, ids, grade})
	}
	r, _ := o.S.One(`select id from inventories where actor_id=? and inventory_type=0 order by id limit 1`, p.Pawn)
	if r == nil {
		return nil, apierr.New(apierr.ErrNotFound, "player backpack not found")
	}
	inv, ok := r["id"].(int64)
	if !ok {
		return nil, apierr.New(apierr.ErrNotFound, "player backpack not found")
	}
	var ids []int64
	var req, got int64
	var results []map[string]any
	if _, err := o.S.Mutate(giveQueueWords(lines, nil), func(m *save.Mut) (e error) {
		if ids, req, got, results, e = giveLinesInTx(m, inv, lines); e != nil {
			return e
		}
		if got == 0 {
			return apierr.New(apierr.ErrNoRoom, "Nothing was given: the backpack is full.")
		}
		if got < req {
			given := make([]int64, len(results))
			for i, r := range results {
				given[i], _ = r["given"].(int64)
			}
			m.Desc = giveQueueWords(lines, given)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	ans := map[string]any{"ok": true, "itemIds": ids, "count": len(ids), "requested": req, "given": got, "lines": results, "reason": "", "limit": "", "volumeNote": ""}
	for _, r := range results {
		if r["reason"] != "" {
			ans["reason"], ans["limit"] = r["reason"], r["limit"]
			break
		}
	}
	for _, r := range results { // the first caveat about the volume check, if any line had one
		if n, _ := r["volumeNote"].(string); n != "" {
			ans["volumeNote"] = n
			break
		}
	}
	return ans, nil
}

// GiveToInventory adds an item to any storage inventory (bases tab).
func (o *Ops) GiveToInventory(a Args) (any, error) {
	inv, tmpl, qty, q, err := o.giveArgs(a)
	if err != nil {
		return nil, err
	}
	if inv == 0 {
		return nil, apierr.New(apierr.ErrBadArgument, "inventory_id is required")
	}
	if err := o.requireBaseContainer(inv); err != nil {
		return nil, err
	}
	if typed, err := o.typedBoxInventory(inv); err != nil {
		return nil, err
	} else if typed { // a type-restricted box (game 1.6.0.0) takes only certain items and the editor does not know which (#1408): nothing is put into it
		return nil, apierr.New(apierr.ErrBadArgument, "This box takes only certain items (ammunition, components, medicine, ores, sand or schematics), and the editor does not know which yet, so it does not add items to it. Nothing was changed.")
	}
	var out giveOutcome
	suffix := fmt.Sprintf("to container %d", inv)
	if _, err := o.S.Mutate(fmt.Sprintf("Give %s x %s %s", commas(qty), itemLabel(tmpl), suffix), func(m *save.Mut) (e error) {
		if none, e := vehicleHoldEmptyInTx(m, inv); e != nil { // a vehicle with no storage part has a hold of 0 slots: it takes nothing (#483)
			return e
		} else if none {
			return errNoCargoHold
		}
		if out, e = giveUpToInTx(m, inv, tmpl, qty, q); e != nil {
			return e
		}
		if out.Given == 0 {
			return refuseNothingFits(out, "the container")
		}
		m.Desc = giveWords(out, tmpl, suffix)
		return nil
	}); err != nil {
		return nil, err
	}
	return giveAnswer(out, "the container"), nil
}

func (o *Ops) SetItem(a Args) (any, error) {
	id, err := a.Int("id")
	if err != nil {
		return nil, err
	}
	type edit struct {
		col string
		val int64
	}
	var edits []edit
	var stackEdit int64
	var wantStack bool
	if _, has := a["stack_size"]; has {
		n, err := a.IntRange("stack_size", 1, 10_000_000)
		if err != nil {
			return nil, err
		}
		stackEdit, wantStack = n, true
		edits = append(edits, edit{"stack_size", n})
	}
	if _, has := a["quality"]; has {
		n, err := a.IntRange("quality", 0, 5)
		if err != nil {
			return nil, err
		}
		edits = append(edits, edit{"quality_level", n})
	}
	if len(edits) == 0 {
		return ok(), nil
	}
	if err := o.requireEditableItem(id); err != nil {
		return nil, err
	}
	_, err = o.S.Mutate(fmt.Sprintf("edit item %d", id), func(m *save.Mut) error {
		old, err := m.One(`select template_id, stack_size, quality_level from items where id=?`, id)
		if err != nil {
			return err
		}
		if old == nil {
			return apierr.New(apierr.ErrNotFound, "item not found")
		}
		if max, known := catalog.MaxStack(fmt.Sprint(old["template_id"])); wantStack && known && stackEdit > max { // a slot holds no more than the item's stack size
			return fmt.Errorf("%s stacks to %s: a stack of %s is not possible (use Give to add stacks)", itemLabel(fmt.Sprint(old["template_id"])), commas(max), commas(stackEdit))
		}
		desc := fmt.Sprintf("%s (item %d):", itemLabel(fmt.Sprint(old["template_id"])), id)
		for i, e := range edits {
			res, err := m.Exec(`update items set `+e.col+`=? where id=?`, e.val, id)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return apierr.New(apierr.ErrNotFound, "item not found")
			}
			was, _ := old[e.col].(int64)
			what := "stack"
			if e.col == "quality_level" {
				what = "grade"
			}
			sep := " "
			if i > 0 {
				sep = ", "
			}
			desc += fmt.Sprintf("%s%s %s", sep, what, change(was, e.val))
		}
		m.Desc = desc
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ok(), nil
}

func (o *Ops) DeleteItem(a Args) (any, error) {
	id, err := a.Int("id")
	if err != nil {
		return nil, err
	}
	if err := o.requireEditableItem(id); err != nil {
		return nil, err
	}
	// Cascading delete: an item that owns an inventory takes that inventory and everything in it with it, as the
	// game's schema declares (ON DELETE CASCADE), instead of leaving them dangling.
	_, err = o.S.MutateCascade(fmt.Sprintf("delete item %d", id), func(m *save.Mut) error {
		if old, _ := m.One(`select template_id, stack_size from items where id=?`, id); old != nil {
			n, _ := old["stack_size"].(int64)
			m.Desc = fmt.Sprintf("Delete %s x %s (item %d)", commas(n), itemLabel(fmt.Sprint(old["template_id"])), id)
		}
		return deleteItemRowTx(m, id)
	})
	if err != nil {
		return nil, err
	}
	return ok(), nil
}

// deleteItemRowTx removes one item row inside an edit that runs with the schema's cascades on (MutateCascade): everything that hangs from the item goes with it.
// It is the one place an item is removed from a save; the single-item delete and the clearing of a container both call it.
func deleteItemRowTx(m *save.Mut, id int64) error {
	res, err := m.Exec(`delete from items where id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apierr.New(apierr.ErrNotFound, "item not found")
	}
	return nil
}

// gearDurability is the part of an item's FItemStackAndDurabilityStats the repair decides on. Absent or non-numeric values stay at their zero
// value with their has flag false.
type gearDurability struct {
	cur, max, decayed          float64
	hasCur, hasMax, hasDecayed bool
}

// readGearDurability reads the durability record out of an item's stats text. ok is false when the item has no such record or no
// CurrentDurability (nothing to repair). Nothing decoded here is ever written back: the repair patches the stored text in place.
func readGearDurability(stats string) (d gearDurability, ok bool) {
	var doc map[string][]json.RawMessage
	if json.Unmarshal([]byte(stats), &doc) != nil {
		return d, false
	}
	pair := doc["FItemStackAndDurabilityStats"]
	if len(pair) < 2 {
		return d, false
	}
	var rec map[string]json.RawMessage
	if json.Unmarshal(pair[1], &rec) != nil {
		return d, false
	}
	num := func(key string) (float64, bool) {
		var f float64
		raw, has := rec[key]
		if !has || json.Unmarshal(raw, &f) != nil {
			return 0, false
		}
		return f, true
	}
	d.cur, d.hasCur = num("CurrentDurability")
	d.max, d.hasMax = num("MaxDurability")
	d.decayed, d.hasDecayed = num("DecayedMaxDurability")
	return d, d.hasCur
}

// RepairGear raises the durability of everything the character wears (inventory type 1), carries as a loadout (type 15) and carries in
// the backpack (type 0) to its maximum. Only the character's own actor is looked at: chests, other actors' items and the storage of
// vehicles are left alone.
//
// The items are read and repaired in one transaction (audit L2 G09), and only the durability keys that change are written, each with
// json_set on the item's own text (audit L2 G10): every other part of the stats document, its key order, 64-bit integers and floats such
// as 100.0 keep exactly the text the game wrote.
//
// The result counts the worn and loadout items ("scanned", "repaired") apart from the backpack items ("backpackScanned", "backpackRepaired").
func (o *Ops) RepairGear() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var g gearRepair
	_, err = o.S.Mutate("repair gear", func(m *save.Mut) error {
		var err error
		if g, err = repairGearTx(m, p.Pawn); err != nil {
			return err
		}
		m.Desc = fmt.Sprintf("repair gear: %d items", g.repaired)
		if g.backpackRepaired > 0 {
			m.Desc += fmt.Sprintf(", %d backpack items", g.backpackRepaired)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "scanned": g.scanned, "repaired": g.repaired, "backpackScanned": g.backpackScanned, "backpackRepaired": g.backpackRepaired}, nil
}

// gearRepair is what repairGearTx did: how many worn and loadout items it looked at and repaired, and the same for the backpack.
type gearRepair struct {
	scanned, repaired                 int // worn (type 1) and loadout (type 15)
	backpackScanned, backpackRepaired int // backpack (type 0)
}

// summary says what a repair did in a few words, the backpack apart from the worn and loadout items ("" when nothing was repaired).
func (g gearRepair) summary() string {
	var parts []string
	if g.repaired > 0 {
		parts = append(parts, many(g.repaired, "worn or loadout item repaired", "worn or loadout items repaired"))
	}
	if g.backpackRepaired > 0 {
		parts = append(parts, many(g.backpackRepaired, "backpack item repaired", "backpack items repaired"))
	}
	return strings.Join(parts, ", ")
}

// repairGearTx is RepairGear inside the edit m, for the character whose pawn actor is pawn: it returns how many items it looked at and how
// many it repaired, the worn and loadout items apart from the backpack. An item at its full durability is not written.
func repairGearTx(m *save.Mut, pawn int64) (gearRepair, error) {
	const rec = schema.ItemDurability
	var g gearRepair
	rows, err := m.Query(`select i.id, i.stats, v.inventory_type from items i join inventories v on v.id=i.inventory_id
		where v.actor_id=? and v.inventory_type in (0,1,15)`, pawn)
	if err != nil {
		return g, err
	}
	for _, r := range rows {
		backpack := r["inventory_type"] == int64(0)
		if backpack {
			g.backpackScanned++
		} else {
			g.scanned++
		}
		d, ok := readGearDurability(fmt.Sprint(r["stats"]))
		if !ok {
			continue
		}
		// as good as new: the item's full durability is its MaxDurability when it records one, else 100, the scale of worn gear.
		// A recorded DecayedMaxDurability (what repairs at a workbench wear down) goes back to it too. A repair only raises an item;
		// it never lowers one that is already above.
		target := 100.0
		if d.hasMax && d.max > 0 {
			target = d.max
		}
		wornMax := d.hasDecayed && d.decayed > 0 && d.decayed < target // a decayed maximum of 0 means none was recorded
		if d.cur >= target && !wornMax {
			continue
		}
		var q string
		var args []any
		switch {
		case d.cur < target && wornMax:
			q, args = `update items set stats=json_set(stats,'`+rec+`CurrentDurability',?,'`+rec+`DecayedMaxDurability',?) where id=?`, []any{target, target, r["id"]}
		case d.cur < target:
			q, args = `update items set stats=json_set(stats,'`+rec+`CurrentDurability',?) where id=?`, []any{target, r["id"]}
		default:
			q, args = `update items set stats=json_set(stats,'`+rec+`DecayedMaxDurability',?) where id=?`, []any{target, r["id"]}
		}
		if _, err := m.Exec(q, args...); err != nil {
			return gearRepair{}, err
		}
		if backpack {
			g.backpackRepaired++
		} else {
			g.repaired++
		}
	}
	return g, nil
}

// removeSolariInTx takes want Solari out of the player's backpack stacks, from the last slot back, deleting a stack it empties. It refuses (and changes nothing) when the
// stacks hold less than want, so a removal never reports more than it took.
func removeSolariInTx(m *save.Mut, pawn, want int64) error {
	rows, err := m.Query(`select i.id, i.stack_size from items i join inventories v on v.id=i.inventory_id
		where v.actor_id=? and v.inventory_type=0 and i.template_id=? order by i.position_index desc, i.id desc`, pawn, solariTemplate)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return errors.New("player has no Solari")
	}
	var have int64
	for _, r := range rows {
		n, _ := r["stack_size"].(int64)
		have += n
	}
	if have < want {
		return fmt.Errorf("not enough Solari: the backpack holds %s and %s were asked to be removed", commas(have), commas(want))
	}
	left := want
	for _, r := range rows {
		if left == 0 {
			break
		}
		n, _ := r["stack_size"].(int64)
		take := min(n, left)
		if take == n {
			_, err = m.Exec(`delete from items where id=?`, r["id"])
		} else {
			_, err = m.Exec(`update items set stack_size=? where id=?`, n-take, r["id"])
		}
		if err != nil {
			return err
		}
		left -= take
	}
	return nil
}

// AddSolari adjusts the player's Solari (an item stack in this game version).
func (o *Ops) AddSolari(a Args) (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	delta, err := a.IntRange("amount", -1_000_000_000, 1_000_000_000)
	if err != nil || delta == 0 {
		return nil, apierr.New(apierr.ErrBadArgument, "amount must be a non-zero integer")
	}
	_, err = o.S.Mutate(fmt.Sprintf("solari %+d", delta), func(m *save.Mut) error {
		// Solari are item stacks, and a slot holds no more than the item tables give (50,000): adding fills the stacks that are there and makes new ones, removing takes
		// from the stacks from the last slot back, so nothing is removed from one stack that it does not hold.
		if delta < 0 {
			return removeSolariInTx(m, p.Pawn, -delta)
		}
		rows, err := m.Query(`select i.inventory_id from items i join inventories v on v.id=i.inventory_id
			where v.actor_id=? and v.inventory_type=0 and i.template_id=? order by i.id limit 1`, p.Pawn, solariTemplate)
		if err != nil {
			return err
		}
		var inv int64
		if len(rows) > 0 {
			inv, _ = rows[0]["inventory_id"].(int64)
		} else {
			bp, err := m.Query(`select id from inventories where actor_id=? and inventory_type=0 order by id limit 1`, p.Pawn)
			if err != nil {
				return err
			}
			if len(bp) == 0 {
				return apierr.New(apierr.ErrNotFound, "backpack not found")
			}
			inv, _ = bp[0]["id"].(int64)
		}
		_, err = giveStacksInTx(m, inv, solariTemplate, delta, 0)
		return err
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "solari": o.solari(p)}, nil
}

// ---------------------------------------------------------------- progression

func (o *Ops) Factions() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	rows, err := o.S.Query(`select f.id faction_id, f.name, coalesce(r.reputation_amount,0) reputation
		from factions f left join player_faction_reputation r on r.faction_id=f.id and r.actor_id=? order by f.id`, p.Controller)
	return rows, err
}

func (o *Ops) SetReputation(a Args) (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	f, err := a.IntRange("faction_id", 1, 32767)
	if err != nil {
		return nil, err
	}
	v, err := a.IntRange("amount", 0, 12474)
	if err != nil {
		return nil, err
	}
	if _, err := o.S.Mutate(fmt.Sprintf("faction %d reputation = %d", f, v), func(m *save.Mut) error {
		// a faction the save does not list is refused here, in plain words, on every layout (#1339): the table's own foreign keys (game 1.6.0.0 and later) would refuse it too, but
		// with a message about a dangling reference, and the older layouts have no such key and would write a row that points at nothing
		r, err := m.One(`select name from factions where id=?`, f)
		if err != nil {
			return err
		}
		if r == nil {
			return apierr.Newf(apierr.ErrBadArgument, "There is no faction %d in this save, so no reputation was set. Nothing was changed.", f)
		}
		name := fmt.Sprint(r["name"])
		var was int64
		if r, _ := m.One(`select reputation_amount from player_faction_reputation where actor_id=? and faction_id=?`, p.Controller, f); r != nil {
			was, _ = r["reputation_amount"].(int64)
		}
		if _, err := m.Exec(`insert into player_faction_reputation(actor_id, faction_id, reputation_amount) values(?,?,?)
			on conflict(actor_id, faction_id) do update set reputation_amount=excluded.reputation_amount`, p.Controller, f, v); err != nil {
			return err
		}
		m.Desc = fmt.Sprintf("Reputation with %s: %s", name, change(was, v))
		return nil
	}); err != nil {
		return nil, err
	}
	return ok(), nil
}

func (o *Ops) SetSpec(a Args) (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	t, e1 := a.IntRange("track_type", 0, 255)
	xp, e2 := a.IntRange("xp", 0, maxSpecXP) // a track never holds more than the XP of its last level (DBA-7)
	lvl, e3 := a.Float("level")
	if err := errors.Join(e1, e2, e3); err != nil {
		return nil, err
	}
	if lvl < 0 || lvl > 100 {
		return nil, apierr.New(apierr.ErrBadArgument, "level out of range (0..100)")
	}
	if _, err := o.run(fmt.Sprintf("specialization %d: xp=%d level=%g", t, xp, lvl), `insert into specialization_tracks(player_id, track_type, xp_amount, level) values(?,?,?,?)
		on conflict(player_id, track_type) do update set xp_amount=excluded.xp_amount, level=excluded.level`, p.Controller, t, xp, lvl); err != nil {
		return nil, err
	}
	return ok(), nil
}

func (o *Ops) Journey(q string) (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	return o.S.Query(`select story_node_id id, has_pending_reward pending, complete_condition_state=? complete
		from journey_story_node where character_id=? and story_node_id like ? order by story_node_id`, jsonTrue, p.Controller, "%"+q+"%")
}

// setNodeStateTx sets the complete state of a story node and of every child ("node.*") and marks them revealed. JourneySet and the reset of the
// whole journey end here. The children are the rows whose id starts with "<id>.". A plain prefix compare is used rather than LIKE, whose "_" matches
// any character (node ids hold underscores) and which ignores case.
func setNodeStateTx(m *save.Mut, controller int64, id string, state []byte) (int64, error) {
	res, err := m.Exec(`update journey_story_node set complete_condition_state=?, reveal_condition_state=?
		where character_id=? and (story_node_id=? or substr(story_node_id, 1, length(?) + 1) = ? || '.')`, state, jsonTrue, controller, id, id, id)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// clearTutorialTx puts a tutorial back to not started (no row). TutorialSet and the reset of the whole journey end here.
func clearTutorialTx(m *save.Mut, controller, id int64) error {
	_, err := m.Exec(`delete from tutorial_per_player where player_id=? and tutorial_id=?`, controller, id)
	return err
}

// JourneySet completes or resets a story node and every child ("node.*").
func (o *Ops) JourneySet(a Args) (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	id := a.Str("node_id")
	if !nodeRe.MatchString(id) {
		return nil, apierr.New(apierr.ErrBadArgument, "invalid node id")
	}
	complete := a.Bool("complete", true)
	state := jsonEmptyObj
	if complete {
		state = jsonTrue
	}
	var n int64
	_, err = o.S.Mutate("", func(m *save.Mut) error {
		var err error
		if n, err = setNodeStateTx(m, p.Controller, id, state); err != nil {
			return err
		}
		if complete {
			// The node's own row too, when only children have rows: completing a node must complete the node itself.
			own, err := m.One(`select count(*) c from journey_story_node where character_id=? and story_node_id=?`, p.Controller, id)
			if err != nil {
				return err
			}
			if c, _ := toInt(own["c"]); c == 0 {
				if _, err := m.Exec(`insert into journey_story_node(character_id, story_node_id, has_pending_reward, complete_condition_state,
					reveal_condition_state, fail_condition_state, metadata_state, reset_group) values(?,?,0,?,?,?,?,0)`,
					p.Controller, id, jsonTrue, jsonTrue, jsonEmptyObj, jsonEmptyObj); err != nil {
					return err
				}
				n++
			}
		}
		m.Desc = fmt.Sprintf("journey %s %s (%d rows)", id, map[bool]string{true: "completed", false: "reset"}[complete], n)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "rows": n}, nil
}

func (o *Ops) Tutorials() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	return o.S.Query(`select t.id, t.name, tp.tutorial_state state from tutorials t
		left join tutorial_per_player tp on tp.tutorial_id=t.id and tp.player_id=? order by t.id`, p.Controller)
}

func (o *Ops) TutorialSet(a Args) (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	id, err := a.IntRange("id", 1, 32767)
	if err != nil {
		return nil, err
	}
	desc := fmt.Sprintf("tutorial %d updated", id)
	if a.Bool("complete", true) {
		_, err = o.run(desc, `insert into tutorial_per_player(player_id, tutorial_id, tutorial_state) values(?,?,2)
			on conflict(player_id, tutorial_id) do update set tutorial_state=2`, p.Controller, id)
	} else {
		_, err = o.S.Mutate(desc, func(m *save.Mut) error { return clearTutorialTx(m, p.Controller, id) })
	}
	if err != nil {
		return nil, err
	}
	return ok(), nil
}

func (o *Ops) Tags() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	return o.S.Query(`select tag from player_tags where character_id=? order by tag`, p.Controller)
}

func (o *Ops) TagSet(a Args) (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	tag := a.Str("tag")
	if !nodeRe.MatchString(tag) {
		return nil, apierr.New(apierr.ErrBadArgument, "invalid tag")
	}
	desc := fmt.Sprintf("tag %s updated", tag)
	if a.Bool("add", true) {
		_, err = o.run(desc, `insert or ignore into player_tags(character_id, tag) values(?,?)`, p.Controller, tag)
	} else {
		_, err = o.run(desc, `delete from player_tags where character_id=? and tag=?`, p.Controller, tag)
	}
	if err != nil {
		return nil, err
	}
	return ok(), nil
}

func (o *Ops) Recipes() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	sets, _ := o.S.Query(`select learned_building_set name from building_progression_learned_building_sets where character_id=? order by 1`, p.Controller)
	pieces, _ := o.S.Query(`select new_buildable_piece name from building_progression_new_buildable_pieces where character_id=? order by 1`, p.Controller)
	return map[string]any{"learnedSets": sets, "newPieces": pieces}, nil
}
