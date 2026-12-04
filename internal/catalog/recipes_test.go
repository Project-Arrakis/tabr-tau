package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"testing"
)

// sha256 of recipes.json as tools/recipesgen wrote it from the dumps of the installed client (Steam build 27097626, game 1.6.0.1): the recipe table (1,543 rows), the 20
// DT_BaseItems_* tables, the six crafting categories of the game's personal crafting menu and the 1,069 recipe nodes of the research tree (they name 1,068 recipes, the number the test below asserts). A change to the file that is meant is
// made with the tool, and this hash is updated with it.
const recipesSHA256 = "395f29ec2643146541a221f3986d07a8" +
	"cfe364799ac15589a9b43e6f3e98193c" // written in two halves

func TestRecipesFileIsTheOneTheToolWrote(t *testing.T) {
	sum := sha256.Sum256(rawRecipes)
	if got := hex.EncodeToString(sum[:]); got != recipesSHA256 {
		t.Errorf("recipes.json is not the file this test pins (sha256 %s): it was changed by hand, or regenerated without updating the hash", got)
	}
	if RecipeCount() != 1543 {
		t.Errorf("recipes.json has %d recipes, want 1,543 (every row of the game's table)", RecipeCount())
	}
	if !strings.Contains(RecipesBuild(), "27097626") {
		t.Errorf("build = %q", RecipesBuild())
	}
}

// Nothing is dropped and nothing is made up: the shape of every entry, the counts the generator printed, and every category id one the page has a name for.
func TestRecipesFileShape(t *testing.T) {
	idRe := regexp.MustCompile(`^[A-Za-z0-9_().\-]{1,200}$`)
	tagRe := regexp.MustCompile(`^[A-Za-z0-9_.]+$`)
	var tree, noOutcome, noCategory, multiple int
	seenLower := map[string]string{}
	for _, id := range RecipeIDs() {
		if !idRe.MatchString(id) {
			t.Errorf("recipe id %q has a character a save's recipe id does not", id)
		}
		if other, dup := seenLower[strings.ToLower(id)]; dup {
			t.Errorf("recipe ids %q and %q differ only in case", other, id)
		}
		seenLower[strings.ToLower(id)] = id
		r, ok := RecipeByID(id)
		if !ok {
			t.Fatalf("%s is listed and not found", id)
		}
		for _, s := range append(append(append([]string{}, r.Outcome...), r.Stations...), r.Tags...) {
			if !tagRe.MatchString(s) {
				t.Errorf("%s: %q is not an id or a tag name", id, s)
			}
		}
		for _, c := range r.Categories {
			if _, ok := recipeCategoryNames[c]; !ok {
				t.Errorf("%s: category %q has no name on the Crafting page", id, c)
			}
		}
		if len(r.Categories) > 0 && len(r.Tags) == 0 {
			t.Errorf("%s: in a category with no tags", id)
		}
		if len(r.Stations) == 0 {
			t.Errorf("%s: no production type", id)
		}
		if r.Tree {
			tree++
		}
		if len(r.Outcome) == 0 {
			noOutcome++
		}
		switch len(r.Categories) {
		case 0:
			noCategory++
		case 1:
		default:
			multiple++
		}
	}
	if tree != 1068 || noOutcome != 2 || noCategory != 589 || multiple != 46 {
		t.Errorf("research tree %d, no outcome %d, in no category %d, in more than one %d; want 1068, 2, 589 and 46 (the generator's summary)", tree, noOutcome, noCategory, multiple)
	}
	if len(recipeFile.Categories) != len(recipeCategoryNames) {
		t.Errorf("categories %v", recipeFile.Categories)
	}
	for _, c := range recipeFile.Categories {
		if _, ok := recipeCategoryNames[c]; !ok {
			t.Errorf("category %q has no name on the Crafting page", c)
		}
	}
}

// Values the game's own files give, read from the installed client of game 1.6.0.1 (see the paragraph on recipes.json in internal/catalog/PROVENANCE.md).
func TestRecipesOfNamedItems(t *testing.T) {
	for _, c := range []struct {
		id, name, category string
		tree               bool
		stations           string
	}{
		// the name is the item's, not the id's: "B1C4_Unique_Consumable_Recipe" is the Thermo-cap (#1481)
		{"B1C4_Unique_Consumable_Recipe", "Thermo-cap", "Essentials", true, "Personal PolarFabricator"},
		{"AssaultRifleRecipe", "Karpov 38", "Combat", true, "Fabricator WeaponsFabricator"},
		{"T6_Augment_Acuracy1_Recipe", "Precision Barrel Adjuster", "", true, "AdvancedWeaponsFabricator"},
		// Essentials and Combat both take light ammunition: the one that is not Essentials is named
		{"AmmoRecipe", "Light Darts", "Combat", true, "Personal Fabricator WeaponsFabricator"},
		// Water Discipline and Exploration both take the stilltent: the first in the menu's order
		{"StilltentRecipe", "Stilltent", "Water Discipline", true, "SurvivalFabricator"},
		// the recipe table writes these two items in another case than the item table's row (healthpack_channeled, DewReaper_prototype); the row is found, so they have a name and the
		// row's tags and categories (Essentials and Combat, as for Healkit Mk2)
		{"HealthPackRecipe", "Healkit", "Combat", true, "Personal Fabricator SurvivalFabricator"},
		{"DewReaper1Recipe", "Dew Reaper Mk2", "Water Discipline", true, "Fabricator SurvivalFabricator"},
		// a Landsraad contract recipe and a refinery recipe are in the table and not in the research tree
		{"Contract_LandsraadPowerGenerator_Recipe", "Power Generator", "Essentials", false, "Personal"},
		{"AluminiumBarRecipe", "Aluminum Ingot", "", false, "MediumOreRefinery"},
	} {
		r, ok := RecipeByID(c.id)
		if !ok {
			t.Errorf("%s: not in the file", c.id)
			continue
		}
		if n, _ := RecipeName(c.id); n != c.name {
			t.Errorf("%s: name %q, want %q", c.id, n, c.name)
		}
		if cat, _ := RecipeCategory(c.id); cat != c.category {
			t.Errorf("%s: category %q, want %q", c.id, cat, c.category)
		}
		if r.Tree != c.tree {
			t.Errorf("%s: tree %v, want %v", c.id, r.Tree, c.tree)
		}
		if got := strings.Join(r.Stations, " "); got != c.stations {
			t.Errorf("%s: stations %q, want %q", c.id, got, c.stations)
		}
	}
}

// The game compares names without regard to case, and a save writes a recipe id in another case than the table's row.
func TestRecipeLookupIgnoresCase(t *testing.T) {
	a, ok1 := RecipeByID("AssaultRifleRecipe")
	b, ok2 := RecipeByID("assaultrifleRECIPE")
	if !ok1 || !ok2 || strings.Join(a.Outcome, ",") != strings.Join(b.Outcome, ",") {
		t.Errorf("case: %v %v %v %v", a, ok1, b, ok2)
	}
	if _, ok := RecipeByID("No_Such_Recipe"); ok {
		t.Error("a recipe the table does not have was found")
	}
	if _, ok := RecipeName("No_Such_Recipe"); ok {
		t.Error("a name for a recipe the table does not have")
	}
	if _, ok := RecipeCategory("No_Such_Recipe"); ok {
		t.Error("a category for a recipe the table does not have")
	}
}

// An outcome is written as the item table spells the item, and an item is found without regard to the case of the id (a file made by an older tool, or a later mismatch).
func TestRecipeOutcomeIsTheItemTablesSpelling(t *testing.T) {
	for id, want := range map[string]string{"HealthPackRecipe": "HealthPack_Channeled", "DewReaper1Recipe": "DewReaper_Prototype"} {
		r, ok := RecipeByID(id)
		if !ok || len(r.Outcome) == 0 || r.Outcome[0] != want {
			t.Errorf("%s: outcome %v, want %s", id, r.Outcome, want)
		}
		if len(r.Tags) == 0 || len(r.Categories) == 0 {
			t.Errorf("%s: no tags or categories for an item the item table lists", id)
		}
		if _, ok := Name(want); !ok {
			t.Errorf("%s: the item catalog does not know %s by that exact id", id, want)
		}
	}
	if n, ok := nameFold("healthpack_channeled"); !ok || n != "Healkit" {
		t.Errorf("nameFold(healthpack_channeled) = %q, %v", n, ok)
	}
	if n, ok := nameFold("DEWREAPER_PROTOTYPE"); !ok || n != "Dew Reaper Mk2" {
		t.Errorf("nameFold(DEWREAPER_PROTOTYPE) = %q, %v", n, ok)
	}
	if _, ok := nameFold("No_Such_Item"); ok {
		t.Error("an item the catalog does not have was found")
	}
	// a name found without regard to case is the same name the exact id gives
	if a, _ := Name("HealthPack_Channeled"); a != "Healkit" {
		t.Errorf("HealthPack_Channeled is %q", a)
	}
}

// A recipe whose item has no name to show has no name here (the page says "Unnamed recipe"): the item is retired, or the game's text is a placeholder. A placeholder or blank
// name is not a name.
func TestRecipeNameIsNeverAPlaceholder(t *testing.T) {
	for _, n := range []string{"", "  ", "EMPTY_TEXT", "PH_Elacca shipment map", "XX_Cut", "NA_Something"} {
		if !placeholderName(n) {
			t.Errorf("%q should be a placeholder", n)
		}
	}
	for _, n := range []string{"Thermo-cap", "Karpov 38", "T6 Suspensor Belt"} {
		if placeholderName(n) {
			t.Errorf("%q is a name", n)
		}
	}
	for _, id := range []string{"TankBodyRecipe", "B1C6_Unique_Kindjal1_Recipe", "WaterRecipe"} {
		if n, ok := RecipeName(id); ok {
			t.Errorf("%s has the name %q; its item has none to show", id, n)
		}
	}
	// every name the file gives is the catalog's name of an outcome item, and none is built from an id
	codeName := regexp.MustCompile(`B\d+ C\d+|^T\d+ `)
	named := 0
	for _, id := range RecipeIDs() {
		n, ok := RecipeName(id)
		if !ok {
			continue
		}
		named++
		if placeholderName(n) || codeName.MatchString(n) || strings.Contains(n, "_") {
			t.Errorf("%s is named %q", id, n)
		}
	}
	if named != 1202 {
		t.Errorf("%d recipes have a name, want 1,202 (the other 341 make an item the catalog lacks or names with a placeholder)", named)
	}
}

// The category rule keeps the menu's six categories and their order, and a recipe with several takes the first that is not Essentials.
func TestRecipeCategoryRule(t *testing.T) {
	want := []string{"Essentials", "WaterDiscipline", "Combat", "Construction", "Exploration", "Vehicles"}
	if strings.Join(recipeFile.Categories, ",") != strings.Join(want, ",") {
		t.Errorf("categories %v, want the menu's %v", recipeFile.Categories, want)
	}
	for _, id := range RecipeIDs() {
		r, _ := RecipeByID(id)
		if len(r.Categories) == 0 {
			if c, ok := RecipeCategory(id); ok {
				t.Errorf("%s is in no category and has %q", id, c)
			}
			continue
		}
		got, ok := RecipeCategory(id)
		if !ok {
			t.Errorf("%s: no category", id)
			continue
		}
		first := r.Categories[0]
		for _, c := range r.Categories {
			if c != "Essentials" {
				first = c
				break
			}
		}
		if got != recipeCategoryNames[first] {
			t.Errorf("%s: %q from %v", id, got, r.Categories)
		}
	}
}
