package ops

import (
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// The cold record of a character in a save of game 1.6.0.0 (a made-up fixture in the shape the game writes: the attribute set holds only ColdLevelCurrent, and the
// number of frostbite stacks is kept in the pawn's properties). The game's own saves hold both as JSON numbers.
func coldWorld(gas, props string) string {
	return `update actors set properties=jsonb('` + props + `'), gas_attributes=jsonb('` + gas + `') where id=2;`
}

func coldVitals(t *testing.T, sql string) map[string]any {
	t.Helper()
	o := &Ops{S: testsave.PlayerWithSQL(t, sql)}
	r, err := o.Summary()
	if err != nil {
		t.Fatal(err)
	}
	return r.(map[string]any)["vitals"].(map[string]any)
}

func TestSummaryReadsTheColdLevelAndTheFrostbiteStacks(t *testing.T) {
	v := coldVitals(t, coldWorld(
		`{"DuneHydrationAttributeSet":{"CurrentHydration":{"CurrentValue":52.5}},"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":17.468349,"CurrentValue":17.468349}}}`,
		`{"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":2}}`))
	if v["cold"] != 17.468349 || v["frostbiteStacks"] != 2.0 {
		t.Fatalf("cold %v (%T), frostbite stacks %v (%T)", v["cold"], v["cold"], v["frostbiteStacks"], v["frostbiteStacks"])
	}
	if v["hydration"].(float64) != 52.5 { // the line next to it is unchanged
		t.Fatalf("hydration: %v", v["hydration"])
	}
}

// A level of 0 is an answer (the bar is empty); a save made before the cold system has no record, and the page shows a dash for it, not a 0.
func TestSummaryColdZeroIsAnAnswerAndNoRecordIsNot(t *testing.T) {
	v := coldVitals(t, coldWorld(
		`{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":0.0,"CurrentValue":0.0}}}`,
		`{"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":0}}`))
	if v["cold"] != 0.0 || v["frostbiteStacks"] != 0.0 {
		t.Fatalf("an empty bar: cold %v, stacks %v", v["cold"], v["frostbiteStacks"])
	}
	v = coldVitals(t, coldWorld(`{"DuneHydrationAttributeSet":{"CurrentHydration":{"CurrentValue":52.5}}}`, `{"TechKnowledgePlayerComponent":{"m_TechKnowledgePoints":300}}`))
	if v["cold"] != nil || v["frostbiteStacks"] != nil {
		t.Fatalf("a save with no cold record: cold %v, stacks %v", v["cold"], v["frostbiteStacks"])
	}
}

// The value is read in the type it is saved in: text such as "7.21519" (what an older or hand-edited save holds) is read as that number; text that is not a number, a
// boolean, an object and a missing value give nothing.
func TestSummaryColdReadsTheStoredTypeAndRefusesTheRest(t *testing.T) {
	for _, c := range []struct {
		name, level string
		want        any
	}{
		{"text", `"7.21519"`, 7.21519},
		{"integer", `12`, 12.0},
		{"words", `"cold"`, nil},
		{"boolean", `true`, nil},
		{"object", `{"x":1}`, nil},
		{"null", `null`, nil},
	} {
		v := coldVitals(t, coldWorld(`{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"CurrentValue":`+c.level+`}}}`, `{}`))
		if v["cold"] != c.want {
			t.Errorf("%s: cold = %v (%T), want %v", c.name, v["cold"], v["cold"], c.want)
		}
	}
}

// The read changes nothing: the character's records are the same after the summary as before it.
func TestSummaryColdReadWritesNothing(t *testing.T) {
	s := testsave.PlayerWithSQL(t, coldWorld(`{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":3.5,"CurrentValue":3.5}}}`, `{"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":1}}`))
	before, err := s.One(`select json(gas_attributes) g, json(properties) p from actors where id=2`)
	if err != nil {
		t.Fatal(err)
	}
	o := &Ops{S: s}
	if _, err := o.Summary(); err != nil {
		t.Fatal(err)
	}
	after, err := s.One(`select json(gas_attributes) g, json(properties) p from actors where id=2`)
	if err != nil {
		t.Fatal(err)
	}
	if before["g"] != after["g"] || before["p"] != after["p"] {
		t.Fatalf("the summary changed the record: %v -> %v", before, after)
	}
	if s.Dirty() {
		t.Fatal("the summary left an edit pending")
	}
}

// The inventory list says what the game's tables give a piece of gear against the cold (read only); an item the tables do not list has no such field.
func TestInventoryRowsCarryTheColdStatsOfGear(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, `
insert into items(id,inventory_id,stack_size,position_index,template_id,is_new,acquisition_time,stats,quality_level) values
  (401,1,1,2,'Radiation_Suit',0,1790000000,'{}',0),
  (402,1,1,3,'ExplorationSuit_Choam_06_Top',0,1790000000,'{}',0),
  (403,1,1,4,'Insulated_Combat_Choam_Light06_Top',0,1790000000,'{}',0),
  (404,1,5,5,'SolarisCoin',0,1790000000,'{}',0);`)}
	r, err := o.Inventory()
	if err != nil {
		t.Fatal(err)
	}
	got := map[int64]map[string]any{}
	for _, it := range r.(map[string]any)["items"].([]map[string]any) {
		id := it["id"].(int64)
		if c, ok := it["cold"].(map[string]any); ok {
			got[id] = c
		} else if it["cold"] != nil {
			t.Fatalf("item %d: cold = %v (%T)", id, it["cold"], it["cold"])
		}
	}
	want := map[int64][2]float64{401: {10, 0.25}, 402: {30, 0.1}, 403: {6, 0.06}}
	for id, w := range want {
		c := got[id]
		if c == nil || c["protection"] != w[0] || c["mitigation"] != w[1] {
			t.Errorf("item %d: cold = %v, want protection %v and mitigation %v", id, c, w[0], w[1])
		}
	}
	if _, has := got[404]; has {
		t.Errorf("a coin has cold stats: %v", got[404])
	}
}

// The stage next to the cold level is an ESTIMATE on the assumption that the bar's maximum is 100 (the save holds no maximum): none under 33, Cold from 33,
// Deep Cold from 70, Frostbite from 100. No record is no stage (the page shows a dash), and the summary carries the stage with the level.
func TestColdStageIsAnEstimateWithFixedThresholds(t *testing.T) {
	cases := []struct {
		level any
		want  any
	}{{nil, nil}, {0.0, nil}, {10.555532, nil}, {32.99, nil}, {33.0, "Cold"}, {69.99, "Cold"}, {70.0, "Deep Cold"}, {99.99, "Deep Cold"}, {100.0, "Frostbite"}, {250.0, "Frostbite"}, {"x", nil}}
	for _, c := range cases {
		if got := coldStage(c.level); got != c.want {
			t.Errorf("coldStage(%v) = %v, want %v", c.level, got, c.want)
		}
	}
}

func TestSummaryCarriesTheColdStage(t *testing.T) {
	v := coldVitals(t, coldWorld(`{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":72.5,"CurrentValue":72.5}}}`, `{}`))
	if v["cold"] != 72.5 || v["coldStage"] != "Deep Cold" {
		t.Fatalf("cold %v, stage %v", v["cold"], v["coldStage"])
	}
	v = coldVitals(t, coldWorld(`{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":10.555532,"CurrentValue":10.555532}}}`, `{}`))
	if v["coldStage"] != nil {
		t.Fatalf("a level under 33 has no stage: %v", v["coldStage"])
	}
	v = coldVitals(t, coldWorld(`{"DuneHydrationAttributeSet":{"CurrentHydration":{"CurrentValue":52.5}}}`, `{}`))
	if v["cold"] != nil || v["coldStage"] != nil {
		t.Fatalf("no cold record: cold %v, stage %v", v["cold"], v["coldStage"])
	}
}
