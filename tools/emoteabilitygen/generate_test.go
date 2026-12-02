package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func row(ref string) map[string]any {
	return map[string]any{"EmoteStats": map[string]any{"EmoteAbilityRef": map[string]any{"AssetPathName": ref, "SubPathString": ""}}}
}

func writeInputs(t *testing.T, rows map[string]any, paths ...string) (table, list string) {
	t.Helper()
	dir := t.TempDir()
	b, err := json.Marshal([]any{map[string]any{"Rows": rows}})
	if err != nil {
		t.Fatal(err)
	}
	table = filepath.Join(dir, "t.json")
	if err := os.WriteFile(table, b, 0o600); err != nil {
		t.Fatal(err)
	}
	list = filepath.Join(dir, "p.txt")
	if err := os.WriteFile(list, []byte(strings.Join(paths, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return table, list
}

func TestGenerateRules(t *testing.T) {
	table, list := writeInputs(t, map[string]any{
		"Emote_Wave":   row("/Game/Dune/Abilities/Emote/GA_Emote_Wave.GA_Emote_Wave_C"),
		"Emote_Gone":   row("/Game/Dune/Abilities/Emote/GA_Emote_Gone.GA_Emote_Gone_C"),
		"Emote_Dlc":    row("/Game/DLC/B1C2/Abilities/Emotes/GA_Emote_Dlc.GA_Emote_Dlc_C"),
		"Emote_Blank":  row(""),
		"Emote_Script": row("/Script/DuneSandbox.GA_Emote"),
		"Emote_Case":   row("/Game/Dune/Abilities/Emote/GA_Emote_Case.GA_Emote_Case_C"),
	},
		"DuneSandbox/Content/Dune/Abilities/Emote/GA_Emote_Wave.uasset",
		"DuneSandbox/Content/DLC/B1C2/Abilities/Emotes/GA_Emote_Dlc.uasset",
		"DuneSandbox/Content/Dune/Abilities/Emote/ga_emote_case.uasset",
		"DuneSandbox/Content/Dune/GUI/Textures/Icons/Gameplay/Emotes/T_UI_IconEmote_Gone_D.uasset", // an icon of the same name is no ability
	)
	r, err := Generate(table, list)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"ids":["Emote_Gone"]}` + "\n"; string(r.JSON) != want {
		t.Errorf("file = %q, want %q", r.JSON, want)
	}
	if r.Rows != 6 || r.WithAbility != 3 || len(r.Gone) != 1 || r.Unresolved != 2 {
		t.Errorf("counts = rows %d, with %d, gone %d, unresolved %d", r.Rows, r.WithAbility, len(r.Gone), r.Unresolved)
	}
	r2, err := Generate(table, list)
	if err != nil || string(r2.JSON) != string(r.JSON) {
		t.Errorf("a second run differs: %v", err)
	}
	if !strings.Contains(r.Summary(), "Emote_Gone") {
		t.Errorf("summary does not name the id: %s", r.Summary())
	}
}

func TestNothingGoneWritesAnEmptyList(t *testing.T) {
	table, list := writeInputs(t, map[string]any{"Emote_Wave": row("/Game/Dune/Abilities/Emote/GA_Emote_Wave.GA_Emote_Wave_C")},
		"DuneSandbox/Content/Dune/Abilities/Emote/GA_Emote_Wave.uasset")
	r, err := Generate(table, list)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"ids":[]}` + "\n"; string(r.JSON) != want {
		t.Errorf("file = %q, want %q", r.JSON, want)
	}
}

// A list that holds none of the abilities must not mark every emote.
func TestWrongListIsRefused(t *testing.T) {
	table, list := writeInputs(t, map[string]any{"Emote_Wave": row("/Game/Dune/Abilities/Emote/GA_Emote_Wave.GA_Emote_Wave_C")}, "DuneSandbox/Content/Other/Thing.uasset")
	if _, err := Generate(table, list); err == nil || !strings.Contains(err.Error(), "none of the") {
		t.Errorf("err = %v, want a refusal", err)
	}
}

func TestBadTablesAreRefused(t *testing.T) {
	dir := t.TempDir()
	list := filepath.Join(dir, "p.txt")
	if err := os.WriteFile(list, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"two.json": `[{"Rows":{}},{"Rows":{}}]`, "empty.json": `[{"Rows":{}}]`, "norow.json": `[{"Rows":{"E":{"Other":1}}}]`, "junk.json": `{`} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Generate(p, list); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := Generate(filepath.Join(dir, "missing.json"), list); err == nil {
		t.Error("a missing table gave no error")
	}
}
