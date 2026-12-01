package ops

import (
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// A character whose research list has entries of the polar chapter of game 1.6.0.0 (keys as the game's tech-tree nodes give them, see research_polar.go),
// a few older entries the word rules sort, and the recipe list a save has.
const polarResearchProps = `{"TechKnowledgePlayerComponent":{"m_TechKnowledgePoints":10,"m_TechKnowledge":{"m_TechKnowledgeData":[` +
	`{"ItemKey":"BLD_B1C4_WaterTower_Placeable","UnlockedState":"NotPurchased","bIsNewEntry":true},` + // 0 Water Discipline, Polar
	`{"ItemKey":"BLD_C4PolarFabricator_Placeable","UnlockedState":"Purchased","bIsNewEntry":false},` + // 1 Construction, Polar
	`{"ItemKey":"BLD_C4IceRefinery_Placeable","UnlockedState":"NotPurchased","bIsNewEntry":true},` + // 2 Construction, Polar
	`{"ItemKey":"RCP_SandbikeHull_Insulated_6_Recipe","UnlockedState":"NotPurchased","bIsNewEntry":true},` + // 3 Vehicles
	`{"ItemKey":"RCP_TreadwheelGenerator_PolarCap_6_Recipe","UnlockedState":"NotPurchased","bIsNewEntry":true},` + // 4 Vehicles (the word rules say Construction)
	`{"ItemKey":"DA_GRP_ChromiumBuggy","UnlockedState":"NotPurchased","bIsNewEntry":true},` + // 5 Vehicles group
	`{"ItemKey":"DA_GRP_Insulated_Combat_Choam_Heavy06","UnlockedState":"NotPurchased","bIsNewEntry":true},` + // 6 Combat group
	`{"ItemKey":"RCP_Insulated_Combat_Choam_Heavy06_Top_Recipe","UnlockedState":"NotPurchased","bIsNewEntry":true},` + // 7 Combat
	`{"ItemKey":"RCP_B1C4_Unique_Consumable_Recipe","UnlockedState":"NotPurchased","bIsNewEntry":true},` + // 8 Exploration
	`{"ItemKey":"RCP_T4_Rifle_Recipe","UnlockedState":"NotPurchased","bIsNewEntry":true}]}},` + // 9 an older entry
	`"CraftingRecipesLibraryActorComponent":{"m_KnownItemRecipes":[` +
	`{"BaseRecipeId":{"Name":"HealthPackRecipe"},"m_QualityLevel":0,"m_bIsNew":false,"m_NumberOfRecipeUses":1,"m_bIsLimitedUseRecipe":true,"m_Source":"SchematicPickup"}]}}`

func polarOps(t *testing.T) *Ops {
	t.Helper()
	return &Ops{S: testsave.PlayerWithSQL(t, `update actors set properties=jsonb('`+polarResearchProps+`') where id=2;`)}
}

func polarRows(t *testing.T, o *Ops) map[string]ResearchRow {
	t.Helper()
	r, err := o.Research()
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]ResearchRow{}
	for _, x := range r.(map[string]any)["rows"].([]ResearchRow) {
		by[x.ItemKey] = x
	}
	return by
}

func TestResearchListsThePolarEntriesWithTheirCategoryGroupAndTab(t *testing.T) {
	by := polarRows(t, polarOps(t))
	if len(by) != 10 {
		t.Fatalf("every entry of the list is a row: %d", len(by))
	}
	for key, want := range map[string][4]string{ // category, product group, tab, type
		"BLD_B1C4_WaterTower_Placeable":                 {"Water Discipline", "Polar Products", "Polar", "Building"},
		"BLD_C4PolarFabricator_Placeable":               {"Construction", "Polar Products", "Polar", "Building"},
		"BLD_C4IceRefinery_Placeable":                   {"Construction", "Polar Products", "Polar", "Building"},
		"RCP_SandbikeHull_Insulated_6_Recipe":           {"Vehicles", "Polar Products", "", "Recipe"},
		"RCP_TreadwheelGenerator_PolarCap_6_Recipe":     {"Vehicles", "Polar Products", "", "Recipe"},
		"DA_GRP_ChromiumBuggy":                          {"Vehicles", "Polar Products", "", "Group"},
		"DA_GRP_Insulated_Combat_Choam_Heavy06":         {"Combat", "Plastanium Products", "", "Group"},
		"RCP_Insulated_Combat_Choam_Heavy06_Top_Recipe": {"Combat", "Plastanium Products", "", "Recipe"},
		"RCP_B1C4_Unique_Consumable_Recipe":             {"Exploration", "Plastanium Products", "", "Recipe"},
		"RCP_T4_Rifle_Recipe":                           {"Combat", "Aluminum Products", "", "Recipe"}, // the word rules still decide an entry the table does not list
	} {
		r, ok := by[key]
		if !ok {
			t.Errorf("%s is not listed", key)
			continue
		}
		if got := [4]string{r.Category, r.ProductGroup, r.Tab, r.Type}; got != want {
			t.Errorf("%s: category/group/tab/type %v, want %v", key, got, want)
		}
	}
	if w := by["BLD_B1C4_WaterTower_Placeable"]; w.Name != "B1 C4 Water Tower Placeable" || !w.Actionable || w.Purchased || w.Unlocked {
		t.Errorf("the water tower row: %+v", w)
	}
	if g := by["DA_GRP_ChromiumBuggy"]; g.Actionable {
		t.Errorf("a group marker is not actionable: %+v", g)
	}
	// a purchased polar building whose set was never written needs the repair, as any other
	if f := by["BLD_C4PolarFabricator_Placeable"]; !f.Purchased || f.Materialized || !f.NeedsRepair {
		t.Errorf("purchased and missing its set: %+v", f)
	}
}

func TestUnlockResearchOnAPolarRecipeWritesOnlyThatEntryAndAddsTheRecipe(t *testing.T) {
	o := polarOps(t)
	r, err := o.UnlockResearch(Args{"item_key": "RCP_SandbikeHull_Insulated_6_Recipe"})
	if err != nil {
		t.Fatal(err)
	}
	if m := r.(map[string]any); m["alreadyPurchased"] != false || m["unlockAdded"] != true || m["unlockId"] != "SandbikeHull_Insulated_6_Recipe" {
		t.Fatalf("%v", m)
	}
	row := mustOne(t, o, `select json_extract(properties,'`+researchArr+`[3].UnlockedState') st, json_extract(properties,'`+researchArr+`[3].bIsNewEntry') nw,
		json_extract(properties,'`+researchArr+`[4].UnlockedState') other, json_extract(properties,'`+researchArr+`[0].UnlockedState') tower,
		json_array_length(properties,'`+recipesArr+`') n, json_extract(properties,'`+recipesArr+`[1].BaseRecipeId.Name') id,
		json_extract(properties,'$.TechKnowledgePlayerComponent.m_TechKnowledgePoints') pts from actors where id=2`)
	if row["st"] != "Purchased" || row["nw"].(int64) != 0 || row["other"] != "NotPurchased" || row["tower"] != "NotPurchased" || row["n"].(int64) != 2 || row["id"] != "SandbikeHull_Insulated_6_Recipe" || row["pts"].(int64) != 10 {
		t.Fatalf("row: %v", row)
	}
	by := polarRows(t, o)
	if x := by["RCP_SandbikeHull_Insulated_6_Recipe"]; !x.Unlocked || x.Tab != "" || x.Category != "Vehicles" {
		t.Fatalf("after the unlock: %+v", x)
	}
	assertDBSound(t, o)
}

func TestUnlockResearchOnAPolarBuildingMarksItAndWritesWhatTheUnlockRuleSays(t *testing.T) {
	o := polarOps(t)
	const key = "BLD_B1C4_WaterTower_Placeable"
	kind, id, piece := unlockOf(key)
	if kind != "building" || id == "" || piece == "" {
		t.Fatalf("a BLD_ key unlocks a building: %q %q %q", kind, id, piece)
	}
	if _, err := o.UnlockResearch(Args{"item_key": key}); err != nil {
		t.Fatal(err)
	}
	if mustOne(t, o, `select json_extract(properties,'`+researchArr+`[0].UnlockedState') st from actors where id=2`)["st"] != "Purchased" {
		t.Fatal("the entry is marked purchased")
	}
	// What is written is what unlockOf says for every BLD_ key, as for the entries of the main tabs (the key of a *_Placeable node is not checked against a real save, see the pull request of #1342).
	if mustOne(t, o, `select count(*) c from building_progression_learned_building_sets where character_id=1 and learned_building_set=?`, id)["c"].(int64) != 1 ||
		mustOne(t, o, `select count(*) c from building_progression_new_buildable_pieces where character_id=1 and new_buildable_piece=?`, piece)["c"].(int64) != 1 {
		t.Fatal("the set and its piece are written once")
	}
	if mustOne(t, o, `select count(*) c from building_progression_learned_building_sets`)["c"].(int64) != 1 {
		t.Fatal("no other set is touched")
	}
	assertDBSound(t, o)
}

func TestUnlockResearchRefusesAPolarGroupMarker(t *testing.T) {
	o := polarOps(t)
	for _, key := range []string{"DA_GRP_ChromiumBuggy", "DA_GRP_Insulated_Combat_Choam_Heavy06"} {
		if _, err := o.UnlockResearch(Args{"item_key": key}); err == nil {
			t.Errorf("%s is a group marker and must be refused", key)
		}
	}
	if o.S.Dirty() {
		t.Fatal("a refusal must not change the save")
	}
}

// The table of research_polar.go is checked against itself: every key has the shape the save's keys have, every category is one the Research view has a button for, the tab is
// "Polar" or empty, and only the categories the operator's screenshot shows on the Polar tab carry it.
func TestGameResearchTableIsWellFormed(t *testing.T) {
	cats := map[string]bool{}
	for _, c := range []string{"Water Discipline", "Combat", "Construction", "Exploration", "Vehicles", "Augmentations", "Uniques", "Essentials"} {
		cats[c] = true
	}
	groups := map[string]bool{"Polar Products": true, "Plastanium Products": true, "Aluminum Products": true, "Duraluminum Products": true, "Steel Products": true, "Iron Products": true, "Copper Products": true, "Salvage Products": true}
	if len(gameResearch) < 50 {
		t.Fatalf("only %d entries", len(gameResearch))
	}
	polar := 0
	for key, n := range gameResearch {
		if !researchKeyRe.MatchString(key) || !(strings.HasPrefix(key, "RCP_") || strings.HasPrefix(key, "BLD_") || strings.HasPrefix(key, "DA_GRP_")) {
			t.Errorf("%q is not shaped like a research key", key)
		}
		if !cats[n.category] || !groups[n.group] {
			t.Errorf("%s: category %q group %q", key, n.category, n.group)
		}
		switch n.tab {
		case "":
		case "Polar":
			polar++
			if n.category != "Construction" && n.category != "Water Discipline" {
				t.Errorf("%s: a Polar entry of category %q", key, n.category)
			}
		default:
			t.Errorf("%s: tab %q", key, n.tab)
		}
		if researchCategory(key) != n.category || researchProductGroup(key, n.category) != n.group || researchTab(key) != n.tab {
			t.Errorf("%s: the functions do not return the table's row", key)
		}
		if k, id, _ := unlockOf(key); strings.HasPrefix(key, "RCP_") && (k != "recipe" || id != strings.TrimPrefix(key, "RCP_")) {
			t.Errorf("%s unlocks %s %s", key, k, id)
		}
	}
	if polar != 12 {
		t.Errorf("the Polar tab has %d entries in the table; 11 buildings of Construction/Chapter4 and the water tower are expected", polar)
	}
}

// Every polar and 1.6.0.0 entry of the table is listed whatever layout the test save has (TABR_TEST_LAYOUT picks the table layout of the save; CI runs the package under each).
func TestPolarResearchRowsOnEveryLayout(t *testing.T) {
	for _, l := range testsave.Layouts {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, `update actors set properties=jsonb('`+polarResearchProps+`') where id=2;`)}
		if by := polarRows(t, o); len(by) != 10 || by["BLD_B1C4_WaterTower_Placeable"].Tab != "Polar" {
			t.Errorf("layout %s: %d rows", l, len(by))
		}
	}
}
