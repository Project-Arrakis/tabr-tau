// augmentfitgen makes internal/augments/augment-fit-client.json from offline dumps of the game's own tables and data assets (#1360).
//
//	<extraction tool> dump 'DT_BaseItems_Augments|DT_ItemTable_Augments'      (the tables, one folder)
//	<extraction tool> dump 'DA_AUGMENT_'                                       (the augment data assets, one folder)
//	go run ./tools/augmentfitgen -tables <tables folder> -assets <assets folder> -build "Steam build 26983797, game 1.6.0.0" \
//	    -compare internal/augments/augment-compatibility.json
//
// The file says, from the game itself, which items each augment applies to (the ApplicableItems tag query of the augment's data asset), its name and
// how many stat rolls it has. -compare reads the console's older file and prints how far the two agree, so a change of the game that breaks the rules
// is seen when the file is made again.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	tables := flag.String("tables", "", "the folder with the dumps of DT_BaseItems_Augments and DT_ItemTable_Augments")
	assets := flag.String("assets", "", "the folder with the dumps of the DA_AUGMENT_* data assets")
	build := flag.String("build", "", "which game build the dumps are from, written into the file")
	out := flag.String("out", "internal/augments/augment-fit-client.json", "where to write the file")
	compare := flag.String("compare", "", "the console's augment-compatibility.json, to report how far the game's data agrees with it")
	flag.Parse()
	if *tables == "" || *assets == "" || *build == "" {
		fmt.Fprintln(os.Stderr, "-tables, -assets and -build are needed")
		os.Exit(2)
	}
	var old []byte
	if *compare != "" {
		b, err := os.ReadFile(*compare)
		if err != nil {
			fmt.Fprintln(os.Stderr, "augmentfitgen:", err)
			os.Exit(1)
		}
		old = b
	}
	r, err := Generate(Options{Tables: *tables, Assets: *assets, Build: *build, Compare: old})
	if err != nil {
		fmt.Fprintln(os.Stderr, "augmentfitgen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, r.JSON, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "augmentfitgen:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", *out)
	fmt.Print(r.Summary())
}
