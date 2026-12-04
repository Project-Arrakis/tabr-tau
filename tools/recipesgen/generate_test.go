package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

type m = map[string]any

// essentialsFilter is an ItemFilter: a dictionary and the token stream of ANY( ANY(tags 0..n-1 of the first group), ALL(the two tags that follow) ).
func essentialsFilter() m {
	return m{"TagDictionary": []m{{"TagName": "Items.Ammo"}, {"TagName": "Items.Consumables"}, {"TagName": "LootTier.0"}, {"TagName": "Items.Holsters.MeleeWeapons.Knife"}},
		// version 0, root present; ANY of 2 expressions: [ANY of 2 tags (0, 1)] and [ALL of 2 tags (2, 3)]
		"QueryTokenStream": []int{0, 1, 4, 2, 1, 2, 0, 1, 2, 2, 2, 3}}
}

func combatFilter() m {
	return m{"TagDictionary": []m{{"TagName": "Items.Holsters.RangedWeapons"}, {"TagName": "Items.Ammo.Light"}}, "QueryTokenStream": []int{0, 1, 1, 2, 0, 1}}
}

type world struct{ recipes, items, cats, tree string }

// A game with six recipes: a gun (Combat), a pistol that carries a tag of Essentials and one of Combat, a refinery bar (in no category), a retired item no base item table lists and a recipe with no
// outcome. Two tables list the same item with different tags, the later one in the composite's order is taken.
func build(t *testing.T, mutate func(w *world)) world {
	t.Helper()
	root := t.TempDir()
	w := world{recipes: filepath.Join(root, "recipes.json"), items: filepath.Join(root, "items"), cats: filepath.Join(root, "cats"), tree: filepath.Join(root, "tree")}
	rec := func(row string, stations []string, items ...string) m {
		out := []m{}
		for _, it := range items {
			out = append(out, m{"item": it, "amount": 1})
		}
		return m{"row": row, "stations": stations, "outcome": out, "ingredients": []m{{"item": "ScrapMetal", "amount": 3}}}
	}
	records := []m{
		rec("RifleRecipe", []string{"WeaponsFabricator"}, "Rifle"),
		rec("Pistol_Recipe", []string{"Personal", "Fabricator"}, "Pistol"),
		rec("BarRecipe", []string{"MediumOreRefinery"}, "Bar"),
		rec("OldRecipe", []string{"Fabricator"}, "RetiredThing"),
		rec("WaterRecipe", []string{"IceRefinery"}),
		rec("Moved_Recipe", []string{"Fabricator"}, "Moved"),
	}
	writeJSON(t, w.recipes, m{"source": "x", "rows": len(records), "readerWarnings": 0, "records": records})

	row := func(tags ...string) m { return m{"StaticData": m{"ItemTags": tags}} }
	writeJSON(t, filepath.Join(w.items, "Dune__Systems__Items__BaseItems__DT_BaseItems_Weapons.json"), []m{{"Name": "DT_BaseItems_Weapons", "Rows": m{
		"Rifle":  row("Items.Holsters.RangedWeapons.Light.Rifle", "LootTier.1"),
		"Pistol": row("Items.Holsters.RangedWeapons.Light.Pistol", "Items.Ammo.Light"),
		"Moved":  row("Items.Holsters.RangedWeapons.Light.Rifle"),
	}}})
	writeJSON(t, filepath.Join(w.items, "Dune__Systems__Items__BaseItems__DT_BaseItems_Resources.json"), []m{{"Name": "DT_BaseItems_Resources", "Rows": m{
		"Bar":   row("Items.RefinedResources.Metal"),
		"Moved": row("Items.Consumables"),
	}}})
	// the composite lists Resources after Weapons, so "Moved" is a consumable
	writeJSON(t, filepath.Join(w.items, "Dune__Systems__Items__CDT_BaseItems.json"), []m{{"Name": "CDT_BaseItems", "Properties": m{"ParentTables": []m{
		{"ObjectName": "DataTable'DT_BaseItems_Weapons'"}, {"ObjectName": "DataTable'DT_BaseItems_Resources'"}}}}})

	writeJSON(t, filepath.Join(w.cats, "Dune__GUI__Data__ItemCategories__DA_PersonalCraftingCategoryTree.json"), []m{{"Name": "DA_PersonalCraftingCategoryTree", "Properties": m{"SubCategories": []m{
		{"ObjectName": "ItemFabricatorCategoryData'DA_Category_Essentials'"}, {"ObjectName": "ItemFabricatorCategoryData'DA_Category_Combat'"}}}}})
	writeJSON(t, filepath.Join(w.cats, "Dune__GUI__Data__ItemCategories__Categories__DA_Category_Essentials.json"), []m{{"Name": "DA_Category_Essentials", "Properties": m{"ItemFilter": essentialsFilter()}}})
	writeJSON(t, filepath.Join(w.cats, "Dune__GUI__Data__ItemCategories__Categories__DA_Category_Combat.json"), []m{{"Name": "DA_Category_Combat", "Properties": m{"ItemFilter": combatFilter()}}})
	// a decoy: another asset whose name ends the same way must not be taken for the category
	writeJSON(t, filepath.Join(w.cats, "Dune__GUI__Data__ItemCategories__Categories__DA_Category_Augment_Combat.json"), []m{{"Name": "DA_Category_Augment_Combat", "Properties": m{"ItemFilter": essentialsFilter()}}})

	node := func(name, typ string, props m) {
		writeJSON(t, filepath.Join(w.tree, "Dune__Systems__TechKnowledge__Data__TechTreeNodes__Combat__"+name+".json"), []m{{"Type": typ, "Name": name, "Properties": props}})
	}
	node("DA_REC_Rifle", "TechTreeNodeDataRecipe", m{"m_RecipeID": m{"Name": "riflerecipe"}}) // the case differs from the table's row
	node("DA_REC_Gone", "TechTreeNodeDataRecipe", m{"m_RecipeID": m{"Name": "GoneRecipe"}})   // no such row in the table
	node("DA_BLD_Thing", "TechTreeNodeDataBuildable", m{"m_BuildableSet": "Thing_Patent"})
	node("DA_GRP_Thing", "TechTreeNodeDataGroup", m{})
	if mutate != nil {
		mutate(&w)
	}
	return w
}

func gen(w world) (*Result, error) {
	return Generate(Options{Recipes: w.recipes, Items: w.items, Categories: w.cats, Tree: w.tree, Build: "Steam build 1 (game 9)", Read: "2026-01-02"})
}

func TestGenerateRules(t *testing.T) {
	r, err := gen(build(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"build":"Steam build 1 (game 9)","read":"2026-01-02","categories":["Essentials","Combat"],"recipes":{
"BarRecipe":{"outcome":["Bar"],"stations":["MediumOreRefinery"],"tags":["Items.RefinedResources.Metal"]},
"Moved_Recipe":{"outcome":["Moved"],"stations":["Fabricator"],"tags":["Items.Consumables"],"categories":["Essentials"]},
"OldRecipe":{"outcome":["RetiredThing"],"stations":["Fabricator"]},
"Pistol_Recipe":{"outcome":["Pistol"],"stations":["Personal","Fabricator"],"tags":["Items.Holsters.RangedWeapons.Light.Pistol","Items.Ammo.Light"],"categories":["Essentials","Combat"]},
"RifleRecipe":{"outcome":["Rifle"],"stations":["WeaponsFabricator"],"tags":["Items.Holsters.RangedWeapons.Light.Rifle","LootTier.1"],"categories":["Combat"],"tree":true},
"WaterRecipe":{"stations":["IceRefinery"]}
}}
`
	if string(r.JSON) != want {
		t.Errorf("file =\n%s\nwant\n%s", r.JSON, want)
	}
	if !json.Valid(r.JSON) {
		t.Error("the file is not valid JSON")
	}
	if r.Recipes != 6 || r.NoOutcome != 1 || r.OutcomeNotInTables != 1 || r.NoCategory != 3 || r.Multiple != 1 || r.InTree != 1 || r.TreeNotInTable != 1 {
		t.Errorf("counts = %+v", r)
	}
	if len(r.TagConflicts) != 1 || r.TagConflicts[0] != "Moved" {
		t.Errorf("conflicts = %v", r.TagConflicts)
	}
	// the same dumps give the same bytes again
	r2, err := gen(build(t, nil))
	if err != nil || string(r2.JSON) != string(r.JSON) {
		t.Errorf("a second run differs: %v", err)
	}
	if !strings.Contains(r.Summary(), "6 recipes (1 in the research tree, 1 research nodes name a recipe the table lacks)") {
		t.Errorf("summary = %s", r.Summary())
	}
}

// The categories are the game's: an item's tags are matched by the engine's rule, a tag also satisfies its parent tags and nothing else.
func TestQueryMatchesLikeTheEngine(t *testing.T) {
	e, err := parseQuery(filter{TagDictionary: []struct {
		TagName string `json:"TagName"`
	}{{"Items.Ammo"}, {"Items.Consumables"}, {"LootTier.0"}, {"Items.Holsters.MeleeWeapons.Knife"}}, QueryTokenStream: []int{0, 1, 4, 2, 1, 2, 0, 1, 2, 2, 2, 3}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		tags []string
		want bool
	}{
		{[]string{"Items.Ammo.Light"}, true},                           // a child of a listed tag
		{[]string{"Items.AmmoBox"}, false},                             // not a child: only a "." starts a child
		{[]string{"Items.Holsters.MeleeWeapons.Knife.Kindjal"}, false}, // the second group needs both of its tags
		{[]string{"Items.Holsters.MeleeWeapons.Knife.Kindjal", "LootTier.0"}, true},
		{[]string{"LootTier.0"}, false},
		{nil, false},
	} {
		if got := e.eval(c.tags); got != c.want {
			t.Errorf("%v: %v, want %v", c.tags, got, c.want)
		}
	}
	// the three kinds of tag expression and of expression expression, and a query with no root
	dict := []struct {
		TagName string `json:"TagName"`
	}{{"A"}, {"B"}}
	for _, c := range []struct {
		stream []int
		tags   []string
		want   bool
	}{
		{[]int{0, 1, 1, 2, 0, 1}, []string{"B"}, true},  // any tag
		{[]int{0, 1, 2, 2, 0, 1}, []string{"B"}, false}, // all tags
		{[]int{0, 1, 2, 2, 0, 1}, []string{"A", "B"}, true},
		{[]int{0, 1, 3, 2, 0, 1}, []string{"C"}, true}, // no tag
		{[]int{0, 1, 3, 2, 0, 1}, []string{"A"}, false},
		{[]int{0, 1, 5, 1, 1, 1, 0}, []string{"A"}, true},  // all expressions: one, any of A
		{[]int{0, 1, 6, 1, 1, 1, 0}, []string{"A"}, false}, // no expression
		{[]int{0, 1, 6, 1, 1, 1, 0}, []string{"B"}, true},
		{[]int{0, 0}, []string{"A"}, false}, // no root expression matches nothing
	} {
		e, err := parseQuery(filter{TagDictionary: dict, QueryTokenStream: c.stream})
		if err != nil {
			t.Errorf("%v: %v", c.stream, err)
			continue
		}
		if got := e.eval(c.tags); got != c.want {
			t.Errorf("%v on %v: %v, want %v", c.stream, c.tags, got, c.want)
		}
	}
}

func TestQueryRefusesWhatItCannotRead(t *testing.T) {
	dict := []struct {
		TagName string `json:"TagName"`
	}{{"A"}}
	for name, stream := range map[string][]int{
		"empty":               {},
		"another version":     {1, 1, 1, 1, 0},
		"bad root flag":       {0, 2, 1, 1, 0},
		"ends early":          {0, 1, 1, 2, 0},
		"index outside":       {0, 1, 1, 1, 5},
		"negative index":      {0, 1, 1, 1, -1},
		"unknown kind":        {0, 1, 9, 1, 0},
		"tokens left over":    {0, 1, 1, 1, 0, 7},
		"root flag 0, tokens": {0, 0, 1},
		"negative count":      {0, 1, 1, -1},
		"sub expression ends": {0, 1, 4, 2, 1, 1, 0},
	} {
		if _, err := parseQuery(filter{TagDictionary: dict, QueryTokenStream: stream}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestGenerateRefusesWhatItCannotTrust(t *testing.T) {
	for name, mutate := range map[string]func(w *world){
		"reader warnings": func(w *world) {
			writeJSON(t, w.recipes, m{"rows": 1, "readerWarnings": 2, "records": []m{{"row": "A", "outcome": []m{}}}})
		},
		"rows and records disagree": func(w *world) {
			writeJSON(t, w.recipes, m{"rows": 5, "readerWarnings": 0, "records": []m{{"row": "A"}}})
		},
		"two rows differing in case": func(w *world) {
			writeJSON(t, w.recipes, m{"rows": 2, "readerWarnings": 0, "records": []m{{"row": "A_Recipe"}, {"row": "a_recipe"}}})
		},
		"a row with no name": func(w *world) {
			writeJSON(t, w.recipes, m{"rows": 1, "readerWarnings": 0, "records": []m{{"row": ""}}})
		},
		"no recipe table": func(w *world) { w.recipes = filepath.Join(w.recipes, "missing") },
		"a parent table with no dump": func(w *world) {
			if err := os.Remove(filepath.Join(w.items, "Dune__Systems__Items__BaseItems__DT_BaseItems_Resources.json")); err != nil {
				t.Fatal(err)
			}
		},
		"a dump the composite does not list": func(w *world) {
			writeJSON(t, filepath.Join(w.items, "Dune__Systems__Items__BaseItems__DT_BaseItems_Extra.json"), []m{{"Name": "DT_BaseItems_Extra", "Rows": m{}}})
		},
		"no composite": func(w *world) {
			if err := os.Remove(filepath.Join(w.items, "Dune__Systems__Items__CDT_BaseItems.json")); err != nil {
				t.Fatal(err)
			}
		},
		"no category tree": func(w *world) {
			if err := os.Remove(filepath.Join(w.cats, "Dune__GUI__Data__ItemCategories__DA_PersonalCraftingCategoryTree.json")); err != nil {
				t.Fatal(err)
			}
		},
		"a category with no dump": func(w *world) {
			if err := os.Remove(filepath.Join(w.cats, "Dune__GUI__Data__ItemCategories__Categories__DA_Category_Combat.json")); err != nil {
				t.Fatal(err)
			}
		},
		"a category with a bad query": func(w *world) {
			writeJSON(t, filepath.Join(w.cats, "Dune__GUI__Data__ItemCategories__Categories__DA_Category_Combat.json"),
				[]m{{"Name": "DA_Category_Combat", "Properties": m{"ItemFilter": m{"TagDictionary": []m{{"TagName": "A"}}, "QueryTokenStream": []int{0, 1, 1, 1, 9}}}}})
		},
		"a category with no filter": func(w *world) {
			writeJSON(t, filepath.Join(w.cats, "Dune__GUI__Data__ItemCategories__Categories__DA_Category_Combat.json"), []m{{"Name": "DA_Category_Combat", "Properties": m{}}})
		},
		"no research tree nodes": func(w *world) {
			if err := os.RemoveAll(w.tree); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(w.tree, 0o700); err != nil {
				t.Fatal(err)
			}
		},
		"a recipe node with no recipe": func(w *world) {
			writeJSON(t, filepath.Join(w.tree, "Dune__Systems__TechKnowledge__Data__TechTreeNodes__X__DA_REC_Bad.json"), []m{{"Type": "TechTreeNodeDataRecipe", "Properties": m{}}})
		},
		"a research node of a type this does not know": func(w *world) {
			writeJSON(t, filepath.Join(w.tree, "Dune__Systems__TechKnowledge__Data__TechTreeNodes__X__DA_REC_Renamed.json"),
				[]m{{"Type": "TechTreeNodeDataRecipeV2", "Name": "DA_REC_Renamed", "Properties": m{"m_RecipeID": m{"Name": "RifleRecipe"}}}})
		},
		"a second recipe node in one dump": func(w *world) {
			writeJSON(t, filepath.Join(w.tree, "Dune__Systems__TechKnowledge__Data__TechTreeNodes__X__DA_REC_Two.json"), []m{
				{"Type": "TechTreeNodeDataRecipe", "Name": "DA_REC_Two", "Properties": m{"m_RecipeID": m{"Name": "Pistol_Recipe"}}},
				{"Type": "TechTreeNodeDataRecipe", "Name": "DA_REC_Three", "Properties": m{"m_RecipeID": m{"Name": "BarRecipe"}}}})
		},
		"two rows of one item table differing only in case": func(w *world) {
			writeJSON(t, filepath.Join(w.items, "Dune__Systems__Items__BaseItems__DT_BaseItems_Weapons.json"), []m{{"Name": "DT_BaseItems_Weapons", "Rows": m{
				"Rifle": m{"StaticData": m{"ItemTags": []string{"A"}}}, "rifle": m{"StaticData": m{"ItemTags": []string{"B"}}}}}})
		},
		"two dumps of one item table": func(w *world) {
			writeJSON(t, filepath.Join(w.items, "Copy__DT_BaseItems_Weapons.json"), []m{{"Name": "DT_BaseItems_Weapons", "Rows": m{}}})
		},
	} {
		if _, err := gen(build(t, mutate)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// The game finds an item by its id without regard to case, and the recipe table writes two of its outcome ids in another case than the item table's row: the item's tags and
// categories are found all the same, and the file keeps the item table's spelling.
func TestGenerateFindsAnItemWithoutRegardToCase(t *testing.T) {
	w := build(t, func(w *world) {
		writeJSON(t, w.recipes, m{"rows": 2, "readerWarnings": 0, "records": []m{
			{"row": "RifleRecipe", "stations": []string{"WeaponsFabricator"}, "outcome": []m{{"item": "rifle", "amount": 1}}},
			{"row": "Both_Recipe", "stations": []string{"Fabricator"}, "outcome": []m{{"item": "PISTOL", "amount": 1}, {"item": "bar", "amount": 1}}},
		}})
	})
	r, err := gen(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"RifleRecipe":{"outcome":["Rifle"],"stations":["WeaponsFabricator"],"tags":["Items.Holsters.RangedWeapons.Light.Rifle","LootTier.1"],"categories":["Combat"],"tree":true}`,
		`"Both_Recipe":{"outcome":["Pistol","Bar"],"stations":["Fabricator"],"tags":["Items.Holsters.RangedWeapons.Light.Pistol","Items.Ammo.Light"],"categories":["Essentials","Combat"]}`,
	} {
		if !strings.Contains(string(r.JSON), want) {
			t.Errorf("the file lacks %s:\n%s", want, r.JSON)
		}
	}
	if r.OutcomeNotInTables != 0 {
		t.Errorf("%d outcomes not found in the item tables", r.OutcomeNotInTables)
	}
}

// A tag name is compared without regard to case, as the engine's names are.
func TestHasTagIgnoresCase(t *testing.T) {
	for _, c := range []struct {
		set  []string
		tag  string
		want bool
	}{
		{[]string{"items.ammo.light"}, "Items.Ammo", true},
		{[]string{"Items.Ammo"}, "ITEMS.AMMO", true},
		{[]string{"Items.AmmoBox"}, "Items.Ammo", false},
		{[]string{"Items"}, "Items.Ammo", false},
		{nil, "Items", false},
	} {
		if got := hasTag(c.set, c.tag); got != c.want {
			t.Errorf("hasTag(%v, %q) = %v, want %v", c.set, c.tag, got, c.want)
		}
	}
}

// A message about a wrong value does not end in "<nil>" when there is no error behind it.
func TestRefusalsDoNotPrintNil(t *testing.T) {
	_, err := gen(build(t, func(w *world) {
		writeJSON(t, filepath.Join(w.tree, "Dune__Systems__TechKnowledge__Data__TechTreeNodes__X__DA_REC_Bad.json"), []m{{"Type": "TechTreeNodeDataRecipe", "Properties": m{}}})
	}))
	if err == nil || strings.Contains(err.Error(), "nil") {
		t.Errorf("error = %v", err)
	}
	_, err = parseQuery(filter{QueryTokenStream: []int{1, 1}})
	if err == nil || strings.Contains(err.Error(), "nil") {
		t.Errorf("error = %v", err)
	}
}
