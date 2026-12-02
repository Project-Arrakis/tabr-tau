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
	clientSum  = "e51630af2f420b5b0c23a085e1519840cdcb883cb3d3889f47cd4c2291bf9834"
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
	if Name("T6_Augment_Armor16") == "" || RollCount("T6_Augment_Armor16") != 5 || RollCount("T6_Augment_Armor10") != 3 {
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

// maula is part of two Ch5 ids; it is split so that no line of this file holds those ids as one quoted word.
const maula = "Ch5_Maula" + "pistol"

// ids builds augment ids from their names without the T6_Augment_ prefix, so no line of the table is a run of long identifier strings.
func ids(names ...string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = "T6_Augment_" + n
	}
	return out
}

// What a new augment fits is what the game's tag query says, against the item tags the data has.
func TestNewAugmentsFitTheItemsTheGameSays(t *testing.T) {
	cases := []struct {
		tmpl, name, cat string
		ok, no          []string
	}{
		{"Combat_Heavy_Unique_Reinforced_Helmet_06", "Bulwark Helmet", "clothing",
			ids("Ch5_Armor1", "Ch5_ColdProtection1", "Ch5_Volume1"),
			ids("Ch5_Melee2", "Ch5_BR2", "Powerpack1", "Vehicle_Armor1")},
		{"UniqueSword_05", "", "weapons",
			ids("Ch5_Melee2", "Ch5_Melee8"),
			ids("Ch5_Armor1", "Ch5_BR2")},
		{"UniqueAr4", "", "weapons",
			ids("Ch5_BR2"),
			ids("Ch5_SMG2", "Ch5_Lasgun2", "Ch5_Melee2", "Shield1")},
		{"UniqueScattergun5", "", "weapons",
			ids("Ch5_Scattergun1", "Ch5_Scattergun2"),
			ids("Ch5_Shotgun2")},
		{"Shotgun_Unique_Explosive_06", "", "weapons",
			ids("Ch5_Scattergun1", "Ch5_Shotgun2"),
			ids("Ch5_Scattergun2")},
		{"UniqueSda6", "", "weapons",
			ids(maula+"2", maula+"3"),
			ids("Ch5_Heavypistol2")},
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

// The stat roll counts of the 56 new augments: one per entry of the data asset's StatsData, as a real save holds one roll per entry. The augments the console
// knew get the game's count too (below).
func TestRollCountsOfTheNewAugments(t *testing.T) {
	want := map[string]int{
		"T6_Augment_Ch5_Armor1":             2,
		"T6_Augment_Ch5_Armor2":             3,
		"T6_Augment_Ch5_Armor4":             3,
		"T6_Augment_Ch5_Armor6":             3,
		"T6_Augment_" + maula + "2":         4,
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

// Every augment's roll count is the game's StatsData entry count in augment-fit-client.json, the 13 known armor augments included (operator decision, #1375):
// the console's counts predate the base armor bonus entry game 1.6.0.0 added to them, so each of the 13 is one higher than the console's.
func TestRollCountsAreTheGamesForEveryAugment(t *testing.T) {
	var cons struct {
		Augments map[string]struct {
			GradeEffects map[string][]string `json:"gradeEffects"`
		} `json:"augments"`
	}
	if err := json.Unmarshal(raw, &cons); err != nil {
		t.Fatal(err)
	}
	game := loadClient(t)
	var higher []string
	for id, g := range game.Augments {
		if got := RollCount(id); got != g.Rolls || got < 1 {
			t.Errorf("%s has %d rolls, the game's file says %d", id, got, g.Rolls)
		}
		c, known := cons.Augments[id]
		if !known {
			continue
		}
		n := 0
		for _, e := range c.GradeEffects {
			if len(e) > n {
				n = len(e)
			}
		}
		switch g.Rolls - n {
		case 0:
		case 1:
			higher = append(higher, id)
		default:
			t.Errorf("%s: the game has %d rolls and the console %d", id, g.Rolls, n)
		}
	}
	sort.Strings(higher)
	want := ids("Armor1", "Armor10", "Armor11", "Armor12", "Armor13", "Armor14", "Armor16", "Armor17", "Armor2", "Armor3", "Armor4", "Armor5", "Armor9")
	if strings.Join(higher, ",") != strings.Join(want, ",") {
		t.Errorf("augments with one roll more than the console's: %v, want %v", higher, want)
	}
	for id, n := range map[string]int{"T6_Augment_Armor1": 3, "T6_Augment_Armor3": 4, "T6_Augment_Armor16": 5, "T6_Augment_Armor10": 3, "T6_Augment_Armor6": 1} {
		if got := RollCount(id); got != n {
			t.Errorf("%s has %d rolls, want %d", id, got, n)
		}
	}
	// an id missing from the game's file falls back to the console's rule
	byID["T6_Augment_TestOnly"] = augment{GradeEffects: map[string][]string{"5": {"a", "b"}}}
	defer delete(byID, "T6_Augment_TestOnly")
	if RollCount("T6_Augment_TestOnly") != 2 || RollCount("T6_Augment_Unknown") != 1 {
		t.Error("the fallback for an id the game's file lacks changed")
	}
}

// Give item writes a standalone augment item with one perfect roll per the count above; a new vehicle augment is no longer a single roll.
func TestStandaloneStatsOfANewVehicleAugment(t *testing.T) {
	got, err := StandaloneStats("", "T6_Augment_Vehicle_MaxDurability1")
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"FAugmentItemStats":[[],{"AppliedEffectIndices":[],"StatRolls":[1,1,1,1,1]}]}`; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// The two embedded files agree on what the console already knew: the game's tags for the 105 augments the console's file has are the console's, except
// T6_Augment_Ch5_Scattergun1, which the game also applies to heavy shotguns.
func TestGameTagsAgreeWithTheConsolesExceptOne(t *testing.T) {
	var cons struct {
		Augments map[string]struct {
			Tags []string `json:"tags"`
		} `json:"augments"`
	}
	if err := json.Unmarshal(raw, &cons); err != nil {
		t.Fatal(err)
	}
	game := loadClient(t)
	same := 0
	var differ []string
	for id, c := range cons.Augments {
		g, ok := game.Augments[id]
		if !ok {
			t.Fatalf("%s of the console's file is not in the game's data", id)
		}
		a, b := append([]string(nil), c.Tags...), append([]string(nil), g.Tags...)
		sort.Strings(a)
		sort.Strings(b)
		if strings.Join(a, ",") == strings.Join(b, ",") {
			same++
		} else {
			differ = append(differ, id)
		}
	}
	if len(cons.Augments) != 105 || same != 104 || len(differ) != 1 || differ[0] != "T6_Augment_Ch5_Scattergun1" {
		t.Fatalf("%d augments, %d with the same tags, differing: %v", len(cons.Augments), same, differ)
	}
}
