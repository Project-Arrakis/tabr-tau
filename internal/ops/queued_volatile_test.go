package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/testsave"
)

// #1383: Fill hydration and Clear heat and cold set what they set to a fixed amount, so what they read of the values the game rewrites (water, heat, cold, the flag) is not compared when
// the queued edit is put back onto a newer file. What the write depends on (the kind of each value, the record being there) still is.

// journaledQueue turns the journal on, makes the game look as if it holds the file, runs the action, and gives the game back its file: the action is waiting in the queue and the
// journal. The returned path is the journal.
func journaledQueue(t *testing.T, o *Ops, action func() (any, error)) string {
	t.Helper()
	jp := filepath.Join(t.TempDir(), "pending.json")
	o.S.EnableJournal(jp)
	restore := save.ActiveSessionForTests()
	if _, err := action(); err != nil {
		restore()
		t.Fatal(err)
	}
	if f := o.S.Flush(); f.Saved || len(o.S.Pending()) != 1 {
		restore()
		t.Fatalf("the edit waits while the game holds the file: %+v %v", f, o.S.Pending())
	}
	restore()
	return jp
}

// journalStatements are the statements the journal keeps for the queue.
func journalStatements(t *testing.T, jp string) []map[string]any {
	t.Helper()
	b, err := os.ReadFile(jp)
	if err != nil {
		t.Fatal(err)
	}
	var j struct {
		Ops []struct {
			Stmts []map[string]any `json:"stmts"`
		} `json:"ops"`
	}
	if err := json.Unmarshal(b, &j); err != nil || len(j.Ops) != 1 {
		t.Fatalf("the journal: %v %s", err, b)
	}
	return j.Ops[0].Stmts
}

func diskRecords(t *testing.T, path string) map[string]any {
	t.Helper()
	chk, err := save.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer chk.Close()
	r, err := chk.One(`select json(gas_attributes) g, json(properties) p from actors where id=2`)
	if err != nil || r == nil {
		t.Fatal(err)
	}
	return r
}

// A queued Clear heat and cold is written when the game saved other heat and cold meanwhile: it sets the six to zero, nothing stale is written, and the queue is not held.
func TestAQueuedClearHeatColdIsWrittenWhenTheGameSavedOtherValues(t *testing.T) {
	defer save.NoGameRunningForTests()()
	o := hcOps(t, hcGas, hcProps)
	jp := journaledQueue(t, o, o.ClearHeatCold)
	// the journal holds the six writes with their absolute values, and none of what was read
	var writes int
	for _, st := range journalStatements(t, jp) {
		if st["rd"] == true {
			if strings.Contains(st["q"].(string), "json_extract") {
				t.Fatalf("the values read are kept to be compared: %v", st)
			}
			continue
		}
		writes++
		for _, a := range st["a"].([]any) {
			v := a.(map[string]any)["v"]
			if v == "17.468349" || v == "42.5" {
				t.Fatalf("a value that was read is written back: %v", st)
			}
		}
	}
	if writes != 6 {
		t.Fatalf("six writes: %d", writes)
	}
	// the game saves other values: a different cold, heat, stacks and the flag off
	gameChanges(t, o.S.Path, `update actors set
		gas_attributes=jsonb_set(jsonb_set(jsonb_set(jsonb_set(gas_attributes,'$.DuneColdnessAttributeSet.ColdLevelCurrent.BaseValue',3.25),'$.DuneColdnessAttributeSet.ColdLevelCurrent.CurrentValue',3.25),
			'$.DuneHydrationAttributeSet.HeatExhaustion.BaseValue',9.5),'$.DuneHydrationAttributeSet.HeatExhaustion.CurrentValue',9.5),
		properties=jsonb_set(jsonb_set(properties,'$.ColdnessLevelActorComponent.m_PersistedFrostbiteStackCount',5),'$.BP_DunePlayerCharacter_C.m_bHeatstroke',jsonb('false')) where id=2`)
	f := o.S.Flush()
	if !f.Saved || o.S.Held() != nil {
		t.Fatalf("the queued clear is written onto the game's file: %+v", f)
	}
	rec := diskRecords(t, o.S.Path)
	if rec["g"] != hcGasAfter || rec["p"] != hcPropsAfter {
		t.Fatalf("the six are zero on the game's file, the rest as the game saved it:\n%v\n%v", rec["g"], rec["p"])
	}
}

// ... and the queue does not stay held: another edit is accepted afterwards (it used to be refused until the queue was discarded)
func TestAQueuedVolatileActionDoesNotHoldBackOtherEdits(t *testing.T) {
	defer save.NoGameRunningForTests()()
	o := hcOps(t, hcGas, hcProps)
	jp := journaledQueue(t, o, o.ClearHeatCold)
	_ = jp
	gameChanges(t, o.S.Path, `update actors set gas_attributes=jsonb_set(gas_attributes,'$.DuneHydrationAttributeSet.HeatExhaustion.CurrentValue',77.5) where id=2`)
	if f := o.S.Flush(); !f.Saved || o.S.Held() != nil {
		t.Fatalf("written: %+v", f)
	}
	if _, err := o.S.Mutate("another edit", func(m *save.Mut) error {
		_, err := m.Exec(`update actors set map='Elsewhere' where id=20`)
		return err
	}); err != nil {
		t.Fatalf("another edit is accepted: %v", err)
	}
}

// A queued Fill hydration is written when the game saved other water meanwhile: both values become the maximum, in the kind they had.
func TestAQueuedFillHydrationIsWrittenWhenTheGameSavedOtherWater(t *testing.T) {
	defer save.NoGameRunningForTests()()
	o := hydrationOps(t)
	jp := journaledQueue(t, o, o.FillHydration)
	for _, st := range journalStatements(t, jp) {
		if st["rd"] == true && strings.Contains(st["q"].(string), "json_extract") {
			t.Fatalf("the water read is kept to be compared: %v", st)
		}
		if st["rd"] != true {
			for _, a := range st["a"].([]any) {
				if a.(map[string]any)["v"] == "70.114852" {
					t.Fatalf("the water that was read is written back: %v", st)
				}
			}
		}
	}
	gameChanges(t, o.S.Path, `update actors set gas_attributes=jsonb_set(jsonb_set(gas_attributes,'$.DuneHydrationAttributeSet.CurrentHydration.CurrentValue','12.5'),'$.DuneHydrationAttributeSet.CurrentHydration.BaseValue','12.5') where id=2`)
	if f := o.S.Flush(); !f.Saved || o.S.Held() != nil {
		t.Fatalf("written: %+v", f)
	}
	row := mustOne(t, o, `select json_extract(gas_attributes,'$.DuneHydrationAttributeSet.CurrentHydration.CurrentValue') c, json_extract(gas_attributes,'$.DuneHydrationAttributeSet.CurrentHydration.BaseValue') b from actors where id=2`)
	if row["c"] != "100.000000" || row["b"] != "100.000000" {
		t.Fatalf("filled, as text like the game's file held it: %v", row)
	}
}

// What the write depends on is still compared: a queued fill is held when the game now keeps the water as a number (the edit would write it back as text), and a queued clear is held
// when a value it was to set is not in the game's file any more (the write would make it).
func TestAQueuedVolatileActionIsStillHeldWhenWhatItWritesDependsOnChanged(t *testing.T) {
	defer save.NoGameRunningForTests()()
	o := hydrationOps(t)
	journaledQueue(t, o, o.FillHydration)
	gameChanges(t, o.S.Path, `update actors set gas_attributes=jsonb_set(jsonb_set(gas_attributes,'$.DuneHydrationAttributeSet.CurrentHydration.CurrentValue',31.5),'$.DuneHydrationAttributeSet.CurrentHydration.BaseValue',31.5) where id=2`)
	mustBeHeld(t, o.S)

	o = hcOps(t, hcGas, hcProps)
	journaledQueue(t, o, o.ClearHeatCold)
	gameChanges(t, o.S.Path, `update actors set properties=jsonb_remove(properties,'$.ColdnessLevelActorComponent.m_PersistedFrostbiteStackCount') where id=2`)
	mustBeHeld(t, o.S)
	if got := diskRecords(t, o.S.Path)["p"]; strings.Contains(got.(string), "m_PersistedFrostbiteStackCount") {
		t.Fatalf("nothing was written: %v", got)
	}
}

// An edit that read one value the ordinary way and another as volatile is put back when only the volatile one changed, and held when the ordinary one changed.
func TestAQueuedEditIsHeldOnARowItReadEvenIfItReadAVolatileOneToo(t *testing.T) {
	defer save.NoGameRunningForTests()()
	queue := func() *Ops {
		o := &Ops{S: testsave.PlayerWithSQL(t, `update actors set location_x=10, map='HaggaBasin' where id=2;`)}
		o.S.EnableJournal(filepath.Join(t.TempDir(), "pending.json"))
		if _, err := o.S.Mutate("mixed", func(m *save.Mut) error {
			if _, err := m.One(`select map from actors where id=2`); err != nil { // not volatile
				return err
			}
			if _, err := m.QueryVolatile(`select location_x from actors where id=2`); err != nil {
				return err
			}
			_, err := m.Exec(`update actors set location_y=1234 where id=2`)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return o
	}
	o := queue()
	gameChanges(t, o.S.Path, `update actors set location_x=999 where id=2`)
	if f := o.S.Flush(); !f.Saved || o.S.Held() != nil {
		t.Fatalf("only the volatile value changed: %+v", f)
	}
	o = queue()
	gameChanges(t, o.S.Path, `update actors set map='Elsewhere' where id=2`)
	mustBeHeld(t, o.S)
}

// when only the base of a bar was not clear the action reports it as cleared and the other values as clear already
func TestClearHeatColdWhenOnlyTheBaseValueWasNotClear(t *testing.T) {
	o := hcOps(t, `{"DuneHydrationAttributeSet":{"HeatExhaustion":{"BaseValue":4.5,"CurrentValue":0.0}},"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":0.0,"CurrentValue":0.0}}}`,
		`{"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":0},"BP_DunePlayerCharacter_C":{"m_bHeatstroke":false}}`)
	r, err := o.ClearHeatCold()
	if err != nil {
		t.Fatal(err)
	}
	res := r.(map[string]any)
	if got := strings.Join(hcIDs(res["cleared"]), ","); got != "heatExhaustionBase" {
		t.Fatalf("cleared: %s", got)
	}
	if got := strings.Join(hcIDs(res["alreadyClear"]), ","); got != "coldBase,coldCurrent,frostbiteStacks,heatExhaustionCurrent,heatstroke" {
		t.Fatalf("already clear: %s", got)
	}
}

// a save with no character body says so, like a move does, instead of "no record"
func TestFillHydrationAndClearHeatColdSaySoWhenThereIsNoBody(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, `delete from actors where class like '%PlayerCharacter%'`)}
	if _, err := o.FillHydration(); err == nil || !strings.Contains(err.Error(), "no character body") {
		t.Fatalf("fill hydration: %v", err)
	}
	if _, err := o.ClearHeatCold(); err == nil || !strings.Contains(err.Error(), "no character body") {
		t.Fatalf("clear heat and cold: %v", err)
	}
}

// a record that is not kept as JSONB is not "not in this save": the action says what it is and writes nothing
func TestClearHeatColdSaysWhenARecordIsNotKeptAsJSONB(t *testing.T) {
	o := &Ops{S: testsave.PlayerWithSQL(t, hcWorld(hcGas, hcProps)+`update actors set properties=cast(json(properties) as blob) where id=2;`)}
	before := hcRecords(t, o, 2)
	n := len(o.S.Ops())
	_, err := o.ClearHeatCold()
	if err == nil || !strings.Contains(err.Error(), "not kept as JSONB") || !strings.Contains(err.Error(), "nothing was changed") {
		t.Fatalf("error: %v", err)
	}
	if after := hcRecords(t, o, 2); after["gx"] != before["gx"] || after["px"] != before["px"] || len(o.S.Ops()) != n {
		t.Fatalf("something was written: %v", after)
	}
}

// A value that was clear when Clear heat and cold was queued and was raised by the game before the put-back ends cleared too: when anything is cleared, every value the save holds is
// written (the reads of the values are not compared, so a skipped one would be skipped for good).
func TestAQueuedClearHeatColdAlsoClearsWhatWasClearAtQueueTimeAndRaisedSince(t *testing.T) {
	defer save.NoGameRunningForTests()()
	o := hcOps(t, `{"DuneHydrationAttributeSet":{"HeatExhaustion":{"BaseValue":0.0,"CurrentValue":0.0}},"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":7.5,"CurrentValue":7.5}}}`,
		`{"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":0},"BP_DunePlayerCharacter_C":{"m_bHeatstroke":false}}`)
	jp := journaledQueue(t, o, o.ClearHeatCold)
	if n := len(journalStatements(t, jp)); n < 6 {
		t.Fatalf("every value the save holds is written, not only the one that was not clear: %d statements", n)
	}
	gameChanges(t, o.S.Path, `update actors set
		gas_attributes=jsonb_set(jsonb_set(gas_attributes,'$.DuneHydrationAttributeSet.HeatExhaustion.BaseValue',80.5),'$.DuneHydrationAttributeSet.HeatExhaustion.CurrentValue',80.5),
		properties=jsonb_set(jsonb_set(properties,'$.ColdnessLevelActorComponent.m_PersistedFrostbiteStackCount',3),'$.BP_DunePlayerCharacter_C.m_bHeatstroke',jsonb('true')) where id=2`)
	if f := o.S.Flush(); !f.Saved || o.S.Held() != nil {
		t.Fatalf("written: %+v", f)
	}
	rec := diskRecords(t, o.S.Path)
	wantG := `{"DuneHydrationAttributeSet":{"HeatExhaustion":{"BaseValue":0.0,"CurrentValue":0.0}},"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":0.0,"CurrentValue":0.0}}}`
	wantP := `{"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":0},"BP_DunePlayerCharacter_C":{"m_bHeatstroke":false}}`
	if rec["g"] != wantG || rec["p"] != wantP {
		t.Fatalf("every value ends cleared:\n%v\n%v", rec["g"], rec["p"])
	}
}

// The automatic pass (fillHydrationTx with onlyBelowMax): a character who was full when the pass was queued is not written, and the game saving less water before the put-back leaves it
// there: the pass runs again by itself. Before #1383 that put-back was held instead, because the read of the water was compared; this documents the change.
func TestAQueuedAutoPassDoesNotFillWaterThatWasFullAtQueueTime(t *testing.T) {
	defer save.NoGameRunningForTests()()
	o := hydrationOps(t)
	if _, err := o.FillHydration(); err != nil { // full now
		t.Fatal(err)
	}
	if f := o.S.Flush(); !f.Saved {
		t.Fatalf("fixture written: %+v", f)
	}
	var pawn int64 = 2
	jp := journaledQueue(t, o, func() (any, error) {
		return o.S.Mutate("pass", func(m *save.Mut) error {
			if _, err := fillHydrationTx(m, pawn, true); err != nil {
				return err
			}
			_, err := m.Exec(`update actors set location_y=555 where id=2`) // another job's write, so the pass leaves an edit
			return err
		})
	})
	_ = jp
	gameChanges(t, o.S.Path, `update actors set gas_attributes=jsonb_set(gas_attributes,'$.DuneHydrationAttributeSet.CurrentHydration.CurrentValue','40.000000') where id=2`)
	if f := o.S.Flush(); !f.Saved {
		t.Fatalf("the edit is put back: %+v", f)
	}
	row := mustOne(t, o, `select json_extract(gas_attributes,'$.DuneHydrationAttributeSet.CurrentHydration.CurrentValue') c from actors where id=2`)
	if row["c"] != "40.000000" {
		t.Fatalf("the water the game saved stays: %v", row)
	}
}

// A whole number turning real (or a real turning whole) between the queue and the put-back is not a change of kind: the queued Clear heat and cold is written, not held (#1427). The
// zero it writes is of the kind the value has on the file it is written onto, not the kind it had when the edit was queued: a type read at queue time would be written by the replay.
func TestAQueuedClearHeatColdIsWrittenWhenAValueChangesBetweenWholeAndReal(t *testing.T) {
	defer save.NoGameRunningForTests()()
	o := hcOps(t, hcGas, hcProps)
	journaledQueue(t, o, o.ClearHeatCold)
	// the game saves the cold level and the heat exhaustion base as whole numbers, and the frostbite stacks as a real
	gameChanges(t, o.S.Path, `update actors set
		gas_attributes=jsonb_set(jsonb_set(gas_attributes,'$.DuneColdnessAttributeSet.ColdLevelCurrent.CurrentValue',json('0')),'$.DuneHydrationAttributeSet.HeatExhaustion.BaseValue',json('3')),
		properties=jsonb_set(properties,'$.ColdnessLevelActorComponent.m_PersistedFrostbiteStackCount',json('4.0')) where id=2`)
	f := o.S.Flush()
	if !f.Saved || o.S.Held() != nil {
		t.Fatalf("the queued clear is written onto the game's file, not held: %+v", f)
	}
	rec := diskRecords(t, o.S.Path)
	wantG := `{"DuneHydrationAttributeSet":{"CurrentHydration":{"BaseValue":59.289321,"CurrentValue":59.289321},"HeatExhaustion":{"BaseValue":0,"CurrentValue":0.0}},` +
		`"DuneColdnessAttributeSet":{"ColdLevelCurrent":{"BaseValue":0.0,"CurrentValue":0}},` +
		`"DuneSpiceAddictionAttributeSet":{"SpiceAddictionLevel":{"BaseValue":1.5,"CurrentValue":1.5}}}`
	wantP := `{"TechKnowledgePlayerComponent":{"m_TechKnowledgePoints":300},"ColdnessLevelActorComponent":{"m_PersistedFrostbiteStackCount":0.0,"m_Other":7},"BP_DunePlayerCharacter_C":{"m_bHeatstroke":false,"m_bOther":true}}`
	if rec["g"] != wantG || rec["p"] != wantP {
		t.Fatalf("each zero has the kind the value has on the game's file:\n%v\n%v", rec["g"], rec["p"])
	}
}
