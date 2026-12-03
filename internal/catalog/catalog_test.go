package catalog

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

// Template ids are spliced into the save, so every one must fit the same pattern the write path accepts (ops.templateRe), or the shape of ops.ampTemplateRe for the three
// Building Sets whose ids the game spells with a literal "&" (#1346): the same characters with single "&" between them, never first, never last, never two in a row.
var (
	idRe    = regexp.MustCompile(`^[A-Za-z0-9_.\-]{1,120}$`)
	ampIDRe = regexp.MustCompile(`^[A-Za-z0-9_.\-]+(?:&[A-Za-z0-9_.\-]+)+$`)
)

// The ids that hold an "&". The write path takes an id with an "&" only when the catalog lists it, so this list is what the write path takes: a fourth one is added here only
// after the paths that take an id have been read again for it (the pull request of #1346 lists them).
var ampersandIDs = map[string]string{
	"MTX_Leto_Chair_&_Desk_pack_Patent":        "Duke Leto's Desk & Chair",
	"MTX_Reception_Light_&_Carpet_pack_Patent": "Reception Hall Light & Carpet Pack",
	"MTX_Wall_Reliefs_&_Artwork_pack_Patent":   "Wall Reliefs & Artwork Pack",
}

func TestCatalogIsSane(t *testing.T) {
	if len(All()) < 2000 {
		t.Fatalf("only %d entries", len(All()))
	}
	seen := map[string]bool{}
	for _, e := range All() {
		if e.ID == "" || e.Name == "" {
			t.Fatalf("empty id or name: %+v", e)
		}
		if strings.Contains(e.ID, "&") {
			if want, ok := ampersandIDs[e.ID]; !ok || e.Name != want || !ampIDRe.MatchString(e.ID) || len(e.ID) > 120 {
				t.Errorf("id %q holds an ampersand and is not one of the three the write path was checked for (name %q)", e.ID, e.Name)
			}
		} else if !idRe.MatchString(e.ID) {
			t.Errorf("id %q does not look like a template id", e.ID)
		}
		if seen[e.ID] {
			t.Errorf("duplicate id %s", e.ID)
		}
		seen[e.ID] = true
	}
	for id := range ampersandIDs {
		if !seen[id] {
			t.Errorf("%s is missing from the catalog", id)
		}
	}
}

func TestKnownNames(t *testing.T) {
	for id, want := range map[string]string{
		"Literjon":                "Literjon",
		"Literjon_T6":             "Literjon Mk6",
		"Decajon":                 "Decaliterjon",
		"HighCapacityLiterjon_06": "Hajra Literjon Mk6",
		"Oil":                     "Fuel Cell",
		"SpicedFuelCell":          "Spice-infused Fuel Cell",
	} {
		if got, ok := Name(id); !ok || got != want {
			t.Errorf("%s: %q %v, want %q", id, got, ok, want)
		}
	}
	if _, ok := Name("NotAnItem"); ok {
		t.Error("an unknown id must not be found")
	}
}

func TestFirstEntryWinsAndNamesResolve(t *testing.T) {
	// items.json has no duplicate ids, but Name must still be deterministic if one is ever added.
	for _, e := range All() {
		if n, ok := Name(e.ID); !ok || n != e.Name {
			t.Fatalf("%s: %q %v", e.ID, n, ok)
		}
	}
}

func TestMaxStack(t *testing.T) {
	for id, want := range map[string]int64{"SpicedFuelCell": 500, "AluminiumBar": 500, "SpiceSand": 2500, "Literjon": 1} {
		if got, ok := MaxStack(id); !ok || got != want {
			t.Errorf("%s: %d %v, want %d", id, got, ok, want)
		}
	}
	if _, ok := MaxStack("NotAnItem"); ok {
		t.Error("an unknown id has no stack size")
	}
	for id, n := range stacks {
		if n < 2 {
			t.Errorf("%s: only items that stack are listed, got %d", id, n)
		}
	}
}

// The two datasets taken from the game's own tables must say where they come from (audit GRC-6): the provenance file names both and carries
// their real sizes, so a refresh of either file cannot leave the notice describing the old one.
func TestProvenanceDescribesTheGameTableDatasets(t *testing.T) {
	b, err := os.ReadFile("PROVENANCE.md")
	if err != nil {
		t.Fatal(err)
	}
	p := string(b)
	ids := map[string]bool{}
	entries := 0
	for _, list := range unlocks {
		for _, id := range list {
			ids[id] = true
			entries++
		}
	}
	for _, want := range []string{
		"`stacks.json`", "`customization_unlocks.json`",
		fmt.Sprintf("For %d item template ids", len(stacks)),
		fmt.Sprintf("For %d cosmetic item template ids", len(unlocks)),
		fmt.Sprintf("%d entries, %d distinct ids", entries, len(ids)),
	} {
		if !strings.Contains(p, want) {
			t.Errorf("PROVENANCE.md does not contain %q; update it with the data", want)
		}
	}
}

func TestVolume(t *testing.T) {
	// values the game's tables give, which the Dune Docker console's own measured values for its volume-tracked items also give (103 of its 106 agree)
	for id, want := range map[string]float64{"Mouse_Corpse": 5, "FuelCanister": 2, "AluminiumBar": 0.7, "AzuriteOre": 0.2, "Silicone": 0.1, "DuraluminumRod": 0.9, "T6ResourceB": 0.5, "WindTurbineLubricant2": 0.2, "T6Machinery": 0.1} {
		if got, ok := Volume(id); !ok || got != want {
			t.Errorf("%s: %v %v, want %v", id, got, ok, want)
		}
	}
	// an item the game lists with no volume is known to take none; an id the tables do not list, and one they list twice with two sizes, is unknown
	if v, ok := Volume("MTX_SardaukarFightingDummy_Patent"); !ok || v != 0 {
		t.Errorf("zero volume: %v %v", v, ok)
	}
	for _, id := range []string{"NotAnItem", "Thumper", "D_Turret", "Stilltent"} {
		if _, ok := Volume(id); ok {
			t.Errorf("%s must be unknown", id)
		}
	}
	if len(volumes) < 4000 {
		t.Errorf("only %d volumes", len(volumes))
	}
	for id, v := range volumes {
		if v < 0 || v > 1000 || id == "" {
			t.Errorf("odd entry %q = %v", id, v)
		}
	}
}

// PROVENANCE.md states how many volumes there are and how many are above zero; it must stay true.
func TestVolumesProvenanceSizesMatch(t *testing.T) {
	b, err := os.ReadFile("PROVENANCE.md")
	if err != nil {
		t.Fatal(err)
	}
	nonzero := 0
	for _, v := range volumes {
		if v > 0 {
			nonzero++
		}
	}
	text := strings.ReplaceAll(string(b), ",", "")
	for _, want := range []string{fmt.Sprintf("For %d item template ids the volume of one unit", len(volumes)), fmt.Sprintf("%d are above 0", nonzero)} {
		if !strings.Contains(text, want) {
			t.Errorf("PROVENANCE.md does not say %q", want)
		}
	}
}

// The 51 ids #1367 took out of the catalog keep the answer they had: an item of the game's tables (a volumes.json row) that is in no stacks.json row holds one per slot, so give,
// a stack edit and a base import stay capped for an item of one of them that is in a save. An id the tables do not list is still unknown (#1434).
func TestMaxStackOfAnIdRemovedFromTheCatalogStaysOne(t *testing.T) {
	const removed = "Combat_Heavy_B1C4_Unique_Top1" // out of items.json by #1367; has a volumes.json row, none in stacks.json
	if _, ok := Name(removed); ok {
		t.Fatalf("%s is expected to be out of the catalog; the test's premise is wrong", removed)
	}
	if _, ok := Volume(removed); !ok {
		t.Fatalf("%s is expected in the game's item tables (volumes.json); the test's premise is wrong", removed)
	}
	if n, ok := MaxStack(removed); !ok || n != 1 {
		t.Errorf("%s: %d %v, want 1 true", removed, n, ok)
	}
	// one that stacks keeps the table's number although it is out of the catalog
	if n, ok := MaxStack("EventChoamCargo"); !ok || n < 2 {
		t.Errorf("EventChoamCargo: %d %v, want its stacks.json size", n, ok)
	}
	for id := range volumes {
		if _, ok := MaxStack(id); !ok {
			t.Errorf("%s is in the game's tables and has no stack size", id)
		}
	}
}

// The notes on the 51 ids #1367 removed name the four that are in stacks.json and keep their stack size, and do not say that none of them is (#1435).
func TestProvenanceNamesTheRemovedIdsThatKeepAStackSize(t *testing.T) {
	b, err := os.ReadFile("PROVENANCE.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	if strings.Contains(doc, "none is in `stacks.json`") {
		t.Error("PROVENANCE.md says none of the removed ids is in stacks.json")
	}
	// the three ids #1344 removed: all keep a volumes.json row, only B1C4_Unique_Consumable keeps a stacks.json row
	for _, id := range []string{"B1C4_Unique_Consumable", "HoltzmanShieldActiveDrain_Unique_B1C4_1", "Heatsource"} {
		_, inStacks := stacks[id]
		if _, inVolumes := Volume(id); !inVolumes || inStacks != (id == "B1C4_Unique_Consumable") {
			t.Errorf("%s: volumes row %v, stacks row %v: the notes on the three removed in #1344 are wrong", id, inVolumes, inStacks)
		}
	}
	if strings.Contains(doc, "Their rows stay in `stacks.json` and `volumes.json`") {
		t.Error("PROVENANCE.md says all three ids removed in #1344 keep a stacks.json row")
	}
	for _, id := range []string{"EventChoamCargo", "OrnithopterScannerDirectionalAbility", "OrnithopterScannerOmniAbility", "SandbikeScannerDirectionalAbility"} {
		if _, ok := byID[id]; ok {
			t.Errorf("%s is expected to be out of the catalog; the test's premise is wrong", id)
		}
		if n, ok := stacks[id]; !ok || n < 2 {
			t.Errorf("%s: the notes say it is in stacks.json, the data has %d %v", id, n, ok)
		}
		if !strings.Contains(doc, "`"+id+"`") {
			t.Errorf("PROVENANCE.md does not name %s as a removed id that keeps its stack size", id)
		}
	}
}
