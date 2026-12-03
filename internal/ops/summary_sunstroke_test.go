package ops

import (
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// Sunstroke (#1409): the HeatExhaustion bar and the sunstroke flag, read as the save holds them (made-up fixtures in the shape the game writes: the bar is in the pawn's
// DuneHydrationAttributeSet, the flag is a JSON boolean in BP_DunePlayerCharacter_C).
func heatWorld(bar, flag string) string {
	gas := `{"DuneHydrationAttributeSet":{"CurrentHydration":{"CurrentValue":52.5}`
	if bar != "" {
		gas += `,"HeatExhaustion":{"BaseValue":0.0,"CurrentValue":` + bar + `}`
	}
	gas += `}}`
	props := `{"TechKnowledgePlayerComponent":{"m_TechKnowledgePoints":300}`
	if flag != "" {
		props = `{"BP_DunePlayerCharacter_C":{"m_bHeatstroke":` + flag + `}`
	}
	props += `}`
	return coldWorld(gas, props)
}

func TestSummaryReadsTheSunstrokeBarAndFlag(t *testing.T) {
	v := coldVitals(t, heatWorld(`42.75`, `true`))
	if v["heatExhaustion"] != 42.75 || v["sunstroke"] != true || v["maxHeatExhaustion"] != 100 {
		t.Fatalf("heat %v (%T), sunstroke %v (%T), max %v", v["heatExhaustion"], v["heatExhaustion"], v["sunstroke"], v["sunstroke"], v["maxHeatExhaustion"])
	}
	if v["hydration"].(float64) != 52.5 { // the line next to it is unchanged
		t.Fatalf("hydration: %v", v["hydration"])
	}
	v = coldVitals(t, heatWorld(`0.0`, `false`))
	if v["heatExhaustion"] != 0.0 || v["sunstroke"] != false {
		t.Fatalf("an empty bar and a false flag are answers: heat %v, sunstroke %v", v["heatExhaustion"], v["sunstroke"])
	}
}

// No record shows a dash on the page, never a made-up zero or a false.
func TestSummarySunstrokeNoRecordIsNil(t *testing.T) {
	v := coldVitals(t, heatWorld(``, ``))
	if v["heatExhaustion"] != nil || v["sunstroke"] != nil {
		t.Fatalf("a save with no sunstroke record: heat %v, sunstroke %v", v["heatExhaustion"], v["sunstroke"])
	}
	v = coldVitals(t, heatWorld(`12.5`, ``)) // the bar without the flag
	if v["heatExhaustion"] != 12.5 || v["sunstroke"] != nil {
		t.Fatalf("bar only: heat %v, sunstroke %v", v["heatExhaustion"], v["sunstroke"])
	}
	v = coldVitals(t, heatWorld(``, `true`)) // the flag without the bar
	if v["heatExhaustion"] != nil || v["sunstroke"] != true {
		t.Fatalf("flag only: heat %v, sunstroke %v", v["heatExhaustion"], v["sunstroke"])
	}
}

// The bar is read in the type it is saved in (a number, or the text an older save holds); the flag only as a JSON boolean. Anything else gives nothing.
func TestSummarySunstrokeReadsTheStoredTypeAndRefusesTheRest(t *testing.T) {
	for _, c := range []struct {
		name, bar string
		want      any
	}{
		{"number", `88.5`, 88.5},
		{"integer", `100`, 100.0},
		{"text number", `"61.25"`, 61.25},
		{"words", `"hot"`, nil},
		{"boolean", `true`, nil},
		{"object", `{"x":1}`, nil},
		{"null", `null`, nil},
	} {
		v := coldVitals(t, heatWorld(c.bar, ``))
		if v["heatExhaustion"] != c.want {
			t.Errorf("bar %s: heatExhaustion = %v (%T), want %v", c.name, v["heatExhaustion"], v["heatExhaustion"], c.want)
		}
	}
	for _, c := range []struct {
		name, flag string
		want       any
	}{
		{"true", `true`, true},
		{"false", `false`, false},
		{"number 1", `1`, nil},
		{"number 0", `0`, nil},
		{"text true", `"true"`, nil},
		{"object", `{"x":true}`, nil},
		{"null", `null`, nil},
	} {
		v := coldVitals(t, heatWorld(``, c.flag))
		if v["sunstroke"] != c.want {
			t.Errorf("flag %s: sunstroke = %v (%T), want %v", c.name, v["sunstroke"], v["sunstroke"], c.want)
		}
	}
}

// The read changes nothing: the character's records are the same after the summary as before it, and no edit is pending.
func TestSummarySunstrokeReadWritesNothing(t *testing.T) {
	s := testsave.PlayerWithSQL(t, heatWorld(`77.5`, `true`))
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
