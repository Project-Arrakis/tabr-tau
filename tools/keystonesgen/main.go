// keystonesgen writes internal/catalog/keystones.json, the specialization keystones of each of the game's five specializations (their ids, the level the game's track
// lists them at and their names), from offline dumps of the game's own assets.
//
//	<extraction tool> dump <the five DA_*Track assets of Dune/Systems/Specialization, the assets of Dune/Systems/Specialization/Keystones and Dune/Systems/Specialization/GUI>
//	go run ./tools/keystonesgen -dumps <that folder> -out internal/catalog/keystones.json
//
// The folder holds the JSON files the extraction step writes, one per package (named Dune__Systems__Specialization__DA_CombatTrack.json and so on). The same dumps give the same
// file, byte for byte.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	dumps := flag.String("dumps", "", "the folder of extraction-tool output of the specialization assets")
	out := flag.String("out", "internal/catalog/keystones.json", "where to write the file")
	flag.Parse()
	if *dumps == "" {
		fmt.Fprintln(os.Stderr, "-dumps is needed")
		os.Exit(2)
	}
	r, err := Generate(*dumps)
	if err != nil {
		fmt.Fprintln(os.Stderr, "keystonesgen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, r.JSON, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "keystonesgen:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", *out)
	fmt.Println(r.Summary())
}
