package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// pe is one entry of the character's research list, as the game writes it. An empty state leaves the field out, as a list the game did not fill would.
func pe(id, state string, isNew bool) string {
	if state == "" {
		return fmt.Sprintf(`{"ItemKey":%q,"bIsNewEntry":%t}`, id, isNew)
	}
	return fmt.Sprintf(`{"ItemKey":%q,"UnlockedState":%q,"bIsNewEntry":%t}`, id, state, isNew)
}

// Names the tests use, so that no research key sits in a line next to a field name.
const (
	polTower   = "BLD_WaterTower_Patent"
	polFab     = "BLD_PolarFabricator_Patent"
	polAmmo    = "BLD_AmmoContainer_Patent"
	polHull    = "RCP_SandbikeHull_Insulated_6_Recipe"
	polBoost   = "RCP_SandbikeBoost_7_Recipe"
	polBuggy   = "DA_GRP_ChromiumBuggy"
	polHeavy   = "DA_GRP_Insulated_Combat_Choam_Heavy06"
	polNoState = "RCP_T4_Pistol_Recipe"
	polOddity  = "RCP_T4_Smg_Recipe"
)

// A character whose research list has entries of the polar chapter of game 1.6.0.0 (as the game's tech-tree nodes name them, see research_polar.go),
// a few older entries the word rules sort, entries in the states the editor leaves alone, and the recipe list a save has.
var polarResearchProps = `{"TechKnowledgePlayerComponent":{"m_TechKnowledgePoints":10,"m_TechKnowledge":{"m_TechKnowledgeData":[` + strings.Join([]string{
	pe(polTower, "NotPurchased", true),                                        // 0 Water Discipline, on the tab
	pe(polFab, "Purchased", false),                                            // 1 Construction, on the tab
	pe("BLD_IceRefinery_Patent", "NotPurchased", true),                        // 2 Construction, on the tab
	pe(polHull, "NotPurchased", true),                                         // 3 Vehicles, on the tab
	pe("RCP_TreadwheelGenerator_PolarCap_6_Recipe", "NotPurchased", true),     // 4 Vehicles, on the tab (the word rules say Construction)
	pe(polBuggy, "NotPurchased", true),                                        // 5 Vehicles group, on the tab
	pe(polHeavy, "NotPurchased", true),                                        // 6 Combat group, on the tab
	pe("RCP_Insulated_Combat_Choam_Heavy06_Top_Recipe", "NotPurchased", true), // 7 Combat, on the tab
	pe("RCP_B1C4_Unique_Consumable_Recipe", "NotPurchased", true),             // 8 Exploration, on the tab
	pe("RCP_T4_Rifle_Recipe", "NotPurchased", true),                           // 9 an older entry
	pe(polAmmo, "ManuallyLocked", false),                                      // 10 a building the game keeps locked
	pe(polBoost, "ManuallyLocked", false),                                     // 11 a recipe the game keeps locked
	pe(polNoState, "", false),                                                 // 12 no state at all
	pe(polOddity, "SomethingNew", false),                                      // 13 a state this editor has never seen
}, ",") + `]}},` +
	`"CraftingRecipesLibraryActorComponent":{"m_KnownItemRecipes":[` +
	`{"BaseRecipeId":{"Name":"HealthPackRecipe"},"m_QualityLevel":0,"m_bIsNew":false,"m_NumberOfRecipeUses":1,"m_bIsLimitedUseRecipe":true,"m_Source":"SchematicPickup"}]}}`

const polarRowCount = 14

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
	if len(by) != polarRowCount {
		t.Fatalf("every entry of the list is a row: %d", len(by))
	}
	for id, want := range map[string][4]string{ // category, product group, tab, type
		polTower:                 {"Water Discipline", "Water Discipline", "Water Discipline", "Building"},
		polFab:                   {"Construction", "Construction", "Water Discipline", "Building"},
		"BLD_IceRefinery_Patent": {"Construction", "Construction", "Water Discipline", "Building"},
		polAmmo:                  {"Construction", "Construction", "Water Discipline", "Building"},
		polHull:                  {"Vehicles", "Vehicles", "Water Discipline", "Recipe"},
		polBoost:                 {"Vehicles", "Vehicles", "Water Discipline", "Recipe"},
		"RCP_TreadwheelGenerator_PolarCap_6_Recipe": {"Vehicles", "Vehicles", "Water Discipline", "Recipe"},
		polBuggy: {"Vehicles", "Vehicles", "Water Discipline", "Group"},
		polHeavy: {"Combat", "Combat", "Water Discipline", "Group"},
		"RCP_Insulated_Combat_Choam_Heavy06_Top_Recipe": {"Combat", "Combat", "Water Discipline", "Recipe"},
		"RCP_B1C4_Unique_Consumable_Recipe":             {"Exploration", "Exploration", "Water Discipline", "Recipe"},
		"RCP_T4_Rifle_Recipe":                           {"Combat", "Aluminum Products", "", "Recipe"}, // the word rules still decide an entry the table does not list
	} {
		r, ok := by[id]
		if !ok {
			t.Errorf("%s is not listed", id)
			continue
		}
		if got := [4]string{r.Category, r.ProductGroup, r.Tab, r.Type}; got != want {
			t.Errorf("%s: category/group/tab/type %v, want %v", id, got, want)
		}
	}
	if w := by[polTower]; w.Name != "Water Tower" || !w.Actionable || w.Locked || w.Purchased || w.Unlocked {
		t.Errorf("the water tower row: %+v", w)
	}
	// the editor acts on exactly NotPurchased and Purchased; any other state is listed as locked, with no Unlock
	for id, st := range map[string]string{polAmmo: "ManuallyLocked", polBoost: "ManuallyLocked", polNoState: "Unknown", polOddity: "SomethingNew"} {
		if l := by[id]; !l.Locked || l.Actionable || l.Purchased || l.State != st {
			t.Errorf("%s in state %s is listed as locked with no Unlock: %+v", id, st, l)
		}
	}
	if g := by[polBuggy]; g.Actionable || g.Locked {
		t.Errorf("a group marker is not actionable and is not a locked entry: %+v", g)
	}
	// a purchased polar building whose set was never written needs the repair, as any other
	if f := by[polFab]; !f.Purchased || f.Materialized || !f.NeedsRepair || !f.Actionable {
		t.Errorf("purchased and missing its set: %+v", f)
	}
}

func TestUnlockResearchOnAPolarRecipeWritesOnlyThatEntryAndAddsTheRecipe(t *testing.T) {
	o := polarOps(t)
	r, err := o.UnlockResearch(Args{"item_key": polHull})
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
	if x := by[polHull]; !x.Unlocked || x.Tab != "Water Discipline" || x.Category != "Vehicles" {
		t.Fatalf("after the unlock: %+v", x)
	}
	assertDBSound(t, o)
}

func TestUnlockResearchOnAPolarBuildingMarksItAndWritesWhatTheUnlockRuleSays(t *testing.T) {
	o := polarOps(t)
	kind, id, piece := unlockOf(polTower)
	if kind != "building" || id == "" || piece == "" {
		t.Fatalf("a BLD_ key unlocks a building: %q %q %q", kind, id, piece)
	}
	if _, err := o.UnlockResearch(Args{"item_key": polTower}); err != nil {
		t.Fatal(err)
	}
	if mustOne(t, o, `select json_extract(properties,'`+researchArr+`[0].UnlockedState') st from actors where id=2`)["st"] != "Purchased" {
		t.Fatal("the entry is marked purchased")
	}
	// A BLD_<name>_Patent key gives the set <name>_Patent and the piece <name>_Placeable.
	if id != "WaterTower_Patent" || piece != "WaterTower_Placeable" {
		t.Fatalf("set %q piece %q", id, piece)
	}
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
	for _, id := range []string{polBuggy, polHeavy} {
		if _, err := o.UnlockResearch(Args{"item_key": id}); err == nil {
			t.Errorf("%s is a group marker and must be refused", id)
		}
	}
	if o.S.Dirty() {
		t.Fatal("a refusal must not change the save")
	}
}

// Unlock research buys an entry only when its state is exactly NotPurchased (and repairs a Purchased one). A state the game keeps locked, no state and a state this editor
// has never seen are refused in a plain sentence, and the save is not touched by the refusal.
func TestUnlockResearchLeavesAnEntryInAnyOtherState(t *testing.T) {
	for id, why := range map[string]string{polAmmo: "locked by the game", polBoost: "locked by the game", polNoState: "no unlock state", polOddity: "state this editor does not know"} {
		o := polarOps(t)
		_, err := o.UnlockResearch(Args{"item_key": id})
		if err == nil || !strings.Contains(err.Error(), why) || !strings.Contains(err.Error(), "Nothing was changed") {
			t.Errorf("%s must be refused with %q: %v", id, why, err)
		}
		if o.S.Dirty() {
			t.Errorf("%s: a refusal must not change the save", id)
		}
	}
}

// Unlock all research, Unlock all recipes and Unlock all building sets leave those entries alone and say how many they skipped.
func TestUnlockAllLeavesTheEntriesTheEditorDoesNotActOn(t *testing.T) {
	o := polarOps(t)
	res, err := o.UnlockAllResearch()
	if err != nil {
		t.Fatal(err)
	}
	if m := res.(map[string]any); m["skippedLocked"] != 4 || m["bought"] != 7 {
		t.Fatalf("unlock all research: %v", m)
	}
	if _, err := o.UnlockAllRecipes(); err != nil {
		t.Fatal(err)
	}
	by := polarRows(t, o)
	for id, st := range map[string]string{polAmmo: "ManuallyLocked", polBoost: "ManuallyLocked", polNoState: "Unknown", polOddity: "SomethingNew"} {
		if l := by[id]; l.State != st || l.Purchased {
			t.Errorf("%s must stay %s: %+v", id, st, l)
		}
	}
	if !by[polTower].Purchased || !by[polHull].Purchased {
		t.Fatal("the other entries are bought")
	}
	known := mustOne(t, o, `select group_concat(json_extract(i.value,'$.BaseRecipeId.Name')) names from actors a, json_each(a.properties,'`+recipesArr+`') i where a.id=2`)["names"].(string)
	for _, id := range []string{polBoost, polNoState, polOddity} {
		if strings.Contains(known, strings.TrimPrefix(id, "RCP_")) {
			t.Errorf("no recipe is written for %s: %s", id, known)
		}
	}
	if !strings.Contains(known, "SandbikeHull_Insulated_6_Recipe") {
		t.Errorf("the recipe of a bought entry is written: %s", known)
	}
	if mustOne(t, o, `select count(*) c from building_progression_learned_building_sets where learned_building_set='AmmoContainer_Patent'`)["c"].(int64) != 0 {
		t.Fatal("no set is written for a locked entry")
	}
}

func TestUnlockAllRecipesAloneSkipsALockedRecipe(t *testing.T) {
	o := polarOps(t)
	if _, err := o.UnlockAllRecipes(); err != nil {
		t.Fatal(err)
	}
	known := mustOne(t, o, `select group_concat(json_extract(i.value,'$.BaseRecipeId.Name')) names from actors a, json_each(a.properties,'`+recipesArr+`') i where a.id=2`)["names"].(string)
	if strings.Contains(known, "SandbikeBoost_7_Recipe") || !strings.Contains(known, "SandbikeHull_Insulated_6_Recipe") {
		t.Fatalf("a locked recipe stays out and an open one is added: %s", known)
	}
}

func TestUnlockAllBuildingSetsSkipsASetTheResearchListKeepsLocked(t *testing.T) {
	has := false
	for _, e := range catalog.All() {
		if e.ID == "AmmoContainer_Patent" && e.Category == "buildings" && e.Source == "BuildingSets" {
			has = true
		}
	}
	if !has {
		t.Fatal("the catalog lists AmmoContainer_Patent as a building set")
	}
	o := polarOps(t)
	res, err := o.UnlockAllBuildingSets()
	if err != nil {
		t.Fatal(err)
	}
	m := res.(map[string]any)
	if m["skippedLocked"] != 1 || m["added"].(int) < 10 {
		t.Fatalf("unlock all building sets: %v", m)
	}
	if mustOne(t, o, `select count(*) c from building_progression_learned_building_sets where learned_building_set='AmmoContainer_Patent'`)["c"].(int64) != 0 {
		t.Fatal("the locked set is not taught")
	}
	if n := mustOne(t, o, `select count(*) c from building_progression_learned_building_sets`)["c"].(int64); n != int64(m["added"].(int)) {
		t.Fatalf("every set added is written once: %d rows, %v added", n, m["added"])
	}
	assertDBSound(t, o)
}

// A recipe the research list keeps locked is not added by the single recipe unlock, is not offered by the Crafting list as a recipe research can still give, and one the character
// already knows stays a no-op.
func TestSingleRecipeUnlockAndCraftingTreatALockedRecipeAsClosed(t *testing.T) {
	o := polarOps(t)
	id := strings.TrimPrefix(polBoost, "RCP_")
	if _, err := o.UnlockRecipe(Args{"recipe_id": id}); err == nil || !strings.Contains(err.Error(), "locked by the game") {
		t.Fatalf("a locked recipe must be refused: %v", err)
	}
	if o.S.Dirty() {
		t.Fatal("a refusal must not change the save")
	}
	c, err := o.Crafting()
	if err != nil {
		t.Fatal(err)
	}
	offered := map[string]string{}
	for _, r := range c.(map[string]any)["rows"].([]CraftingRow) {
		offered[r.RecipeID] = r.Source
	}
	if _, ok := offered[id]; ok {
		t.Errorf("a locked recipe is not offered: %v", offered[id])
	}
	if offered["SandbikeHull_Insulated_6_Recipe"] != "Research" {
		t.Errorf("an open recipe is offered: %v", offered)
	}
	// an open one still works
	if _, err := o.UnlockRecipe(Args{"recipe_id": "SandbikeHull_Insulated_6_Recipe"}); err != nil {
		t.Fatal(err)
	}
}

// The table of research_polar.go is checked against itself: every key has the shape the save's keys have, every building key has the _Patent form, every category is one the
// Research view has a button for, the tab is "Water Discipline" or empty, the size is the one the pak gives, and the entries make the 40 cards of the game's tab.
func TestGameResearchTableIsWellFormed(t *testing.T) {
	cats := map[string]bool{}
	for _, c := range []string{"Water Discipline", "Combat", "Construction", "Exploration", "Vehicles", "Augmentations", "Uniques", "Essentials"} {
		cats[c] = true
	}
	if len(gameResearch) != 64 {
		t.Fatalf("the table has %d entries, the pak gives 64", len(gameResearch))
	}
	perCat := map[string]int{}
	for id, n := range gameResearch {
		if !researchKeyRe.MatchString(id) || !(strings.HasPrefix(id, "RCP_") || strings.HasPrefix(id, "BLD_") || strings.HasPrefix(id, "DA_GRP_")) {
			t.Errorf("%q is not shaped like a research key", id)
		}
		if strings.HasPrefix(id, "BLD_") && !strings.HasSuffix(id, "_Patent") {
			t.Errorf("%s: a building key of the save is BLD_<name>_Patent", id)
		}
		if !cats[n.category] {
			t.Errorf("%s: category %q is not one the Research view has a button for", id, n.category)
		}
		switch n.tab {
		case "Water Discipline":
			perCat[n.category]++
		default:
			t.Errorf("%s: tab %q (every entry of the table is on the Water Discipline tab)", id, n.tab)
		}
		if researchCategory(id) != n.category || researchProductGroup(id, n.category) != n.category || researchTab(id) != n.tab {
			t.Errorf("%s: the functions do not return the table's row", id)
		}
		if k, uid, _ := unlockOf(id); strings.HasPrefix(id, "RCP_") && (k != "recipe" || uid != strings.TrimPrefix(id, "RCP_")) {
			t.Errorf("%s unlocks %s %s", id, k, uid)
		}
	}
	// the cards of the game's tab: a group is one card and its member recipes are its stack, so the cards are the entries that are no member
	members := researchStacks
	stacked := map[string]bool{}
	for g, ms := range members {
		if _, ok := gameResearch[g]; !ok {
			t.Errorf("group %s is not in the table", g)
		}
		for _, m := range ms {
			if _, ok := gameResearch[m]; !ok {
				t.Errorf("member %s of %s is not in the table", m, g)
			}
			if gameResearch[m].category != gameResearch[g].category {
				t.Errorf("member %s sits in another category than %s", m, g)
			}
			stacked[m] = true
		}
	}
	cards := map[string]int{}
	for id, n := range gameResearch {
		if !stacked[id] {
			cards[n.category]++
		}
	}
	for cat, want := range map[string]int{"Water Discipline": 2, "Combat": 2, "Construction": 11, "Exploration": 2, "Vehicles": 23} {
		if cards[cat] != want {
			t.Errorf("%s: %d cards on the Water Discipline tab, the game shows %d", cat, cards[cat], want)
		}
	}
}

// Every polar entry of the table is listed whatever layout the test save has (TABR_TEST_LAYOUT picks the table layout of the save; CI runs the package under each).
func TestPolarResearchRowsOnEveryLayout(t *testing.T) {
	for _, l := range testsave.Layouts {
		o := &Ops{S: testsave.PlayerWithSQLIn(t, l, `update actors set properties=jsonb('`+polarResearchProps+`') where id=2;`)}
		if by := polarRows(t, o); len(by) != polarRowCount || by[polTower].Tab != "Water Discipline" {
			t.Errorf("layout %s: %d rows", l, len(by))
		}
	}
}

// The game calls the tab Water Discipline (#1351). No word the editor shows, and no tab, category or group the table or the rows carry, says "Polar" any more; the only
// "polar" left in a research key is the pak's own asset name (PolarCap, Polar) inside an id.
// researchKeyWord matches an entry key as the save writes it (RCP_..., BLD_..., DA_GRP_...).
var researchKeyWord = regexp.MustCompile(`\b(?:RCP|BLD|DA_GRP)_[A-Za-z0-9_]+`)

func TestNoResearchTabOrUIStringSaysPolar(t *testing.T) {
	for id, n := range gameResearch {
		for _, v := range []string{n.category, n.tab, researchProductGroup(id, n.category)} {
			if strings.Contains(strings.ToLower(v), "polar") {
				t.Errorf("%s: %q is shown as a tab, category or group", id, v)
			}
		}
	}
	for id, r := range polarRows(t, polarOps(t)) {
		for _, v := range []string{r.Category, r.ProductGroup, r.Tab, r.Name} {
			if strings.Contains(strings.ToLower(v), "polar") && !strings.Contains(id, "Polar") {
				t.Errorf("%s: %q is shown, and the id has no pak asset name Polar", id, v)
			}
		}
	}
	files, err := filepath.Glob(filepath.Join("..", "web", "static", "*.*"))
	if err != nil || len(files) == 0 {
		t.Fatalf("the page files are not found: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		// an item key is data, not a string the page shows (the table of card pictures in app.js names the pak's own keys, BLD_PolarFabricator_Patent among them), so keys are taken out before the words are searched
		text := researchKeyWord.ReplaceAllString(string(b), "")
		if i := strings.Index(strings.ToLower(text), "polar"); i >= 0 {
			t.Errorf("%s says %q: the tab is named Water Discipline", f, strings.TrimSpace(text[max(0, i-20):min(len(text), i+20)]))
		}
	}
}

// The page draws a group as one card and leaves its members out (#1352), so the listing says which group a member is the stack of: only for the members of the table, and a group or a plain entry has none.
func TestResearchRowsSayWhichGroupACardStacks(t *testing.T) {
	by := polarRows(t, polarOps(t))
	if x := by["RCP_Insulated_Combat_Choam_Heavy06_Top_Recipe"]; x.StackOf != polHeavy {
		t.Errorf("a member of the heavy armor group: %q", x.StackOf)
	}
	for _, id := range []string{polHeavy, polBuggy, polTower, polHull, polBoost, "RCP_T4_Rifle_Recipe"} {
		if x := by[id]; x.StackOf != "" {
			t.Errorf("%s is a card of its own, not a stack member: %q", id, x.StackOf)
		}
	}
	for g, ms := range researchStacks {
		for _, m := range ms {
			if researchStackOf[m] != g {
				t.Errorf("%s: stack of %q, want %s", m, researchStackOf[m], g)
			}
		}
	}
}

// researchStacks is the table the page counts cards with, and the 40-card self-check above reads it too, so it is pinned here on its own: the group, its number of pieces (the stack markers of the game's screenshot) and a piece named in each (#1352).
func TestResearchStacksArePinnedIndependently(t *testing.T) {
	want := map[string]struct {
		n     int
		piece string
	}{
		"DA_GRP_ChromiumBuggy":                  {6, "RCP_BuggyHullBackExtra_7_Recipe"},
		"DA_GRP_ChromiumSandbike":               {4, "RCP_SandbikeLocomotion_7_Recipe"},
		"DA_GRP_ExplorationSuit_Choam_06":       {4, "RCP_ExplorationSuit_Choam_06_Mask_Recipe"},
		"DA_GRP_Insulated_Combat_Choam_Heavy06": {5, "RCP_Insulated_Combat_Choam_Heavy06_Helmet_Recipe"},
		"DA_GRP_Insulated_Combat_Choam_Light06": {5, "RCP_Insulated_Combat_Choam_Light06_Boots_Recipe"},
	}
	if len(researchStacks) != len(want) {
		t.Fatalf("%d groups, want %d", len(researchStacks), len(want))
	}
	for g, w := range want {
		ms := researchStacks[g]
		found := false
		for _, m := range ms {
			found = found || m == w.piece
		}
		if len(ms) != w.n || !found {
			t.Errorf("%s: %d pieces (want %d), has %s: %v", g, len(ms), w.n, w.piece, found)
		}
	}
	if len(researchStackOf) != 24 {
		t.Errorf("%d pieces in all, want 24", len(researchStackOf))
	}
}

// The listing carries every entry of the tab, listed in the save or not, so the page can draw the cards a save does not list yet (the game writes research entries lazily) and total them as the game does.
func TestResearchListingCarriesEveryEntryOfTheTab(t *testing.T) {
	r, err := polarOps(t).Research()
	if err != nil {
		t.Fatal(err)
	}
	es := r.(map[string]any)["tabEntries"].([]ResearchTabEntry)
	if len(es) != 64 || len(es) != len(gameResearch) {
		t.Fatalf("%d entries, the table has %d", len(es), len(gameResearch))
	}
	cards := map[string]int{}
	for _, e := range es {
		if e.Name == "" || e.Name != researchName(e.ItemKey) || e.Category != gameResearch[e.ItemKey].category || e.Type != researchType(e.ItemKey) || e.StackOf != researchStackOf[e.ItemKey] {
			t.Errorf("%s: %+v", e.ItemKey, e)
		}
		if e.StackOf == "" {
			cards[e.Category]++
		}
	}
	for cat, want := range map[string]int{"Water Discipline": 2, "Combat": 2, "Construction": 11, "Exploration": 2, "Vehicles": 23} {
		if cards[cat] != want {
			t.Errorf("%s: %d cards, the game shows %d", cat, cards[cat], want)
		}
	}
	// the save above lists only 14 entries and the listing says nothing more about them: the rows are what the save holds, no row is made up
	if rows := polarRows(t, polarOps(t)); len(rows) != polarRowCount {
		t.Errorf("%d rows", len(rows))
	}
}

// The five group cards of the tab read as the names the game gives their group nodes (m_GroupName in the pak of Steam build 26983797, #1359), not as the words of their keys ("Exploration Suit Choam 06",
// "Insulated Combat Choam Heavy 06"). The names are pinned here with the key each belongs to, and they come through the listing the page reads; the pieces keep the names of their keys.
func TestResearchGroupCardsReadAsTheGameNames(t *testing.T) {
	want := map[string]string{
		"DA_GRP_ExplorationSuit_Choam_06":       "Insulated Stillsuit",
		"DA_GRP_Insulated_Combat_Choam_Heavy06": "Water Shipper Heavy Armor",
		"DA_GRP_Insulated_Combat_Choam_Light06": "Water Shipper Scout Armor",
		"DA_GRP_ChromiumBuggy":                  "Chromium Buggy",
		"DA_GRP_ChromiumSandbike":               "Chromium Sandbike",
	}
	if len(want) != len(researchStacks) {
		t.Fatalf("%d groups pinned, the table has %d", len(want), len(researchStacks))
	}
	r, err := polarOps(t).Research()
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, e := range r.(map[string]any)["tabEntries"].([]ResearchTabEntry) {
		if w, ok := want[e.ItemKey]; ok {
			seen++
			if e.Name != w || e.Type != "Group" {
				t.Errorf("%s: name %q, type %q; the game's name is %q", e.ItemKey, e.Name, e.Type, w)
			}
		}
	}
	if seen != len(want) {
		t.Errorf("%d of the %d groups are in the listing", seen, len(want))
	}
	for _, bad := range []string{"Exploration Suit Choam 06", "Insulated Combat Choam Heavy 06", "Insulated Combat Choam Light 06"} {
		for k := range want {
			if researchName(k) == bad {
				t.Errorf("%s still reads %q", k, bad)
			}
		}
	}
}
