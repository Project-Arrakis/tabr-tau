package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	items := flag.String("items", "", "the folder with the DT_BaseItems_* dumps (pakread dumpassets 'DT_BaseItems|CDT_BaseItems')")
	cust := flag.String("customizations", "", "the DT_ItemTableCustomizations dump")
	out := flag.String("out", "internal/catalog", "the folder to write stacks.json, volumes.json and customization_unlocks.json into")
	flag.Parse()
	if *items == "" || *cust == "" {
		fmt.Fprintln(os.Stderr, "both -items and -customizations are needed")
		os.Exit(2)
	}
	r, err := Generate(*items, *cust)
	if err != nil {
		fmt.Fprintln(os.Stderr, "itemtablesgen:", err)
		os.Exit(1)
	}
	for name, b := range map[string][]byte{"volumes.json": r.Volumes, "stacks.json": r.Stacks, "customization_unlocks.json": r.Unlocks} {
		if err := os.WriteFile(filepath.Join(*out, name), b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "itemtablesgen:", err)
			os.Exit(1)
		}
	}
	fmt.Println("wrote the three files into", *out)
	fmt.Println(r.Summary())
}
