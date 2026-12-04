package ops

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
)

// Research and crafting recipes, as the console's Research and Crafting tabs have them (internal/ops/research.go follows
// console/api/src/duneDb.js and console/api/src/duneDb/presentation.js, MIT, RedBlink).
//
// In a save the research tree is the character actor's TechKnowledgePlayerComponent.m_TechKnowledge.m_TechKnowledgeData, a list of
// {ItemKey, UnlockedState (Purchased / NotPurchased / ManuallyLocked), bIsNewEntry}. A "RCP_x" key unlocks the crafting recipe "x", which lives in
// CraftingRecipesLibraryActorComponent.m_KnownItemRecipes; a "BLD_x" key unlocks the building set "x" (or "x_Patent"), which lives in
// the building_progression_* tables. A "DA_GRP_" key is a group marker with nothing of its own to unlock.
const (
	researchArr = "$.TechKnowledgePlayerComponent.m_TechKnowledge.m_TechKnowledgeData"
	recipesArr  = "$.CraftingRecipesLibraryActorComponent.m_KnownItemRecipes"
)

var (
	researchKeyRe = regexp.MustCompile(`^[A-Za-z0-9_().+\-]{1,200}$`)
	recipeIDRe    = regexp.MustCompile(`^[A-Za-z0-9_().\-]{1,200}$`)
	camelA        = regexp.MustCompile(`([a-z])([A-Z0-9])`)
	camelB        = regexp.MustCompile(`([0-9])([A-Z])`)
	wsRe          = regexp.MustCompile(`\s+`)
	rcpPrefix     = regexp.MustCompile(`^(RCP_|DA_GRP_|BLD_)`)
	patentSuffix  = regexp.MustCompile(`(?i)_?Patent$`)
	recipeSuffix  = regexp.MustCompile(`(?i)_?Recipe$`)
)

// researchLocked is the UnlockedState of an entry the game keeps locked ("ManuallyLocked", which matches the pak node's m_bIsManuallyBlocked flag).
// The editor buys only what is exactly NotPurchased (and repairs what is Purchased): researchBuyable is that allow-list. Any other state
// (ManuallyLocked, a state this editor has never seen, no state at all) is listed as locked, and Unlock research, Unlock all research,
// Unlock all recipes, Unlock all building sets and the single recipe unlock leave it alone.
const (
	researchLocked      = "ManuallyLocked"
	researchNotBought   = "NotPurchased"
	researchBoughtState = "Purchased"
)

// researchBuyable says whether the editor may act on a research entry in this UnlockedState.
func researchBuyable(st string) bool { return st == researchNotBought || st == researchBoughtState }

// researchBuyableSQL is researchBuyable for a query on a research entry value (a null state is not buyable).
const researchBuyableSQL = `json_extract(i.value,'$.UnlockedState') in ('NotPurchased','Purchased')`

// researchLockedWhy is the plain sentence for an entry the editor does not unlock.
func researchLockedWhy(key, st string) error {
	if st == researchLocked {
		return fmt.Errorf("%s is locked by the game (UnlockedState %s); the editor does not unlock it. Nothing was changed", key, researchLocked)
	}
	if st == "" {
		return fmt.Errorf("%s has no unlock state in this save, so the editor does not unlock it. Nothing was changed", key)
	}
	return fmt.Errorf("%s is in a state this editor does not know (UnlockedState %s), so it does not unlock it. Nothing was changed", key, st)
}

// researchAliases are names the key words do not give. The three group cards of the Water Discipline tab whose key is not the game's name carry the name the game's own group node gives them (m_GroupName of
// DA_GRP_ExplorationSuit_Choam_06, DA_GRP_Insulated_Combat_Choam_Heavy06 and _Light06 in the pak of Steam build 26983797, read with an offline extraction tool; #1359). The other two groups of the tab (Chromium Buggy, Chromium Sandbike) already read as their game names.
var researchAliases = map[string]string{
	"RCP_AssaultRifleRecipe":                "Karpov 38",
	"DA_GRP_ExplorationSuit_Choam_06":       "Insulated Stillsuit",
	"DA_GRP_Insulated_Combat_Choam_Heavy06": "Water Shipper Heavy Armor",
	"DA_GRP_Insulated_Combat_Choam_Light06": "Water Shipper Scout Armor",
}
var recipeAliases = map[string]string{"AssaultRifleRecipe": "Karpov 38"}

func tidyWords(s string) string {
	s = strings.ReplaceAll(s, "_", " ")
	s = camelA.ReplaceAllString(s, "$1 $2")
	s = camelB.ReplaceAllString(s, "$1 $2")
	return strings.TrimSpace(wsRe.ReplaceAllString(s, " "))
}

func researchName(key string) string {
	if a, ok := researchAliases[key]; ok {
		return a
	}
	s := rcpPrefix.ReplaceAllString(key, "")
	s = patentSuffix.ReplaceAllString(s, "")
	s = recipeSuffix.ReplaceAllString(s, "")
	if t := tidyWords(s); t != "" {
		return t
	}
	return key
}

// unnamedRecipe is what the Crafting page shows for a recipe of the game's table whose item has no name to show (the item is retired, or the game's text for it is a placeholder); the
// recipe id is in the id column. The game stores no name for a recipe: the name is the name of the item it makes (#1481).
const unnamedRecipe = "Unnamed recipe"

// recipeName is the name of a crafting recipe: the name of the item it makes, from the recipe table (internal/catalog/recipes.json) and the item catalog, never a name built
// from the recipe id (a tier token or a "B1 C4" code is not a name). A recipe the table has whose item has no name shows unnamedRecipe. An id the table does not have (a recipe added
// by a game update after the file was made) is not guessed at either way: it shows its id in words, as before.
func recipeName(id string) string {
	if a, ok := recipeAliases[id]; ok {
		return a
	}
	if n, ok := catalog.RecipeName(id); ok {
		return n
	}
	if _, ok := catalog.RecipeByID(id); ok {
		return unnamedRecipe
	}
	if t := tidyWords(recipeSuffix.ReplaceAllString(id, "")); t != "" {
		return t
	}
	return id
}

func researchType(key string) string {
	switch {
	case strings.HasPrefix(key, "RCP_"):
		return "Recipe"
	case strings.HasPrefix(key, "BLD_"):
		return "Building"
	case strings.HasPrefix(key, "DA_GRP_"):
		return "Group"
	}
	return "Research"
}

func anyOf(s string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

func researchCategory(key string) string {
	if n, ok := gameResearch[key]; ok {
		return n.category
	}
	v := strings.ToLower(key)
	switch {
	case anyOf(v, "unique", "recyclerdummy"):
		return "Uniques"
	case anyOf(v, "vehicle", "sandbike", "buggy", "orni", "ornithopter", "thopter", "repairtool", "welding", "fuel"):
		return "Vehicles"
	case anyOf(v, "stillsuit", "literjon", "blood", "dew", "water", "windtrap", "cistern", "exsanguination", "stilltent"):
		return "Water Discipline"
	case anyOf(v, "armor", "ammo", "rifle", "pistol", "shotgun", "smg", "lmg", "weapon", "lasgun", "compactor", "kindjal", "crysknife", "knife", "sword", "shield", "napalm", "dirk", "rapier", "rocket"):
		return "Combat"
	case anyOf(v, "bld_", "building", "shelter", "totem", "generator", "lighting", "silo", "fabricator", "refinery", "container", "staking", "pentashield", "turbine", "spice"):
		return "Construction"
	case anyOf(v, "scanner", "binocular", "powerpack", "radiation", "cutteray", "mining", "thumper", "suspensor", "probe", "spice", "stabilization"):
		return "Exploration"
	case anyOf(v, "augment"):
		return "Augmentations"
	}
	return "Essentials"
}

func researchProductGroup(key, category string) string {
	if n, ok := gameResearch[key]; ok {
		return n.category
	}
	v := strings.ToLower(key)
	switch {
	case anyOf(v, "t6", "plastanium", "regis"):
		return "Plastanium Products"
	case anyOf(v, "t5", "duraluminum", "duraluminium"):
		return "Duraluminum Products"
	case anyOf(v, "t4", "aluminum", "aluminium"):
		return "Aluminum Products"
	case anyOf(v, "t3", "steel"):
		return "Steel Products"
	case anyOf(v, "t2", "iron"):
		return "Iron Products"
	case anyOf(v, "copper"):
		return "Copper Products"
	case anyOf(v, "augment"):
		return "Generic Augmentations"
	case category == "Uniques", category == "Vehicles":
		return "Copper Products"
	}
	return "Salvage Products"
}

// researchTab is the Research screen's tab an entry sits on when it is not one of the main ones: "Water Discipline" for the entries of the Water Discipline tab (game 1.6.0.0), else "".
func researchTab(key string) string { return gameResearch[key].tab }

// recipeCategory is the Crafting category of a recipe: the game's own (the category of the item it makes in the game's crafting menu, #1482), and for a recipe the game puts in no
// category (augments, materials, refinery products) or the table does not have, the keyword rule on the id as before.
func recipeCategory(id string) string {
	if c, ok := catalog.RecipeCategory(id); ok {
		return c
	}
	return recipeCategoryByWords(id)
}

func recipeCategoryByWords(id string) string {
	v := strings.ToLower(id)
	switch {
	case anyOf(v, "buggy", "sandbike", "vehicle", "treadwheel", "ornithopter", "sandcrawler"):
		return "Vehicles"
	case anyOf(v, "stillsuit", "literjon", "bloodsack", "blood_sack", "bodyfluid", "dew", "water", "stilltent"):
		return "Water Discipline"
	case anyOf(v, "ammo", "rifle", "pistol", "shotgun", "smg", "weapon", "lasgun", "flamethrower", "staticcompactor", "kindjal", "crysknife", "knife", "sword", "shield", "napalm", "disruptor"):
		return "Combat"
	case anyOf(v, "building", "basebackup", "portablelight", "decajon", "totem", "refinery", "container", "fabricator", "placeable", "structure", "generator", "turbine", "pentashield", "silo", "lighting"):
		return "Construction"
	case anyOf(v, "scanner", "powerpack", "radiation", "cutteray", "miningtool", "mining_tool", "thumper", "suspensor", "fuel", "harvester"):
		return "Exploration"
	}
	return "Essentials"
}

// unlockOf says what a research key unlocks: a crafting recipe, a building set (and its placeable), or nothing (a group marker).
func unlockOf(key string) (kind, id, piece string) {
	switch {
	case strings.HasPrefix(key, "BLD_"):
		b := strings.TrimPrefix(key, "BLD_")
		id = b
		if !strings.HasSuffix(key, "_Patent") && catalog.Category(b) != "buildings" {
			id = b + "_Patent"
		}
		return "building", id, strings.TrimSuffix(id, "_Patent") + "_Placeable"
	case strings.HasPrefix(key, "RCP_"):
		return "recipe", strings.TrimPrefix(key, "RCP_"), ""
	}
	return "group", "", ""
}

// ResearchRow is one research entry of the character.
type ResearchRow struct {
	ItemKey      string `json:"itemKey"`
	Name         string `json:"name"`
	Category     string `json:"category"`
	ProductGroup string `json:"productGroup"`
	Tab          string `json:"tab,omitempty"`     // "Water Discipline" for the entries of the Water Discipline tab (game 1.6.0.0); empty on the main tabs
	StackOf      string `json:"stackOf,omitempty"` // for an entry that is a member of a group card of the Water Discipline tab: the key of that group (the page draws the group, not the member; #1352)
	Type         string `json:"type"`
	State        string `json:"state"`
	IsNew        bool   `json:"isNew"`
	UnlockKind   string `json:"unlockKind"`
	UnlockID     string `json:"unlockId"`
	Purchased    bool   `json:"purchased"`
	Materialized bool   `json:"materialized"` // the recipe or building set the entry unlocks is really there
	Unlocked     bool   `json:"unlocked"`     // purchased and materialized
	NeedsRepair  bool   `json:"needsRepair"`  // purchased but its recipe / building set is missing
	Locked       bool   `json:"locked"`       // the editor does not act on the entry: its UnlockedState is not NotPurchased or Purchased (ManuallyLocked, or a state it does not know); it has no Unlock
	Actionable   bool   `json:"actionable"`
}

func (o *Ops) knownRecipes(pawn int64) (map[string]bool, error) {
	rows, err := o.S.Query(`select json_extract(i.value,'$.BaseRecipeId.Name') n from actors a, json_each(a.properties,'`+recipesArr+`') i where a.id=?`, pawn)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, r := range rows {
		if n, ok := r["n"].(string); ok && n != "" {
			out[n] = true
		}
	}
	return out, nil
}

// Research is the character's research tree as the console's Research tab lists it.
func (o *Ops) Research() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	rows, err := o.S.Query(`select json_extract(i.value,'$.ItemKey') k, json_extract(i.value,'$.UnlockedState') st, json_extract(i.value,'$.bIsNewEntry') nw
		from actors a, json_each(a.properties,'`+researchArr+`') i where a.id=?`, p.Pawn)
	if err != nil {
		return nil, err
	}
	known, err := o.knownRecipes(p.Pawn)
	if err != nil {
		return nil, err
	}
	sets := map[string]bool{}
	lr, _ := o.S.Query(`select learned_building_set s from building_progression_learned_building_sets where character_id=?`, p.Controller)
	for _, r := range lr {
		sets[fmt.Sprint(r["s"])] = true
	}
	out := make([]ResearchRow, 0, len(rows))
	for _, r := range rows {
		key, _ := r["k"].(string)
		if key == "" {
			continue
		}
		st, _ := r["st"].(string)
		raw := st
		if st == "" {
			st = "Unknown"
		}
		kind, id, _ := unlockOf(key)
		mat := true
		switch kind {
		case "recipe":
			mat = known[id]
		case "building":
			mat = sets[id]
		}
		cat := researchCategory(key)
		purchased := st == "Purchased"
		out = append(out, ResearchRow{ItemKey: key, Name: researchName(key), Category: cat, ProductGroup: researchProductGroup(key, cat), Tab: researchTab(key), StackOf: researchStackOf[key], Type: researchType(key),
			State: st, IsNew: truthy(r["nw"]), UnlockKind: kind, UnlockID: id, Purchased: purchased, Materialized: mat, Unlocked: purchased && mat,
			NeedsRepair: id != "" && purchased && !mat, Locked: id != "" && !researchBuyable(raw), Actionable: id != "" && researchBuyable(raw)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ItemKey < out[j].ItemKey })
	rs, err := researchReset(o.S, p.Pawn, p.Controller)
	if errors.Is(err, errNoResearchList) {
		rs, err = &researchResetSet{}, nil // a save without the list shows an empty tree and nothing to reset
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"rows": out, "tabEntries": researchTabEntries(), "resetCount": int64(len(rs.entries)), "resetRecipes": int64(len(rs.recipes)), "resetSets": int64(len(rs.sets))}, nil
}

// newRecipeJSON is a known-recipe entry in the order and shape the game writes them.
func newRecipeJSON(id string) string {
	return fmt.Sprintf(`{"BaseRecipeId":{"Name":%q},"m_QualityLevel":0,"m_bIsNew":true,"m_NumberOfRecipeUses":0,"m_bIsLimitedUseRecipe":false,"m_Source":"SchematicPickup"}`, id)
}

// addRecipeTx adds a recipe to the character's known recipes when it is not there. It reports whether it added one.
func addRecipeTx(m *save.Mut, pawn int64, id string) (bool, error) {
	rows, err := m.Query(`select json_type(properties,'`+recipesArr+`') t,
			(select count(*) from json_each(properties,'`+recipesArr+`') i where json_extract(i.value,'$.BaseRecipeId.Name')=?) c
		from actors where id=?`, id, pawn)
	if err != nil {
		return false, err
	}
	if len(rows) == 0 || rows[0]["t"] != "array" {
		return false, errors.New("this save has no known-recipes list for the character")
	}
	if c, _ := toInt(rows[0]["c"]); c > 0 {
		return false, nil
	}
	_, err = m.Exec(`update actors set properties=jsonb_insert(properties, ?, jsonb(?)) where id=?`, recipesArr+"[#]", newRecipeJSON(id), pawn)
	return err == nil, err
}

// UnlockResearch marks a research entry purchased and adds what it unlocks (its recipe or building set), as the console does.
// Group markers are refused (they unlock nothing of their own), and so are keys the character's research list does not have.
func (o *Ops) UnlockResearch(a Args) (any, error) {
	key := a.Str("item_key")
	if !researchKeyRe.MatchString(key) {
		return nil, apierr.New(apierr.ErrBadArgument, "invalid research key")
	}
	kind, id, piece := unlockOf(key)
	if id == "" {
		return nil, fmt.Errorf("%s is a group marker; unlock its individual Recipe or Building entries instead", key)
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var already, added bool
	_, err = o.S.Mutate("unlock research "+key, func(m *save.Mut) error {
		rows, err := m.Query(`select i.key idx, json_extract(i.value,'$.UnlockedState') st from actors a, json_each(a.properties,'`+researchArr+`') i
			where a.id=? and json_extract(i.value,'$.ItemKey')=?`, p.Pawn, key)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return fmt.Errorf("research key %s is not in this character's research list", key)
		}
		// every entry of the key must be one the editor acts on: a key held twice (not seen in a save) is not unlocked because the first entry looks fine
		for _, r := range rows {
			if s, _ := r["st"].(string); !researchBuyable(s) {
				return researchLockedWhy(key, s)
			}
		}
		st, _ := rows[0]["st"].(string)
		idx, _ := toInt(rows[0]["idx"])
		already = st == researchBoughtState
		switch kind {
		case "recipe":
			added, err = addRecipeTx(m, p.Pawn, id)
			if err != nil {
				return err
			}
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
			added = n1+n2 > 0
		}
		if already {
			return nil
		}
		base := fmt.Sprintf("%s[%d]", researchArr, idx)
		_, err = m.Exec(`update actors set properties=jsonb_set(jsonb_set(properties, ?, 'Purchased'), ?, jsonb('false')) where id=?`, base+".UnlockedState", base+".bIsNewEntry", p.Pawn)
		return err
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "alreadyPurchased": already, "unlockKind": kind, "unlockId": id, "unlockAdded": added, "repaired": already && added}, nil
}

// CraftingRow is one crafting recipe, known or available.
type CraftingRow struct {
	RecipeID   string `json:"recipeId"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Source     string `json:"source"` // how the character has it ("Known", "Schematic", ...) or "Research" when it can still be unlocked
	Known      bool   `json:"known"`
	Limited    bool   `json:"limited"` // a limited-use recipe
	Uses       int64  `json:"uses"`
	ResearchOf string `json:"researchKey,omitempty"`
	// Listed says whether the page shows the recipe by default: the recipe is a node of the research tree (the game's tree in recipes.json, or this save's research list). That is the
	// research tree's recipes, not the console's Crafting list (the console builds its list from its item catalog's schematic and building patent items; see internal/catalog/PROVENANCE.md).
	// The known recipes the tree does not list (Landsraad contracts, refinery and fabricator production recipes, retired recipes, a few schematic recipes) are still returned, with Listed
	// false, and the page shows them behind "Show all recipes" (#1480). An old page that does not read the field shows every row.
	Listed bool `json:"listed"`
	// Outcome is the item id the recipe makes (the first one), from the game's recipe table; empty for a recipe the file does not have or one with no outcome.
	Outcome string `json:"outcome,omitempty"`
}

// craftingExtras is what recipes.json adds to a row: its outcome and, with the save's own research list, whether it is a node of the tree.
func craftingExtras(id string, inSaveTree map[string]bool) (listed bool, outcome string) {
	r, ok := catalog.RecipeByID(id)
	if len(r.Outcome) > 0 {
		outcome = r.Outcome[0]
	}
	return (ok && r.Tree) || inSaveTree[strings.ToLower(id)], outcome
}

// Crafting lists the recipes the character knows and the ones its research tree can still give. The recipe universe is the research
// tree's RCP_ keys plus what the character already knows: in a real save every known recipe is one of those, which the console's
// guess from the item catalog's schematic names is not (it found 15 of 180).
func (o *Ops) Crafting() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	rows, err := o.S.Query(`select json_extract(i.value,'$.BaseRecipeId.Name') n, json_extract(i.value,'$.m_Source') src,
			json_extract(i.value,'$.m_bIsLimitedUseRecipe') lim, json_extract(i.value,'$.m_NumberOfRecipeUses') uses
		from actors a, json_each(a.properties,'`+recipesArr+`') i where a.id=?`, p.Pawn)
	if err != nil {
		return nil, err
	}
	// every research entry of the save, in any state, names a recipe of the game's research tree (a state the editor does not act on still means the recipe is in the tree)
	tree := map[string]bool{}
	rs, _ := o.S.Query(`select json_extract(i.value,'$.ItemKey') k, json_extract(i.value,'$.UnlockedState') st from actors a, json_each(a.properties,'`+researchArr+`') i
		where a.id=? and json_extract(i.value,'$.ItemKey') like 'RCP\_%' escape '\'`, p.Pawn)
	for _, r := range rs {
		if key, _ := r["k"].(string); strings.HasPrefix(key, "RCP_") && len(key) > 4 {
			tree[strings.ToLower(strings.TrimPrefix(key, "RCP_"))] = true
		}
	}
	out := []CraftingRow{}
	seen := map[string]bool{}
	for _, r := range rows {
		id, _ := r["n"].(string)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		src, _ := r["src"].(string)
		if src == "" {
			src = "Known"
		}
		uses, _ := toInt(r["uses"])
		listed, outcome := craftingExtras(id, tree)
		out = append(out, CraftingRow{RecipeID: id, Name: recipeName(id), Category: recipeCategory(id), Source: src, Known: true, Limited: truthy(r["lim"]), Uses: uses, Listed: listed, Outcome: outcome})
	}
	// An entry the editor does not act on (researchBuyable) is not offered: the recipe it would give stays out of the list until the game opens it.
	for _, r := range rs {
		if st, _ := r["st"].(string); !researchBuyable(st) {
			continue
		}
		key, _ := r["k"].(string)
		id := strings.TrimPrefix(key, "RCP_")
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		_, outcome := craftingExtras(id, tree)
		out = append(out, CraftingRow{RecipeID: id, Name: recipeName(id), Category: recipeCategory(id), Source: "Research", ResearchOf: key, Listed: true, Outcome: outcome})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].RecipeID < out[j].RecipeID
	})
	return map[string]any{"rows": out}, nil
}

// UnlockRecipe adds a crafting recipe to the character's known recipes (args recipe_id). The id must be one the character already
// knows or one its research tree offers (RCP_<id>).
func (o *Ops) UnlockRecipe(a Args) (any, error) {
	id := a.Str("recipe_id")
	if !recipeIDRe.MatchString(id) {
		return nil, apierr.New(apierr.ErrBadArgument, "invalid recipe id")
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var added bool
	if _, err := o.S.Mutate("unlock recipe "+id, func(m *save.Mut) error {
		// c is how many entries the key has, bad how many of them are not researchBuyable (a null state counts), st the first of their states in sort order ("" for no state; null when none is bad)
		rows, err := m.Query(`select count(*) c, coalesce(sum(case when `+researchBuyableSQL+` then 0 else 1 end),0) bad,
				min(case when `+researchBuyableSQL+` then null else coalesce(json_extract(i.value,'$.UnlockedState'),'') end) st
			from actors a, json_each(a.properties,'`+researchArr+`') i where a.id=? and json_extract(i.value,'$.ItemKey')=?`, p.Pawn, "RCP_"+id)
		if err != nil {
			return err
		}
		c, _ := toInt(rows[0]["c"])
		bad, _ := toInt(rows[0]["bad"])
		st, _ := rows[0]["st"].(string)
		if c > 0 && bad > 0 {
			// the research entry is one the editor does not act on: a recipe the character already knows stays a no-op, a new one is not added
			k, err := m.Query(`select count(*) c from actors a, json_each(a.properties,'`+recipesArr+`') i where a.id=? and json_extract(i.value,'$.BaseRecipeId.Name')=?`, p.Pawn, id)
			if err != nil {
				return err
			}
			if kc, _ := toInt(k[0]["c"]); kc == 0 {
				return researchLockedWhy("RCP_"+id, st)
			}
		}
		if c == 0 {
			k, err := m.Query(`select count(*) c from actors a, json_each(a.properties,'`+recipesArr+`') i where a.id=? and json_extract(i.value,'$.BaseRecipeId.Name')=?`, p.Pawn, id)
			if err != nil {
				return err
			}
			if c, _ := toInt(k[0]["c"]); c == 0 {
				return fmt.Errorf("recipe %s is not in this character's research or known recipes", id)
			}
		}
		added, err = addRecipeTx(m, p.Pawn, id)
		return err
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "alreadyKnown": !added}, nil
}
