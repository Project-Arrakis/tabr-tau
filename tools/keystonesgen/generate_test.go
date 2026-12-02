package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeJSON(t *testing.T, dir, name string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, specPrefix+name+".json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func ks(id string, level int, asset string) map[string]any {
	return map[string]any{"m_UniqueIdentifier": id, "m_Level": level, "m_Cost": 1,
		"m_Keystone": map[string]any{"ObjectPath": "/Game/Dune/Systems/Specialization/Keystones/" + asset + ".0"}}
}

// A folder of dumps with two keystones on every track: one with a name, one whose asset is missing.
func world(t *testing.T, mutate func(line string, list []any) []any) string {
	t.Helper()
	dir := t.TempDir()
	for _, line := range Lines {
		list := []any{ks(line+"_"+line+"Keystone_B20", 20, "DA_"+line+"_B"), ks(line+"_"+line+"Keystone_A5", 5, "DA_"+line+"_A")}
		if mutate != nil {
			list = mutate(line, list)
		}
		writeJSON(t, dir, "DA_"+line+"Track", []any{map[string]any{"Name": "DA_" + line + "Track", "Properties": map[string]any{"m_Keystones": list}}})
		writeJSON(t, dir, "Keystones__DA_"+line+"_A", []any{map[string]any{"Name": "DA_" + line + "_A", "Properties": map[string]any{
			"m_GUIData": map[string]any{"AssetPathName": "/Game/Dune/Systems/Specialization/GUI/GUI_" + line + "_A.GUI_" + line + "_A"}}}})
		writeJSON(t, dir, "GUI__GUI_"+line+"_A", []any{
			map[string]any{"Name": "ext", "Properties": map[string]any{"m_Attributes": []any{}}},
			map[string]any{"Name": "GUI_" + line + "_A", "Properties": map[string]any{"m_Name": map[string]any{"SourceString": " Name of " + line + " A ", "LocalizedString": "x"}}},
		})
	}
	return dir
}

func TestGenerateRules(t *testing.T) {
	r, err := Generate(world(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	got := r.Lines["Combat"]
	// ordered by level, a name read through the keystone asset and its GUI asset (trimmed), none when the asset is missing
	if len(got) != 2 || got[0].ID != "Combat_CombatKeystone_A5" || got[0].Level != 5 || got[0].Name != "Name of Combat A" || got[1].ID != "Combat_CombatKeystone_B20" || got[1].Name != "" {
		t.Errorf("Combat = %+v", got)
	}
	if r.Total != 10 || len(r.NoName) != 5 {
		t.Errorf("total %d, without a name %d", r.Total, len(r.NoName))
	}
	if !strings.Contains(string(r.JSON), `{"id":"Combat_CombatKeystone_A5","level":5,"name":"Name of Combat A"},`+"\n"+`{"id":"Combat_CombatKeystone_B20","level":20}`+"\n") {
		t.Errorf("file = %s", r.JSON)
	}
	var parsed struct {
		Lines map[string][]Keystone `json:"lines"`
	}
	if err := json.Unmarshal(r.JSON, &parsed); err != nil || len(parsed.Lines) != 5 {
		t.Errorf("the file is not the shape the catalog reads: %v %d", err, len(parsed.Lines))
	}
	// The same dumps give the same bytes again.
	r2, err := Generate(world(t, nil))
	if err != nil || string(r2.JSON) != string(r.JSON) {
		t.Errorf("a second run differs: %v", err)
	}
	if !strings.Contains(r.Summary(), "10 keystones") || !strings.Contains(r.Summary(), "without a name: 5") {
		t.Errorf("summary = %s", r.Summary())
	}
}

func TestGenerateRefusesWhatItCannotTrust(t *testing.T) {
	bad := map[string]func(line string, list []any) []any{
		"an id of another line": func(line string, list []any) []any {
			if line == "Gathering" {
				return append(list, ks("Combat_CombatKeystone_X", 1, "DA_X"))
			}
			return list
		},
		"a duplicate id": func(line string, list []any) []any { return append(list, list[0]) },
		"an id with odd characters": func(line string, list []any) []any {
			return append(list, ks(line+"_a b", 1, "DA_X"))
		},
		"a keystone with no level": func(line string, list []any) []any {
			return append(list, map[string]any{"m_UniqueIdentifier": line + "_NoLevel"})
		},
		"a track with no keystones": func(line string, list []any) []any { return nil },
	}
	for name, m := range bad {
		if _, err := Generate(world(t, m)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if _, err := Generate(t.TempDir()); err == nil {
		t.Error("an empty folder was accepted")
	}
}
