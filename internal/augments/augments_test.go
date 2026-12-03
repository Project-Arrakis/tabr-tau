package augments

import (
	"strings"
	"testing"
)

// An augmented item as a real save stores it (a Bulwark Helmet with two grade-5 augments).
const realStats = `{"FAugmentedItemStats":[[],{"AppliedAugmentQualities":[5,5],"AppliedAugmentRollData":[{"AppliedEffectIndices":[],"StatRolls":[1,1,1,1]},{"AppliedEffectIndices":[],"StatRolls":[1,1]}],"AppliedAugments":[{"Name":"T6_Augment_Armor16"},{"Name":"T6_Augment_Armor10"}]}],"FClothingHydrationStats":[[],{}],"FCustomizationStats":[[],{"VariantId":"Fremen_FedaykinArmor_Helmet"}],"FDeteriorationStats":[[],{}],"FItemStackAndDurabilityStats":[[],{"CurrentDurability":99.732658}]}`

func TestStatsReproducesARealItemExactly(t *testing.T) {
	plain, err := Stats(realStats, nil)
	if err != nil || strings.Contains(plain, "FAugmentedItemStats") {
		t.Fatalf("clearing: %v %s", err, plain)
	}
	got, err := Stats(plain, []Applied{Perfect("T6_Augment_Armor16", 5), Perfect("T6_Augment_Armor10", 5)})
	if err != nil {
		t.Fatal(err)
	}
	// realStats was saved before game 1.6.0.0 added a base armor bonus roll to both augments (#1375): the same shape with one more roll each
	want := strings.Replace(strings.Replace(realStats, `"StatRolls":[1,1,1,1]`, `"StatRolls":[1,1,1,1,1]`, 1), `"StatRolls":[1,1]`, `"StatRolls":[1,1,1]`, 1)
	if got != want {
		t.Fatalf("not the game's own shape:\n got %s\nwant %s", got, want)
	}
}

func TestRollCountsAreTheGamesStatsDataEntries(t *testing.T) {
	// a real save from before 1.6.0.0 held 4 and 2 rolls; the game now has one more entry for each (the base armor bonus), and every roll is written (#1375)
	if RollCount("T6_Augment_Armor16") != 5 || RollCount("T6_Augment_Armor10") != 3 {
		t.Fatalf("rolls: %d %d", RollCount("T6_Augment_Armor16"), RollCount("T6_Augment_Armor10"))
	}
}

func TestReadAppliedKeepsStoredQualityAndRolls(t *testing.T) {
	a := ReadApplied(realStats)
	if len(a) != 2 || a[0].ID != "T6_Augment_Armor16" || string(a[0].Quality) != "5" || string(a[1].RollData) != `{"AppliedEffectIndices":[],"StatRolls":[1,1]}` {
		t.Fatalf("%+v", a)
	}
	again, err := Stats(realStats, a)
	if err != nil || again != realStats {
		t.Fatalf("round trip changed the stats: %v\n%s", err, again)
	}
}

func TestFitFollowsTheConsoleRules(t *testing.T) {
	h := For("Combat_Heavy_Unique_Reinforced_Helmet_06", "Bulwark Helmet", "clothing")
	if h.Kind != KindClothing || h.Limit != 2 || len(h.Options) == 0 {
		t.Fatalf("helmet: kind=%s limit=%d options=%d", h.Kind, h.Limit, len(h.Options))
	}
	found := false
	for _, o := range h.Options {
		if o.ID == "T6_Augment_Armor16" {
			found = true
		}
		if strings.Contains(o.ID, "Acuracy") {
			t.Fatalf("a ranged-weapon augment must not fit a helmet: %s", o.ID)
		}
	}
	if !found {
		t.Fatal("the augments on the real helmet must be offered for it")
	}
	if err := Check("Combat_Heavy_Unique_Reinforced_Helmet_06", "Bulwark Helmet", "clothing", []string{"T6_Augment_Armor16", "T6_Augment_Armor10"}); err != nil {
		t.Fatalf("the real helmet's own augments must be valid: %v", err)
	}
	if Check("Combat_Heavy_Unique_Reinforced_Helmet_06", "Bulwark Helmet", "clothing", []string{"T6_Augment_Armor16", "T6_Augment_Armor10", "T6_Augment_Armor11"}) == nil {
		t.Fatal("clothing holds two")
	}
	if Check("Combat_Heavy_Unique_Reinforced_Helmet_06", "Bulwark Helmet", "clothing", []string{"T6_Augment_Acuracy1"}) == nil {
		t.Fatal("an augment for another kind of item must be refused")
	}
	if Check("Combat_Heavy_Unique_Reinforced_Helmet_06", "Bulwark Helmet", "clothing", []string{"T6_Augment_Armor16", "T6_Augment_Armor16"}) == nil {
		t.Fatal("duplicates must be refused")
	}
}

func TestItemsThatTakeNoAugments(t *testing.T) {
	for _, c := range [][3]string{{"CopperOre", "Copper Ore", "resources"}, {"Crysknife_Schematic", "Crysknife Schematic", "schematics"}, {"Unknown_Gun_XYZ", "Unknown", "weapons"}} {
		f := For(c[0], c[1], c[2])
		if f.Limit != 0 || len(f.Options) != 0 {
			t.Errorf("%v must offer nothing, got %+v", c, f)
		}
	}
	if Check("CopperOre", "Copper Ore", "resources", []string{"T6_Augment_Armor16"}) == nil {
		t.Fatal("ore takes no augments")
	}
}

func TestStatsKeepsOtherPartsAndRejectsGarbage(t *testing.T) {
	out, err := Stats(`{"FItemStackAndDurabilityStats":[[],{"CurrentDurability":1.5}]}`, []Applied{Perfect("T6_Augment_Armor10", 3)})
	if err != nil || !strings.Contains(out, `"CurrentDurability":1.5`) || !strings.Contains(out, `"AppliedAugmentQualities":[3]`) {
		t.Fatalf("%v %s", err, out)
	}
	if _, err := Stats("not json", nil); err == nil {
		t.Fatal("unreadable stats must be refused, not overwritten")
	}
}

func TestStandaloneAugmentItemsGetPerfectRollsAndKeepTheirOtherStats(t *testing.T) {
	for _, id := range []string{"T6_Augment_Armor16", "T9_Augment_Newer", "t6_augment_lower"} {
		if !IsStandalone(id) {
			t.Errorf("%s is an augment item", id)
		}
	}
	for _, id := range []string{"Combat_Heavy_Unique_Reinforced_Helmet_06", "T6_Armor", "AugmentKit"} {
		if IsStandalone(id) {
			t.Errorf("%s is not", id)
		}
	}
	got, err := StandaloneStats(`{"FItemStackAndDurabilityStats":[[],{"CurrentDurability":5.0}],"FAugmentItemStats":[[],{"AppliedEffectIndices":[3],"StatRolls":[0.2]}]}`, "T6_Augment_Armor16")
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"FAugmentItemStats":[[],{"AppliedEffectIndices":[3],"StatRolls":[1,1,1,1,1]}],"FItemStackAndDurabilityStats":[[],{"CurrentDurability":5.0}]}`; got != want {
		t.Fatalf("%s", got)
	}
	if _, err := StandaloneStats(`not json`, "T6_Augment_Armor16"); err == nil {
		t.Fatal("unreadable stats must be refused")
	}
}

// An augment whose grade or rolls the item does not store (shorter lists than AppliedAugments: not in a game save, but another tool can write one) is read at the augment's own
// minimum grade with every roll, and so written back, never below the floor of #1399 or short of RollCount (#1431).
func TestReadAppliedDefaultsAreTheMinimumGradeAndAFullSetOfRolls(t *testing.T) {
	stats := `{"FAugmentedItemStats":[[],{"AppliedAugments":[{"Name":"T6_Augment_Shield3"},{"Name":"T6_Augment_Armor16"}],"AppliedAugmentQualities":[],"AppliedAugmentRollData":[]}]}`
	a := ReadApplied(stats)
	if len(a) != 2 {
		t.Fatalf("%+v", a)
	}
	if string(a[0].Quality) != "3" || string(a[1].Quality) != "1" {
		t.Errorf("default grades %s and %s, want 3 (the minimum of Shield3) and 1", a[0].Quality, a[1].Quality)
	}
	want := Perfect("T6_Augment_Armor16", 1)
	if string(a[1].RollData) != string(want.RollData) || RollCount("T6_Augment_Armor16") < 2 {
		t.Errorf("default rolls %s, want %s", a[1].RollData, want.RollData)
	}
	back, err := Stats(stats, a)
	if err != nil {
		t.Fatal(err)
	}
	again := ReadApplied(back)
	if len(again) != 2 || string(again[0].Quality) != "3" || string(again[1].RollData) != string(want.RollData) {
		t.Errorf("written back: %s", back)
	}
}

// A list that is only partly stored keeps what is stored and defaults only the rest; an id the data does not know defaults to grade 1 and one roll, as before (#1431).
func TestReadAppliedPartialListsAndAnUnknownID(t *testing.T) {
	stored := `{"AppliedEffectIndices":[],"StatRolls":[1,1,1,1,1]}`
	stats := `{"FAugmentedItemStats":[[],{"AppliedAugments":[{"Name":"T6_Augment_Armor16"},{"Name":"T6_Augment_Shield3"},{"Name":"Not_An_Augment"}],"AppliedAugmentQualities":[4],"AppliedAugmentRollData":[` + stored + `]}]}`
	a := ReadApplied(stats)
	if len(a) != 3 {
		t.Fatalf("%+v", a)
	}
	if string(a[0].Quality) != "4" || string(a[0].RollData) != stored {
		t.Errorf("the stored grade and rolls of the first are kept: %s %s", a[0].Quality, a[0].RollData)
	}
	if want := Perfect("T6_Augment_Shield3", 1); string(a[1].Quality) != "3" || string(a[1].RollData) != string(want.RollData) {
		t.Errorf("the second has nothing stored: %s %s, want grade 3 and %s", a[1].Quality, a[1].RollData, want.RollData)
	}
	if string(a[2].Quality) != "1" || string(a[2].RollData) != `{"AppliedEffectIndices":[],"StatRolls":[1]}` {
		t.Errorf("an unknown id defaults to grade 1 and one roll: %s %s", a[2].Quality, a[2].RollData)
	}
}
