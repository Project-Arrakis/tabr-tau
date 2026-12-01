package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The three files of internal/catalog that come from the game's item tables (internal/catalog/PROVENANCE.md):
//
//	volumes.json              {"size": {"<template id>": volume of one unit}}: StaticData.ItemSize of every row of the DT_BaseItems_* tables
//	stacks.json               {"max": {"<template id>": most one slot holds}}: StackAndDurability.MaxStackSize, only for ids that stack (above 1)
//	customization_unlocks.json {"<template id>": ["<customization id>", ...]}: CustomizationItemStats.UnlockableCustomizations of DT_ItemTableCustomizations
//
// An id that two DT_BaseItems_* tables list with different values is left out of the file of that value, not guessed (the first two files: ItemSize and MaxStackSize
// are judged separately). The rule reproduces the files of the 2026-10-24 extraction byte for byte from the dumps of that day.
//
// The inputs are the JSON dumps `pakread dumpassets` writes (a one-element array whose first object has "Rows").

// Result is what Generate returns: the three files' bytes and the ids it left out.
type Result struct {
	Volumes, Stacks, Unlocks []byte
	SizeConflicts            []string // ids whose ItemSize differs between tables: not in volumes.json
	StackConflicts           []string // ids whose MaxStackSize differs between tables: not in stacks.json
	Tables, Ids              int
}

type itemRow struct {
	StaticData struct {
		ItemSize *float64 `json:"ItemSize"`
	} `json:"StaticData"`
	StackAndDurability struct {
		MaxStackSize *float64 `json:"MaxStackSize"`
	} `json:"StackAndDurability"`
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

// Generate reads every DT_BaseItems_*.json in itemsDir and the customization table dump.
func Generate(itemsDir, custDump string) (*Result, error) {
	files, err := filepath.Glob(filepath.Join(itemsDir, "*DT_BaseItems_*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("no DT_BaseItems_*.json in %s", itemsDir)
	}
	sizes := map[string]map[float64]bool{}
	stacks := map[string]map[float64]bool{}
	for _, f := range files {
		rows, err := readDump(f)
		if err != nil {
			return nil, err
		}
		for id, raw := range rows {
			var r itemRow
			if err := json.Unmarshal(raw, &r); err != nil {
				return nil, fmt.Errorf("%s: row %s: %w", f, id, err)
			}
			if r.StaticData.ItemSize == nil || r.StackAndDurability.MaxStackSize == nil {
				return nil, fmt.Errorf("%s: row %s has no ItemSize or MaxStackSize", f, id)
			}
			if sizes[id] == nil {
				sizes[id] = map[float64]bool{}
				stacks[id] = map[float64]bool{}
			}
			sizes[id][*r.StaticData.ItemSize] = true
			stacks[id][*r.StackAndDurability.MaxStackSize] = true
		}
	}
	res := &Result{Tables: len(files), Ids: len(sizes)}
	vol := map[string]float64{}
	max := map[string]float64{}
	for id := range sizes {
		if len(sizes[id]) > 1 {
			res.SizeConflicts = append(res.SizeConflicts, id)
		} else {
			for v := range sizes[id] {
				vol[id] = v
			}
		}
		if len(stacks[id]) > 1 {
			res.StackConflicts = append(res.StackConflicts, id)
		} else {
			for v := range stacks[id] {
				if v > 1 {
					max[id] = v
				}
			}
		}
	}
	sort.Strings(res.SizeConflicts)
	sort.Strings(res.StackConflicts)
	if res.Volumes, err = json.Marshal(map[string]any{"size": vol}); err != nil {
		return nil, err
	}
	if res.Stacks, err = json.Marshal(map[string]any{"max": max}); err != nil {
		return nil, err
	}

	crow, err := readDump(custDump)
	if err != nil {
		return nil, err
	}
	un := map[string][]string{}
	for id, raw := range crow {
		var r struct {
			Stats struct {
				Unlockable []string `json:"UnlockableCustomizations"`
			} `json:"CustomizationItemStats"`
		}
		if err := json.Unmarshal(raw, &r); err != nil {
			return nil, fmt.Errorf("%s: row %s: %w", custDump, id, err)
		}
		if len(r.Stats.Unlockable) > 0 {
			un[id] = r.Stats.Unlockable
		}
	}
	if res.Unlocks, err = json.Marshal(un); err != nil {
		return nil, err
	}
	return res, nil
}

func (r *Result) Summary() string {
	return fmt.Sprintf("%d tables, %d ids; left out of volumes (two tables disagree, %d): %s; left out of stacks (%d): %s",
		r.Tables, r.Ids, len(r.SizeConflicts), strings.Join(r.SizeConflicts, ", "), len(r.StackConflicts), strings.Join(r.StackConflicts, ", "))
}
