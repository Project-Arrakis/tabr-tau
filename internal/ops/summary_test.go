package ops

import (
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// The character (controller 1, pawn 2, account 1) with the same kinds of values a real save holds: FLevelComponent and
// FHealthComponent on the DuneCharacter entity, Intel in actors.properties, hydration in gas_attributes, a faction row owned
// by the controller and a virtual currency balance. The fixture already gives the pawn 100 Solari Coin.
const summaryWorld = `
insert into fgl_entities(entity_id,components) values (-10, jsonb('{"FLevelComponent":[[],{"TotalXPEarned":20000,"TotalSkillPoints":35,"UnspentSkillPoints":5}],"FHealthComponent":[[],{"m_CurrentHealth":112.5}]}'));
insert into actor_fgl_entities(actor_id,entity_id,slot_name) values (2,-10,'DuneCharacter');
update actors set properties=jsonb('{"TechKnowledgePlayerComponent":{"m_TechKnowledgePoints":300}}'),
  gas_attributes=jsonb('{"DuneHydrationAttributeSet":{"CurrentHydration":{"CurrentValue":52.5}},"DuneSpiceAddictionAttributeSet":{"SpiceAddictionLevel":{"CurrentValue":0.0}}}') where id=2;
insert into factions(id,name) values (2,'Harkonnen');
insert into player_faction(actor_id,faction_id,utc_time_faction_change) values (1,2,1);
insert into player_virtual_currency_balances(player_controller_id,currency_id,balance) values (1,0,250000);
-- Processed Ice: two stacks in the backpack (inventory 1) and one in the pawn's loadout (inventory 41), which all count; one on another character (inventory 42), which must not.
insert into inventories(id,actor_id,inventory_type,max_item_count,max_item_volume) values (41,2,15,8,1000.0),(42,99,0,8,1000.0);
insert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values
  (4001,1,2500,2,'ProcessedIce',0,1790000000,'{}',0),(4002,1,1200,3,'ProcessedIce',0,1790000000,'{}',0),
  (4003,41,700,0,'ProcessedIce',0,1790000000,'{}',0),(4004,42,900,0,'ProcessedIce',0,1790000000,'{}',0);`

func TestSummaryReadsTheCharacterFromTheSave(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, summaryWorld)}
	r, err := o.Summary()
	if err != nil {
		t.Fatal(err)
	}
	s := r.(map[string]any)
	if s["name"] != "Tester" || s["map"] != "HaggaBasin" || s["faction"] != "Harkonnen" || s["status"] != "Offline" {
		t.Fatalf("identity: %v", s)
	}
	// 20,000 XP is level 36, and a level-36 character has 35 skill points in total.
	if s["xp"].(int64) != 20000 || s["level"].(int) != 36 {
		t.Fatalf("xp and level: %v %v", s["xp"], s["level"])
	}
	if sp := s["skillPoints"].(map[string]any); sp["unspent"].(int64) != 5 || sp["total"].(int64) != 35 {
		t.Fatalf("skill points: %v", sp)
	}
	if in := s["intel"].(map[string]any); in["points"].(int64) != 300 || in["max"].(int) != 2779 {
		t.Fatalf("intel: %v", in)
	}
	v := s["vitals"].(map[string]any)
	if v["health"].(float64) != 112.5 || v["hydration"].(float64) != 52.5 || v["spiceAddiction"].(float64) != 0 || v["healthMinMax"].(int) != 150 {
		t.Fatalf("vitals: %v", v)
	}
	ids := s["ids"].(map[string]any)
	if ids["actor"].(int64) != 2 || ids["account"].(int64) != 1 || ids["controller"].(int64) != 1 {
		t.Fatalf("ids: %v", ids)
	}
	id := s["identity"].(map[string]any)
	if id["platform"] != "Tester" || id["platformId"] != "PLATFORM-TEST" || id["funcomId"] != "FUNCOM-TEST" || id["flsId"] != "u" {
		t.Fatalf("identity block: %v", id)
	}
	// Solari in wallet (virtual currency), Solari in backpack (item stacks), then the secondary wallet, always shown, then the Processed Ice the pawn carries in every inventory (2,500 + 1,200 in the backpack + 700 in the loadout; not another character's 900).
	tiles := s["currency"].([]map[string]any)
	want := []struct {
		label string
		n     int64
	}{{"Solari in wallet", 250000}, {"Solari in backpack", 100}, {"House credit in wallet", 0}, {"Processed Ice carried", 4400}}
	if len(tiles) != len(want) {
		t.Fatalf("currency tiles: %v", tiles)
	}
	for i, w := range want {
		if tiles[i]["label"] != w.label || tiles[i]["balance"].(int64) != w.n {
			t.Errorf("tile %d = %v, want %s %d", i, tiles[i], w.label, w.n)
		}
	}
}

// A save missing the components still answers: absent values are left out, never invented.
func TestSummaryWithNothingButTheCharacter(t *testing.T) {
	o := &Ops{S: testsave.Player(t)}
	r, err := o.Summary()
	if err != nil {
		t.Fatal(err)
	}
	s := r.(map[string]any)
	if s["name"] != "Tester" {
		t.Fatalf("%v", s)
	}
	for _, k := range []string{"level", "xp", "skillPoints", "intel", "faction"} {
		if _, has := s[k]; has {
			t.Errorf("%s must be absent when the save has no data for it: %v", k, s[k])
		}
	}
}

func TestXPToLevel(t *testing.T) {
	cases := map[int64]int{-5: 0, 0: 0, 39: 0, 40: 1, 214: 1, 215: 2, 344440: 200, 9999999: 200}
	for xp, want := range cases {
		if got := xpToLevel(xp); got != want {
			t.Errorf("xpToLevel(%d) = %d, want %d", xp, got, want)
		}
	}
}

// A character with no Processed Ice still has the tile, at 0: shown always, like the wallets, never left out or invented.
func TestSummaryProcessedIceIsZeroWhenThereIsNone(t *testing.T) {
	o := &Ops{S: testsave.Player(t)}
	r, err := o.Summary()
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, tile := range r.(map[string]any)["currency"].([]map[string]any) {
		if tile["label"] == "Processed Ice carried" {
			found = true
			if tile["balance"].(int64) != 0 {
				t.Fatalf("balance = %v, want 0", tile["balance"])
			}
		}
	}
	if !found {
		t.Fatal("the Processed Ice tile is missing")
	}
}
