package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// internal/catalog/emote_no_ability.json: the emote items whose ability the client no longer has.
//
//	{"ids": ["<item template id>", ...]}
//
// Each row of DT_ItemTableEmotes (the row name is the item's template id) names the ability that plays the emote, EmoteStats.EmoteAbilityRef, for example
// /Game/Dune/Abilities/Emote/GA_Emote_Wave.GA_Emote_Wave_C. That package is looked up in the client's file list (the same path under DuneSandbox/Content, with .uasset). A row
// whose package is not in the list is written: giving the item works, but using it plays nothing. A row with no reference, or one that is not under /Game/, is counted as
// unresolved and is neither written nor counted as having an ability: nothing is marked that is not proven.
//
// The inputs are the JSON dump the extraction step writes (a one-element array whose first object has "Rows") and the list of the client's package paths it writes.

// Result is what Generate returns: the file's bytes and the counts the summary names.
type Result struct {
	JSON                          []byte
	Rows, WithAbility, Unresolved int
	Gone                          []string // the template ids written
	Packages                      int      // paths in the list
}

type dump []struct {
	Rows map[string]json.RawMessage `json:"Rows"`
}

const contentRoot = "DuneSandbox/Content/"

// packagePath turns an object path (/Game/Dune/Abilities/Emote/GA_Emote_Wave.GA_Emote_Wave_C) into the client's file path of its package, lower case, or "" when it is not one.
func packagePath(ref string) string {
	pkg, _, _ := strings.Cut(ref, ".")
	rest, ok := strings.CutPrefix(pkg, "/Game/")
	if !ok || rest == "" {
		return ""
	}
	return strings.ToLower(contentRoot + rest + ".uasset")
}

func readPaths(path string) (map[string]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	set := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" {
			set[strings.ToLower(l)] = true
		}
	}
	return set, sc.Err()
}

// Generate reads the table dump and the package list and builds the file.
func Generate(tableDump, pathList string) (*Result, error) {
	b, err := os.ReadFile(tableDump)
	if err != nil {
		return nil, err
	}
	var d dump
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", tableDump, err)
	}
	if len(d) != 1 {
		return nil, fmt.Errorf("%s: expected a one-element array, got %d elements", tableDump, len(d))
	}
	if len(d[0].Rows) == 0 {
		return nil, fmt.Errorf("%s: no rows", tableDump)
	}
	have, err := readPaths(pathList)
	if err != nil {
		return nil, err
	}
	res := &Result{Rows: len(d[0].Rows), Packages: len(have), Gone: []string{}}
	for id, raw := range d[0].Rows {
		var r struct {
			Stats *struct {
				Ref struct {
					Name string `json:"AssetPathName"`
				} `json:"EmoteAbilityRef"`
			} `json:"EmoteStats"`
		}
		if err := json.Unmarshal(raw, &r); err != nil {
			return nil, fmt.Errorf("%s: row %s: %w", tableDump, id, err)
		}
		if r.Stats == nil {
			return nil, fmt.Errorf("%s: row %s has no EmoteStats", tableDump, id)
		}
		p := packagePath(r.Stats.Ref.Name)
		switch {
		case p == "":
			res.Unresolved++
		case have[p]:
			res.WithAbility++
		default:
			res.Gone = append(res.Gone, id)
		}
	}
	// A list that holds none of the abilities (the wrong file, or a list cut short) would mark every emote: refused.
	if res.WithAbility == 0 {
		return nil, fmt.Errorf("%s holds none of the %d abilities the table names (is it the client's list of ability packages?)", pathList, res.Rows)
	}
	sort.Strings(res.Gone)
	// The ids are sorted above, so the bytes do not depend on the order the dump listed the rows in.
	if res.JSON, err = json.Marshal(map[string]any{"ids": res.Gone}); err != nil {
		return nil, err
	}
	res.JSON = append(res.JSON, '\n')
	return res, nil
}

// Summary says what was read and written.
func (r *Result) Summary() string {
	return fmt.Sprintf("%d emote rows, %d packages in the list; %d with their ability, %d without (%s), %d unresolved (no reference under /Game/)",
		r.Rows, r.Packages, r.WithAbility, len(r.Gone), strings.Join(r.Gone, ", "), r.Unresolved)
}
