package ops

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// The six type-restricted storage boxes of game 1.6.0.0 (#1408), each in both spellings, exactly as the building_type column would hold them. No
// save of ours holds a placed one yet, so the spelling a single-player save writes is not known and both are listed.
var typedBoxNames = []struct{ BuildingType, Label string }{
	{"AmmoContainer_Placeable", "Ammunition Chest"}, {"C4AmmoContainer_Placeable", "Ammunition Chest"},
	{"ComponentsContainer_Placeable", "Salvage Locker"}, {"C4ComponentsContainer_Placeable", "Salvage Locker"},
	{"MedicalContainer_Placeable", "Medical Storage Bin"}, {"C4MedicalContainer_Placeable", "Medical Storage Bin"},
	{"OreContainer_Placeable", "Mineral Vault"}, {"C4OreContainer_Placeable", "Mineral Vault"},
	{"SandContainer_Placeable", "Sand Silo"}, {"C4SandContainer_Placeable", "Sand Silo"},
	{"SchematicContainer_Placeable", "Schematic Archive"}, {"C4SchematicContainer_Placeable", "Schematic Archive"},
}

// storageTypesWorld is one base (totem 601, entity -601) with one box for each building type of the Storage group, written as the group
// spells it (lower case, which also proves the match ignores case), and the same twelve typed boxes spelled as the game does (mixed case). Every
// box is at its own place on the Hagga Basin, holds two stacks and has 20 slots. Box n has placeable id 1000+n, inventory 2000+n, and its stacks
// are 3000+2n and 3001+2n.
func storageTypesWorld(types []string) string {
	var b strings.Builder
	b.WriteString(`insert into actors(id,class,map,location_x,location_y,location_z) values (601,'/Game/BP_Totem.BP_Totem_C','HaggaBasin',5000,6000,0)`)
	for i := range types {
		fmt.Fprintf(&b, ",(%d,'p','HaggaBasin',%d,%d,0)", 1000+i, 5100+i, 6100+i)
	}
	b.WriteString(`;
insert into totems(id) values (601);
insert into fgl_entities(entity_id,components) values (-601, jsonb('{}'));
insert into actor_fgl_entities(actor_id,entity_id,slot_name) values (601,-601,'Actor');
insert into placeables(id,owner_entity_id,building_type,last_placed_by_player_id) values `)
	for i, t := range types {
		fmt.Fprintf(&b, "%s(%d,-601,'%s',1)", comma(i), 1000+i, t)
	}
	b.WriteString(";\ninsert into inventories(id,actor_id,inventory_type,max_item_count,max_item_volume) values ")
	for i := range types {
		fmt.Fprintf(&b, "%s(%d,%d,4,20,1000.0)", comma(i), 2000+i, 1000+i)
	}
	b.WriteString(";\ninsert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values ")
	for i := range types {
		fmt.Fprintf(&b, "%s(%d,%d,500,0,'CopperOre',0,1790000000,'{}',0),(%d,%d,3,1,'Knife',0,1790000000,'{}',0)", comma(i), 3000+2*i, 2000+i, 3001+2*i, 2000+i)
	}
	b.WriteString(";")
	return b.String()
}

func comma(i int) string {
	if i == 0 {
		return ""
	}
	return ","
}

// The twelve typed spellings are the typeRestrictedStorage keys and nothing else, and every one is a type of the Storage group: the list in the
// test and the list in the code cannot drift apart.
func TestTypeRestrictedStorageIsTheSixBoxesInBothSpellings(t *testing.T) {
	if len(typeRestrictedStorage) != len(typedBoxNames) {
		t.Fatalf("typeRestrictedStorage has %d types, the six boxes in both spellings are %d", len(typeRestrictedStorage), len(typedBoxNames))
	}
	for _, n := range typedBoxNames {
		key := strings.ToLower(n.BuildingType)
		if typeRestrictedStorage[key] != n.Label {
			t.Errorf("%s: label %q, want %q", n.BuildingType, typeRestrictedStorage[key], n.Label)
		}
		if storageTypes[key] != n.Label {
			t.Errorf("%s is not in the Storage group (the Live Map list) with the label %q: %q", n.BuildingType, n.Label, storageTypes[key])
		}
		// both spellings of one box carry one label
		if plain := strings.Replace(key, "c4", "", 1); typeRestrictedStorage[plain] != n.Label {
			t.Errorf("%s and %s have different labels", key, plain)
		}
	}
}

// Every building type of the Storage group (the plain boxes and the typed ones, as the group spells them) is counted by Bases > Inventory
// (BaseInventory), by the Storage list and by the Live Map's storage markers, with its label and its items. A type added to the group later is
// covered by this test without a change here.
func TestEveryStorageGroupTypeIsCountedByBasesInventoryAndTheLiveMap(t *testing.T) {
	var types []string
	for ty := range storageTypes {
		types = append(types, ty)
	}
	slices.Sort(types)
	if len(types) < 18 {
		t.Fatalf("the Storage group lists %d types, the six plain ones and the twelve typed ones are 18", len(types))
	}
	o := &Ops{S: testsave.PlayerWithSQL(t, storageTypesWorld(types))}

	r, err := o.BaseInventory(601)
	if err != nil {
		t.Fatal(err)
	}
	inv := r.(map[string]any)
	byActor := map[int64]map[string]any{}
	for _, c := range inv["containers"].([]map[string]any) {
		byActor[c["actor_id"].(int64)] = c
	}
	for i, ty := range types {
		c := byActor[int64(1000+i)]
		if c == nil {
			t.Errorf("%s: Bases > Inventory does not list the box", ty)
			continue
		}
		if c["group"] != "storage" || c["type"] != storageTypes[ty] || c["name"] != storageTypes[ty] || c["items"].(int64) != 2 || c["max_item_count"].(int64) != 20 || c["inventory_id"].(int64) != int64(2000+i) {
			t.Errorf("%s: wrong row %v", ty, c)
		}
	}
	for _, g := range inv["groups"].([]map[string]any) {
		if g["id"] == "storage" && g["count"].(int) != len(types) {
			t.Errorf("the Storage group counts %v boxes, there are %d", g["count"], len(types))
		}
	}

	s, err := o.Storage()
	if err != nil {
		t.Fatal(err)
	}
	if rows := s.([]map[string]any); len(rows) != len(types) {
		t.Errorf("the Storage list has %d boxes, there are %d", len(rows), len(types))
	}

	lm, err := o.LiveMap("HaggaBasin")
	if err != nil {
		t.Fatal(err)
	}
	marked := map[int64]string{}
	for _, m := range lm.(map[string]any)["storage"].([]map[string]any) {
		marked[m["id"].(int64)], _ = m["name"].(string)
	}
	for i, ty := range types {
		if marked[int64(1000+i)] != storageTypes[ty] {
			t.Errorf("%s: the Live Map marker is %q, want %q", ty, marked[int64(1000+i)], storageTypes[ty])
		}
	}
}

// The same count with the typed boxes spelled as the game does (mixed case, plain and C4), and with the scope of the write routes: a typed box's own
// stacks can be edited and deleted, as in any other box, and its inventory is a base container; Give item into it is refused and puts nothing in.
func TestTypedBoxesAsTheGameSpellsThem(t *testing.T) {
	var types []string
	for _, n := range typedBoxNames {
		types = append(types, n.BuildingType)
	}
	types = append(types, "GenericContainer_Placeable") // the control: an ordinary Chest
	o := &Ops{S: testsave.PlayerWithSQL(t, storageTypesWorld(types))}

	r, err := o.BaseInventory(601)
	if err != nil {
		t.Fatal(err)
	}
	labelOf := map[int64]string{}
	for _, c := range r.(map[string]any)["containers"].([]map[string]any) {
		labelOf[c["actor_id"].(int64)] = c["type"].(string)
	}
	for i, n := range typedBoxNames {
		if labelOf[int64(1000+i)] != n.Label {
			t.Errorf("%s: Bases > Inventory shows %q, want %q", n.BuildingType, labelOf[int64(1000+i)], n.Label)
		}
	}

	count := func(inv int) int64 {
		row, err := o.S.One(`select count(*) n from items where inventory_id=?`, inv)
		if err != nil {
			t.Fatal(err)
		}
		return row["n"].(int64)
	}
	for i, n := range typedBoxNames {
		inv := 2000 + i
		_, err := o.GiveToInventory(Args{"inventory_id": float64(inv), "template_id": "Literjon", "quantity": 1.0})
		if err == nil || !errors.Is(err, apierr.ErrBadArgument) || !strings.Contains(err.Error(), "takes only certain items") {
			t.Errorf("%s: Give item into a type-restricted box must be refused with the reason, got %v", n.BuildingType, err)
		}
		if got := count(inv); got != 2 {
			t.Errorf("%s: the refused Give changed the box: %d stacks, want 2", n.BuildingType, got)
		}
		if ok, err := o.baseContainerInventory(int64(inv)); err != nil || !ok {
			t.Errorf("%s: the box is a container of the base (%v, %v)", n.BuildingType, ok, err)
		}
	}
	chest := 2000 + len(typedBoxNames)
	if _, err := o.GiveToInventory(Args{"inventory_id": float64(chest), "template_id": "Literjon", "quantity": 1.0}); err != nil {
		t.Fatalf("Give item into an ordinary Chest still works: %v", err)
	}
	if got := count(chest); got != 3 {
		t.Fatalf("the Chest holds %d stacks, want 3", got)
	}
}
