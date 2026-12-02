package journey

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The data of game 1.6.0.0 (build 26983797) was added to journey-tags.json by tools/journeytagsgen from the game's own assets (#1361).
// testdata/added-1-6-0.json is the generator's list of everything it added.

type added struct {
	Aliases         []string            `json:"journey_aliases"`
	NodeTags        []string            `json:"journey_node_tags"`
	NewParents      []string            `json:"journey_children_new_parents"`
	Extended        map[string][]string `json:"journey_children_extended"`
	Roots           []string            `json:"journey_children_roots"`
	Contracts       []string            `json:"contract_tags"`
	ContractAliases []string            `json:"contract_aliases"`
}

func loadAdded(t *testing.T) added {
	t.Helper()
	b, err := os.ReadFile("testdata/added-1-6-0.json")
	if err != nil {
		t.Fatal(err)
	}
	var a added
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatal(err)
	}
	return a
}

// sha256 of the catalog as it was before 1.6.0.0 (git blob 62bd7f08), read as JSON and written with sorted keys, so the layout does not matter.
const catalogBefore1600 = "6efec4ff11157e1e594df4684e8241db01aec1696e18200ae0b16fc3b7c83787"

// sha256 of the whole catalog as it is with the 1.6.0.0 additions, read the same way: it pins their values (names, order of children, tags), which the
// comparison above takes out before it hashes. A change to the file that is meant is made with tools/journeytagsgen and this hash is updated with it.
const catalogWith1600 = "4191c9bf84c50207893a241d3ec017dd450116cb0ac43f57f5232141eb2ff3bc"

func canonical(t *testing.T, doc map[string]any) string {
	t.Helper()
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func without(list []any, drop map[string]bool) []any {
	out := make([]any, 0, len(list))
	for _, v := range list {
		if s, _ := v.(string); !drop[s] {
			out = append(out, v)
		}
	}
	return out
}

func set(ids []string) map[string]bool {
	m := make(map[string]bool, len(ids))
	for _, id := range ids {
		m[id] = true
	}
	return m
}

// Everything but the additions is exactly what it was: take the generator's list of additions out and the file is the one before 1.6.0.0.
func TestCatalogOnlyGainedEntries(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	a := loadAdded(t)
	for list, ids := range map[string][]string{
		"journey_aliases": a.Aliases, "journey_node_tags": a.NodeTags, "contract_tags": a.Contracts, "contract_aliases": a.ContractAliases,
	} {
		m := doc[list].(map[string]any)
		for _, id := range ids {
			if _, ok := m[id]; !ok {
				t.Fatalf("%s: added id %q is not in the file", list, id)
			}
			delete(m, id)
		}
	}
	children := doc["journey_children"].(map[string]any)
	for _, id := range a.NewParents {
		if _, ok := children[id]; !ok {
			t.Fatalf("journey_children: added parent %q is not in the file", id)
		}
		delete(children, id)
	}
	for parent, kids := range a.Extended {
		children[parent] = without(children[parent].([]any), set(kids))
	}
	children[""] = without(children[""].([]any), set(a.Roots))
	if got := canonical(t, doc); got != catalogBefore1600 {
		t.Errorf("with the 1.6.0.0 additions taken out the catalog is not the one before (sha256 %s): an existing entry changed", got)
	}
}

// No id twice in a list: a JSON object with a repeated key loads as the last one and hides the first.
func TestNoDuplicateIds(t *testing.T) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, _ := dec.Token(); tok != json.Delim('{') {
		t.Fatal("not an object")
	}
	for dec.More() {
		name, _ := dec.Token()
		seen := map[string]bool{}
		if tok, _ := dec.Token(); tok != json.Delim('{') {
			t.Fatalf("%v is not an object", name)
		}
		for dec.More() {
			k, _ := dec.Token()
			id, _ := k.(string)
			if seen[id] {
				t.Errorf("%v: %q twice", name, id)
			}
			seen[id] = true
			var skip json.RawMessage
			if err := dec.Decode(&skip); err != nil {
				t.Fatal(err)
			}
		}
		dec.Token() // }
	}
}

// the 25 contracts of the Polar Cap (the game's DA_CT_PolarCap_* assets)
var polarCapContracts = []string{
	"DA_CT_PolarCap_CairnHouse_1", "DA_CT_PolarCap_CairnHouse_2",
	"DA_CT_PolarCap_Chingo1_BareShelves", "DA_CT_PolarCap_Chingo2_Grounded", "DA_CT_PolarCap_Chingo3_HiredHands",
	"DA_CT_PolarCap_Chingo4_ListeningPost", "DA_CT_PolarCap_Chingo5_IceMining",
	"DA_CT_PolarCap_Cyro_KillCaptainOfTheGuard",
	"DA_CT_PolarCap_Esope_1_PriceOfFreedom", "DA_CT_PolarCap_Esope_1_PriceOfFreedom_KillEmersyn",
	"DA_CT_PolarCap_Esope_1_PriceOfFreedom_KillJustinia", "DA_CT_PolarCap_Esope_1_PriceOfFreedom_KillRashida",
	"DA_CT_PolarCap_Esope_1_PriceOfFreedom_KillWijs", "DA_CT_PolarCap_Esope_2_PriceOfFreedom_Betrayal",
	"DA_CT_PolarCap_Funnel_ElaraWaterWars", "DA_CT_PolarCap_GlasshouseAnnex_1", "DA_CT_PolarCap_KulonWrangler_1_MissingKulons",
	"DA_CT_PolarCap_QuietusHouse_1", "DA_CT_PolarCap_RamiAtonement",
	"DA_CT_PolarCap_Tekna_1_RetreiveBody", "DA_CT_PolarCap_Tekna_2_ProperBurial",
	"DA_CT_PolarCap_UnderGround1_SuppliesShortage", "DA_CT_PolarCap_Underground2_ResourceDelivery",
	"DA_CT_PolarCap_Underground3_ReadyToMove", "DA_CT_PolarCap_Underground4_Safety",
}

func TestPolarCapContracts(t *testing.T) {
	if len(polarCapContracts) != 25 {
		t.Fatalf("the list has %d contracts", len(polarCapContracts))
	}
	have := set(Contracts())
	for _, id := range polarCapContracts {
		if !have[id] {
			t.Errorf("%s is not a catalog contract", id)
		}
		tags := ContractTags(id)
		short := strings.TrimPrefix(id, "DA_CT_")
		if len(tags) == 0 || !strings.HasPrefix(tags[0], "Contract.Tracking.Completed.") {
			t.Errorf("%s: tags %v", id, tags)
		}
		for _, tag := range tags {
			// a tag that hides a character is not listed (the generator's rule, as for the Planetologist trainers)
			if strings.Contains(strings.ToLower(tag), "invisible") {
				t.Errorf("%s sets %s", id, tag)
			}
		}
		if cat.ContractAliases[short] != id {
			t.Errorf("%s has no alias %q", id, short)
		}
	}
	// the game spells this tag with a capital G in UnderGround2, the asset name has a small g; the tag is the game's
	if got := ContractTags("DA_CT_PolarCap_Underground2_ResourceDelivery"); len(got) != 1 || got[0] != "Contract.Tracking.Completed.PolarCap_UnderGround2_ResourceDelivery" {
		t.Errorf("Underground2: %v", got)
	}
	if got := ContractTags("DA_CT_PolarCap_RamiAtonement"); len(got) != 1 || got[0] != "Contract.Tracking.Completed.PolarCap_RamiAtonement" {
		t.Errorf("RamiAtonement: %v", got)
	}
	if n := len(Contracts()); n != 255+25 {
		t.Errorf("%d catalog contracts, want 280", n)
	}
	if len(cat.ContractTags) != len(cat.ContractAliases) {
		t.Errorf("contract_tags has %d entries, contract_aliases %d", len(cat.ContractTags), len(cat.ContractAliases))
	}
}

func TestNewStoryJourneys(t *testing.T) {
	roots := cat.Children[""]
	if len(roots) != 17 {
		t.Fatalf("%d story journeys, want 17", len(roots))
	}
	for id, name := range map[string]string{"DA_SQ_PolarCap": "Polar Cap", "DA_SQ_WaterWars": "Blood and Ice"} {
		if indexOf(roots, id) < 15 {
			t.Errorf("%s is not among the new roots", id)
		}
		if got := DisplayName(id); got != name {
			t.Errorf("%s is shown as %q, want %q", id, got, name)
		}
		if len(cat.Children[id]) == 0 {
			t.Errorf("%s has no children", id)
		}
		if Group(id) != "story" {
			t.Errorf("%s is not a story node", id)
		}
	}
	// every child of every listed parent is itself named or a parent, so no node of the new journeys is left with its raw id
	for _, root := range []string{"DA_SQ_PolarCap", "DA_SQ_WaterWars"} {
		var walk func(id string)
		walk = func(id string) {
			for _, c := range cat.Children[id] {
				if cat.Aliases[c] == "" {
					t.Errorf("%s has no name", c)
				}
				walk(c)
			}
		}
		walk(root)
	}
	// a parent sorts before its children and siblings keep the game's order
	if !Less("DA_SQ_PolarCap", "DA_SQ_PolarCap.PolarExploration") || !Less("DA_SQ_PolarCap.PolarExploration", "DA_SQ_PolarCap.PolarExploration.Z") {
		t.Error("a parent comes before its children")
	}
	// the two cards that gained nodes: the new ones are named and in the game's place
	if DisplayName("DA_SQ_OverlandMap.16Update") != "Delving Deeper Into the Ice" {
		t.Error("OverlandMap 16Update")
	}
	if DisplayName("DA_FQ_ClimbTheRanks.Rank10_PolarCap_Atreides") != "The Janus Deception" || DisplayName("DA_FQ_ClimbTheRanks.Rank10_PolarCap_Harkonnen") != "The Janus Deception" {
		t.Error("ClimbTheRanks Rank10_PolarCap")
	}
	if NodeTagCount("DA_FQ_ClimbTheRanks.Rank10_PolarCap_Atreides.GetCall_Atreides.ReachBase_Atreides") != 1 {
		t.Error("a ClimbTheRanks node's tag")
	}
}

// The 8 Landsraad journeys: a Landsraad journey has tags only in the catalog (as before), and only two of the eight set any.
func TestNewLandsraadJourneyTags(t *testing.T) {
	want := map[string]int{
		"DA_LDR_Combat_EnvironmentalControl.TestingArea.SearchForStims":                                        1,
		"DA_LDR_Exploration_SignalInstability.Trace the missing shipment.Reach the crew's last known position": 2,
		"DA_LDR_Exploration_SignalInstability.Recover the package.Search the cave":                             1,
	}
	for id, n := range want {
		if got := NodeTagCount(id); got != n {
			t.Errorf("%s sets %d tags, want %d", id, got, n)
		}
		if Group(id) != "contract" {
			t.Errorf("%s is not shown with the contracts", id)
		}
	}
	for id := range cat.NodeTags {
		if strings.Contains(strings.ToLower(strings.Join(cat.NodeTags[id], " ")), "invisible") {
			t.Errorf("%s sets a tag that hides a character", id)
		}
	}
}

// The counts of 1.6.0.0: what the generator added, and the catalog it was added to.
func TestCatalogCounts(t *testing.T) {
	a := loadAdded(t)
	for what, got := range map[string][2]int{
		"journey_aliases":   {len(cat.Aliases), 971 + 224},
		"journey_children":  {len(cat.Children), 346 + 63},
		"journey_node_tags": {len(cat.NodeTags), 111 + 32},
		"added aliases":     {len(a.Aliases), 224},
		"added node tags":   {len(a.NodeTags), 32},
		"added parents":     {len(a.NewParents), 63},
		"added contracts":   {len(a.Contracts), 25},
	} {
		if got[0] != got[1] {
			t.Errorf("%s: %d, want %d", what, got[0], got[1])
		}
	}
}

// The added entries themselves are pinned: an invented tag, a reworded name or two children swapped changes the hash.
func TestCatalogWithTheAdditionsIsPinned(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if got := canonical(t, doc); got != catalogWith1600 {
		t.Errorf("the catalog is not the one this test pins (sha256 %s): an entry, new or old, changed", got)
	}
}
