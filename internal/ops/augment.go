package ops

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/augments"
	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
)

// fitOf is what an item takes in augments, from its template id and the catalog's name and category.
func fitOf(template string) augments.Fit {
	name, _ := catalog.Name(template)
	return augments.For(template, name, catalog.Category(template))
}

func checkAugments(template string, ids []string) error {
	name, _ := catalog.Name(template)
	return augments.Check(template, name, catalog.Category(template), ids)
}

// unfittedAugment is an augment the game has (an item of the catalog) that no item the editor fits augments to takes, so it cannot be fitted here (#1360). Since #1399 the shield, power pack and vehicle
// augments fit the equipment of game 1.6.0.0, so the list is empty for the game's data; it stays so that an augment the game adds later that fits nothing is named, not hidden.
type unfittedAugment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var (
	unfittedOnce sync.Once
	unfittedList []unfittedAugment
)

// unfittedAugments lists the augment items of the catalog that no item the fit data lists takes, by name. Their schematics are not augments and are left out. It reads only the
// catalog and the fit data, so it never guesses what they fit.
func unfittedAugments() []unfittedAugment {
	unfittedOnce.Do(func() {
		unfittedList = []unfittedAugment{}
		for _, e := range catalog.All() {
			if e.Source != "Augments" || !augments.IsStandalone(e.ID) || augments.Fittable(e.ID) || strings.HasSuffix(e.ID, "_Schematic") {
				continue
			}
			unfittedList = append(unfittedList, unfittedAugment{ID: e.ID, Name: e.Name})
		}
		sort.Slice(unfittedList, func(i, j int) bool {
			if unfittedList[i].Name != unfittedList[j].Name {
				return unfittedList[i].Name < unfittedList[j].Name
			}
			return unfittedList[i].ID < unfittedList[j].ID
		})
	})
	return unfittedList
}

// augmentIDs reads the "augments" argument: a list of augment ids, empty ones dropped.
func augmentIDs(a Args) ([]string, error) {
	raw, has := a["augments"]
	if !has || raw == nil {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, apierr.New(apierr.ErrBadArgument, "augments must be a list")
	}
	var ids []string
	for _, e := range list {
		s, ok := e.(string)
		if !ok {
			return nil, apierr.New(apierr.ErrBadArgument, "augments must be a list of augment ids")
		}
		if s = strings.TrimSpace(s); s != "" {
			ids = append(ids, s)
		}
	}
	return ids, nil
}

func augmentGrade(a Args) (int, error) {
	if _, has := a["grade"]; !has {
		return 1, nil
	}
	g, err := a.IntRange("grade", 1, 5)
	return int(g), err
}

// slotKeystonePattern is the name of the specialization keystones that open the augment slots for an item kind: the save's
// own map names them (Crafting_CraftingKeystone_ArmoirAugmentSlots10, ...MeleeWeaponAugmentSlots3, ...RangedWeaponAugmentSlots1).
func slotKeystonePatterns(template string) []string {
	f := fitOf(template)
	switch f.Kind {
	case augments.KindClothing:
		return []string{"Crafting_CraftingKeystone_ArmoirAugmentSlots%"}
	case augments.KindWeapon:
		name, _ := catalog.Name(template)
		tags := strings.Join(augments.Tags(template, name), " ")
		melee, ranged := strings.Contains(tags, "MeleeWeapons"), strings.Contains(tags, "RangedWeapons")
		switch {
		case melee && !ranged:
			return []string{"Crafting_CraftingKeystone_MeleeWeaponAugmentSlots%"}
		case ranged && !melee:
			return []string{"Crafting_CraftingKeystone_RangedWeaponAugmentSlots%"}
		}
		return []string{"Crafting_CraftingKeystone_MeleeWeaponAugmentSlots%", "Crafting_CraftingKeystone_RangedWeaponAugmentSlots%"}
	}
	return nil
}

// equipmentKeystones is the names of the keystones that open the augment slots of the equipment of game 1.6.0.0 (Blood and Ice, #1399), as the console's equipmentAugmentProfile names them: the
// shields and power packs need Crafting_CraftingKeystone_UtilityAugmentSlots11, a vehicle PSU needs both VehicleAugmentSlots9 and VehicleAugmentSlots81. Nil for any other item. The save's own map
// is read by name, as for clothing and weapons; an id is never assumed: the console's database has them as 211, 222 and 228, but a single-player save that game 1.6.0.0 appended them to holds
// them as 217 (Utility 11), 215 (Vehicle 9) and 216 (Vehicle 81) (the 2026-12-01 checkpoint).
func equipmentKeystones(template string) []string {
	p, ok := augments.EquipmentOf(template)
	switch {
	case !ok:
		return nil
	case p.Kind == augments.KindVehiclePSU:
		return []string{"Crafting_CraftingKeystone_VehicleAugmentSlots9", "Crafting_CraftingKeystone_VehicleAugmentSlots81"}
	}
	return []string{"Crafting_CraftingKeystone_UtilityAugmentSlots11"}
}

// requireEquipmentKeystones refuses, in plain words, when the save's keystone map lacks a keystone the equipment's slots need: the save was made before game 1.6.0.0, so the game would not
// show the slot. The read goes through the edit (m.Query), so it is hashed in the journal and checked again when a queued edit is put back. Only an edit that adds augments asks.
func requireEquipmentKeystones(m *save.Mut, template string) error {
	want := equipmentKeystones(template)
	if want == nil {
		return nil
	}
	rows, err := m.Query(`select name from specialization_keystones_map where name in (`+strings.TrimSuffix(strings.Repeat("?,", len(want)), ",")+`)`, anyList(want)...)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, r := range rows {
		have[fmt.Sprint(r["name"])] = true
	}
	var missing []string
	for _, w := range want {
		if !have[w] {
			missing = append(missing, w)
		}
	}
	if len(missing) > 0 {
		name, _ := catalog.Name(template)
		return apierr.Newf(apierr.ErrBadArgument, "%s can only take augments in a save that game 1.6.0.0 (the Blood and Ice update) has loaded and saved: this save's keystone list lacks %s. Nothing was changed.", firstNonEmpty(name, template), strings.Join(missing, ", "))
	}
	return nil
}

func anyList(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// unlockSlots buys the augment-slot keystones for the kind of item, as the console does so the slots show in game. It only
// adds missing rows and returns how many.
func unlockSlots(m *save.Mut, controller int64, template string) (int64, error) {
	var total int64
	if names := equipmentKeystones(template); names != nil {
		for _, n := range names {
			res, err := m.Exec(`insert or ignore into purchased_specialization_keystones(player_id, keystone_id)
				select ?, id from specialization_keystones_map where name = ?`, controller, n)
			if err != nil {
				return 0, err
			}
			c, _ := res.RowsAffected()
			total += c
		}
		return total, nil
	}
	for _, pat := range slotKeystonePatterns(template) {
		res, err := m.Exec(`insert or ignore into purchased_specialization_keystones(player_id, keystone_id)
			select ?, id from specialization_keystones_map where name like ?`, controller, pat)
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		total += n
	}
	return total, nil
}

// setAugmentsTx writes exactly the given augments onto an item (the ones already on it keep their stored grade and rolls; new
// ones get the grade with perfect rolls). It returns the item's template id and whether it wrote anything: when the item already has exactly these augments (the same ids in the same
// order, with the same grades and rolls) it writes nothing, so the stats stay as they are, a hash the game added included, and no edit is made (#1428).
func setAugmentsTx(m *save.Mut, itemID int64, ids []string, grade int) (string, bool, error) {
	rows, err := m.Query(`select template_id, stats from items where id=?`, itemID)
	if err != nil || len(rows) == 0 {
		return "", false, apierr.New(apierr.ErrNotFound, "item not found")
	}
	tmpl := fmt.Sprint(rows[0]["template_id"])
	if err := checkAugments(tmpl, ids); err != nil {
		return "", false, err
	}
	if len(ids) > 0 { // removing augments never needs the keystones
		if err := requireEquipmentKeystones(m, tmpl); err != nil {
			return "", false, err
		}
	}
	stats := ""
	if s, ok := rows[0]["stats"].(string); ok {
		stats = s
	}
	before := augments.ReadApplied(stats)
	have := map[string]augments.Applied{}
	for _, ap := range before {
		have[ap.ID] = ap
	}
	next := make([]augments.Applied, 0, len(ids))
	for _, id := range ids {
		if ap, ok := have[id]; ok {
			next = append(next, ap)
		} else {
			next = append(next, augments.Perfect(id, grade))
		}
	}
	out, err := augments.Stats(stats, next)
	if err != nil {
		return "", false, err
	}
	// The skip needs the item to hold the augments in a form ReadApplied reads: removing them all from stats it could not read (len(next) == 0 and an FAugmentedItemStats entry in the text) still writes, as before.
	if sameApplied(before, next) && (len(next) > 0 || !strings.Contains(stats, "FAugmentedItemStats")) {
		return tmpl, false, nil
	}
	if _, err := m.Exec(`update items set stats=? where id=?`, out, itemID); err != nil {
		return "", false, err
	}
	return tmpl, true, nil
}

// sameApplied says whether two lists of applied augments are the same: the same ids in the same order, each with the same stored grade and rolls.
func sameApplied(a, b []augments.Applied) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || !bytes.Equal(a[i].Quality, b[i].Quality) || !bytes.Equal(a[i].RollData, b[i].RollData) {
			return false
		}
	}
	return true
}

func (o *Ops) ownedItem(itemID int64) (template, stats string, err error) {
	p, err := o.player()
	if err != nil {
		return "", "", err
	}
	r, _ := o.S.One(`select i.template_id, i.stats from items i join inventories v on v.id=i.inventory_id where i.id=? and v.actor_id=?`, itemID, p.Pawn)
	if r == nil {
		return "", "", errors.New("that item is not in the player's inventory")
	}
	stats, _ = r["stats"].(string)
	return fmt.Sprint(r["template_id"]), stats, nil
}

// AugmentOptions says what the item takes and what it has: its augment limit, the augments that fit with their best-grade
// effects, and the ones applied now. args: item_id, or template_id to ask about an item that is not in the save yet.
func (o *Ops) AugmentOptions(a Args) (any, error) {
	var tmpl, stats string
	if _, has := a["item_id"]; has {
		id, err := a.Int("item_id")
		if err != nil {
			return nil, err
		}
		if tmpl, stats, err = o.ownedItem(id); err != nil {
			return nil, err
		}
	} else {
		tmpl = a.Str("template_id")
		if err := o.requireKnownTemplate(tmpl); err != nil {
			return nil, err
		}
	}
	f := fitOf(tmpl)
	applied := []map[string]any{}
	for _, ap := range augments.ReadApplied(stats) {
		applied = append(applied, map[string]any{"id": ap.ID, "name": augments.Name(ap.ID), "quality": string(ap.Quality)})
	}
	out := map[string]any{"template_id": tmpl, "kind": f.Kind, "limit": f.Limit, "options": f.Options, "applied": applied}
	if f.Limit > 0 { // an item that takes augments: say which of the game's augments cannot be fitted to anything here (#1360)
		out["unfitted"] = unfittedAugments()
	}
	return out, nil
}

// AugmentItem sets the augments on an item in the player's inventory: args item_id, augments (the full list wanted, empty to
// remove them all), grade 1 to 5 for the ones being added, and unlock_slots to also buy the augment-slot keystones.
func (o *Ops) AugmentItem(a Args) (any, error) {
	id, err := a.Int("item_id")
	if err != nil {
		return nil, err
	}
	ids, err := augmentIDs(a)
	if err != nil {
		return nil, err
	}
	grade, err := augmentGrade(a)
	if err != nil {
		return nil, err
	}
	tmpl, _, err := o.ownedItem(id)
	if err != nil {
		return nil, err
	}
	if err := checkAugments(tmpl, ids); err != nil {
		return nil, err
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	unlock, _ := a["unlock_slots"].(bool)
	var unlocked int64
	var written bool
	label := fmt.Sprintf("set %d augment(s) on item %d (%s)", len(ids), id, tmpl)
	if _, err := o.S.Mutate(label, func(m *save.Mut) error {
		// the item must still be in this character's inventory when the edit runs, and when it is put back from the queue: this read is hashed with the edit, so an item that left the
		// inventory (a PSU fitted into a vehicle) drops the queued edit as a conflict instead of writing to it
		if own, err := m.Query(`select i.id from items i join inventories v on v.id=i.inventory_id where i.id=? and v.actor_id=?`, id, p.Pawn); err != nil {
			return err
		} else if len(own) == 0 {
			return errors.New("that item is not in the player's inventory")
		}
		var err error
		if _, written, err = setAugmentsTx(m, id, ids, grade); err != nil {
			return err
		}
		if unlock && len(ids) > 0 {
			var e error
			unlocked, e = unlockSlots(m, p.Controller, tmpl)
			return e
		}
		return nil
	}); err != nil {
		return nil, err
	}
	ans := map[string]any{"ok": true, "augments": len(ids), "slotsUnlocked": unlocked, "changed": written || unlocked > 0}
	if !written && unlocked == 0 {
		ans["note"] = "The item already has exactly these augments, so nothing was changed."
	}
	return ans, nil
}
