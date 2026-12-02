package ops

import (
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// The heat and cold values of a character in a save of game 1.6.0.0 (a made-up fixture in the shape the game writes them: reals in the attribute sets, a whole number for the
// frostbite stacks, a boolean for the sunstroke flag), with keys beside them that the action must leave as they are.
const (
	hcGas = `{"DuneHydrationAttributeSet":{"CurrentHydration":{"BaseValue":59.289321,"CurrentValue":59.289321},"HeatExhaustion":{"BaseValue":42.5,"CurrentValue":42.5}},` +
		`"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":17.468349,"CurrentValue":17.468349}},` +
		`"DuneSpiceAddictionAttributeSet":{"SpiceAddictionLevel":{"BaseValue":1.5,"CurrentValue":1.5}}}`
	hcProps = `{"TechKnowledgePlayerComponent":{"m_TechKnowledgePoints":300},` +
		`"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":2,"m_Other":7},` +
		`"BP_DunePlayerCharacter_C":{"m_bHeatstroke":true,"m_bOther":true}}`
	// what the two columns must read after the action: only the six values differ
	hcGasAfter = `{"DuneHydrationAttributeSet":{"CurrentHydration":{"BaseValue":59.289321,"CurrentValue":59.289321},"HeatExhaustion":{"BaseValue":0.0,"CurrentValue":0.0}},` +
		`"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":0.0,"CurrentValue":0.0}},` +
		`"DuneSpiceAddictionAttributeSet":{"SpiceAddictionLevel":{"BaseValue":1.5,"CurrentValue":1.5}}}`
	hcPropsAfter = `{"TechKnowledgePlayerComponent":{"m_TechKnowledgePoints":300},` +
		`"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":0,"m_Other":7},` +
		`"BP_DunePlayerCharacter_C":{"m_bHeatstroke":false,"m_bOther":true}}`
)

// hcWorld sets the character (actor 2) to the given records and adds a second player's pawn (actor 20, of another account) with the same hot and cold values.
func hcWorld(gas, props string) string {
	return `insert into accounts(id,"user",funcom_id,takeoverable,platform_id,platform_name) values (2,'u2','FUNCOM-TEST-2',0,'PLATFORM-TEST-2','Other');
update actors set gas_attributes=jsonb('` + gas + `'), properties=jsonb('` + props + `') where id=2;
insert into actors(id,class,map,owner_account_id,gas_attributes,properties) values (20,'/Game/Dune/Characters/Player/BP_DunePlayerCharacter.BP_DunePlayerCharacter_C','HaggaBasin',2,jsonb('` + hcGas + `'),jsonb('` + hcProps + `'));`
}

func hcOps(t *testing.T, gas, props string) *Ops {
	t.Helper()
	return &Ops{S: testsave.PlayerWithSQL(t, hcWorld(gas, props))}
}

// the two columns of an actor as the JSON text they hold and as the bytes they are kept in
func hcRecords(t *testing.T, o *Ops, id int64) map[string]any {
	t.Helper()
	return mustOne(t, o, `select json(gas_attributes) g, json(properties) p, hex(gas_attributes) gx, hex(properties) px, typeof(gas_attributes) gt, typeof(properties) pt from actors where id=?`, id)
}

func hcIDs(v any) []string {
	var out []string
	for _, e := range v.([]map[string]any) {
		out = append(out, e["field"].(string))
	}
	return out
}

func TestClearHeatColdZeroesTheSixValuesAndNothingElse(t *testing.T) {
	o := hcOps(t, hcGas, hcProps)
	other := hcRecords(t, o, 20)
	r, err := o.ClearHeatCold()
	if err != nil {
		t.Fatal(err)
	}
	res := r.(map[string]any)
	if got := strings.Join(hcIDs(res["cleared"]), ","); got != "coldBase,coldCurrent,frostbiteStacks,heatExhaustionBase,heatExhaustionCurrent,heatstroke" {
		t.Fatalf("cleared: %s", got)
	}
	if len(res["alreadyClear"].([]map[string]any)) != 0 || len(res["missing"].([]map[string]any)) != 0 {
		t.Fatalf("result: %v", res)
	}
	first := res["cleared"].([]map[string]any)
	if first[0]["before"] != 17.468349 || first[2]["before"] != int64(2) || first[3]["before"] != 42.5 || first[5]["before"] != true {
		t.Fatalf("the values it had: %v", first)
	}
	rec := hcRecords(t, o, 2)
	if rec["g"] != hcGasAfter || rec["p"] != hcPropsAfter {
		t.Fatalf("the records after:\n%v\n%v", rec["g"], rec["p"])
	}
	if rec["gt"] != "blob" || rec["pt"] != "blob" {
		t.Fatalf("the storage type changed: %v", rec)
	}
	for _, c := range []struct{ path, want string }{
		{"$.DuneColdnessAttributeSet.ColdLevelCurrent.CurrentValue", "real"},
		{"$.DuneHydrationAttributeSet.HeatExhaustion.BaseValue", "real"},
	} {
		if row := mustOne(t, o, `select json_type(gas_attributes, ?) t from actors where id=2`, c.path); row["t"] != c.want {
			t.Fatalf("%s is %v, not a %s", c.path, row["t"], c.want)
		}
	}
	if row := mustOne(t, o, `select json_type(properties,'$.ColdnessLevelActorComponent.m_PersistedFrostbiteStackCount') t, json_type(properties,'$.BP_DunePlayerCharacter_C.m_bHeatstroke') f from actors where id=2`); row["t"] != "integer" || row["f"] != "false" {
		t.Fatalf("the stacks stay a whole number and the flag a boolean: %v", row)
	}
	if after := hcRecords(t, o, 20); after["gx"] != other["gx"] || after["px"] != other["px"] {
		t.Fatalf("another player's actor was written:\n%v\n%v", other, after)
	}
	if ops := o.S.Ops(); len(ops) != 1 || ops[0].Desc != "clear heat and cold (cold level (base), cold level, frostbite stacks, heat exhaustion (base), heat exhaustion, sunstroke)" {
		t.Fatalf("the edit as the queue and the write log name it: %v", ops)
	}
	assertDBSound(t, o)
	// the summary reads the same record: a cold level of 0, no stacks
	sum, err := o.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if v := sum.(map[string]any)["vitals"].(map[string]any); v["cold"] != 0.0 || v["frostbiteStacks"] != 0.0 {
		t.Fatalf("summary: %v", v)
	}
}

// a second run finds everything clear: it says so, writes nothing and leaves no edit behind
func TestClearHeatColdTwiceLeavesNoSecondEdit(t *testing.T) {
	o := hcOps(t, hcGas, hcProps)
	if _, err := o.ClearHeatCold(); err != nil {
		t.Fatal(err)
	}
	once := hcRecords(t, o, 2)
	n := len(o.S.Ops())
	r, err := o.ClearHeatCold()
	if err != nil {
		t.Fatal(err)
	}
	res := r.(map[string]any)
	if len(res["cleared"].([]map[string]any)) != 0 || len(res["alreadyClear"].([]map[string]any)) != 6 || len(res["missing"].([]map[string]any)) != 0 {
		t.Fatalf("result: %v", res)
	}
	if len(o.S.Ops()) != n {
		t.Fatalf("the second run queued an edit: %v", o.S.Ops())
	}
	if twice := hcRecords(t, o, 2); twice["gx"] != once["gx"] || twice["px"] != once["px"] {
		t.Fatalf("the second run changed the bytes:\n%v\n%v", once, twice)
	}
}

// only what is not clear is written, and a save that holds values that are zero already says so
func TestClearHeatColdWritesOnlyWhatIsNotClear(t *testing.T) {
	gas := `{"DuneHydrationAttributeSet":{"HeatExhaustion":{"BaseValue":0.0,"CurrentValue":3.0}},"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":0.0,"CurrentValue":0.0}}}`
	props := `{"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":0},"BP_DunePlayerCharacter_C":{"m_bHeatstroke":false}}`
	o := hcOps(t, gas, props)
	r, err := o.ClearHeatCold()
	if err != nil {
		t.Fatal(err)
	}
	res := r.(map[string]any)
	if got := strings.Join(hcIDs(res["cleared"]), ","); got != "heatExhaustionCurrent" {
		t.Fatalf("cleared: %s", got)
	}
	if len(hcIDs(res["alreadyClear"])) != 5 {
		t.Fatalf("result: %v", res)
	}
	if rec := hcRecords(t, o, 2); rec["p"] != props || !strings.Contains(rec["g"].(string), `"HeatExhaustion":{"BaseValue":0.0,"CurrentValue":0.0}`) {
		t.Fatalf("records: %v", rec)
	}
}

// the type a value has is the type it keeps: a whole number is written as 0, not 0.0
func TestClearHeatColdKeepsAWholeNumberAWholeNumber(t *testing.T) {
	o := hcOps(t, `{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":12,"CurrentValue":9}}}`, `{}`)
	if _, err := o.ClearHeatCold(); err != nil {
		t.Fatal(err)
	}
	row := mustOne(t, o, `select json_type(gas_attributes,'$.DuneColdnessAttributeSet.ColdLevelCurrent.BaseValue') b, json_type(gas_attributes,'$.DuneColdnessAttributeSet.ColdLevelCurrent.CurrentValue') c,
		json_extract(gas_attributes,'$.DuneColdnessAttributeSet.ColdLevelCurrent.BaseValue') bv, json_extract(gas_attributes,'$.DuneColdnessAttributeSet.ColdLevelCurrent.CurrentValue') cv from actors where id=2`)
	if row["b"] != "integer" || row["c"] != "integer" || row["bv"] != int64(0) || row["cv"] != int64(0) {
		t.Fatalf("%v", row)
	}
}

// a field the save does not hold is skipped and reported, never made: a save from before game 1.6.0.0 has the heat values but no cold record
func TestClearHeatColdSkipsAndReportsWhatTheSaveDoesNotHold(t *testing.T) {
	gas := `{"DuneHydrationAttributeSet":{"CurrentHydration":{"CurrentValue":50.0},"HeatExhaustion":{"BaseValue":10.0,"CurrentValue":10.0}}}`
	props := `{"BP_DunePlayerCharacter_C":{"m_bHeatstroke":true}}`
	o := hcOps(t, gas, props)
	r, err := o.ClearHeatCold()
	if err != nil {
		t.Fatal(err)
	}
	res := r.(map[string]any)
	if got := strings.Join(hcIDs(res["cleared"]), ","); got != "heatExhaustionBase,heatExhaustionCurrent,heatstroke" {
		t.Fatalf("cleared: %s", got)
	}
	if got := strings.Join(hcIDs(res["missing"]), ","); got != "coldBase,coldCurrent,frostbiteStacks" {
		t.Fatalf("missing: %s", got)
	}
	rec := hcRecords(t, o, 2)
	if rec["g"] != `{"DuneHydrationAttributeSet":{"CurrentHydration":{"CurrentValue":50.0},"HeatExhaustion":{"BaseValue":0.0,"CurrentValue":0.0}}}` ||
		rec["p"] != `{"BP_DunePlayerCharacter_C":{"m_bHeatstroke":false}}` {
		t.Fatalf("a missing record was made, or something else changed:\n%v\n%v", rec["g"], rec["p"])
	}
	// a record with only one of its two values: the other is not made
	o = hcOps(t, `{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"CurrentValue":5.5}}}`, `{}`)
	r, err = o.ClearHeatCold()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(hcIDs(r.(map[string]any)["missing"]), ","); got != "coldBase,frostbiteStacks,heatExhaustionBase,heatExhaustionCurrent,heatstroke" {
		t.Fatalf("missing: %s", got)
	}
	if g := hcRecords(t, o, 2)["g"]; g != `{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"CurrentValue":0.0}}}` {
		t.Fatalf("%v", g)
	}
}

// a save with none of the six is refused, like a save with no hydration record, and nothing is made
func TestClearHeatColdRefusesASaveWithNoHeatOrColdRecord(t *testing.T) {
	gas := `{"DuneSpiceAddictionAttributeSet":{"SpiceAddictionLevel":{"CurrentValue":1.5}}}`
	props := `{"TechKnowledgePlayerComponent":{"m_TechKnowledgePoints":300}}`
	o := hcOps(t, gas, props)
	before := hcRecords(t, o, 2)
	if _, err := o.ClearHeatCold(); err == nil || !strings.Contains(err.Error(), "no heat or cold record") {
		t.Fatalf("error: %v", err)
	}
	if after := hcRecords(t, o, 2); after["gx"] != before["gx"] || after["px"] != before["px"] || len(o.S.Ops()) != 0 {
		t.Fatalf("the save changed: %v", after)
	}
}

// a value of another type than the game writes is an error, not a coercion, and the edit is refused as a whole: values that were fine are not written either
func TestClearHeatColdRefusesAValueOfTheWrongTypeAndWritesNothing(t *testing.T) {
	cases := []struct {
		name       string
		gas, props string
		label      string
	}{
		{"cold as text", `{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":"7.5","CurrentValue":7.5}}}`, hcProps, "cold level (base)"},
		{"cold as a boolean", `{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":1.0,"CurrentValue":true}}}`, hcProps, "cold level"},
		{"cold as an object", `{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":{"a":1},"CurrentValue":1.0}}}`, hcProps, "cold level (base)"},
		{"cold as null", `{"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":1.0,"CurrentValue":null}}}`, hcProps, "cold level"},
		{"stacks as text", hcGas, `{"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":"2"},"BP_DunePlayerCharacter_C":{"m_bHeatstroke":true}}`, "frostbite stacks"},
		{"stacks as an array", hcGas, `{"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":[2]}}`, "frostbite stacks"},
		{"heat exhaustion as text", `{"DuneHydrationAttributeSet":{"HeatExhaustion":{"BaseValue":"42.5","CurrentValue":"42.5"}}}`, hcProps, "heat exhaustion (base)"},
		{"the flag as text", hcGas, `{"BP_DunePlayerCharacter_C":{"m_bHeatstroke":"true"}}`, "sunstroke"},
		{"the flag as a number", hcGas, `{"BP_DunePlayerCharacter_C":{"m_bHeatstroke":1}}`, "sunstroke"},
		{"the flag as null", hcGas, `{"BP_DunePlayerCharacter_C":{"m_bHeatstroke":null}}`, "sunstroke"},
	}
	for _, c := range cases {
		o := hcOps(t, c.gas, c.props)
		before := hcRecords(t, o, 2)
		_, err := o.ClearHeatCold()
		if err == nil || !strings.Contains(err.Error(), c.label) || !strings.Contains(err.Error(), "nothing was changed") {
			t.Errorf("%s: error %v", c.name, err)
			continue
		}
		if after := hcRecords(t, o, 2); after["gx"] != before["gx"] || after["px"] != before["px"] {
			t.Errorf("%s: the record was written:\n%v\n%v", c.name, before, after)
		}
		if len(o.S.Ops()) != 0 {
			t.Errorf("%s: an edit was queued: %v", c.name, o.S.Ops())
		}
	}
}

// the flag is written as false, a boolean (the JSON type is checked, not the text) and a flag that is true while the numbers are clear is still cleared
func TestClearHeatColdClearsTheSunstrokeFlagAlone(t *testing.T) {
	props := `{"BP_DunePlayerCharacter_C":{"m_bHeatstroke":true}}`
	o := hcOps(t, `{"DuneHydrationAttributeSet":{"HeatExhaustion":{"BaseValue":0.0,"CurrentValue":0.0}}}`, props)
	r, err := o.ClearHeatCold()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(hcIDs(r.(map[string]any)["cleared"]), ","); got != "heatstroke" {
		t.Fatalf("cleared: %s", got)
	}
	if row := mustOne(t, o, `select json_type(properties,'$.BP_DunePlayerCharacter_C.m_bHeatstroke') f from actors where id=2`); row["f"] != "false" {
		t.Fatalf("%v", row)
	}
}

// the action acts on the character of the save (the player's own pawn), whichever actor rows come first
func TestClearHeatColdActsOnThePlayersPawnOnly(t *testing.T) {
	o := hcOps(t, hcGas, hcProps)
	before20 := hcRecords(t, o, 20)
	if _, err := o.ClearHeatCold(); err != nil {
		t.Fatal(err)
	}
	if row := mustOne(t, o, `select json_extract(properties,'$.BP_DunePlayerCharacter_C.m_bHeatstroke') f, json_extract(gas_attributes,'$.DuneHydrationAttributeSet.HeatExhaustion.CurrentValue') h from actors where id=20`); row["f"] != int64(1) || row["h"] != 42.5 {
		t.Fatalf("the other player's values: %v", row)
	}
	if after := hcRecords(t, o, 20); after["gx"] != before20["gx"] || after["px"] != before20["px"] {
		t.Fatal("the other player's actor changed")
	}
}
