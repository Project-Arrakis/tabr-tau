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
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func augRow(name string, deprecated bool) map[string]any {
	return map[string]any{"StaticData": map[string]any{"Name": map[string]any{"SourceString": name}, "ItemTags": []string{"Items.Augment.Ranged"}}, "bIsDeprecated": deprecated}
}

func linkRow(asset string) map[string]any {
	return map[string]any{"AugmentStaticStats": map[string]any{"AugmentData": map[string]any{"ObjectName": "AugmentStatsPerQualityDataAsset'" + asset + "'"}}}
}

func stat(curve string) map[string]any {
	return map[string]any{"RangeCurve": map[string]any{"ObjectName": "CurveVector'" + curve + "'"}}
}

func asset(name string, tags []string, auto string, stats ...map[string]any) map[string]any {
	var dict []map[string]string
	for _, t := range tags {
		dict = append(dict, map[string]string{"TagName": t})
	}
	return map[string]any{"Name": name, "Properties": map[string]any{
		"ApplicableItems": map[string]any{"TagDictionary": dict, "AutoDescription": auto},
		"StatsData":       stats,
	}}
}

func setup(t *testing.T) (tables, assets string) {
	t.Helper()
	tables, assets = t.TempDir(), t.TempDir()
	rows := func(r map[string]any) []any { return []any{map[string]any{"Rows": r}} }
	writeJSON(t, tables, "x__DT_BaseItems_Augments.json", rows(map[string]any{
		"Ranged1": augRow("Barrel", false),
		"Armor1":  augRow("Plating", false),
		"Armor6":  augRow("Lone", false),
		"Old":     augRow("RESOURCE_OLD_NAME", true),
	}))
	writeJSON(t, tables, "x__DT_ItemTable_Augments.json", rows(map[string]any{
		"Ranged1": linkRow("DA_AUGMENT_Ranged1"), "Armor1": linkRow("DA_AUGMENT_Armor1"), "Armor6": linkRow("DA_AUGMENT_Armor6"),
		"Old": linkRow("DA_AUGMENT_Old"),
	}))
	writeJSON(t, assets, "p__DA_AUGMENT_Ranged1.json", []any{asset("DA_AUGMENT_Ranged1", []string{"Items.Holsters.RangedWeapons.Light.SMG"}, " ALL( Items.Holsters.RangedWeapons.Light.SMG )", stat("CV_A"))})
	writeJSON(t, assets, "p__DA_AUGMENT_Armor1.json", []any{asset("DA_AUGMENT_Armor1", []string{"Items.Clothes.Stillsuit", "Items.Clothes.HeavyArmor"}, " ANY( Items.Clothes.Stillsuit, Items.Clothes.HeavyArmor )",
		stat("CV_Global_EnergyMitigationPenalty"), stat("CV_Global_PhysicalMitigationBonus"), stat("CV_Global_BaseArmorBonus_Half"))})
	writeJSON(t, assets, "p__DA_AUGMENT_Armor6.json", []any{asset("DA_AUGMENT_Armor6", []string{"Items.Clothes.Stillsuit"}, " ANY( Items.Clothes.Stillsuit )", stat("CV_Global_BaseArmorBonus_Half"))})
	writeJSON(t, assets, "p__DA_AUGMENT_Old.json", []any{asset("DA_AUGMENT_Old", []string{"Items.Holsters.RangedWeapons"}, " ANY( Items.Holsters.RangedWeapons )", stat("CV_A"))})
	return tables, assets
}

func TestGenerateRules(t *testing.T) {
	tables, assets := setup(t)
	r, err := Generate(Options{Tables: tables, Assets: assets, Build: "test build"})
	if err != nil {
		t.Fatal(err)
	}
	var got fileOut
	if err := json.Unmarshal(r.JSON, &got); err != nil {
		t.Fatal(err)
	}
	if got.Build != "test build" || len(got.Augments) != 3 || r.Augments != 3 {
		t.Fatalf("%+v", got)
	}
	if len(r.Deprecated) != 1 || r.Deprecated[0] != "Old" || got.Augments["Old"].Name != "" {
		t.Fatalf("a deprecated row must be left out: %v", r.Deprecated)
	}
	if a := got.Augments["Ranged1"]; a.Name != "Barrel" || a.Rolls != 1 || len(a.Tags) != 1 || a.Tags[0] != "Items.Holsters.RangedWeapons.Light.SMG" {
		t.Errorf("Ranged1 = %+v", a)
	}
	if a := got.Augments["Armor1"]; a.Rolls != 2 || len(a.Tags) != 2 {
		t.Errorf("the base armor bonus is not a roll: %+v", a)
	}
	if a := got.Augments["Armor6"]; a.Rolls != 1 {
		t.Errorf("an augment whose only entry is the base armor bonus has that one roll: %+v", a)
	}
	again, err := Generate(Options{Tables: tables, Assets: assets, Build: "test build"})
	if err != nil || string(again.JSON) != string(r.JSON) {
		t.Fatalf("the output must be the same every time: %v", err)
	}
}

func TestGenerateRefusesWhatItWouldHaveToGuess(t *testing.T) {
	for name, edit := range map[string]func(t *testing.T, tables, assets string){
		"a nested query": func(t *testing.T, _, assets string) {
			writeJSON(t, assets, "p__DA_AUGMENT_Ranged1.json", []any{asset("DA_AUGMENT_Ranged1", []string{"A", "B"}, " ALL( A, ANY( B ) )", stat("CV_A"))})
		},
		"a NOT": func(t *testing.T, _, assets string) {
			writeJSON(t, assets, "p__DA_AUGMENT_Ranged1.json", []any{asset("DA_AUGMENT_Ranged1", []string{"A"}, " NOT( A )", stat("CV_A"))})
		},
		"an ALL of two tags": func(t *testing.T, _, assets string) {
			writeJSON(t, assets, "p__DA_AUGMENT_Ranged1.json", []any{asset("DA_AUGMENT_Ranged1", []string{"A", "B"}, " ALL( A, B )", stat("CV_A"))})
		},
		"a description that differs from the dictionary": func(t *testing.T, _, assets string) {
			writeJSON(t, assets, "p__DA_AUGMENT_Ranged1.json", []any{asset("DA_AUGMENT_Ranged1", []string{"A"}, " ANY( B )", stat("CV_A"))})
		},
		"an augment without its data asset": func(t *testing.T, _, assets string) {
			if err := os.Remove(filepath.Join(assets, "p__DA_AUGMENT_Ranged1.json")); err != nil {
				t.Fatal(err)
			}
		},
		"an augment without stats": func(t *testing.T, _, assets string) {
			writeJSON(t, assets, "p__DA_AUGMENT_Ranged1.json", []any{asset("DA_AUGMENT_Ranged1", []string{"A"}, " ANY( A )")})
		},
		"an augment without a name": func(t *testing.T, tables, _ string) {
			writeJSON(t, tables, "x__DT_BaseItems_Augments.json", []any{map[string]any{"Rows": map[string]any{"Ranged1": augRow("", false)}}})
		},
	} {
		tables, assets := setup(t)
		edit(t, tables, assets)
		if _, err := Generate(Options{Tables: tables, Assets: assets, Build: "b"}); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestCompareSaysWhereTheGameDiffers(t *testing.T) {
	tables, assets := setup(t)
	old := `{"augments":{
	  "Ranged1":{"tags":["Items.Holsters.RangedWeapons.Light.SMG"],"gradeEffects":{"5":["x"]}},
	  "Armor1":{"tags":["Items.Clothes.Stillsuit"],"gradeEffects":{"5":["x","y","z"]}},
	  "Gone":{"tags":["T"],"gradeEffects":{}}}}`
	r, err := Generate(Options{Tables: tables, Assets: assets, Build: "b", Compare: []byte(old)})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"2 augments in both", "same tags 1", "same roll count 1", "tags differ (the game's are written): Armor1", "Armor1(console 3, game 2)", "not in the game's data: Gone"} {
		if !strings.Contains(r.Compared, want) {
			t.Errorf("the comparison lacks %q:\n%s", want, r.Compared)
		}
	}
}
