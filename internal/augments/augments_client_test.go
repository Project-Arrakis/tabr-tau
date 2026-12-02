package augments

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
	"testing"
)

// The game's own fit data (#1360): augment-fit-client.json is made by tools/augmentfitgen from the dumps of build 26983797 and merged over the console's file.

// canonicalSum is the sha256 of a JSON file read and written again with sorted keys and no layout, so a line-ending change does not matter.
func canonicalSum(t *testing.T, b []byte) string {
	t.Helper()
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	s := sha256.Sum256(out)
	return hex.EncodeToString(s[:])
}

// The console's file is not touched (git blob 0c2bd7cf of the console repository), and the generated file is exactly what the tool wrote: a hand edit of either
// changes the hash. A change that is meant is made with tools/augmentfitgen and the hash is updated with it.
const (
	consoleSum = "0674690cfc1c9757ac7f5f37d27ea95afeea3030bb263b147095da45ab887194"
	clientSum  = "e78db74d217d0faeb4c2a3184136962c1dc3eb41d34f09e6086a7756131a6a4e"
)

func TestTheTwoDataFilesAreThePinnedOnes(t *testing.T) {
	if got := canonicalSum(t, raw); got != consoleSum {
		t.Errorf("the console's augment-compatibility.json is not the copy this test pins (canonical sha256 %s)", got)
	}
	if got := canonicalSum(t, rawClient); got != clientSum {
		t.Errorf("augment-fit-client.json is not the file tools/augmentfitgen wrote and this test pins (canonical sha256 %s)", got)
	}
}

type clientFile struct {
	Build    string `json:"build"`
	Augments map[string]struct {
		Name  string   `json:"name"`
		Tags  []string `json:"tags"`
		Rolls int      `json:"rolls"`
	} `json:"augments"`
}

func loadClient(t *testing.T) clientFile {
	t.Helper()
	var c clientFile
	if err := json.Unmarshal(rawClient, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func consoleIDs(t *testing.T) map[string]bool {
	t.Helper()
	var d struct {
		Augments map[string]json.RawMessage `json:"augments"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	m := map[string]bool{}
	for id := range d.Augments {
		m[id] = true
	}
	return m
}

// The 56 augments new in 1.6.0.0 are in the data with the game's own tags, names and roll counts; the 105 the console knew are all still there.
func TestTheGamesAugmentsAreMergedIn(t *testing.T) {
	c := loadClient(t)
	if !strings.Contains(c.Build, "26983797") || len(c.Augments) != 161 {
		t.Fatalf("build %q, %d augments", c.Build, len(c.Augments))
	}
	old := consoleIDs(t)
	if len(old) != 105 {
		t.Fatalf("the console's file has %d augments", len(old))
	}
	families := map[string]int{}
	for id, a := range c.Augments {
		if !Known(id) || Name(id) == "" || len(byID[id].Tags) == 0 || RollCount(id) < 1 || a.Rolls < 1 {
			t.Errorf("%s is not complete in the merged data", id)
		}
		if old[id] {
			continue
		}
		switch {
		case strings.HasPrefix(id, "T6_Augment_Ch5_"):
			families["ch5"]++
		case strings.HasPrefix(id, "T6_Augment_Powerpack"):
			families["powerpack"]++
		case strings.HasPrefix(id, "T6_Augment_Shield"):
			families["shield"]++
		case strings.HasPrefix(id, "T6_Augment_Vehicle_"):
			families["vehicle"]++
		default:
			families["other"]++
		}
	}
	if families["ch5"] != 24 || families["powerpack"] != 4 || families["shield"] != 4 || families["vehicle"] != 24 || families["other"] != 0 {
		t.Fatalf("the new augments are %v, want 24 Ch5, 4 power pack, 4 shield, 24 vehicle", families)
	}
	for id := range old {
		if _, ok := c.Augments[id]; !ok {
			t.Errorf("%s of the console's file is not in the game's data", id)
		}
	}
	for _, id := range []string{"WeakDamageAugment", "WeakArmorAugment", "testaugment"} {
		if Known(id) {
			t.Errorf("%s is deprecated in the game and must not be offered", id)
		}
	}
}

// For the 105 the console knew, the console's names and effects are kept and its tags are the game's: 104 are the same and Ch5_Scattergun1 gains heavy shotguns.
func TestTheConsolesAugmentsKeepTheirNamesAndEffects(t *testing.T) {
	if Name("T6_Augment_Armor16") == "" || RollCount("T6_Augment_Armor16") != 4 || RollCount("T6_Augment_Armor10") != 2 {
		t.Fatal("an augment the console knew changed")
	}
	got := append([]string(nil), byID["T6_Augment_Ch5_Scattergun1"].Tags...)
	sort.Strings(got)
	want := []string{"Items.Holsters.RangedWeapons.Heavy.Shotgun", "Items.Holsters.RangedWeapons.Light.Shotgun"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("Ch5_Scattergun1 tags %v, want the game's %v", got, want)
	}
	if len(byID["T6_Augment_Armor16"].GradeEffects) == 0 {
		t.Fatal("the console's effects per grade are gone")
	}
}

// What a new augment fits is what the game's tag query says, against the item tags the data has.
func TestNewAugmentsFitTheItemsTheGameSays(t *testing.T) {
	cases := []struct {
		tmpl, name, cat string
		ok, no          []string
	}{
		{"Combat_Heavy_Unique_Reinforced_Helmet_06", "Bulwark Helmet", "clothing",
			[]string{"T6_Augment_Ch5_Armor1", "T6_Augment_Ch5_ColdProtection1", "T6_Augment_Ch5_Volume1"},
			[]string{"T6_Augment_Ch5_Melee2", "T6_Augment_Ch5_BR2", "T6_Augment_Powerpack1", "T6_Augment_Vehicle_Armor1"}},
		{"UniqueSword_05", "", "weapons",
			[]string{"T6_Augment_Ch5_Melee2", "T6_Augment_Ch5_Melee8"},
			[]string{"T6_Augment_Ch5_Armor1", "T6_Augment_Ch5_BR2"}},
		{"UniqueAr4", "", "weapons",
			[]string{"T6_Augment_Ch5_BR2"},
			[]string{"T6_Augment_Ch5_SMG2", "T6_Augment_Ch5_Lasgun2", "T6_Augment_Ch5_Melee2", "T6_Augment_Shield1"}},
		{"UniqueScattergun5", "", "weapons",
			[]string{"T6_Augment_Ch5_Scattergun1", "T6_Augment_Ch5_Scattergun2"},
			[]string{"T6_Augment_Ch5_Shotgun2"}},
		{"Shotgun_Unique_Explosive_06", "", "weapons",
			[]string{"T6_Augment_Ch5_Scattergun1", "T6_Augment_Ch5_Shotgun2"},
			[]string{"T6_Augment_Ch5_Scattergun2"}},
		{"UniqueSda6", "", "weapons",
			[]string{"T6_Augment_Ch5_Maulapistol2", "T6_Augment_Ch5_Maulapistol3"},
			[]string{"T6_Augment_Ch5_Heavypistol2"}},
	}
	for _, c := range cases {
		for _, id := range c.ok {
			if err := Check(c.tmpl, c.name, c.cat, []string{id}); err != nil {
				t.Errorf("%s must fit %s: %v", id, c.tmpl, err)
			}
		}
		for _, id := range c.no {
			if err := Check(c.tmpl, c.name, c.cat, []string{id}); err == nil || !strings.Contains(err.Error(), "does not fit") {
				t.Errorf("%s must not fit %s: %v", id, c.tmpl, err)
			}
		}
	}
	// the options of a gun name them with no effect text for an augment the console has none for
	for _, o := range For("UniqueAr4", "", "weapons").Options {
		if o.ID == "T6_Augment_Ch5_BR2" && (o.Name == "" || o.Effects == nil) {
			t.Fatalf("the option is incomplete: %+v", o)
		}
	}
}

// Which augments no item the data lists takes: the power pack, shield and vehicle ones, whose items are not clothing or weapons.
func TestOnlyPowerPackShieldAndVehicleAugmentsHaveNoItem(t *testing.T) {
	var none []string
	for id := range byID {
		if !Fittable(id) {
			none = append(none, id)
		}
	}
	sort.Strings(none)
	if len(none) != 32 {
		t.Fatalf("%d augments fit no item: %v", len(none), none)
	}
	for _, id := range none {
		if !strings.HasPrefix(id, "T6_Augment_Powerpack") && !strings.HasPrefix(id, "T6_Augment_Shield") && !strings.HasPrefix(id, "T6_Augment_Vehicle_") {
			t.Errorf("%s fits no item", id)
		}
	}
	if !Fittable("T6_Augment_Armor16") || !Fittable("T6_Augment_Ch5_Armor1") {
		t.Fatal("gear augments must be fittable")
	}
}

// The stat roll counts of the 56: the game's StatsData entries, without the base armor bonus. The rule gave the console's own counts for all 105 it knew
// when the file was made (tools/augmentfitgen -compare); these are the new ones the rule decides.
func TestRollCountsOfTheNewAugments(t *testing.T) {
	want := map[string]int{
		"T6_Augment_Ch5_Armor1":             2,
		"T6_Augment_Ch5_Armor2":             2, // three entries, one of them the base armor bonus
		"T6_Augment_Ch5_Armor4":             2, // the same
		"T6_Augment_Ch5_Armor6":             3,
		"T6_Augment_Ch5_Maulapistol2":       4,
		"T6_Augment_Vehicle_Armor1":         1,
		"T6_Augment_Vehicle_MaxDurability1": 5,
		"T6_Augment_Powerpack3":             2,
		"T6_Augment_Shield1":                1,
	}
	for id, n := range want {
		if got := RollCount(id); got != n {
			t.Errorf("%s has %d rolls, want %d", id, got, n)
		}
		p := Perfect(id, 5)
		if got := strings.Count(string(p.RollData), "1"); got != n {
			t.Errorf("%s writes %d rolls: %s", id, got, p.RollData)
		}
	}
}
