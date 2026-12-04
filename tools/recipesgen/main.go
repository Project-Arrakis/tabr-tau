// recipesgen writes internal/catalog/recipes.json, the game's crafting recipes with their outcome item, production types, item tags, crafting categories and research tree
// membership, from offline dumps of the game's own files (what the file holds and the rules are in generate.go).
//
//	go run ./tools/recipesgen -recipes <recipe table output> -items <folder of the DT_BaseItems_* dumps> -categories <folder with DA_PersonalCraftingCategoryTree and DA_Category_*> \
//	    -tree <folder of the TechTreeNodes dumps> -build "<build>" -read <YYYY-MM-DD> -out internal/catalog/recipes.json
//
// The same dumps give the same file, byte for byte.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	var o Options
	flag.StringVar(&o.Recipes, "recipes", "", "the recipe table, read with the extraction tool's recipe verb (a JSON file with rows, readerWarnings and records)")
	flag.StringVar(&o.Items, "items", "", "the folder with the DT_BaseItems_* and CDT_BaseItems dumps")
	flag.StringVar(&o.Categories, "categories", "", "the folder with the DA_PersonalCraftingCategoryTree and DA_Category_* dumps")
	flag.StringVar(&o.Tree, "tree", "", "the folder with the research tree node dumps (TechTreeNodes)")
	flag.StringVar(&o.Build, "build", "", "the game build the dumps were read from")
	flag.StringVar(&o.Read, "read", "", "the date they were read (YYYY-MM-DD)")
	out := flag.String("out", "internal/catalog/recipes.json", "where to write the file")
	flag.Parse()
	if o.Recipes == "" || o.Items == "" || o.Categories == "" || o.Tree == "" || o.Build == "" || o.Read == "" {
		fmt.Fprintln(os.Stderr, "all of -recipes -items -categories -tree -build -read are needed")
		os.Exit(2)
	}
	r, err := Generate(o)
	if err != nil {
		fmt.Fprintln(os.Stderr, "recipesgen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, r.JSON, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "recipesgen:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", *out)
	fmt.Println(r.Summary())
}
