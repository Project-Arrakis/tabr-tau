// coldstatsgen writes internal/catalog/cold.json, the cold stats of the game's gear, from offline dumps of two of the game's own data tables.
//
//	<extraction tool> dump '<DT_ClothingColdnessItemTable and DT_ArmorItemTable>'      (the client's assets, one JSON file per package)
//	go run ./tools/coldstatsgen -clothing <DT_ClothingColdnessItemTable dump> -armor <DT_ArmorItemTable dump> -out internal/catalog/cold.json
//
// The same dumps give the same file, byte for byte.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	clothing := flag.String("clothing", "", "the DT_ClothingColdnessItemTable dump (DLC/B1C4/Systems/Coldness)")
	armor := flag.String("armor", "", "the DT_ArmorItemTable dump (Dune/Systems/Items)")
	out := flag.String("out", "internal/catalog/cold.json", "where to write the file")
	flag.Parse()
	if *clothing == "" || *armor == "" {
		fmt.Fprintln(os.Stderr, "both -clothing and -armor are needed")
		os.Exit(2)
	}
	r, err := Generate(*clothing, *armor)
	if err != nil {
		fmt.Fprintln(os.Stderr, "coldstatsgen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, r.JSON, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "coldstatsgen:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", *out)
	fmt.Println(r.Summary())
}
