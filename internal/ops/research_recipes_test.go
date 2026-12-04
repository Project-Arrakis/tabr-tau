package ops

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// recipesOps is a character that knows the given recipes (a list of ids) and whose research list holds the given entries (ItemKey and state).
func recipesOps(t *testing.T, known []string, research ...[2]string) *Ops {
	t.Helper()
	var kr, rs []string
	for _, id := range known {
		kr = append(kr, fmt.Sprintf(`{"BaseRecipeId":{"Name":%q},"m_QualityLevel":0,"m_bIsNew":false,"m_NumberOfRecipeUses":0,"m_bIsLimitedUseRecipe":false,"m_Source":"Known"}`, id))
	}
	for _, e := range research {
		rs = append(rs, pe(e[0], e[1], false))
	}
	props := `{"TechKnowledgePlayerComponent":{"m_TechKnowledgePoints":10,"m_TechKnowledge":{"m_TechKnowledgeData":[` + strings.Join(rs, ",") + `]}},` +
		`"CraftingRecipesLibraryActorComponent":{"m_KnownItemRecipes":[` + strings.Join(kr, ",") + `]}}`
	return &Ops{S: testsave.PlayerWithSQL(t, `update actors set properties=jsonb('`+props+`') where id=2;`)}
}

func craftingBy(t *testing.T, o *Ops) map[string]CraftingRow {
	t.Helper()
	r, err := o.Crafting()
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]CraftingRow{}
	for _, x := range r.(map[string]any)["rows"].([]CraftingRow) {
		by[x.RecipeID] = x
	}
	return by
}

// A Crafting row is named for the item the recipe makes, not for its id, and is in the game's category (#1481, #1482).
func TestCraftingNamesAndCategoriesAreTheGames(t *testing.T) {
	o := recipesOps(t, []string{"B1C4_Unique_Consumable_Recipe", "b1c4_unique_consumable_t2_recipe", "AssaultRifleRecipe", "StilltentRecipe", "AmmoRecipe", "HealthPackRecipe", "DewReaper1Recipe",
		"B1C6_Unique_Kindjal1_Recipe", "T4_Rifle_Recipe", "Not_In_The_Table_Recipe"})
	by := craftingBy(t, o)
	for _, c := range []struct{ id, name, category, outcome string }{
		// the id says "B1 C4 Unique Consumable"; the item is the Thermo-cap
		{"B1C4_Unique_Consumable_Recipe", "Thermo-cap", "Essentials", "HeatConsumable"},
		// a save may write the id in another case than the table's row
		{"b1c4_unique_consumable_t2_recipe", "", "Essentials", "B1C4_Unique_Consumable_T2"},
		{"AssaultRifleRecipe", "Karpov 38", "Combat", "HarkAr2"},
		// the game puts the stilltent in two categories; the first that is not Essentials
		{"StilltentRecipe", "Stilltent", "Water Discipline", "Stilltent"},
		{"AmmoRecipe", "Light Darts", "Combat", "Ammo"},
		// the recipe table writes these items in another case than the item table's row; the row is found and its spelling is the outcome
		{"HealthPackRecipe", "Healkit", "Combat", "HealthPack_Channeled"},
		{"DewReaper1Recipe", "Dew Reaper Mk2", "Water Discipline", "DewReaper_Prototype"},
		// the table has this one, and its item has no name to show
		{"B1C6_Unique_Kindjal1_Recipe", unnamedRecipe, "", "B1C6_Unique_Kindjal1"},
	} {
		x, ok := by[c.id]
		if !ok {
			t.Errorf("%s: not listed", c.id)
			continue
		}
		if c.name != "" && x.Name != c.name {
			t.Errorf("%s: name %q, want %q", c.id, x.Name, c.name)
		}
		if c.category != "" && x.Category != c.category {
			t.Errorf("%s: category %q, want %q", c.id, x.Category, c.category)
		}
		if x.Outcome != c.outcome {
			t.Errorf("%s: outcome %q, want %q", c.id, x.Outcome, c.outcome)
		}
	}
	if n := by["b1c4_unique_consumable_t2_recipe"].Name; n == "" || n == unnamedRecipe || strings.Contains(n, "B1") {
		t.Errorf("a recipe id in another case is named %q", n)
	}
	// a recipe the file does not have (an update's) is not given a made-up game name: its id in words, as before, and no outcome
	if x := by["Not_In_The_Table_Recipe"]; x.Name != "Not In The Table" || x.Outcome != "" || x.Category != "Essentials" {
		t.Errorf("a recipe not in the table: %+v", x)
	}
	if x := by["T4_Rifle_Recipe"]; x.Name != "T4 Rifle" || x.Category != "Combat" {
		t.Errorf("a recipe not in the table keeps the keyword category: %+v", x)
	}
}

// A recipe the game puts in no category (an augment, a material) keeps the keyword category it had.
func TestCraftingKeepsTheKeywordCategoryWhereTheGameHasNone(t *testing.T) {
	for _, id := range []string{"T6_Augment_Acuracy1_Recipe", "AluminiumBarRecipe", "WaterRecipe", "Not_In_The_Table_Recipe"} {
		if _, ok := catalog.RecipeCategory(id); ok {
			t.Fatalf("%s has a game category: the test needs one with none", id)
		}
		if got, want := recipeCategory(id), recipeCategoryByWords(id); got != want {
			t.Errorf("%s: %q, want the keyword rule's %q", id, got, want)
		}
	}
	if recipeCategory("WaterRecipe") != "Water Discipline" {
		t.Errorf("the keyword rule is the one that was there")
	}
}

// The default list is the research tree's recipes; the rest are returned with listed false, never dropped (#1480).
func TestCraftingMarksTheRecipesTheDefaultListHolds(t *testing.T) {
	o := recipesOps(t, []string{"AssaultRifleRecipe", "Contract_LandsraadPowerGenerator_Recipe", "AluminiumBarRecipe", "MediumSpice_Recipe", "Not_In_The_Table_Recipe", "not_in_the_table_but_in_the_tree_recipe"},
		[2]string{"RCP_MediumSpice_Recipe", "Purchased"}, [2]string{"RCP_Not_In_The_Table_But_In_The_Tree_Recipe", "NotPurchased"}, [2]string{"RCP_Locked_Recipe", "ManuallyLocked"}, [2]string{"BLD_Some_Patent", "Purchased"})
	by := craftingBy(t, o)
	for id, want := range map[string]bool{
		"AssaultRifleRecipe":                      true,  // a node of the game's research tree
		"Contract_LandsraadPowerGenerator_Recipe": false, // a Landsraad contract's recipe: the table has it, the tree does not
		"AluminiumBarRecipe":                      false, // a refinery recipe
		"MediumSpice_Recipe":                      true,  // not a node in the file, but this save's research list holds it, so a game update's new node is listed
		"Not_In_The_Table_Recipe":                 false, // in neither
		"not_in_the_table_but_in_the_tree_recipe": true,  // the save's research list names it in another case
	} {
		x, ok := by[id]
		if !ok {
			t.Errorf("%s: not returned (the server keeps every recipe)", id)
			continue
		}
		if x.Listed != want {
			t.Errorf("%s: listed %v, want %v", id, x.Listed, want)
		}
	}
	// a research entry the editor does not act on is not offered as a recipe to unlock, but it still makes a known recipe of the tree one the page lists
	if _, ok := by["Locked_Recipe"]; ok {
		t.Error("a locked research recipe was offered")
	}
}

// A recipe that research offers and the character does not know is listed (the page shows what research can give).
func TestCraftingListsWhatResearchOffers(t *testing.T) {
	by := craftingBy(t, recipesOps(t, nil, [2]string{"RCP_AluminiumBarRecipe", "NotPurchased"}))
	x, ok := by["AluminiumBarRecipe"]
	if !ok || !x.Listed || x.Known || x.Source != "Research" || x.Name != "Aluminum Ingot" || x.Outcome != "AluminiumBar" {
		t.Errorf("%+v", x)
	}
}

// Every recipe of the game's table, known by one character: none is named from its id, the numbers are the file's, and nothing is left out.
func TestCraftingEveryRecipeOfTheTable(t *testing.T) {
	ids := catalog.RecipeIDs()
	by := craftingBy(t, recipesOps(t, ids))
	if len(by) != len(ids) || len(ids) != catalog.RecipeCount() {
		t.Fatalf("%d rows for %d recipes", len(by), len(ids))
	}
	code := regexp.MustCompile(`B\d+ C\d+|^T\d+ `)
	listed, unnamed := 0, 0
	for _, id := range ids {
		x := by[id]
		if x.Name == "" || code.MatchString(x.Name) || strings.Contains(x.Name, "_") {
			t.Errorf("%s is named %q", id, x.Name)
		}
		if x.Name == unnamedRecipe {
			unnamed++
		}
		if _, ok := catalog.RecipeName(id); !ok && x.Name != unnamedRecipe && recipeAliases[id] == "" {
			t.Errorf("%s has no item name and is shown as %q", id, x.Name)
		}
		if x.Listed {
			listed++
		}
		if x.Category == "" {
			t.Errorf("%s has no category", id)
		}
	}
	if listed != 1068 {
		t.Errorf("%d recipes are listed by default, the research tree has 1,068", listed)
	}
	if unnamed != 341 {
		t.Errorf("%d recipes are unnamed; the item catalog names 1,202 of the table's 1,543 recipes, so 341 are not", unnamed)
	}
}
