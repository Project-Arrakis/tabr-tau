package augments

import (
	"sort"
	"strings"
	"testing"
)

// The equipment that takes augments in game 1.6.0.0 (#1399), as the console lists it (equipmentSlots, commit 00548c36) less one: 2 shields and 3 power packs with one slot, 7 Polar vehicle PSUs with
// two. The console also lists PowerPack_Unique_PoisRadMitigation_06, which the game's own augmentable-items filter excludes (no LootTier.6 tag), so it gets none here.
const equipmentSum = "571ade52f70247920076cc3ca8afe8b2d38c35b3a6fa8d902427d0f542ee7046"

var wantEquipment = map[string]Profile{
	"HoltzmanShieldActiveDrain_Unique_01":             {KindShield, 1, "Items.Holsters.UtilityTools.Shield"},
	"D_HoltzmanShield_Unique_Dashcost":                {KindShield, 1, "Items.Holsters.UtilityTools.Shield"},
	"PowerPack_Unique_Capacity_06":                    {KindPowerPack, 1, "Items.Holsters.UtilityTools.Power"},
	"PowerPack_Unique_Regen_06":                       {KindPowerPack, 1, "Items.Holsters.UtilityTools.Power"},
	"PowerPack_Unique_CompactorYield_06":              {KindPowerPack, 1, "Items.Holsters.UtilityTools.Power"},
	"BuggyGenerator_PolarCap_6_Unique":                {KindVehiclePSU, 2, "Items.Holsters.Deployables.VehicleBase.BuggyChoam.PSU"},
	"OrnithopterLightGenerator_PolarCap_6_Unique":     {KindVehiclePSU, 2, "Items.Holsters.Deployables.VehicleBase.LightOrniCHOAM.PSU"},
	"OrnithopterMediumGenerator_PolarCap_6_Unique":    {KindVehiclePSU, 2, "Items.Holsters.Deployables.VehicleBase.MediumOrniCHOAM.PSU"},
	"OrnithopterTransportGenerator_PolarCap_6_Unique": {KindVehiclePSU, 2, "Items.Holsters.Deployables.VehicleBase.TransportOrniCHOAM.PSU"},
	"SandbikeGenerator_PolarCap_6_Unique":             {KindVehiclePSU, 2, "Items.Holsters.Deployables.VehicleBase.Sandbike.PSU"},
	"SandcrawlerGenerator_PolarCap_6_Unique":          {KindVehiclePSU, 2, "Items.Holsters.Deployables.VehicleBase.SandcrawlerCHOAM.PSU"},
	"TreadwheelGenerator_PolarCap_6_Unique":           {KindVehiclePSU, 2, "Items.Holsters.Deployables.VehicleBase.Treadwheel.PSU"},
}

func TestEquipmentSlotsFileIsThePinnedOne(t *testing.T) {
	if got := canonicalSum(t, rawEquipment); got != equipmentSum {
		t.Errorf("equipment-slots.json is not the copy this test pins (canonical sha256 %s)", got)
	}
}

// Every template the console lists, with nothing more and nothing less, each with its kind, slot count and tag; the kind's own limit agrees with the data's count.
func TestEquipmentSlotsAreTheConsolesTwelve(t *testing.T) {
	if len(equipment) != len(wantEquipment) {
		t.Fatalf("%d templates, want %d: %v", len(equipment), len(wantEquipment), EquipmentTemplates())
	}
	for id, want := range wantEquipment {
		got, ok := EquipmentOf(id)
		if !ok || got != want {
			t.Errorf("%s: got %+v (%v), want %+v", id, got, ok, want)
		}
		if Limit(got.Kind) != got.Slots {
			t.Errorf("%s: Limit(%s) = %d, the data says %d slots", id, got.Kind, Limit(got.Kind), got.Slots)
		}
		if k := KindOf(id, "", ""); k != want.Kind {
			t.Errorf("%s: KindOf = %s", id, k)
		}
		if tags := Tags(id, ""); len(tags) != 1 || tags[0] != want.Tag {
			t.Errorf("%s: Tags = %v", id, tags)
		}
	}
}

func optionIDs(f Fit) []string {
	out := make([]string, 0, len(f.Options))
	for _, o := range f.Options {
		out = append(out, o.ID)
	}
	sort.Strings(out)
	return out
}

func has(list []string, id string) bool {
	for _, x := range list {
		if x == id {
			return true
		}
	}
	return false
}

func TestShieldsAndPowerPacksTakeOneAugmentOfTheirOwnFamily(t *testing.T) {
	for id, p := range wantEquipment {
		if p.Kind != KindShield && p.Kind != KindPowerPack {
			continue
		}
		f := For(id, "", "")
		prefix := "T6_Augment_Shield"
		if p.Kind == KindPowerPack {
			prefix = "T6_Augment_Powerpack"
		}
		if f.Kind != p.Kind || f.Limit != 1 || len(f.Options) != 4 {
			t.Fatalf("%s: kind=%s limit=%d options=%v", id, f.Kind, f.Limit, optionIDs(f))
		}
		for _, o := range optionIDs(f) {
			if !strings.HasPrefix(o, prefix) || strings.HasPrefix(o, "T6_Augment_Shielddamage") {
				t.Errorf("%s is offered %s", id, o)
			}
		}
		if err := Check(id, "", "", []string{prefix + "1"}); err != nil {
			t.Errorf("%s must take %s1: %v", id, prefix, err)
		}
		if err := Check(id, "", "", []string{prefix + "1", prefix + "2"}); err == nil || !strings.Contains(err.Error(), "holds up to 1") {
			t.Errorf("%s holds one augment: %v", id, err)
		}
	}
	other := map[string]string{KindShield: "T6_Augment_Powerpack1", KindPowerPack: "T6_Augment_Shield1"}
	for id, p := range wantEquipment {
		if bad, ok := other[p.Kind]; ok {
			if err := Check(id, "", "", []string{bad}); err == nil || !strings.Contains(err.Error(), "does not fit") {
				t.Errorf("%s must refuse %s: %v", id, bad, err)
			}
		}
	}
	if err := Check("HoltzmanShieldActiveDrain_Unique_01", "", "", []string{"T6_Augment_Vehicle_Armor1"}); err == nil {
		t.Error("a vehicle augment must not fit a shield")
	}
}

// The console's own test cases for the PSUs (augmentEligibility.test.ts): the Buggy PSU takes Hardcase Plating (Armor1) and not the air handling kit, the light ornithopter's takes both.
func TestVehiclePSUsTakeTwoAugmentsTheirVehicleTakes(t *testing.T) {
	buggy, light := "BuggyGenerator_PolarCap_6_Unique", "OrnithopterLightGenerator_PolarCap_6_Unique"
	fb, fl := For(buggy, "", ""), For(light, "", "")
	if fb.Kind != KindVehiclePSU || fb.Limit != 2 || fl.Limit != 2 {
		t.Fatalf("%+v %+v", fb, fl)
	}
	if !has(optionIDs(fb), "T6_Augment_Vehicle_Armor1") || !has(optionIDs(fb), "T6_Augment_Vehicle_GroundHandling1") || has(optionIDs(fb), "T6_Augment_Vehicle_AirHandling1") {
		t.Errorf("buggy: %v", optionIDs(fb))
	}
	if !has(optionIDs(fl), "T6_Augment_Vehicle_Armor1") || !has(optionIDs(fl), "T6_Augment_Vehicle_AirHandling1") || has(optionIDs(fl), "T6_Augment_Vehicle_GroundHandling1") {
		t.Errorf("light ornithopter: %v", optionIDs(fl))
	}
	if err := Check(light, "", "", []string{"T6_Augment_Vehicle_Armor1", "T6_Augment_Vehicle_AirHandling1"}); err != nil {
		t.Errorf("two fitting augments: %v", err)
	}
	if err := Check(light, "", "", []string{"T6_Augment_Vehicle_Armor1", "T6_Augment_Vehicle_AirHandling1", "T6_Augment_Vehicle_MaxHeat1"}); err == nil || !strings.Contains(err.Error(), "holds up to 2") {
		t.Errorf("three: %v", err)
	}
	if err := Check(buggy, "", "", []string{"T6_Augment_Vehicle_Armor1", "T6_Augment_Vehicle_Armor1"}); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Errorf("twice: %v", err)
	}
	if err := Check(buggy, "", "", []string{"T6_Augment_Vehicle_AirHandling1"}); err == nil || !strings.Contains(err.Error(), "does not fit") {
		t.Errorf("wrong vehicle: %v", err)
	}
	if err := Check(buggy, "", "", []string{"T6_Augment_Armor16"}); err == nil {
		t.Error("a clothing augment must not fit a PSU")
	}
}

// Each vehicle augment fits exactly the PSUs whose tag the game lists for it, and no PSU is left without an augment; each equipment tag is one an augment of the data names.
func TestEveryEquipmentTagHasAugmentsAndEveryVehicleAugmentHasAPSU(t *testing.T) {
	for id := range wantEquipment {
		if len(For(id, "", "").Options) == 0 {
			t.Errorf("%s offers nothing", id)
		}
	}
	for id, a := range byID {
		if !strings.HasPrefix(id, "T6_Augment_Vehicle_") {
			continue
		}
		n := 0
		for tmpl, p := range equipment {
			if tagsMatch([]string{p.Tag}, a.Tags) {
				n++
				if p.Kind != KindVehiclePSU {
					t.Errorf("%s fits %s", id, tmpl)
				}
			}
		}
		if n != len(a.Tags) {
			t.Errorf("%s names %d PSU tags and fits %d templates", id, len(a.Tags), n)
		}
	}
}

// The exact-id rule and the console's negative cases: nothing else gets slots, whatever its name or category says.
func TestNothingElseGetsEquipmentSlots(t *testing.T) {
	for _, id := range []string{
		"PowerPack_Unique_PoisRadMitigation_06", "PowerPack_Unique_PoisRadMitigation_06_Schematic", "HoltzmanShieldActiveDrain4", "PowerPack4", "PowerPack_Unique_Regen_05", "BuggyGenerator_PolarCap_6", "BuggyGenerator_PolarCap_6_Unique_Schematic",
		"HoltzmanShieldActiveDrain_Unique_01_Schematic", "PowerPack_Unique_Regen_06_Schematic", "holtzmanshieldactivedrain_unique_01", "PowerPack_Unique_Regen_06 ",
		"BuggyGenerator_PolarCap_6_Unique2", "OrnithopterLightGenerator_PolarCap_5_Unique", "GlidePartialStabilizationBelt_06", "FullStabilizationBelt_Unique_DmgReduction", "",
	} {
		if _, ok := EquipmentOf(id); ok {
			t.Errorf("%q must not be equipment", id)
		}
		for _, name := range []string{"", "Adaptive Holtzman Shield", "Young Sparky Mk6", "Coldstart Buggy Generator Mk6"} {
			f := For(id, name, "")
			if f.Limit != 0 || len(f.Options) != 0 {
				t.Errorf("%q (%q) takes augments: %+v", id, name, f)
			}
			if err := Check(id, name, "", []string{"T6_Augment_Shield1"}); err == nil {
				t.Errorf("%q (%q) must refuse an augment", id, name)
			}
		}
		if f := For(id, "", "schematics"); f.Limit != 0 {
			t.Errorf("%q as a schematic takes augments", id)
		}
	}
}

// What the item already holds in FAugmentedItemStats beside the applied lists is kept, as the console keeps it (#1399); removing every augment keeps it too.
func TestStatsKeepsTheNativeEntriesOfFAugmentedItemStats(t *testing.T) {
	start := `{"FAugmentedItemStats":[["Native"],{"NativeField":42,"AppliedAugments":[{"Name":"T6_Augment_Shield1"}],"AppliedAugmentQualities":[2],"AppliedAugmentRollData":[{"AppliedEffectIndices":[],"StatRolls":[1]}]}],"FItemStackAndDurabilityStats":[[],{"CurrentDurability":80.0}]}`
	cur := ReadApplied(start)
	got, err := Stats(start, cur)
	want := `{"FAugmentedItemStats":[["Native"],{"AppliedAugmentQualities":[2],"AppliedAugmentRollData":[{"AppliedEffectIndices":[],"StatRolls":[1]}],"AppliedAugments":[{"Name":"T6_Augment_Shield1"}],"NativeField":42}],"FItemStackAndDurabilityStats":[[],{"CurrentDurability":80.0}]}`
	if err != nil || got != want {
		t.Fatalf("a round trip changed the item (%v): %s", err, got)
	}
	next, err := Stats(start, []Applied{Perfect("T6_Augment_Shield2", 4)})
	if err != nil || !strings.Contains(next, `"NativeField":42`) || !strings.Contains(next, `["Native"]`) || !strings.Contains(next, `"AppliedAugments":[{"Name":"T6_Augment_Shield2"}]`) || !strings.Contains(next, `"AppliedAugmentQualities":[4]`) || !strings.Contains(next, "CurrentDurability") {
		t.Fatalf("%v\n%s", err, next)
	}
	cleared, err := Stats(start, nil)
	if err != nil || strings.Contains(cleared, "Applied") || !strings.Contains(cleared, `"NativeField":42`) || !strings.Contains(cleared, `["Native"]`) {
		t.Fatalf("clearing must keep the native entries and drop the lists: %v\n%s", err, cleared)
	}
	plain, err := Stats(`{"FAugmentedItemStats":[[],{"AppliedAugments":[{"Name":"T6_Augment_Shield1"}]}]}`, nil)
	if err != nil || plain != `{}` {
		t.Fatalf("an item with nothing else in the entry loses the whole key: %v %s", err, plain)
	}
}

// The 45 new augments whose data asset has a minimum grade above 1 are never written below it, and the options say which (#1399).
func TestMinGradeRaisesANewAugmentAndIsOfferedInTheOptions(t *testing.T) {
	if len(minGrade) != 45 {
		t.Fatalf("%d minimums, want 45", len(minGrade))
	}
	for id, g := range minGrade {
		if !Known(id) || g < 2 || g > 5 {
			t.Errorf("%s: minimum %d", id, g)
		}
	}
	for id, want := range map[string]int{"T6_Augment_Shield3": 3, "T6_Augment_Powerpack3": 4, "T6_Augment_Ch5_Volume1": 5, "T6_Augment_Shield2": 1, "T6_Augment_Armor16": 1} {
		if got := MinGrade(id); got != want {
			t.Errorf("MinGrade(%s) = %d, want %d", id, got, want)
		}
	}
	if a := Perfect("T6_Augment_Shield3", 1); string(a.Quality) != "3" {
		t.Errorf("grade 1 of a minimum-3 augment: %s", a.Quality)
	}
	if a := Perfect("T6_Augment_Shield3", 5); string(a.Quality) != "5" {
		t.Errorf("a grade above the minimum is kept: %s", a.Quality)
	}
	if a := Perfect("T6_Augment_Armor16", 1); string(a.Quality) != "1" {
		t.Errorf("an old augment is not raised: %s", a.Quality)
	}
	for _, o := range For("HoltzmanShieldActiveDrain_Unique_01", "", "").Options {
		if want := MinGrade(o.ID); o.MinGrade != want {
			t.Errorf("%s: option says %d, data %d", o.ID, o.MinGrade, want)
		}
	}
}
