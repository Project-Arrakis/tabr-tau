package ops

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
)

// Building sets and customizations as the Dune Docker console's tabs have them (console/api/src/adminCatalog.js, MIT, RedBlink): the
// building sets are the catalog's items filed under "BuildingSets", sorted into groups with an Experimental one; the customizations
// are cosmetic sets (Atreides, Harkonnen, Smuggler, Dune Man, Filmic Archive), some of which need a DLC or an account entitlement.

// CatalogRow is one entry of the Building Sets or Customizations tab.
type CatalogRow struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Group        string `json:"group"`
	GroupID      string `json:"groupId,omitempty"`
	Experimental bool   `json:"experimental,omitempty"`
	RequiredDLC  string `json:"requiredDlc,omitempty"`
	Entitlement  bool   `json:"entitlement,omitempty"` // controlled by an account entitlement, which this editor cannot grant
	Learned      bool   `json:"learned"`               // a building set the character has learned
	InInventory  bool   `json:"inInventory"`           // the item is in one of the character's inventories
	InCatalog    bool   `json:"inCatalog"`             // the item catalog knows it (the give action needs that)
	Unlockable   bool   `json:"unlockable,omitempty"`  // the game's table says which customization ids this cosmetic unlocks, so it can be unlocked directly
	Unlocked     bool   `json:"unlocked,omitempty"`    // every one of those ids is in the character's customization library
}

var (
	experimentalRe     = regexp.MustCompile(`(?i)(?:^|[_\s])(Developer|Polar|Test|Placeholder|Debug)(?:$|[_\s])`)
	experimentalIDRe   = regexp.MustCompile(`(?i)^(?:IceRefinery|WaterTower)_Patent$`)
	experimentalNameRe = regexp.MustCompile(`(?i)^(?:PH_|XX|BUILDING_SET_)`)
	factionSetRe       = regexp.MustCompile(`(?i)(?:Atreides|Harkonnen|Choam|Smug|Fremen|House|Faction).*Set`)
	craftingSetRe      = regexp.MustCompile(`(?i)(?:Fabricator|Refinery|Station|Container|Extraction|Cistern|Windtrap|Windturbine|Generator|Recycler|Pentashield|Silo|Deathstill|Compactor|Workbench|Printer)`)
	furnitureSetRe     = regexp.MustCompile(`(?i)(?:Furniture|Bedroom|Dining|Office|Lighting|Table|Chair|Statue|Decor|Mural|Banner|Carpet|Glowglobe|Trophy)`)
	factionPrefixRe    = regexp.MustCompile(`(?i)^(?:Atre_|Hark_|Choam_)`)
	mtxRe              = regexp.MustCompile(`(?i)^MTX_`)
)

// buildingGroup files a building-set item into one of the console's groups. An item with developer-only or incomplete metadata is
// Experimental.
func buildingGroup(id, name string) (group string, experimental bool) {
	experimental = experimentalRe.MatchString(id+" "+name) || experimentalIDRe.MatchString(id) || experimentalNameRe.MatchString(name) || id == name
	switch {
	case experimental:
		return "Experimental", true
	case mtxRe.MatchString(id):
		return "Special & Promotional", false
	case factionPrefixRe.MatchString(id) || factionSetRe.MatchString(id):
		return "Faction & House Sets", false
	case craftingSetRe.MatchString(id):
		return "Crafting & Utilities", false
	case furnitureSetRe.MatchString(id):
		return "Furniture & Decorations", false
	}
	return "Structures & Building Sets", false
}

// learnedAlias says whether a set id counts as learned: the table may hold the id with or without its "_Patent" ending.
func learnedAlias(learned map[string]bool, id string) bool {
	if learned[id] {
		return true
	}
	if k := catalog.BuildingSetKey(id); k != id && learned[k] { // the set the game's unlockable-sets table spells another way (#1367)
		return true
	}
	if strings.HasSuffix(id, "_Patent") {
		return learned[strings.TrimSuffix(id, "_Patent")]
	}
	return learned[id+"_Patent"]
}

func (o *Ops) learnedSets(controller int64) map[string]bool {
	rows, _ := o.S.Query(`select learned_building_set s from building_progression_learned_building_sets where character_id=?`, controller)
	out := map[string]bool{}
	for _, r := range rows {
		out[fmt.Sprint(r["s"])] = true
	}
	return out
}

// BuildingSets lists the catalog's building sets in the console's groups (Experimental among them), with whether each is learned or
// already in the inventory, plus the learned sets the catalog does not list (store packs), and the character's new buildable pieces.
func (o *Ops) BuildingSets() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	learned := o.learnedSets(p.Controller)
	inv, err := o.inventoryTemplates(p.Pawn)
	if err != nil {
		return nil, err
	}
	out := []CatalogRow{}
	seen := map[string]bool{}
	for _, e := range catalog.All() {
		if e.Category != "buildings" || e.Source != "BuildingSets" || seen[e.ID] {
			continue
		}
		seen[e.ID] = true
		seen[catalog.BuildingSetKey(e.ID)] = true // a learned set under the unlockable-sets spelling is this row, not one the catalog lacks
		g, exp := buildingGroup(e.ID, e.Name)
		out = append(out, CatalogRow{ID: e.ID, Name: e.Name, Group: g, Experimental: exp, RequiredDLC: e.RequiredDLC, Learned: learnedAlias(learned, e.ID), InInventory: inv[e.ID], InCatalog: true})
	}
	for id := range learned {
		if !seen[id] && !seen[id+"_Patent"] && !seen[strings.TrimSuffix(id, "_Patent")] {
			out = append(out, CatalogRow{ID: id, Name: tidyWords(strings.TrimSuffix(id, "_Patent")), Group: "Learned, not in the catalog", Learned: true, InInventory: inv[id]})
		}
	}
	sortRows(out)
	pieces, _ := o.S.Query(`select new_buildable_piece name from building_progression_new_buildable_pieces where character_id=? order by 1`, p.Controller)
	return map[string]any{"rows": out, "newPieces": pieces}, nil
}

var customizationGroups = []struct {
	ID, Name string
	re       *regexp.Regexp
}{
	{"atreides", "Atreides", regexp.MustCompile(`(?i)^B1C3_Atre`)},
	{"harkonnen", "Harkonnen", regexp.MustCompile(`(?i)^B1C3_Hark`)},
	{"smuggler", "Smuggler", regexp.MustCompile(`(?i)^(?:MTX_)?B1C3_Smug`)},
	{"dune-man", "Dune Man", regexp.MustCompile(`(?i)^MTX_B1C2_DuneMan`)},
	{"filmic-archive", "Filmic Archive", regexp.MustCompile(`(?i)^(?:MTX_Fremen_FedaykinArmor_SetVariant|MTX_Atre_CaladanTrenchcoat_SetVariant|MTX_Sard_Scout_SetVariant)$`)},
}

var lostHarvestRe = regexp.MustCompile(`(?i)^(?:MTX_B1C2_DuneMan|MTX_Neut_DesertMechanic)`)

const otherCustomizations = "other"

// customizationRows is the catalog's cosmetic items in the console's sets, then the rest under "Other" (the console lists only the sets;
// the others stay available here).
func (o *Ops) customizationRows(inv map[string]bool, lib map[string]bool) []CatalogRow {
	out := []CatalogRow{}
	seen := map[string]bool{}
	for _, e := range catalog.All() {
		if e.Category != "customizations" || e.Source != "Customizations" || seen[e.ID] {
			continue
		}
		seen[e.ID] = true
		row := CatalogRow{ID: e.ID, Name: e.Name, GroupID: otherCustomizations, Group: "Other cosmetics", InInventory: inv[e.ID], InCatalog: true}
		for _, g := range customizationGroups {
			if g.re.MatchString(e.ID) {
				row.GroupID, row.Group = g.ID, g.Name
				break
			}
		}
		row.RequiredDLC = e.RequiredDLC
		if row.RequiredDLC == "" && lostHarvestRe.MatchString(e.ID) {
			row.RequiredDLC = "Lost Harvest"
		}
		row.Entitlement = row.RequiredDLC != "" || mtxRe.MatchString(e.ID)
		if ids := catalog.Unlocks(e.ID); len(ids) > 0 {
			row.Unlockable, row.Unlocked = true, lib != nil
			for _, id := range ids {
				if !lib[id] {
					row.Unlocked = false
				}
			}
		}
		out = append(out, row)
	}
	sortRows(out)
	return out
}

// CustomizationSet is one cosmetic set: how many cosmetics it has and what it requires.
type CustomizationSet struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Count       int    `json:"count"`
	Requirement string `json:"requirement"`
}

// Customizations lists the cosmetic sets (with their counts and what they require) and every cosmetic, with whether it is already in an
// inventory or already unlocked. A character's unlocked cosmetics are a list of ids in its CustomizationLibraryActorComponent (customizationLibrary); an item
// in an inventory is a cosmetic that has been given but not used yet.
func (o *Ops) Customizations() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	inv, err := o.inventoryTemplates(p.Pawn)
	if err != nil {
		return nil, err
	}
	lib, libOK := o.customizationLibrary(p.Pawn)
	rows := o.customizationRows(inv, lib)
	var groups []CustomizationSet
	for _, g := range append(customizationGroupList(), struct{ ID, Name string }{otherCustomizations, "Other cosmetics"}) {
		gr := CustomizationSet{ID: g.ID, Name: g.Name}
		dlc := map[string]bool{}
		ent := false
		for _, r := range rows {
			if r.GroupID == g.ID {
				gr.Count++
				if r.RequiredDLC != "" {
					dlc[r.RequiredDLC] = true
				}
				ent = ent || r.Entitlement
			}
		}
		if len(dlc) > 0 {
			var names []string
			for n := range dlc {
				names = append(names, n)
			}
			gr.Requirement = "Requires " + strings.Join(sortedStrings(names), ", ")
		} else if ent {
			gr.Requirement = "Entitlement controlled"
		}
		if gr.Count > 0 {
			groups = append(groups, gr)
		}
	}
	return map[string]any{"rows": rows, "groups": groups, "libraryAvailable": libOK, "libraryCount": len(lib)}, nil
}

func customizationGroupList() []struct{ ID, Name string } {
	out := make([]struct{ ID, Name string }, 0, len(customizationGroups))
	for _, g := range customizationGroups {
		out = append(out, struct{ ID, Name string }{g.ID, g.Name})
	}
	return out
}

func sortedStrings(in []string) []string {
	out := append([]string(nil), in...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// GrantCustomizations puts the cosmetic items of one set (args group: a set id, or "all" for the console's five sets) into the backpack,
// one of each, skipping what is already in an inventory. It is all or nothing: if the backpack cannot hold them all, nothing is added and
// the message says how many fit.
func (o *Ops) GrantCustomizations(a Args) (any, error) {
	want := a.Str("group")
	if want == "" {
		return nil, errors.New("choose a set")
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	bp, _ := o.S.One(`select id from inventories where actor_id=? and inventory_type=0 order by id limit 1`, p.Pawn)
	if bp == nil {
		return nil, apierr.New(apierr.ErrNotFound, "player backpack not found")
	}
	// What is already owned is read in the same transaction that adds the rest (audit L2 G09), so two overlapping calls cannot both grant
	// the same set: the second finds it all there.
	var ids []int64
	var already bool
	if _, err := o.S.Mutate("grant customizations ("+want+")", func(m *save.Mut) error {
		ids, already = nil, false
		have, err := m.Query(inventoryTemplatesSQL, p.Pawn)
		if err != nil {
			return err
		}
		inv := templateSet(have)
		var items []CatalogRow
		valid := want == "all"
		for _, r := range o.customizationRows(inv, nil) {
			if r.GroupID == want {
				valid = true
			}
			if (want == "all" && r.GroupID != otherCustomizations) || r.GroupID == want {
				if !r.InInventory {
					items = append(items, r)
				}
			}
		}
		if !valid {
			return apierr.New(apierr.ErrBadArgument, "unknown set")
		}
		if len(items) == 0 {
			already = true
			return nil
		}
		m.Desc = fmt.Sprintf("grant %d customizations (%s)", len(items), want)
		for i, it := range items {
			bpID, isNum := bp["id"].(int64)
			if !isNum {
				return errors.New("the backpack's id in this save is not a number")
			}
			id, e := giveInTx(m, bpID, it.ID, 1, 0)
			if e != nil {
				return fmt.Errorf("the backpack has room for %d of the %d items (%s: %v); make room and try again", i, len(items), it.ID, e)
			}
			ids = append(ids, id)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if already {
		return map[string]any{"ok": true, "granted": 0, "skipped": "all of this set is already in your inventory"}, nil
	}
	return map[string]any{"ok": true, "granted": len(ids)}, nil
}

// customizationIDs is where a character actor keeps the cosmetics it has unlocked: a list of {"m_CustomizationId": id}.
const customizationIDs = "$.CustomizationLibraryActorComponent.m_UnlockedCustomizationSerializableList.m_UnlockedCustomizationIds"

// customizationLibrary is the set of customization ids the character has unlocked, and whether the character has such a list at all.
func (o *Ops) customizationLibrary(pawn int64) (map[string]bool, bool) {
	t, _ := o.S.One(`select json_type(properties,'`+customizationIDs+`') t from actors where id=?`, pawn)
	if t == nil || t["t"] != "array" {
		return nil, false
	}
	rows, _ := o.S.Query(`select json_extract(i.value,'$.m_CustomizationId') c from actors a, json_each(a.properties,'`+customizationIDs+`') i where a.id=?`, pawn)
	out := map[string]bool{}
	for _, r := range rows {
		if c, ok := r["c"].(string); ok {
			out[c] = true
		}
	}
	return out, true
}

// UnlockCustomizations unlocks cosmetics directly, as using their items would, without putting anything in a backpack: it adds the customization ids the
// chosen cosmetics unlock (the game's own table, catalog.Unlocks) to the character's customization library. args group: a set id, or "all" for the
// console's five sets; or args id: one cosmetic's item id. Ids already in the library are not added twice. It does not give an account entitlement, and the
// game takes out an unlock it believes the account does not own (seen in game: a plain dye pack stayed, a store cosmetic was removed when the save was
// loaded). So a set or "all" skips the entitlement-controlled cosmetics (MTX_ items and ones that need a DLC) and says how many; one cosmetic by id is
// unlocked whatever it needs, with a warning, in case the account does own it.
//
// args ids: a list of cosmetic item ids, unlocked in the one edit whatever they need, as one id is (#1303: the Not owned list's "Unlock all listed"). The page
// asks for it after a question that says the game may remove the entitlement ones when it loads the save. No warning field is sent for a list; the answer
// carries cosmetics (how many of the listed ones were added) and entitlement (how many of those need an account entitlement) for the page to word its message.
// It is the same write as one id, through the same Mutate, so the gate, the journal entry and the discard are the same; only the selection differs.
func (o *Ops) UnlockCustomizations(a Args) (any, error) {
	group, item := a.Str("group"), a.Str("id")
	want, err := unlockIDList(a)
	if err != nil {
		return nil, err
	}
	if want != nil && (group != "" || item != "") {
		return nil, apierr.New(apierr.ErrBadArgument, "give a list of cosmetics, or one set, or one cosmetic")
	}
	if group == "" && item == "" && want == nil {
		return nil, errors.New("choose a set or a cosmetic")
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var added, skippedEnt, listed, listedEnt int
	var already bool
	var warning string
	if _, err := o.S.Mutate("unlock customizations", func(m *save.Mut) error {
		added, skippedEnt, listed, listedEnt, already, warning = 0, 0, 0, 0, false, ""
		t, err := m.Query(`select json_type(properties,'`+customizationIDs+`') t from actors where id=?`, p.Pawn)
		if err != nil {
			return err
		}
		if len(t) == 0 || t[0]["t"] != "array" {
			return errors.New("this save has no customization library for the character")
		}
		have, err := m.Query(`select json_extract(i.value,'$.m_CustomizationId') c from actors a, json_each(a.properties,'`+customizationIDs+`') i where a.id=?`, p.Pawn)
		if err != nil {
			return err
		}
		lib := map[string]bool{}
		for _, r := range have {
			if c, ok := r["c"].(string); ok {
				lib[c] = true
			}
		}
		matched := false
		found := map[string]bool{}
		var todo []string
		seen := map[string]bool{}
		for _, r := range o.customizationRows(map[string]bool{}, nil) {
			sel := r.ID == item
			if want != nil {
				sel = want[r.ID]
			} else if item == "" {
				sel = (group == "all" && r.GroupID != otherCustomizations) || r.GroupID == group
			}
			if !sel {
				continue
			}
			matched = true
			found[r.ID] = true
			if r.Entitlement {
				if item == "" && want == nil { // a set or all: the game would remove these again
					skippedEnt++
					continue
				}
				if want == nil {
					warning = "This cosmetic needs an account entitlement. If your account does not own it the game removes the unlock when it loads the save."
				}
			}
			adds := false // a listed cosmetic counts when any of its ids is not in the library yet, even when an earlier listed one (a shared id) has already queued it
			for _, c := range catalog.Unlocks(r.ID) {
				if !lib[c] {
					adds = true
				}
				if !lib[c] && !seen[c] {
					seen[c] = true
					todo = append(todo, c)
				}
			}
			if want != nil && adds {
				listed++
				if r.Entitlement {
					listedEnt++
				}
			}
		}
		if !matched || (want != nil && len(found) != len(want)) {
			return apierr.New(apierr.ErrBadArgument, "unknown set or cosmetic")
		}
		if len(todo) == 0 {
			already = true
			return nil
		}
		label := group
		if item != "" {
			label = item
		}
		if want != nil {
			label = fmt.Sprintf("%d listed", len(want))
		}
		m.Desc = fmt.Sprintf("unlock %d customizations (%s)", len(todo), label)
		for _, c := range todo {
			b, err := json.Marshal(map[string]string{"m_CustomizationId": c})
			if err != nil {
				return err
			}
			if _, err := m.Exec(`update actors set properties=jsonb_insert(properties, ?, jsonb(?)) where id=?`, customizationIDs+"[#]", string(b), p.Pawn); err != nil {
				return err
			}
		}
		added = len(todo)
		return nil
	}); err != nil {
		return nil, err
	}
	out := map[string]any{"ok": true, "added": added}
	if already {
		out["skipped"] = "everything in that selection is already unlocked"
		if skippedEnt > 0 {
			out["skipped"] = "everything else in that selection is already unlocked"
		}
	}
	if skippedEnt > 0 {
		out["skippedEntitlement"] = skippedEnt
	}
	if warning != "" && added > 0 {
		out["warning"] = warning
	}
	if want != nil {
		out["cosmetics"] = listed
		out["entitlement"] = listedEnt
	}
	return out, nil
}

// maxUnlockIDs bounds the list a request may carry: the catalog holds a few hundred cosmetics, so a longer list is not one the page made.
const maxUnlockIDs = 1000

// unlockIDList reads args ids: nil when the request has none, otherwise the set of listed cosmetic ids. A list that is not strings of the shape of a
// template id, is empty, or is longer than maxUnlockIDs is refused before anything is read from the save; whether each id is a known cosmetic is checked
// against the catalog inside the edit, and one unknown id refuses the whole request.
func unlockIDList(a Args) (map[string]bool, error) {
	raw, present := a["ids"]
	if !present || raw == nil {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok || len(list) == 0 || len(list) > maxUnlockIDs {
		return nil, apierr.Newf(apierr.ErrBadArgument, "ids must be a list of 1 to %d cosmetic ids", maxUnlockIDs)
	}
	out := make(map[string]bool, len(list))
	for _, v := range list {
		id, ok := v.(string)
		if !ok || !templateRe.MatchString(id) {
			return nil, apierr.New(apierr.ErrBadArgument, "ids must be a list of cosmetic ids")
		}
		out[id] = true
	}
	return out, nil
}

// UnlockAllBuildingSets teaches the character every building set of the catalog that is not Experimental and not yet learned, by adding
// it to the learned sets. It adds only learned-set rows (the pieces' "new" markers are left as they are).
func (o *Ops) UnlockAllBuildingSets() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var added, skipped int
	if _, err := o.S.Mutate("unlock all building sets", func(m *save.Mut) error {
		// A set whose research entry the editor does not act on (the game keeps it locked, researchBuyable) is not taught either: the
		// research list is where the game says so, and teaching the set directly would walk around it.
		locked := map[string]bool{}
		lrows, err := m.Query(`select json_extract(i.value,'$.ItemKey') k from actors a, json_each(a.properties,'`+researchArr+`') i
			where a.id=? and json_extract(i.value,'$.ItemKey') like 'BLD\_%' escape '\' and not coalesce(`+researchBuyableSQL+`,0)`, p.Pawn)
		if err != nil {
			return err
		}
		for _, r := range lrows {
			if k, _ := r["k"].(string); k != "" {
				_, id, _ := unlockOf(k)
				locked[id] = true
			}
		}
		learned := map[string]bool{}
		rows, err := m.Query(`select learned_building_set s from building_progression_learned_building_sets where character_id=?`, p.Controller)
		if err != nil {
			return err
		}
		for _, r := range rows {
			learned[fmt.Sprint(r["s"])] = true
		}
		for _, e := range catalog.All() {
			if e.Category != "buildings" || e.Source != "BuildingSets" {
				continue
			}
			if _, exp := buildingGroup(e.ID, e.Name); exp || learnedAlias(learned, e.ID) {
				continue
			}
			if locked[catalog.BuildingSetKey(e.ID)] { // the research list names a set by the unlockable-sets spelling (#1367)
				skipped++
				continue
			}
			key := catalog.BuildingSetKey(e.ID) // the name the game's unlockable-sets table gives the set: the item id, except for Desert Mechanic Set 02 (#1367)
			if _, err := m.Exec(`insert or ignore into building_progression_learned_building_sets(character_id, learned_building_set) values (?,?)`, p.Controller, key); err != nil {
				return err
			}
			learned[key] = true
			added++
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "added": added, "skippedLocked": skipped}, nil
}

// UnlockAllResearch buys every research entry that unlocks something (recipes and buildings; group markers have nothing of their own),
// adding the recipe or building set each one unlocks, and repairs purchased entries whose recipe or set is missing.
func (o *Ops) UnlockAllResearch() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var bought, repaired, added, skipped int
	if _, err := o.S.Mutate("unlock all research", func(m *save.Mut) error {
		rows, err := m.Query(`select i.key idx, json_extract(i.value,'$.ItemKey') k, json_extract(i.value,'$.UnlockedState') st from actors a, json_each(a.properties,'`+researchArr+`') i where a.id=? order by i.key`, p.Pawn)
		if err != nil {
			return err
		}
		for _, r := range rows {
			key, _ := r["k"].(string)
			kind, id, piece := unlockOf(key)
			if key == "" || id == "" {
				continue // a group marker
			}
			if st, _ := r["st"].(string); !researchBuyable(st) {
				skipped++ // an entry the game keeps locked, or in a state this editor does not know (researchBuyable)
				continue
			}
			did := false
			switch kind {
			case "recipe":
				a, err := addRecipeTx(m, p.Pawn, id)
				if err != nil {
					return err
				}
				did = a
			case "building":
				r1, err := m.Exec(`insert or ignore into building_progression_learned_building_sets(character_id, learned_building_set) values (?,?)`, p.Controller, id)
				if err != nil {
					return err
				}
				r2, err := m.Exec(`insert or ignore into building_progression_new_buildable_pieces(character_id, new_buildable_piece) values (?,?)`, p.Controller, piece)
				if err != nil {
					return err
				}
				n1, _ := r1.RowsAffected()
				n2, _ := r2.RowsAffected()
				did = n1+n2 > 0
			}
			if did {
				added++
			}
			if r["st"] == "Purchased" {
				if did {
					repaired++
				}
				continue
			}
			idx, _ := toInt(r["idx"])
			base := fmt.Sprintf("%s[%d]", researchArr, idx)
			if _, err := m.Exec(`update actors set properties=jsonb_set(jsonb_set(properties, ?, 'Purchased'), ?, jsonb('false')) where id=?`, base+".UnlockedState", base+".bIsNewEntry", p.Pawn); err != nil {
				return err
			}
			bought++
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "bought": bought, "repaired": repaired, "unlocksAdded": added, "skippedLocked": skipped}, nil
}

// UnlockAllRecipes adds every crafting recipe the character's research tree offers and the character does not know yet.
func (o *Ops) UnlockAllRecipes() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var added int
	if _, err := o.S.Mutate("unlock all crafting recipes", func(m *save.Mut) error {
		rows, err := m.Query(`select json_extract(i.value,'$.ItemKey') k from actors a, json_each(a.properties,'`+researchArr+`') i
			where a.id=? and json_extract(i.value,'$.ItemKey') like 'RCP\_%' escape '\' and `+researchBuyableSQL, p.Pawn)
		if err != nil {
			return err
		}
		for _, r := range rows {
			key, _ := r["k"].(string)
			id := strings.TrimPrefix(key, "RCP_")
			if id == "" {
				continue
			}
			a, err := addRecipeTx(m, p.Pawn, id)
			if err != nil {
				return err
			}
			if a {
				added++
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "added": added}, nil
}
