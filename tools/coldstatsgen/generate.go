package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// internal/catalog/cold.json: what the game's tables say about the cold stats of gear, by item template id.
//
//	{"protection": {"<id>": n}, "mitigation": {"<id>": n}}
//
//	protection  DT_ClothingColdnessItemTable, ClothingColdnessStats.ColdProtectionValue: the Cold Protection one worn piece adds (every row is listed, 1 for plain clothing)
//	mitigation  DT_ArmorItemTable, ArmorStats.ColdDamageMitigationArmor: the share of frostbite damage the piece takes off, shown by the game as "Cryo Mitigation" in
//	            percent (0.25 is 25 percent). Only rows above 0 are listed: an id that is not there has none.
//
// The inputs are the JSON dumps `pakread dumpassets` writes (a one-element array whose first object has "Rows"). A row without the field, or a negative value, is refused,
// not guessed.

// Result is what Generate returns: the file's bytes and the counts the summary names.
type Result struct {
	JSON                           []byte
	ProtectionRows, MitigationRows int // rows read of each table
	Protection, Mitigation         int // entries written
	OnlyInArmor, OnlyInClothing    []string
}

type dump []struct {
	Rows map[string]json.RawMessage `json:"Rows"`
}

func readDump(path string) (map[string]json.RawMessage, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d dump
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(d) != 1 {
		return nil, fmt.Errorf("%s: expected a one-element array, got %d elements", path, len(d))
	}
	return d[0].Rows, nil
}

// Generate reads the two dumps and builds the file.
func Generate(clothingDump, armorDump string) (*Result, error) {
	crows, err := readDump(clothingDump)
	if err != nil {
		return nil, err
	}
	arows, err := readDump(armorDump)
	if err != nil {
		return nil, err
	}
	prot := map[string]float64{}
	for id, raw := range crows {
		var r struct {
			Stats struct {
				Value *float64 `json:"ColdProtectionValue"`
			} `json:"ClothingColdnessStats"`
		}
		if err := json.Unmarshal(raw, &r); err != nil {
			return nil, fmt.Errorf("%s: row %s: %w", clothingDump, id, err)
		}
		if r.Stats.Value == nil || *r.Stats.Value < 0 {
			return nil, fmt.Errorf("%s: row %s has no valid ColdProtectionValue", clothingDump, id)
		}
		prot[id] = *r.Stats.Value
	}
	mit := map[string]float64{}
	for id, raw := range arows {
		var r struct {
			Stats struct {
				Value *float64 `json:"ColdDamageMitigationArmor"`
			} `json:"ArmorStats"`
		}
		if err := json.Unmarshal(raw, &r); err != nil {
			return nil, fmt.Errorf("%s: row %s: %w", armorDump, id, err)
		}
		if r.Stats.Value == nil || *r.Stats.Value < 0 {
			return nil, fmt.Errorf("%s: row %s has no valid ColdDamageMitigationArmor", armorDump, id)
		}
		if *r.Stats.Value > 0 {
			mit[id] = *r.Stats.Value
		}
	}
	res := &Result{ProtectionRows: len(crows), MitigationRows: len(arows), Protection: len(prot), Mitigation: len(mit)}
	for id := range arows {
		if _, ok := crows[id]; !ok {
			res.OnlyInArmor = append(res.OnlyInArmor, id)
		}
	}
	for id := range crows {
		if _, ok := arows[id]; !ok {
			res.OnlyInClothing = append(res.OnlyInClothing, id)
		}
	}
	sort.Strings(res.OnlyInArmor)
	sort.Strings(res.OnlyInClothing)
	// encoding/json writes the keys of a map in order, so the bytes do not depend on the order the dump listed the rows in.
	if res.JSON, err = json.Marshal(map[string]any{"protection": prot, "mitigation": mit}); err != nil {
		return nil, err
	}
	res.JSON = append(res.JSON, '\n')
	return res, nil
}

// Summary says what was read and written, and the ids only one of the two tables lists.
func (r *Result) Summary() string {
	return fmt.Sprintf("%d clothing rows, %d armor rows; %d protection entries, %d mitigation entries (above 0); only in the armor table: %d; only in the clothing table: %d",
		r.ProtectionRows, r.MitigationRows, r.Protection, r.Mitigation, len(r.OnlyInArmor), len(r.OnlyInClothing))
}
