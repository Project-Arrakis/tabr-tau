package ops

import (
	"strconv"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// #608: every decree id the editor knows has the name the game shows, and an id it does not know still comes through.
func TestEveryKnownDecreeIdHasAPlayerFacingName(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, decreeWorld)}
	rows := decreeRows(t, o)
	if len(rows) != 11 {
		t.Fatalf("the test world has %d decrees, want 11", len(rows))
	}
	for id, d := range rows {
		name, _ := d["display_name"].(string)
		if name == "" {
			t.Errorf("%s has no display_name", id)
		}
		if name == id || !strings.Contains(name, " ") && id != "SpecialVendorActive" {
			t.Errorf("%s: display_name %q is the internal id, not a name", id, name)
		}
	}
	for id := range decreeNames {
		if n, _, _ := decreeDisplay(id); n == "" {
			t.Errorf("decree-names.json has an empty name for %s", id)
		}
	}
}

func TestDecreeNamesAreTheGamesOwn(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, decreeWorld)}
	rows := decreeRows(t, o)
	want := map[string]string{
		"ExperienceRateIncrease":        "Scholarly Collaboration",
		"RangedDamageIncreased":         "In Honor of the Fallen (Ranged)",
		"MeleeDamageIncreased":          "In Honor of the Fallen (Melee)",
		"CraftingCostReduced":           "CHOAM Production Contract",
		"DropInventoryOnDefeatActive":   "The Right of Salvage",
		"RepairAndRefiningTimes":        "CHOAM Refining Contract",
		"SpecialVendorActive_Vehicles":  "Exclusive Vehicle Import Rights",
		"SpecialVendorActive_Weapons":   "Exclusive Weapon Import Rights",
		"SpecialVendorActive_Armor":     "Exclusive Armor Import Rights",
		"SpecialVendorActive_Utilities": "Exclusive Tool Import Rights",
	}
	for id, w := range want {
		d := rows[id]
		if d["display_name"] != w || d["name_known"] != true {
			t.Errorf("%s: display_name %v known %v, want %q known", id, d["display_name"], d["name_known"], w)
		}
		if e, _ := d["effect"].(string); e == "" {
			t.Errorf("%s has no effect line", id)
		}
	}
	// the plain row has no row in the game's table: the editor's own wording, marked as not the game's
	p := rows["SpecialVendorActive"]
	if p["display_name"] != "Special Vendor" || p["name_known"] != false {
		t.Errorf("SpecialVendorActive: %v known %v", p["display_name"], p["name_known"])
	}
	if rows["RangedDamageIncreased"]["variant"] != "Ranged" || rows["MeleeDamageIncreased"]["variant"] != "Melee" || rows["CraftingCostReduced"]["variant"] != "" {
		t.Errorf("variant: Ranged %v, Melee %v, Crafting %v", rows["RangedDamageIncreased"]["variant"], rows["MeleeDamageIncreased"]["variant"], rows["CraftingCostReduced"]["variant"])
	}
	if rows["RangedDamageIncreased"]["display_name"] == rows["MeleeDamageIncreased"]["display_name"] {
		t.Error("the Ranged and Melee decrees share one game name and must be told apart")
	}
}

func TestAnUnknownDecreeIdStillComesThroughWithoutAName(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, decreeWorld+`insert into landsraad_decrees(id, decree_name, disabled, weight) values (99, 'SomeNewDecreeFromAPatch', 0, 1.0);`)}
	d := decreeRows(t, o)["SomeNewDecreeFromAPatch"]
	if d == nil {
		t.Fatal("the unknown decree is missing from the read")
	}
	if d["display_name"] != "" || d["name_known"] != false || d["decree_name"] != "SomeNewDecreeFromAPatch" {
		t.Errorf("unknown decree: %v", d)
	}
}

// #1362: game 1.6.0.0 added five decrees (row ids 6438 to 6442 in a post-update save) that decree-names.json lacked, so the editor showed each with the raw id and name_known false. These are the
// 16 decree ids of a save read after the update: the 15 rows of the game's DT_LandsraadDecrees (build 26983797) and the plain SpecialVendorActive row the save also holds. Every one must come
// through with the game's name; only the plain row (no row in the game's table) is the editor's own wording.
func TestEveryDecreeIdOfAPostUpdateSaveHasAName(t *testing.T) {
	want := map[string]string{
		"ExperienceRateIncrease":        "Scholarly Collaboration",
		"RangedDamageIncreased":         "In Honor of the Fallen (Ranged)",
		"MeleeDamageIncreased":          "In Honor of the Fallen (Melee)",
		"CraftingCostReduced":           "CHOAM Production Contract",
		"DropInventoryOnDefeatActive":   "The Right of Salvage",
		"RepairAndRefiningTimes":        "CHOAM Refining Contract",
		"SpecialVendorActive_Vehicles":  "Exclusive Vehicle Import Rights",
		"SpecialVendorActive_Weapons":   "Exclusive Weapon Import Rights",
		"SpecialVendorActive_Armor":     "Exclusive Armor Import Rights",
		"SpecialVendorActive_Utilities": "Exclusive Tool Import Rights",
		"DampeningControllersRemoved":   "Dampening Controllers Removed",
		"FavoredSurvivors":              "Favored Survivors",
		"WaterRationsEased":             "Water Rations Eased",
		"StolenGoodsRecovery":           "Notice: Stolen Goods Recovery",
		"IncreasedCompetitionDirective": "CHOAM Increased Competition Directive",
		"SpecialVendorActive":           "Special Vendor",
	}
	var sb strings.Builder
	sb.WriteString("delete from landsraad_decree_rotation;\ndelete from landsraad_decree_term;\ndelete from landsraad_decrees;\n")
	n := 0
	for id := range want {
		n++
		sb.WriteString("insert into landsraad_decrees(id, decree_name, disabled, weight) values (" + strconv.Itoa(6400+n) + ", '" + id + "', 1, 1.0);\n")
	}
	o := &Ops{S: testsave.PlayerWithSQL(t, sb.String())}
	rows := decreeRows(t, o)
	if len(rows) != len(want) {
		t.Fatalf("the test save has %d decrees, want %d", len(rows), len(want))
	}
	for id, name := range want {
		d := rows[id]
		if d["display_name"] != name {
			t.Errorf("%s: display_name %q, want %q", id, d["display_name"], name)
		}
		if known := id != "SpecialVendorActive"; d["name_known"] != known {
			t.Errorf("%s: name_known %v, want %v", id, d["name_known"], known)
		}
		if e, _ := d["effect"].(string); e == "" && id != "SpecialVendorActive" {
			t.Errorf("%s has no effect line", id)
		}
	}
}
