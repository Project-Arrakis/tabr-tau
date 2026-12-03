package ops

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/augments"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// #1399: the equipment that gained augment slots in game 1.6.0.0 (Blood and Ice): a shield and a power pack (one slot each), a vehicle PSU (two). The player's backpack holds one of each,
// a shield that already carries a native FAugmentedItemStats entry, a look-alike of each (not in the console's list) and a plain Mk5 power pack; the save's keystone map has the keystones the
// new slots need (ids 217, 215 and 216, which is what the single-player checkpoint of game 1.6.0.0 holds; the console's database has 211, 222 and 228, and Tau looks the keystones up by name).
const (
	shield   = "HoltzmanShieldActiveDrain_Unique_01"
	pack     = "PowerPack_Unique_Regen_06"
	psu      = "BuggyGenerator_PolarCap_6_Unique"
	psuLight = "OrnithopterLightGenerator_PolarCap_6_Unique"
)

const keystonesNew = `
insert into specialization_keystones_map(id,name) values
  (217,'Crafting_CraftingKeystone_UtilityAugmentSlots11'),(215,'Crafting_CraftingKeystone_VehicleAugmentSlots9'),(216,'Crafting_CraftingKeystone_VehicleAugmentSlots81'),
  (42,'Crafting_CraftingKeystone_ArmoirAugmentSlots10');`

const equipmentWorld = `
insert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values
  (401,1,1,2,'` + shield + `',0,1790000000,'{"FItemStackAndDurabilityStats":[[],{"CurrentDurability":50.0}]}',6),
  (402,1,1,3,'` + pack + `',0,1790000000,'{}',6),
  (403,1,1,4,'` + psu + `',0,1790000000,'{}',6),
  (404,1,1,5,'` + psuLight + `',0,1790000000,'{"FAugmentedItemStats":[["Native"],{"NativeField":42}],"FItemStackAndDurabilityStats":[[],{"CurrentDurability":50.0}]}',6),
  (405,1,1,6,'HoltzmanShieldActiveDrain4',0,1790000000,'{}',6),
  (406,1,1,7,'PowerPack_Unique_Regen_05',0,1790000000,'{}',6),
  (407,1,1,8,'BuggyGenerator_PolarCap_6',0,1790000000,'{}',6),
  (408,1,1,9,'BuggyGenerator_PolarCap_6_Unique_Schematic',0,1790000000,'{}',6),
  (409,1,1,10,'PowerPack_Unique_PoisRadMitigation_06',0,1790000000,'{}',6);
insert into actors(id,class,map,location_x,location_y,location_z) values (9,'/Game/Other.Other_C','HaggaBasin',0,0,0);
insert into inventories(id,actor_id,inventory_type,max_item_count,max_item_volume) values (31,9,0,10,1000.0);
update inventories set max_item_count=40, max_item_volume=100000 where id=1;` + keystonesNew

func equipOps(t *testing.T, sql string) *Ops {
	t.Helper()
	return &Ops{S: testsave.PlayerWithSQL(t, sql)}
}

func purchased(t *testing.T, o *Ops) []int64 {
	t.Helper()
	rows, err := o.S.Query(`select keystone_id from purchased_specialization_keystones order by 1`)
	if err != nil {
		t.Fatal(err)
	}
	var out []int64
	for _, r := range rows {
		out = append(out, r["keystone_id"].(int64))
	}
	return out
}

func TestEquipmentAugmentsAreWrittenAndOpenTheRightKeystones(t *testing.T) {
	for _, c := range []struct {
		name string
		item float64
		augs []any
		ids  []int64
	}{
		{"shield", 401, []any{"T6_Augment_Shield1"}, []int64{217}},
		{"power pack", 402, []any{"T6_Augment_Powerpack3"}, []int64{217}},
		{"buggy PSU", 403, []any{"T6_Augment_Vehicle_Armor1", "T6_Augment_Vehicle_GroundHandling1"}, []int64{215, 216}},
		{"light ornithopter PSU", 404, []any{"T6_Augment_Vehicle_Armor1", "T6_Augment_Vehicle_AirHandling1"}, []int64{215, 216}},
	} {
		o := equipOps(t, equipmentWorld)
		r, err := o.AugmentItem(Args{"item_id": c.item, "augments": c.augs, "grade": 5.0, "unlock_slots": true})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if int(r.(map[string]any)["slotsUnlocked"].(int64)) != len(c.ids) {
			t.Errorf("%s: %v", c.name, r)
		}
		if got := purchased(t, o); len(got) != len(c.ids) || got[0] != c.ids[0] || got[len(got)-1] != c.ids[len(c.ids)-1] {
			t.Errorf("%s: keystones %v, want %v (the clothing keystone 42 must stay shut)", c.name, got, c.ids)
		}
		st := statsOf(t, o, int64(c.item))
		for _, a := range c.augs {
			if !strings.Contains(st, `{"Name":"`+a.(string)+`"}`) {
				t.Errorf("%s: %s not written: %s", c.name, a, st)
			}
		}
		for _, a := range augments.ReadApplied(st) {
			if string(a.Quality) != "5" || !strings.Contains(string(a.RollData), `"StatRolls":[1`) {
				t.Errorf("%s: %+v", c.name, a)
			}
		}
		if !strings.Contains(st, "CurrentDurability") && c.item != 402 && c.item != 403 {
			t.Errorf("%s: the other stats are kept: %s", c.name, st)
		}
	}
}

func TestEquipmentWriteKeepsTheRollsAlreadyThereAndDropsNativeEntries(t *testing.T) {
	o := equipOps(t, equipmentWorld)
	if _, err := o.AugmentItem(Args{"item_id": 404.0, "augments": []any{"T6_Augment_Vehicle_Armor1"}, "grade": 2.0}); err != nil {
		t.Fatal(err)
	}
	want := `{"FAugmentedItemStats":[[],{"AppliedAugmentQualities":[2],"AppliedAugmentRollData":[{"AppliedEffectIndices":[],"StatRolls":[1]}],"AppliedAugments":[{"Name":"T6_Augment_Vehicle_Armor1"}]}],"FItemStackAndDurabilityStats":[[],{"CurrentDurability":50.0}]}`
	if got := statsOf(t, o, 404); got != want {
		t.Fatalf("stats:\n got %s\nwant %s", got, want)
	}
	// a second edit keeps the grade of the augment already on it and adds one at the new grade
	if _, err := o.AugmentItem(Args{"item_id": 404.0, "augments": []any{"T6_Augment_Vehicle_Armor1", "T6_Augment_Vehicle_MaxHeat1"}, "grade": 5.0}); err != nil {
		t.Fatal(err)
	}
	if got := statsOf(t, o, 404); !strings.Contains(got, `"AppliedAugmentQualities":[2,5]`) {
		t.Fatalf("%s", got)
	}
	// putting every augment back removes the whole entry and nothing else
	if _, err := o.AugmentItem(Args{"item_id": 404.0, "augments": []any{}}); err != nil {
		t.Fatal(err)
	}
	if got := statsOf(t, o, 404); strings.Contains(got, "FAugmentedItemStats") || !strings.Contains(got, "CurrentDurability") {
		t.Fatalf("%s", got)
	}
}

// Game 1.6.0.0 writes AugmentedItemHash inside FAugmentedItemStats of the clothing it has loaded, a value that follows the augment pair. Replacing the pair, removing it and giving another of
// the same item must never leave a stale hash, an entry with only a hash, or another item's hash on a new item (review of #1401).
const hashedHelmetStats = `{"FAugmentedItemStats":[[],{"AppliedAugmentQualities":[5,5],"AppliedAugmentRollData":[{"AppliedEffectIndices":[],"StatRolls":[1,1,1]},{"AppliedEffectIndices":[],"StatRolls":[1,1,1]}],"AppliedAugments":[{"Name":"T6_Augment_Armor12"},{"Name":"T6_Augment_Armor4"}],"AugmentedItemHash":3}],"FItemStackAndDurabilityStats":[[],{"CurrentDurability":50.0}]}`

func TestAugmentedItemHashIsKeptOnlyWhenNothingChangesAndNeverCopied(t *testing.T) {
	world := equipmentWorld + "\ninsert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values (410,1,1,11,'" + helmet + "',0,1790000000,'" + hashedHelmetStats + "',5);"
	o := equipOps(t, world)
	if _, err := o.AugmentItem(Args{"item_id": 410.0, "augments": []any{"T6_Augment_Armor14", "T6_Augment_Armor3"}, "grade": 5.0}); err != nil {
		t.Fatal(err)
	}
	if got := statsOf(t, o, 410); strings.Contains(got, "AugmentedItemHash") || !strings.Contains(got, `"Name":"T6_Augment_Armor14"`) {
		t.Fatalf("replace: %s", got)
	}
	// the augments already on it written again is no change at all, so the game's hash stays where it was (#1428; before, the rewrite dropped it)
	o = equipOps(t, world)
	if _, err := o.AugmentItem(Args{"item_id": 410.0, "augments": []any{"T6_Augment_Armor12", "T6_Augment_Armor4"}}); err != nil {
		t.Fatal(err)
	}
	if got := statsOf(t, o, 410); got != hashedHelmetStats || len(o.S.Ops()) != 0 {
		t.Fatalf("same pair: %s %v", got, o.S.Ops())
	}
	// removed: no entry at all
	o = equipOps(t, world)
	if _, err := o.AugmentItem(Args{"item_id": 410.0, "augments": []any{}}); err != nil {
		t.Fatal(err)
	}
	if got := statsOf(t, o, 410); strings.Contains(got, "FAugmentedItemStats") || strings.Contains(got, "AugmentedItemHash") {
		t.Fatalf("remove all: %s", got)
	}
	// a plain Give copies the stats of the oldest item of the template: the new item has no augment entry and no hash, with or without augments asked for
	for _, line := range []map[string]any{
		{"template_id": helmet, "quantity": 1.0},
		{"template_id": helmet, "quantity": 1.0, "augments": []any{"T6_Augment_Armor14"}, "grade": 5.0},
	} {
		o = equipOps(t, world)
		r, err := o.GiveItems(Args{"items": []any{line}})
		if err != nil {
			t.Fatal(err)
		}
		ids := r.(map[string]any)["itemIds"].([]int64)
		got := statsOf(t, o, ids[0])
		if len(ids) != 1 || strings.Contains(got, "AugmentedItemHash") || strings.Contains(got, `"Name":"T6_Augment_Armor12"`) || (line["augments"] == nil && strings.Contains(got, "FAugmentedItemStats")) {
			t.Fatalf("give %v: %s", line, got)
		}
	}
	// the item the stats were copied from is untouched
	if got := statsOf(t, o, 410); got != hashedHelmetStats {
		t.Fatalf("the source item changed: %s", got)
	}
}

// The queue line states the grade that is written: an augment with a minimum above the grade asked for reads at its own grade (review of #1401).
func TestQueueLineNamesTheGradeWrittenWhenTheFloorRaisesIt(t *testing.T) {
	o := equipOps(t, equipmentWorld)
	if _, err := o.GiveItems(Args{"items": []any{map[string]any{"template_id": shield, "quantity": 1.0, "augments": []any{"T6_Augment_Shield1"}, "grade": 1.0}}}); err != nil {
		t.Fatal(err)
	}
	if p := strings.Join(o.S.Pending(), " | "); !strings.Contains(p, "Field Reinforcement Module (grade 3)") || strings.Contains(p, "at grade 1") {
		t.Fatalf("%s", p)
	}
	o = equipOps(t, equipmentWorld)
	if _, err := o.GiveItems(Args{"items": []any{map[string]any{"template_id": shield, "quantity": 1.0, "augments": []any{"T6_Augment_Shield2"}, "grade": 2.0}}}); err != nil {
		t.Fatal(err)
	}
	if p := strings.Join(o.S.Pending(), " | "); !strings.Contains(p, "Field Recovery Regulator at grade 2") {
		t.Fatalf("no floor: the line is as it was: %s", p)
	}
}

func TestEquipmentRefusesWhatDoesNotFitAndLookAlikes(t *testing.T) {
	o := equipOps(t, equipmentWorld)
	for name, a := range map[string]Args{
		"two on a shield":                                         {"item_id": 401.0, "augments": []any{"T6_Augment_Shield1", "T6_Augment_Shield2"}},
		"two on a power pack":                                     {"item_id": 402.0, "augments": []any{"T6_Augment_Powerpack1", "T6_Augment_Powerpack2"}},
		"three on a PSU":                                          {"item_id": 404.0, "augments": []any{"T6_Augment_Vehicle_Armor1", "T6_Augment_Vehicle_AirHandling1", "T6_Augment_Vehicle_MaxHeat1"}},
		"a power pack augment on a shield":                        {"item_id": 401.0, "augments": []any{"T6_Augment_Powerpack1"}},
		"a shield augment on a power pack":                        {"item_id": 402.0, "augments": []any{"T6_Augment_Shield1"}},
		"a clothing augment on a shield":                          {"item_id": 401.0, "augments": []any{"T6_Augment_Armor16"}},
		"the air kit on the buggy PSU":                            {"item_id": 403.0, "augments": []any{"T6_Augment_Vehicle_AirHandling1"}},
		"the same one twice":                                      {"item_id": 404.0, "augments": []any{"T6_Augment_Vehicle_Armor1", "T6_Augment_Vehicle_Armor1"}},
		"a shield with no unique id":                              {"item_id": 405.0, "augments": []any{"T6_Augment_Shield1"}},
		"a Mk5 power pack":                                        {"item_id": 406.0, "augments": []any{"T6_Augment_Powerpack1"}},
		"a PSU that is not Unique":                                {"item_id": 407.0, "augments": []any{"T6_Augment_Vehicle_Armor1"}},
		"a PSU schematic":                                         {"item_id": 408.0, "augments": []any{"T6_Augment_Vehicle_Armor1"}},
		"the Purifier power pack (the game's filter excludes it)": {"item_id": 409.0, "augments": []any{"T6_Augment_Powerpack1"}},
	} {
		if _, err := o.AugmentItem(a); err == nil {
			t.Errorf("%s must be refused", name)
		}
	}
	if o.S.Dirty() {
		t.Fatal("refused requests must not change the save")
	}
}

// A save made before game 1.6.0.0 has no keystone for the new slots: the edit is refused in plain words and changes nothing, however many of the keystones are missing; taking augments off still works.
func TestEquipmentIsRefusedOnASaveWithoutTheNewKeystones(t *testing.T) {
	for name, world := range map[string]string{
		"none of them":           strings.Replace(equipmentWorld, keystonesNew, `insert into specialization_keystones_map(id,name) values (42,'Crafting_CraftingKeystone_ArmoirAugmentSlots10');`, 1),
		"only the first PSU one": strings.Replace(equipmentWorld, `,(216,'Crafting_CraftingKeystone_VehicleAugmentSlots81')`, ``, 1),
	} {
		o := equipOps(t, world)
		for _, item := range []float64{401, 402, 403} {
			for _, unlock := range []bool{true, false} {
				if name == "only the first PSU one" && item != 403 {
					continue
				}
				_, err := o.AugmentItem(Args{"item_id": item, "augments": []any{firstFit(item)}, "unlock_slots": unlock})
				if err == nil || !strings.Contains(err.Error(), "Blood and Ice") || !strings.Contains(err.Error(), "Nothing was changed") {
					t.Errorf("%s, item %v, unlock %v: %v", name, item, unlock, err)
				}
			}
		}
		line := map[string]any{"template_id": shield, "quantity": 1.0, "augments": []any{"T6_Augment_Shield1"}}
		if name == "only the first PSU one" {
			line = map[string]any{"template_id": psu, "quantity": 1.0, "augments": []any{"T6_Augment_Vehicle_Armor1"}}
		}
		if _, err := o.GiveItems(Args{"items": []any{line}}); err == nil || !strings.Contains(err.Error(), "Blood and Ice") {
			t.Errorf("%s: give item with an augment: %v", name, err)
		}
		if o.S.Dirty() {
			t.Fatalf("%s: a refused edit must not change the save", name)
		}
	}
	// the clothing keystone path is not touched: a helmet still takes augments on such a save
	o := equipOps(t, augmentWorld)
	if _, err := o.AugmentItem(Args{"item_id": 301.0, "augments": []any{"T6_Augment_Armor10"}, "unlock_slots": true}); err != nil {
		t.Fatal(err)
	}
	// taking the augments off needs no keystone
	o = equipOps(t, strings.Replace(equipmentWorld, keystonesNew, "", 1)+`update items set stats='{"FAugmentedItemStats":[[],{"AppliedAugmentQualities":[1],"AppliedAugmentRollData":[{"AppliedEffectIndices":[],"StatRolls":[1]}],"AppliedAugments":[{"Name":"T6_Augment_Shield1"}]}]}' where id=401;`)
	if _, err := o.AugmentItem(Args{"item_id": 401.0, "augments": []any{}}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(statsOf(t, o, 401), "Applied") {
		t.Fatal("not removed")
	}
}

func firstFit(item float64) string {
	return map[float64]string{401: "T6_Augment_Shield1", 402: "T6_Augment_Powerpack1", 403: "T6_Augment_Vehicle_Armor1"}[item]
}

func TestEquipmentOptionsSayWhatTheItemTakes(t *testing.T) {
	o := equipOps(t, equipmentWorld)
	for tmpl, want := range map[string]struct {
		kind  string
		limit int
		n     int
	}{shield: {"shield", 1, 4}, pack: {"powerPack", 1, 4}, psu: {"vehiclePsu", 2, 0}, psuLight: {"vehiclePsu", 2, 0}} {
		r, err := o.AugmentOptions(Args{"template_id": tmpl})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]any)
		if m["kind"] != want.kind || m["limit"].(int) != want.limit || (want.n > 0 && len(m["options"].([]augments.Option)) != want.n) || len(m["options"].([]augments.Option)) == 0 {
			t.Errorf("%s: %v %v %d", tmpl, m["kind"], m["limit"], len(m["options"].([]augments.Option)))
		}
		if l := m["unfitted"].([]unfittedAugment); len(l) != 0 {
			t.Errorf("every augment of the game fits some item now: %v", l)
		}
	}
	// the inventory lists the Augments button for them, and not for the look-alikes
	inv, err := o.Inventory()
	if err != nil {
		t.Fatal(err)
	}
	limits := map[int64]int{}
	for _, it := range inv.(map[string]any)["items"].([]map[string]any) {
		limits[it["id"].(int64)] = it["aug_limit"].(int)
	}
	if limits[401] != 1 || limits[402] != 1 || limits[403] != 2 || limits[404] != 2 || limits[405] != 0 || limits[406] != 0 || limits[407] != 0 || limits[408] != 0 || limits[409] != 0 {
		t.Fatalf("aug_limit: %v", limits)
	}
}

// A new augment is never stored below the lowest grade the game makes it at (#1399): Shield1 and Shield3 start at 3, Powerpack1 at 4, Shield2 at 1; one already on the item keeps what it has.
func TestEquipmentAugmentGradeIsRaisedToTheMinimum(t *testing.T) {
	o := equipOps(t, equipmentWorld)
	if _, err := o.AugmentItem(Args{"item_id": 401.0, "augments": []any{"T6_Augment_Shield1"}, "grade": 1.0}); err != nil {
		t.Fatal(err)
	}
	if got := statsOf(t, o, 401); !strings.Contains(got, `"AppliedAugmentQualities":[3]`) {
		t.Fatalf("grade 1 asked, minimum 3: %s", got)
	}
	if _, err := o.AugmentItem(Args{"item_id": 402.0, "augments": []any{"T6_Augment_Powerpack1"}, "grade": 5.0}); err != nil || !strings.Contains(statsOf(t, o, 402), `"AppliedAugmentQualities":[5]`) {
		t.Fatalf("a grade above the minimum is kept: %v %s", err, statsOf(t, o, 402))
	}
	if _, err := o.AugmentItem(Args{"item_id": 403.0, "augments": []any{"T6_Augment_Vehicle_Armor1"}, "grade": 1.0}); err != nil || !strings.Contains(statsOf(t, o, 403), `"AppliedAugmentQualities":[1]`) {
		t.Fatalf("an augment with no minimum is written at the grade asked: %v %s", err, statsOf(t, o, 403))
	}
}

// The queue (Give item) and the care package apply augments to the stacks they make: an equipment line is checked as the rest are, and written in the same edit.
func TestGiveItemsWithEquipmentAugments(t *testing.T) {
	o := equipOps(t, equipmentWorld)
	r, err := o.GiveItems(Args{"items": []any{
		map[string]any{"template_id": psu, "quantity": 1.0, "augments": []any{"T6_Augment_Vehicle_Armor1", "T6_Augment_Vehicle_GroundHandling1"}, "grade": 3.0},
		map[string]any{"template_id": shield, "quantity": 1.0, "augments": []any{"T6_Augment_Shield2"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	ids := r.(map[string]any)["itemIds"].([]int64)
	if len(ids) != 2 || !strings.Contains(statsOf(t, o, ids[0]), `"AppliedAugmentQualities":[3,3]`) || !strings.Contains(statsOf(t, o, ids[1]), `"Name":"T6_Augment_Shield2"`) {
		t.Fatalf("%v", ids)
	}
	if p := strings.Join(o.S.Pending(), " | "); !strings.Contains(p, "Hardcase Plating") || !strings.Contains(p, "Field Recovery Regulator") {
		t.Fatalf("the queue line names the augments: %s", p)
	}
	for _, bad := range []map[string]any{
		{"template_id": shield, "quantity": 1.0, "augments": []any{"T6_Augment_Shield1", "T6_Augment_Shield2"}},
		{"template_id": "PowerPack_Unique_Regen_05", "quantity": 1.0, "augments": []any{"T6_Augment_Powerpack1"}},
	} {
		if _, err := o.GiveItems(Args{"items": []any{bad}}); err == nil {
			t.Errorf("%v must be refused", bad)
		}
	}
}

// The edit is put back through the journal: a queued equipment edit is kept, replayed when the editor starts again with the same result, and dropped as a conflict (not written) when the file
// it meets no longer has the keystones the edit read, because its check of the keystone map is a hashed read of the edit.
func TestEquipmentEditIsPutBackThroughTheJournal(t *testing.T) {
	s1 := testsave.PlayerWithSQL(t, equipmentWorld)
	jp := filepath.Join(t.TempDir(), "pending.json")
	s1.EnableJournal(jp)
	o1 := &Ops{S: s1}
	if _, err := o1.AugmentItem(Args{"item_id": 403.0, "augments": []any{"T6_Augment_Vehicle_Armor1", "T6_Augment_Vehicle_IceYield1"}, "grade": 4.0, "unlock_slots": true}); err != nil {
		t.Fatal(err)
	}
	want := statsOf(t, o1, 403)
	pending := s1.Pending()
	if len(pending) != 1 {
		t.Fatalf("pending: %v", pending)
	}
	s1.Close()

	s2, err := save.Open(s1.Path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s2.Close)
	s2.EnableJournal(jp)
	o2 := &Ops{S: s2}
	if strings.Contains(statsOf(t, o2, 403), "Applied") {
		t.Fatal("the file does not hold the edit yet")
	}
	r, err := s2.RestoreJournal()
	if err != nil || r == nil || r.Applied != 1 || len(r.Conflicts) != 0 {
		t.Fatalf("put back: %+v %v", r, err)
	}
	if got := statsOf(t, o2, 403); got != want {
		t.Fatalf("put back differently:\n got %s\nwant %s", got, want)
	}
	if got := purchased(t, o2); len(got) != 2 || got[0] != 215 || got[1] != 216 {
		t.Fatalf("keystones after the put-back: %v", got)
	}
	assertDBSound(t, o2)

	// the same edit met by a file whose keystone map lacks the new keystones is not put back: with unlock_slots on, the insert of the keystones changes no row, and with it off only the hashed
	// read of the keystone map (requireEquipmentKeystones) can drop the edit, so both are tried (#1429)
	for _, unlock := range []bool{true, false} {
		s3 := testsave.PlayerWithSQL(t, equipmentWorld)
		jp3 := filepath.Join(t.TempDir(), "pending.json")
		s3.EnableJournal(jp3)
		if _, err := (&Ops{S: s3}).AugmentItem(Args{"item_id": 403.0, "augments": []any{"T6_Augment_Vehicle_Armor1"}, "unlock_slots": unlock}); err != nil {
			t.Fatal(err)
		}
		s3.Close()
		older, err := save.Open(s3.Path) // another program (the game, a restored backup) leaves the file with the keystone map of an older game
		if err != nil {
			t.Fatal(err)
		}
		if _, err := older.Mutate("an older game's map", func(m *save.Mut) error {
			_, e := m.Exec(`delete from specialization_keystones_map where id in (215,216)`)
			return e
		}); err != nil {
			t.Fatal(err)
		}
		if f := older.Flush(); !f.Saved {
			t.Fatalf("%+v", f)
		}
		older.Close()
		s4, err := save.Open(s3.Path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s4.Close)
		s4.EnableJournal(jp3)
		r, err = s4.RestoreJournal()
		if err != nil || r == nil || r.Applied != 0 || len(r.Conflicts) != 1 {
			t.Fatalf("unlock_slots %v: the edit must be dropped as a conflict: %+v %v", unlock, r, err)
		}
		if strings.Contains(statsOf(t, &Ops{S: s4}, 403), "Applied") {
			t.Fatalf("unlock_slots %v: a dropped edit must not be written", unlock)
		}
	}
}

// A queued edit is put back only onto an item that is still in this character's inventory: the ownership read is part of the edit, so a PSU that left the inventory (fitted into a vehicle) drops
// the edit as a conflict and is not written (review of #1401).
func TestQueuedEquipmentEditIsDroppedWhenTheItemLeftTheInventory(t *testing.T) {
	s1 := testsave.PlayerWithSQL(t, equipmentWorld)
	jp := filepath.Join(t.TempDir(), "pending.json")
	s1.EnableJournal(jp)
	if _, err := (&Ops{S: s1}).AugmentItem(Args{"item_id": 403.0, "augments": []any{"T6_Augment_Vehicle_Armor1"}}); err != nil {
		t.Fatal(err)
	}
	s1.Close()
	other, err := save.Open(s1.Path) // the game moved the item out of the character's inventory with its stats unchanged
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Mutate("the PSU left", func(m *save.Mut) error {
		_, e := m.Exec(`update items set inventory_id=31 where id=403`)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if f := other.Flush(); !f.Saved {
		t.Fatalf("%+v", f)
	}
	other.Close()
	s2, err := save.Open(s1.Path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s2.Close)
	s2.EnableJournal(jp)
	r, err := s2.RestoreJournal()
	if err != nil || r == nil || r.Applied != 0 || len(r.Conflicts) != 1 {
		t.Fatalf("the edit must be dropped as a conflict: %+v %v", r, err)
	}
	if strings.Contains(statsOf(t, &Ops{S: s2}, 403), "Applied") {
		t.Fatal("a dropped edit must not be written")
	}
}

// Applying the augments an item already has again (the editor's Apply with nothing changed) is not an edit: no operation is queued, the stats are byte for byte as they were (the hash the
// game wrote stays), and the answer says nothing was changed. A different list still writes (#1428).
func TestApplyingTheSameAugmentsAgainMakesNoEdit(t *testing.T) {
	world := equipmentWorld + "\ninsert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values (410,1,1,11,'" + helmet + "',0,1790000000,'" + hashedHelmetStats + "',5);"
	o := equipOps(t, world)
	same := Args{"item_id": 410.0, "augments": []any{"T6_Augment_Armor12", "T6_Augment_Armor4"}, "grade": 3.0}
	for i := 0; i < 2; i++ { // twice: the second call is no different from the first
		r, err := o.AugmentItem(same)
		if err != nil {
			t.Fatal(err)
		}
		a := r.(map[string]any)
		if a["changed"] != false || !strings.Contains(fmt.Sprint(a["note"]), "nothing was changed") || a["ok"] != true || a["augments"] != 2 {
			t.Fatalf("the answer: %v", a)
		}
		if got := statsOf(t, o, 410); got != hashedHelmetStats || len(o.S.Ops()) != 0 {
			t.Fatalf("call %d wrote: %s %v", i+1, got, o.S.Ops())
		}
	}
	// the same two in another order is a change, and so is a different one: both write, and the hash is dropped as before
	for _, ids := range [][]any{{"T6_Augment_Armor4", "T6_Augment_Armor12"}, {"T6_Augment_Armor12", "T6_Augment_Armor3"}, {"T6_Augment_Armor12"}} {
		o = equipOps(t, world)
		r, err := o.AugmentItem(Args{"item_id": 410.0, "augments": ids, "grade": 3.0})
		if err != nil {
			t.Fatal(err)
		}
		if a := r.(map[string]any); a["changed"] != true || a["note"] != nil || len(o.S.Ops()) != 1 || strings.Contains(statsOf(t, o, 410), "AugmentedItemHash") {
			t.Fatalf("%v: %v %v %s", ids, a, o.S.Ops(), statsOf(t, o, 410))
		}
	}
	// asking for the slot keystones with the same augments is still an edit when one is missing (the helmet's clothing keystones are not bought in this world): the keystones are
	// bought, the answer says changed, one operation is queued, and the item's stats are byte for byte as they were
	o = equipOps(t, world)
	r, err := o.AugmentItem(Args{"item_id": 410.0, "augments": []any{"T6_Augment_Armor12", "T6_Augment_Armor4"}, "unlock_slots": true})
	if err != nil {
		t.Fatal(err)
	}
	if a := r.(map[string]any); a["slotsUnlocked"].(int64) <= 0 || a["changed"] != true || a["note"] != nil || len(o.S.Ops()) != 1 || statsOf(t, o, 410) != hashedHelmetStats {
		t.Fatalf("the keystones were missing: %v %v %s", a, o.S.Ops(), statsOf(t, o, 410))
	}
}

// Taking every augment off still writes when the item's stats hold an FAugmentedItemStats entry that holds no augment ReadApplied can read (an entry cut short, or one with an empty list):
// the entry is removed, as before. Only an item with no such entry at all is left alone (#1428).
func TestRemovingAllAugmentsStillWritesWhenTheEntryHoldsNoReadableAugment(t *testing.T) {
	for name, stats := range map[string]string{
		"an entry cut short":    `{"FAugmentedItemStats":[[]],"FItemStackAndDurabilityStats":[[],{"CurrentDurability":50.0}]}`,
		"an empty augment list": `{"FAugmentedItemStats":[[],{"AppliedAugments":[],"AppliedAugmentQualities":[],"AppliedAugmentRollData":[]}],"FItemStackAndDurabilityStats":[[],{"CurrentDurability":50.0}]}`,
	} {
		o := equipOps(t, equipmentWorld+"\ninsert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values (410,1,1,11,'"+helmet+"',0,1790000000,'"+stats+"',5);")
		r, err := o.AugmentItem(Args{"item_id": 410.0, "augments": []any{}})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := statsOf(t, o, 410); strings.Contains(got, "FAugmentedItemStats") || !strings.Contains(got, "CurrentDurability") || len(o.S.Ops()) != 1 || r.(map[string]any)["changed"] != true {
			t.Fatalf("%s: %s %v %v", name, got, o.S.Ops(), r)
		}
	}
	// an item with no such entry is not an edit
	o := equipOps(t, equipmentWorld)
	r, err := o.AugmentItem(Args{"item_id": 402.0, "augments": []any{}})
	if err != nil || r.(map[string]any)["changed"] != false || len(o.S.Ops()) != 0 {
		t.Fatalf("%v %v %v", r, err, o.S.Ops())
	}
}
