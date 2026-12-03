package ops

import (
	"errors"
	"fmt"

	"github.com/Project-Arrakis/tabr-tau/internal/save"
)

// heatColdField is one value of the character that ClearHeatCold sets to nothing: where it is kept and what kind of value it is.
type heatColdField struct {
	id      string // the name the answer gives it
	label   string // the words the page and the write log use
	column  string // "gas_attributes" or "properties" of the character's actor row
	path    string // JSON path in that column
	boolean bool   // a JSON true or false; every other field is a JSON number
}

// heatColdFields are the six values the game saves for the heat and cold of a character (game 1.6.0.0; the evidence is in #1370 and #1376): the cold level (a base and a current
// value, JSON reals), the frostbite stacks the pawn keeps (a number), the sunstroke bar HeatExhaustion (a base and a current value) and the sunstroke flag (a JSON boolean). The game's
// Freezing and Warming effects were not seen saved (not proven that they never are), and ColdLevelMax and the protection value are not saved, so there is no effect here to clear and no maximum to write.
var heatColdFields = []heatColdField{
	{"coldBase", "cold level (base)", "gas_attributes", "$.DuneColdnessAttributeSet.ColdLevelCurrent.BaseValue", false},
	{"coldCurrent", "cold level", "gas_attributes", "$.DuneColdnessAttributeSet.ColdLevelCurrent.CurrentValue", false},
	{"frostbiteStacks", "frostbite stacks", "properties", "$.ColdnessLevelActorComponent.m_PersistedFrostbiteStackCount", false},
	{"heatExhaustionBase", "heat exhaustion (base)", "gas_attributes", "$.DuneHydrationAttributeSet.HeatExhaustion.BaseValue", false},
	{"heatExhaustionCurrent", "heat exhaustion", "gas_attributes", "$.DuneHydrationAttributeSet.HeatExhaustion.CurrentValue", false},
	{"heatstroke", "sunstroke", "properties", "$.BP_DunePlayerCharacter_C.m_bHeatstroke", true},
}

// errNoHeatCold is the answer for a save that holds none of the six values for the character.
var errNoHeatCold = errors.New("this save has no heat or cold record for the character")

// shapeHeatCold reads what a write depends on and the game does not rewrite: how the column is kept ("null" for no record, "jsonb", or "other" for anything the game does not write
// there) and the JSON type at a path (nil when the path is not there; a true and a false are both "boolean", because which of them it is is the value, which the game changes, and an
// integer and a real are both "number", because a whole number turning real is not a change of what the write depends on, #1427: the zero is given its type by the write itself). It is
// read the ordinary way, so a queued edit is put back only onto a file whose values are still of the kinds it wrote them as. The column names are written out so no SQL is built from text.
var shapeHeatCold = map[string]string{
	"gas_attributes": `select case when gas_attributes is null then 'null' when json_valid(gas_attributes, 8) then 'jsonb' else 'other' end k,
		case when json_valid(gas_attributes, 8) then case json_type(gas_attributes, ?) when 'true' then 'boolean' when 'false' then 'boolean' when 'integer' then 'number' when 'real' then 'number' else json_type(gas_attributes, ?) end end t from actors where id=?`,
	"properties": `select case when properties is null then 'null' when json_valid(properties, 8) then 'jsonb' else 'other' end k,
		case when json_valid(properties, 8) then case json_type(properties, ?) when 'true' then 'boolean' when 'false' then 'boolean' when 'integer' then 'number' when 'real' then 'number' else json_type(properties, ?) end end t from actors where id=?`,
}

// readHeatCold reads the JSON type and the value at a path of one column of the character's actor row, as volatile values (the game rewrites them, and the action sets them to nothing
// whatever they were, so they are not compared when a queued edit is put back, #1383). A row that is not there, a column that is not JSONB and a path that is not there all give a nil type.
var readHeatCold = map[string]string{
	"gas_attributes": `select json_type(gas_attributes, ?) t, json_extract(gas_attributes, ?) v from actors where id=? and json_valid(gas_attributes, 8)`,
	"properties":     `select json_type(properties, ?) t, json_extract(properties, ?) v from actors where id=? and json_valid(properties, 8)`,
}

// The three writes: one value of one column. A number is written back in the type it has in the file written onto, decided by the statement itself (a whole number as 0, anything else as
// 0.0, a real, as the game writes them), so the replay of a queued edit never writes a type read when it was queued; a flag as false.
const (
	setGasNumber  = `update actors set gas_attributes=jsonb_set(gas_attributes, ?, case json_type(gas_attributes, ?) when 'integer' then 0 else 0.0 end) where id=?`
	setPropNumber = `update actors set properties=jsonb_set(properties, ?, case json_type(properties, ?) when 'integer' then 0 else 0.0 end) where id=?`
	setPropFalse  = `update actors set properties=jsonb_set(properties, ?, jsonb('false')) where id=?`
)

// heatColdItem is what one field was and what became of it: Before is the value as read.
type heatColdItem struct {
	Field heatColdField
	Type  any // the kind SQLite found ("number" for an integer or a real, else the JSON type); nil when the field is not in the save
	Value any // the value as read
}

// heatColdWrite is what clearHeatColdTx found and did.
type heatColdWrite struct {
	Cleared      []heatColdItem // had a value other than zero or false, and was set to zero or false
	AlreadyClear []heatColdItem // was zero or false when read (it is still written, as zero, when anything else is cleared)
	Missing      []heatColdItem // is not in this save, and was not made
}

// ClearHeatCold sets the character's heat and cold values to nothing: the cold level (base and current), the frostbite stacks, the heat exhaustion bar (base and current) and the
// sunstroke flag. Each is written back as the type it has (a number as a number, 0 for a whole number and 0.0 for a real; the flag as false) and nothing else in the actor's records is
// touched. A value the save does not hold is skipped and reported, never made; a value of another type than a number (or, for the flag, a boolean) is an error and nothing at all is
// written. A cold value is never set above zero. The answer lists what was cleared (with the value it had), what was clear already and what the save does not hold.
func (o *Ops) ClearHeatCold() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	if p.Pawn == 0 { // no body to clear: say so, as the teleport does, instead of reporting a record that is missing
		return nil, errors.New("this save has no character body to clear heat and cold on")
	}
	var w heatColdWrite
	_, err = o.S.Mutate("clear heat and cold", func(m *save.Mut) error {
		var err error
		w, err = clearHeatColdTx(m, p.Pawn)
		if err == nil && len(w.Cleared) > 0 {
			m.Desc = "clear heat and cold (all values)" // the write logs every value the save holds, not only the ones that were not clear
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	list := func(items []heatColdItem, withBefore bool) []map[string]any {
		out := []map[string]any{}
		for _, it := range items {
			e := map[string]any{"field": it.Field.id, "label": it.Field.label}
			if withBefore {
				e["before"] = it.Value
			}
			out = append(out, e)
		}
		return out
	}
	return map[string]any{"ok": true, "cleared": list(w.Cleared, true), "alreadyClear": list(w.AlreadyClear, false), "missing": list(w.Missing, false)}, nil
}

// clearHeatColdTx is ClearHeatCold inside the edit m, for the character whose pawn actor is pawn. It reads all six values first and refuses the edit for a value of the wrong type before
// it writes any. When nothing needs clearing it writes nothing, so a second run leaves no edit behind. When something does, it writes EVERY value the save holds (zero in its own kind,
// the flag false), the ones that were clear too: the values are not compared when a queued edit is put back (#1383), so a value that was clear at queue time and raised by the game before
// the put-back must still end cleared. The answer still names what was clear already. It sets no description.
func clearHeatColdTx(m *save.Mut, pawn int64) (heatColdWrite, error) {
	var w heatColdWrite
	var todo, present []heatColdItem
	for _, f := range heatColdFields {
		shape, err := m.Query(shapeHeatCold[f.column], f.path, f.path, pawn)
		if err != nil {
			return heatColdWrite{}, err
		}
		if len(shape) == 1 && shape[0]["k"] == "other" {
			// a column that is not kept as the game keeps it is not "not in this save": say what it is, and write nothing
			return heatColdWrite{}, fmt.Errorf("the character's %s record is not kept as JSONB, as the game keeps it: nothing was changed", f.column)
		}
		it := heatColdItem{Field: f}
		if len(shape) == 1 {
			it.Type = shape[0]["t"] // what the write depends on, compared when the edit is put back; the value below is not
		}
		if it.Type == nil {
			w.Missing = append(w.Missing, it)
			continue
		}
		// The JSON type decides, not the value read: SQLite reads true as 1 and "0" as text, and neither is a number here.
		if f.boolean && it.Type != "boolean" {
			return heatColdWrite{}, wrongHeatColdType(f, it.Type, "true or false")
		}
		if !f.boolean && it.Type != "number" {
			return heatColdWrite{}, wrongHeatColdType(f, it.Type, "a number")
		}
		rows, err := m.QueryVolatile(readHeatCold[f.column], f.path, f.path, pawn)
		if err != nil {
			return heatColdWrite{}, err
		}
		if len(rows) != 1 {
			return heatColdWrite{}, wrongHeatColdType(f, "missing", "what it was a moment ago")
		}
		it.Value = rows[0]["v"]
		var clear bool
		if f.boolean {
			clear = rows[0]["t"] == "false"
			if rows[0]["t"] == "true" {
				it.Value = true
			} else if clear {
				it.Value = false
			} else {
				return heatColdWrite{}, wrongHeatColdType(f, rows[0]["t"], "true or false")
			}
		} else {
			switch v := it.Value.(type) {
			case float64:
				clear = v == 0
			case int64:
				clear = v == 0
			default:
				return heatColdWrite{}, wrongHeatColdType(f, rows[0]["t"], "a number")
			}
		}
		present = append(present, it)
		if clear {
			w.AlreadyClear = append(w.AlreadyClear, it)
		} else {
			todo = append(todo, it)
		}
	}
	if len(w.Missing) == len(heatColdFields) {
		return heatColdWrite{}, errNoHeatCold
	}
	if len(todo) == 0 {
		return w, nil
	}
	for _, it := range present {
		f := it.Field
		var err error
		switch {
		case f.boolean:
			_, err = m.Exec(setPropFalse, f.path, pawn)
		case f.column == "gas_attributes":
			_, err = m.Exec(setGasNumber, f.path, f.path, pawn)
		default:
			_, err = m.Exec(setPropNumber, f.path, f.path, pawn)
		}
		if err != nil {
			return heatColdWrite{}, err
		}
	}
	w.Cleared = todo
	return w, nil
}

// wrongHeatColdType is the refusal for a value that is not what the game saves there. The save is left as it was.
func wrongHeatColdType(f heatColdField, got any, want string) error {
	return fmt.Errorf("the character's %s is saved as %v, not as %s: nothing was changed", f.label, got, want)
}
