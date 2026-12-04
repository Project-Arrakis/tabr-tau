package catalog

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
	"sync"
)

// recipes.json holds every crafting recipe of the game's recipe table (DT_ItemsCraftingRecipes, 1,543 rows in game 1.6.0.1), by recipe id, with what the game's own files say about
// it: the item it makes, where it is made, the gameplay tags of that item, the crafting categories of the game's personal crafting menu the item falls in, and whether the research
// tree unlocks the recipe. tools/recipesgen makes it. It holds ids and tag names only, no text. The editor reads it for the name of a recipe (the name of the item it makes), its
// category, and the list the Crafting page shows by default; nothing is dropped from it, because a later feature will use the rest.
//
//go:embed recipes.json
var rawRecipes []byte

// Recipe is one recipe of the file. Outcome lists the item ids it makes (the first one names it), Stations the production types it can be made at, Tags the gameplay tags of the
// first outcome item, Categories the ids of the game's crafting categories that item is in (in the menu's order), and Tree says a research tree node unlocks the recipe.
type Recipe struct {
	Outcome    []string `json:"outcome,omitempty"`
	Stations   []string `json:"stations,omitempty"`
	Tags       []string `json:"tags,omitempty"`
	Categories []string `json:"categories,omitempty"`
	Tree       bool     `json:"tree,omitempty"`
}

var recipeFile struct {
	Build      string            `json:"build"`
	Read       string            `json:"read"`
	Categories []string          `json:"categories"`
	Recipes    map[string]Recipe `json:"recipes"`
}

// recipeByLower is the table by lower case id: the game compares names without regard to case, so a save may write a recipe id in another case than the table's row. The generator
// refuses two rows that differ only in case, so the key is unique.
var recipeByLower map[string]Recipe

func init() {
	if err := json.Unmarshal(rawRecipes, &recipeFile); err != nil {
		panic("catalog: recipes.json is not valid: " + err.Error())
	}
	recipeByLower = make(map[string]Recipe, len(recipeFile.Recipes))
	for id, r := range recipeFile.Recipes {
		recipeByLower[strings.ToLower(id)] = r
	}
}

// recipeCategoryNames are the names the editor's Crafting page gives the game's category ids (the asset names DA_Category_<id>).
var recipeCategoryNames = map[string]string{
	"Essentials":      "Essentials",
	"WaterDiscipline": "Water Discipline",
	"Combat":          "Combat",
	"Construction":    "Construction",
	"Exploration":     "Exploration",
	"Vehicles":        "Vehicles",
}

// RecipeByID returns what the game's recipe table and item tables say about a recipe, and whether the table has it. The id is matched without regard to case, as the game does.
// The slices must not be changed.
func RecipeByID(id string) (Recipe, bool) {
	r, ok := recipeByLower[strings.ToLower(id)]
	return r, ok
}

// RecipeCount returns how many recipes the file holds.
func RecipeCount() int { return len(recipeFile.Recipes) }

// RecipesBuild returns the game build the recipes were read from.
func RecipesBuild() string { return recipeFile.Build }

// RecipeCategory returns the name of the game's crafting category of a recipe, and whether it has one. The game puts some items in two categories (Essentials is a broad one:
// pistols and light armor, consumables, ammunition, contracts, utility tools); the category named is the first that is not Essentials in the menu's order, else Essentials. A recipe
// the table does not have, one whose item no base item table lists, and one whose item no category takes (raw and refined materials, refinery products) has none.
func RecipeCategory(id string) (string, bool) {
	r, ok := RecipeByID(id)
	if !ok || len(r.Categories) == 0 {
		return "", false
	}
	pick := r.Categories[0]
	for _, c := range r.Categories {
		if c != "Essentials" {
			pick = c
			break
		}
	}
	n, ok := recipeCategoryNames[pick]
	return n, ok
}

// placeholderName says whether a name is one the game's text leaves as a placeholder (PH_..., XX_..., NA_..., EMPTY_TEXT) or blank: it is no name to show.
func placeholderName(n string) bool {
	n = strings.TrimSpace(n)
	return n == "" || n == "EMPTY_TEXT" || strings.HasPrefix(n, "PH_") || strings.HasPrefix(n, "XX_") || strings.HasPrefix(n, "NA_")
}

// RecipeName returns the name of a recipe, which the game does not store: it is the name of the item the recipe makes (its first outcome the item catalog names with a real name).
// The second value is false when the table does not have the recipe, or none of its items has a name in the catalog or only a placeholder one.
func RecipeName(id string) (string, bool) {
	r, ok := RecipeByID(id)
	if !ok {
		return "", false
	}
	for _, item := range r.Outcome {
		n, ok := Name(item)
		if !ok {
			// the game compares item ids without regard to case, so an id the file spells in another case than the catalog still finds its item
			n, ok = nameFold(item)
		}
		if ok && !placeholderName(n) {
			return strings.TrimSpace(n), true
		}
	}
	return "", false
}

var (
	foldOnce  sync.Once
	nameLower map[string]string // lower-case catalog id to the item's name; the first entry of the catalog wins
)

// nameFold is Name without regard to the case of the id. The index is made on first use, after the catalog has loaded.
func nameFold(id string) (string, bool) {
	foldOnce.Do(func() {
		nameLower = make(map[string]string, len(entries))
		for _, e := range entries {
			k := strings.ToLower(e.ID)
			if _, dup := nameLower[k]; !dup {
				nameLower[k] = e.Name
			}
		}
	})
	n, ok := nameLower[strings.ToLower(id)]
	return n, ok
}

// RecipeIDs returns the id of every recipe of the file, sorted.
func RecipeIDs() []string {
	ids := make([]string, 0, len(recipeFile.Recipes))
	for id := range recipeFile.Recipes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
