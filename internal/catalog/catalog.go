// Package catalog maps game template ids to the names the game shows ("Hajra Literjon Mk6" for HighCapacityLiterjon_06).
// It is data only: it never imports the save, so it can be used by any layer.
//
// The names come from the item catalog of the Dune Awakening Docker console (runtime/data/admin-items.json, MIT
// licence, copyright RedBlink; refreshed 2026-12-01 from the fork's main 3a6c8fc9, blob 7fef31c8, which holds the upstream v1.4.71 file, #1344; the earlier copies are in PROVENANCE.md). Only the id, the name, the category, the source, the
// required DLC (name and Steam id) and the group of a resource are kept, not the stack sizes or volumes (those come from the game's own tables: stacks.json and volumes.json). The licence text is
// reproduced in internal/notices/THIRD-PARTY-NOTICES.md. Seven ids appear twice in the source (the same item listed under two categories); the rule is that the first entry wins,
// and in the console's file the placeable comes before the weapon.
//
// stacks.json holds the most of an item one inventory slot can hold, as the game's own item tables list it (the base item rows, StackAndDurability.MaxStackSize). Only
// the items that stack are listed; every other item the catalog knows holds one.
//
// volumes.json holds the volume of one unit of an item, as the game's own item tables list it (the base item rows, StaticData.ItemSize; no row has an
// ItemSizeOverride). 0 means the game lists the item with no volume. An item that is not listed is unknown, not zero: the 17 ids that two tables list with different
// sizes are left out rather than guessed.
//
// Where each file in this folder comes from, and what is not recorded about it, is in PROVENANCE.md (the notice is in internal/notices).
package catalog

import (
	_ "embed"
	"encoding/json"
	"sort"
)

//go:embed items.json
var raw []byte

//go:embed stacks.json
var rawStacks []byte

//go:embed volumes.json
var rawVolumes []byte

// customization_unlocks.json maps each cosmetic item (a token the character uses to unlock cosmetics) to the customization ids it unlocks, as the game's own
// item table lists them (DT_ItemTableCustomizations, CustomizationItemStats.UnlockableCustomizations). It holds ids only. A character's unlocked ids are
// kept in its CustomizationLibraryActorComponent, which is how a cosmetic can be unlocked without putting its item in an inventory.
//
//go:embed customization_unlocks.json
var rawUnlocks []byte

// cold.json holds the cold stats of gear, as the game's own tables list them (by item template id): the Cold Protection one worn piece adds (DT_ClothingColdnessItemTable,
// ClothingColdnessStats.ColdProtectionValue) and the share of frostbite damage it takes off (DT_ArmorItemTable, ArmorStats.ColdDamageMitigationArmor; the game shows it as
// "Cryo Mitigation", in percent). tools/coldstatsgen makes it. It holds ids and numbers only.
//
//go:embed cold.json
var rawCold []byte

// emote_no_ability.json lists the emote items whose ability the client no longer has (the emote table row still names it, but its package is gone from the pak), so giving
// the item works and using it does nothing. tools/emoteabilitygen makes it. It holds item template ids only.
//
//go:embed emote_no_ability.json
var rawEmoteNoAbility []byte

// Entry is one item: its template id, in-game name and category, where the console files it (Source, for example "BuildingSets" or
// "Customizations"), the DLC it needs, if any (its name, and the Steam id of the DLC for the eight Filmic Archive items), and Group:
// "component", "refined_resource" or "raw_resource" for the 129 resources the console groups, empty for every other item.
type Entry struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Category         string `json:"category"`
	Source           string `json:"source,omitempty"`
	RequiredDLC      string `json:"requiredDlc,omitempty"`
	RequiredSteamDLC string `json:"requiredSteamDlc,omitempty"`
	Group            string `json:"group,omitempty"`
	// AbilityRemoved is set for an emote whose ability is gone from the client (emote_no_ability.json): the item can be given, using it does nothing. It is not in items.json.
	AbilityRemoved bool `json:"abilityRemoved,omitempty"`
	// Hidden is set for an item the editor keeps out of every picker (hiddenIDs): it stays in the catalog, so its name, its stack size and the checks of the write paths are
	// unchanged, but the page does not list it as a choice. It is not in items.json.
	Hidden bool `json:"hidden,omitempty"`
}

// hiddenIDs are the catalog items no picker offers (#1392). HalloweenCoin is the item the game names Blood Marks: Blood Marks was removed from the editor by the operator's
// decision (the Give Blood Marks row and request are gone), and the console hides it from its catalog on Blood and Ice builds; this item is the one left. Like AbilityRemoved
// the mark is made here from ids only and travels as a flag of the entry. An item already in a save keeps its name in the lists, and the ids the write paths accept are unchanged.
var hiddenIDs = map[string]bool{"HalloweenCoin": true}

var (
	entries   []Entry
	byID      map[string]Entry
	unlocks   map[string][]string
	stacks    map[string]int64
	volumes   map[string]float64
	noAbility map[string]bool
	cold      struct {
		Protection map[string]float64 `json:"protection"`
		Mitigation map[string]float64 `json:"mitigation"`
	}
)

func init() {
	if err := json.Unmarshal(raw, &entries); err != nil {
		panic("catalog: items.json is not valid: " + err.Error())
	}
	if err := json.Unmarshal(rawUnlocks, &unlocks); err != nil {
		panic("catalog: customization_unlocks.json is not valid: " + err.Error())
	}
	var st struct {
		Max map[string]int64 `json:"max"`
	}
	if err := json.Unmarshal(rawStacks, &st); err != nil {
		panic("catalog: stacks.json is not valid: " + err.Error())
	}
	stacks = st.Max
	var vo struct {
		Size map[string]float64 `json:"size"`
	}
	if err := json.Unmarshal(rawVolumes, &vo); err != nil {
		panic("catalog: volumes.json is not valid: " + err.Error())
	}
	volumes = vo.Size
	if err := json.Unmarshal(rawCold, &cold); err != nil {
		panic("catalog: cold.json is not valid: " + err.Error())
	}
	var ne struct {
		IDs []string `json:"ids"`
	}
	if err := json.Unmarshal(rawEmoteNoAbility, &ne); err != nil {
		panic("catalog: emote_no_ability.json is not valid: " + err.Error())
	}
	noAbility = make(map[string]bool, len(ne.IDs))
	for _, id := range ne.IDs {
		noAbility[id] = true
	}
	byID = make(map[string]Entry, len(entries))
	for i := range entries {
		entries[i].AbilityRemoved = noAbility[entries[i].ID]
		entries[i].Hidden = hiddenIDs[entries[i].ID]
	}
	for _, e := range entries {
		if _, dup := byID[e.ID]; !dup { // the first entry for an id wins
			byID[e.ID] = e
		}
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
}

// MaxStack returns the most of an item one slot holds, and whether it is known: an item the game's tables list with a stack size has it, any other item in the catalog
// holds one (gear, schematics, vehicles), and so does any other item the game's tables list with a volume (the ids that left the catalog keep the answer they had, #1434);
// an id that neither the catalog nor the tables know has no answer.
func MaxStack(id string) (int64, bool) {
	if n, ok := stacks[id]; ok {
		return n, true
	}
	if _, ok := byID[id]; ok {
		return 1, true
	}
	if _, ok := volumes[id]; ok {
		return 1, true
	}
	return 0, false
}

// Volume returns the volume of one unit of an item, and whether it is known: only an item the game's tables list has an answer (0 is an answer: the item takes no volume).
func Volume(id string) (float64, bool) {
	v, ok := volumes[id]
	return v, ok
}

// ColdStats is what the game's tables say a piece of gear does against the cold: Protection is the Cold Protection it adds (a plain number, 1 for ordinary clothing) and
// Mitigation the share of frostbite damage it takes off (0.25 is 25 percent; 0 when the table lists none).
type ColdStats struct {
	Protection float64 `json:"protection"`
	Mitigation float64 `json:"mitigation"`
}

// Cold returns the cold stats of an item and whether the game's tables list the item at all (a piece that is listed with 0 mitigation has an answer).
func Cold(id string) (ColdStats, bool) {
	p, inP := cold.Protection[id]
	m, inM := cold.Mitigation[id]
	return ColdStats{Protection: p, Mitigation: m}, inP || inM
}

// AbilityRemoved says whether the item is an emote whose ability the game's client no longer has (game 1.6.0.0): it can be given, but using it does nothing.
func AbilityRemoved(id string) bool { return noAbility[id] }

// Hidden says whether the item is one the pickers do not offer (#1392): it is in the catalog, by name and for the write paths, and is not listed as a choice.
func Hidden(id string) bool { return hiddenIDs[id] }

// Unlocks returns the customization ids a cosmetic item unlocks when it is used, or nil when the game's table has no entry for it. The slice must not be changed.
func Unlocks(id string) []string { return unlocks[id] }

// All returns every known item, sorted by name. The slice must not be changed.
func All() []Entry { return entries }

// Name returns the in-game name of a template id, and whether the id is known.
func Name(id string) (string, bool) {
	e, ok := byID[id]
	return e.Name, ok
}

// buildingSetKeys maps the id of a building set's item row to the name the game's table of unlockable building sets (DT_BuildableUnlockableSetsData) gives the same set. Only
// Desert Mechanic Set 02 is such a pair of near spellings: the item row is `MTX_Neut_DesertMechanicSet_02_Patent` (DT_BaseItems_BuildingSets); the unlockable-sets table, where the
// game keeps what a set builds and whether it must be learned, lists the set as `MTX_Neut_DesertMechanicSet02_Patent`, with no underscore before 02 (#1367). The catalog carries
// the item's id, because Give item writes an item; the learned-set checks and writes use this key. Seven other catalog building sets have item ids that are no row of the
// unlockable-sets table at all (`MTX_Neut_Raider_Makeshift_Lampost_Placeable_Patent`, `Console_Placeable_Playstation_Patent`, `Console_Placeable_Xbox_Patent`,
// `MTX_Observer_Building_Set_Extension_Patent`, `MTX_Roof_Spire_Pack_1_Patent`, `MTX_Roof_Spire_Pack_2_Patent`, `MTX_WaterCrisis_Pauls_Throne_Patent`); no spelling of them is known to
// the table, so Unlock all building sets keeps writing their item id as it did before (no change).
var buildingSetKeys = map[string]string{
	"MTX_Neut_DesertMechanicSet_02_Patent": "MTX_Neut_DesertMechanicSet02_Patent",
}

// BuildingSetKey returns the name the game's table of unlockable building sets uses for the set of a building-set item when it is a near spelling of the item's id (Desert Mechanic
// Set 02, the only one, #1367), and the id itself for every other item.
func BuildingSetKey(id string) string {
	if k, ok := buildingSetKeys[id]; ok {
		return k
	}
	return id
}

// Group returns the console's group of a resource ("component", "refined_resource" or "raw_resource"), or "" when the item has none or the id is not in the catalog.
func Group(id string) string { return byID[id].Group }

// Category returns the category of a template id ("clothing", "weapons", ...), or "" when the id is not in the catalog.
func Category(id string) string { return byID[id].Category }
