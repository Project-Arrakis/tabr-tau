package ops

import (
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// #1367: the catalog id of Desert Mechanic Set 02 is the game's item row (_02_), while the game's table of unlockable building sets, which is what the learned-set table
// holds, spells the set MTX_Neut_DesertMechanicSet02_Patent. The learned-set checks and the Unlock all building sets write keep the unlockable-sets spelling.
func TestDesertMechanicSet02KeepsItsUnlockSpellingInTheLearnedSets(t *testing.T) {
	const item, set = "MTX_Neut_DesertMechanicSet_02_Patent", "MTX_Neut_DesertMechanicSet02_Patent"
	learned := func(o *Ops, id string) int64 {
		return mustOne(t, o, `select count(*) n from building_progression_learned_building_sets where character_id=1 and learned_building_set=?`, id)["n"].(int64)
	}
	rowOf := func(o *Ops) map[string]CatalogRow {
		r, err := o.BuildingSets()
		if err != nil {
			t.Fatal(err)
		}
		by := map[string]CatalogRow{}
		for _, x := range r.(map[string]any)["rows"].([]CatalogRow) {
			by[x.ID] = x
		}
		return by
	}
	if !learnedAlias(map[string]bool{set: true}, item) || learnedAlias(map[string]bool{}, item) {
		t.Error("a set learned under the unlockable-sets spelling counts as learned for the item id, and nothing else does")
	}

	// A character that has learned the set under the game's table spelling: the row shows learned and the old spelling is not a "not in the catalog" row.
	o := &Ops{S: testsave.PlayerWithSQL(t, `insert into building_progression_learned_building_sets(character_id,learned_building_set) values (1,'`+set+`');`)}
	by := rowOf(o)
	if x, ok := by[item]; !ok || !x.Learned || !x.InCatalog || x.Name != "Desert Mechanic Set 02" {
		t.Errorf("%s is listed as %+v %v, want learned", item, x, ok)
	}
	if x, ok := by[set]; ok {
		t.Errorf("%s must not be a row of its own: %+v", set, x)
	}
	if _, err := o.UnlockAllBuildingSets(); err != nil {
		t.Fatal(err)
	}
	if learned(o, set) != 1 || learned(o, item) != 0 {
		t.Errorf("a set already learned is not taught again under the item spelling: %d under the table's, %d under the item's", learned(o, set), learned(o, item))
	}

	// A character that has not: Unlock all building sets writes the unlockable-sets spelling, once, and a second run adds nothing.
	o = &Ops{S: testsave.PlayerWithSQL(t, ``)}
	if _, err := o.UnlockAllBuildingSets(); err != nil {
		t.Fatal(err)
	}
	if learned(o, set) != 1 || learned(o, item) != 0 {
		t.Errorf("Unlock all building sets wrote %d rows under the table's spelling and %d under the item's, want 1 and 0", learned(o, set), learned(o, item))
	}
	if x := rowOf(o)[item]; !x.Learned {
		t.Errorf("%s must show as learned after Unlock all: %+v", item, x)
	}
	r, err := o.UnlockAllBuildingSets()
	if err != nil || r.(map[string]any)["added"].(int) != 0 {
		t.Errorf("a second run adds nothing: %v %v", r, err)
	}
}

// #1367: the sets the catalog names by their item id that the unlockable-sets table has no row for are written under the item id, as before; and the building set the game's
// text names EMPTY_TEXT is a real learnable set that Unlock all building sets keeps teaching.
func TestUnlockAllBuildingSetsKeepsWritingTheItemIdOfTheOtherSets(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, ``)}
	if _, err := o.UnlockAllBuildingSets(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"MTX_Atre_BreakfastRoomSet_Patent", "MTX_Neut_Raider_Makeshift_Lampost_Placeable_Patent", "Console_Placeable_Playstation_Patent", "Console_Placeable_Xbox_Patent",
		"MTX_Observer_Building_Set_Extension_Patent", "MTX_Roof_Spire_Pack_1_Patent", "MTX_Roof_Spire_Pack_2_Patent", "MTX_WaterCrisis_Pauls_Throne_Patent",
	} {
		if n := mustOne(t, o, `select count(*) n from building_progression_learned_building_sets where character_id=1 and learned_building_set=?`, id)["n"].(int64); n != 1 {
			t.Errorf("%s: %d learned rows, want 1", id, n)
		}
	}
}
