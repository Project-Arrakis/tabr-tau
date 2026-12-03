// emoteabilitygen writes internal/catalog/emote_no_ability.json, the emote items of the game whose ability is gone, from two things read off the installed client:
// the emote item table and the list of the client's packages.
//
//	<extraction tool> dump 'DT_ItemTableEmotes'      (Dune/Systems/Items/DT_ItemTableEmotes: one JSON file)
//	<extraction tool> list GA_ > ability-packages.txt      (the client's file list, one path per line; only the ability packages are needed)
//	go run ./tools/emoteabilitygen -table <DT_ItemTableEmotes dump> -paths ability-packages.txt -out internal/catalog/emote_no_ability.json
//
// The same inputs give the same file, byte for byte.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	table := flag.String("table", "", "the DT_ItemTableEmotes dump (Dune/Systems/Items)")
	paths := flag.String("paths", "", "the client's package list: one path per line, as the extraction step writes its GA_ list")
	out := flag.String("out", "internal/catalog/emote_no_ability.json", "where to write the file")
	flag.Parse()
	if *table == "" || *paths == "" {
		fmt.Fprintln(os.Stderr, "both -table and -paths are needed")
		os.Exit(2)
	}
	r, err := Generate(*table, *paths)
	if err != nil {
		fmt.Fprintln(os.Stderr, "emoteabilitygen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, r.JSON, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "emoteabilitygen:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", *out)
	fmt.Println(r.Summary())
}
