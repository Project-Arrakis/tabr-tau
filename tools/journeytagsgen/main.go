// journeytagsgen adds the journeys and contracts of a game update to internal/journey/journey-tags.json from offline dumps of the game's own assets.
//
//	<extraction tool> dump '<the DA_SQ_, DA_MQ_, DA_FQ_, DA_DLC_, DA_LDR_ and DA_CT_ assets>'      (the client's assets, one JSON file per package)
//	go run ./tools/journeytagsgen -dumps <that folder> -cards DA_SQ_PolarCap,DA_SQ_WaterWars,DA_FQ_ClimbTheRanks -contract-prefix DA_CT_PolarCap_
//
// It only adds. A name, child list or tag set the catalog already has is kept as it is (a difference is reported), a story journey gets names, the
// order of its nodes and the tags its nodes set, a Landsraad journey (DA_LDR_*) gets the tags its nodes set only (as the catalog's own Landsraad
// journeys have), and a contract gets the tags the game sets when it completes. A node the dump gives no name or tags for is not added, so tau shows
// its id and counts no tags, as before.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	dumps := flag.String("dumps", "", "the folder of extraction-tool output of the client's DA_* assets")
	in := flag.String("in", "internal/journey/journey-tags.json", "the catalog to read")
	out := flag.String("out", "", "where to write the new catalog (default: the -in file)")
	cards := flag.String("cards", "", "comma-separated journey cards to add or extend")
	added := flag.String("added", "", "also write the list of everything added, as JSON (the test of internal/journey takes it out again)")
	prefix := flag.String("contract-prefix", "", "add the contracts whose id starts with this and that the catalog lacks")
	flag.Parse()
	if *dumps == "" || (*cards == "" && *prefix == "") {
		fmt.Fprintln(os.Stderr, "-dumps and at least one of -cards and -contract-prefix are needed")
		os.Exit(2)
	}
	if *out == "" {
		*out = *in
	}
	existing, err := os.ReadFile(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "journeytagsgen:", err)
		os.Exit(1)
	}
	var list []string
	for _, c := range strings.Split(*cards, ",") {
		if c = strings.TrimSpace(c); c != "" {
			list = append(list, c)
		}
	}
	r, err := Generate(Options{Existing: existing, Dumps: *dumps, Cards: list, ContractPrefix: *prefix})
	if err != nil {
		fmt.Fprintln(os.Stderr, "journeytagsgen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, r.JSON, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "journeytagsgen:", err)
		os.Exit(1)
	}
	if *added != "" {
		b, err := json.MarshalIndent(r.Manifest, "", "  ")
		if err == nil {
			err = os.WriteFile(*added, append(b, '\n'), 0o644)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "journeytagsgen:", err)
			os.Exit(1)
		}
	}
	fmt.Println("wrote", *out)
	fmt.Print(r.Summary())
}
