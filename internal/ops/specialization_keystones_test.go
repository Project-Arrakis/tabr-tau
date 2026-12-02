package ops

import (
	"encoding/json"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/catalog"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// A made-up save whose keystone list holds, for Crafting, four names of the game's list and one the game's list does not have; for Sabotage one keystone whose id says Exploration; and
// for Combat two. The character owns two Crafting keystones (one of them listed after the others by level), the Sabotage one and no Combat one.
const keystoneListWorld = `
insert into specialization_keystones_map(id,name) values
  (1,'Crafting_CraftingKeystone_RefiningYield85'),(2,'Crafting_CraftingKeystone_ArmoirAugmentSlots10'),(3,'Crafting_CraftingKeystone_RefiningYield12'),
  (4,'Crafting_CraftingKeystone_NotInTheGamesList'),(5,'Crafting_CraftingKeystone_RecyclingYield14'),
  (6,'Sabotage_ExplorationKeystone_SubFiefLimit4'),
  (7,'Combat_CombatKeystone_SkillPoint1'),(8,'Combat_CombatKeystone_MaxStamina2');
insert into purchased_specialization_keystones(player_id,keystone_id) values (1,1),(1,2),(1,6);`

func keystoneOps(t *testing.T) *Ops {
	t.Helper()
	return &Ops{S: testsave.PlayerWithSQL(t, keystoneListWorld)}
}

func ids(list []SpecKeystone) []string {
	out := make([]string, len(list))
	for i, k := range list {
		out[i] = k.ID
	}
	return out
}

func TestSpecKeystoneListIsTheSetTheCountsCount(t *testing.T) {
	r, err := keystoneOps(t).Specs(nil)
	if err != nil {
		t.Fatal(err)
	}
	by := rowsOf(r)
	for track, row := range by {
		earned := int64(0)
		for _, k := range row.Keystones {
			if k.Earned {
				earned++
			}
		}
		if int64(len(row.Keystones)) != row.KeystoneTotal || earned != row.KeystoneOwned {
			t.Errorf("%s: the list has %d entries, %d earned; the bar says %d / %d", track, len(row.Keystones), earned, row.KeystoneOwned, row.KeystoneTotal)
		}
	}
	c := by["Crafting"]
	if c.KeystoneTotal != 5 || c.KeystoneOwned != 2 {
		t.Fatalf("Crafting %d / %d", c.KeystoneOwned, c.KeystoneTotal)
	}
	// the game's order (level), the game's names, the earned flag from the purchases; the id the game's list lacks goes last and has no name
	want := []SpecKeystone{
		{ID: "Crafting_CraftingKeystone_ArmoirAugmentSlots10", Name: "Garment Augmentation Limit", Earned: true},
		{ID: "Crafting_CraftingKeystone_RefiningYield12", Name: "Superior Spice Yield"},
		{ID: "Crafting_CraftingKeystone_RecyclingYield14", Name: mustName(t, "Crafting_CraftingKeystone_RecyclingYield14")},
		{ID: "Crafting_CraftingKeystone_RefiningYield85", Name: mustName(t, "Crafting_CraftingKeystone_RefiningYield85"), Earned: true},
		{ID: "Crafting_CraftingKeystone_NotInTheGamesList"},
	}
	if len(c.Keystones) != len(want) {
		t.Fatalf("Crafting list = %+v", c.Keystones)
	}
	for i := range want {
		if c.Keystones[i] != want[i] {
			t.Errorf("Crafting[%d] = %+v, want %+v", i, c.Keystones[i], want[i])
		}
	}
	// the game lists 47 for Crafting; the save's list holds four of them
	if c.KeystonesNotInSave != 43 {
		t.Errorf("not in the save = %d, want 43", c.KeystonesNotInSave)
	}
}

func mustName(t *testing.T, id string) string {
	t.Helper()
	k, ok := catalog.Keystone(id)
	if !ok || k.Name == "" {
		t.Fatalf("%s has no name in the game's list", id)
	}
	return k.Name
}

// A keystone belongs to the specialization its save name starts with: the one whose id says Exploration is Sabotage's.
func TestSpecKeystoneMembershipIsTheSavesPrefix(t *testing.T) {
	r, _ := keystoneOps(t).Specs(nil)
	by := rowsOf(r)
	if got := ids(by["Sabotage"].Keystones); len(got) != 1 || got[0] != "Sabotage_ExplorationKeystone_SubFiefLimit4" || !by["Sabotage"].Keystones[0].Earned {
		t.Errorf("Sabotage = %+v", by["Sabotage"].Keystones)
	}
	if len(by["Exploration"].Keystones) != 0 {
		t.Errorf("Exploration = %+v: a keystone is not listed under a specialization its name does not start with", by["Exploration"].Keystones)
	}
	cb := by["Combat"].Keystones
	if len(cb) != 2 || cb[0].ID != "Combat_CombatKeystone_SkillPoint1" || cb[0].Earned || cb[1].Earned || cb[0].Name != "Skill Points" {
		t.Errorf("Combat = %+v", cb)
	}
}

// With no keystone in the save's list the lists are empty arrays (never null), so the page can tell "none" from "no answer".
func TestSpecKeystoneListIsAnEmptyArrayWhenTheSaveHasNone(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, `select 1;`)}
	r, err := o.Specs(nil)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(r)
	var back struct {
		Rows []struct {
			Track              string          `json:"track"`
			Keystones          *[]SpecKeystone `json:"keystones"`
			KeystonesNotInSave int             `json:"keystonesNotInSave"`
			Extra              map[string]any  `json:"-"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(b, &back); err != nil || len(back.Rows) != 5 {
		t.Fatalf("%v %d", err, len(back.Rows))
	}
	for _, row := range back.Rows {
		if row.Keystones == nil || len(*row.Keystones) != 0 || row.KeystonesNotInSave != 47 {
			t.Errorf("%s: keystones %v, not in the save %d", row.Track, row.Keystones, row.KeystonesNotInSave)
		}
	}
}

// Grant all and Reset all keep the list and the counts in step: after a grant every entry is earned, after a reset none.
func TestSpecKeystoneListFollowsGrantAndReset(t *testing.T) {
	o := keystoneOps(t)
	if _, err := o.GrantAllKeystones(); err != nil {
		t.Fatal(err)
	}
	r, _ := o.Specs(nil)
	for track, row := range rowsOf(r) {
		for _, k := range row.Keystones {
			if !k.Earned {
				t.Errorf("%s: %s is not earned after Grant all", track, k.ID)
			}
		}
		if int64(len(row.Keystones)) != row.KeystoneOwned {
			t.Errorf("%s: %d listed, %d owned", track, len(row.Keystones), row.KeystoneOwned)
		}
	}
	if _, err := o.ResetAllKeystones(); err != nil {
		t.Fatal(err)
	}
	r, _ = o.Specs(nil)
	for track, row := range rowsOf(r) {
		for _, k := range row.Keystones {
			if k.Earned {
				t.Errorf("%s: %s is earned after Reset all", track, k.ID)
			}
		}
		if row.KeystoneOwned != 0 {
			t.Errorf("%s: %d owned after reset", track, row.KeystoneOwned)
		}
	}
}

// Reading the specializations writes nothing: the keystone tables are the same before and after.
func TestSpecKeystoneListIsReadOnly(t *testing.T) {
	o := keystoneOps(t)
	count := func() (int64, int64) {
		a := mustOne(t, o, `select count(*) c from purchased_specialization_keystones`)["c"].(int64)
		b := mustOne(t, o, `select count(*) c from specialization_keystones_map`)["c"].(int64)
		return a, b
	}
	a0, b0 := count()
	for i := 0; i < 3; i++ {
		if _, err := o.Specs(nil); err != nil {
			t.Fatal(err)
		}
	}
	if a1, b1 := count(); a1 != a0 || b1 != b0 {
		t.Errorf("tables changed: %d,%d -> %d,%d", a0, b0, a1, b1)
	}
}
