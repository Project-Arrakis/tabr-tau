package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeDump(t *testing.T, dir, name string, rows map[string]any) string {
	t.Helper()
	b, err := json.Marshal([]any{map[string]any{"Rows": rows}})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func clothing(v float64) map[string]any {
	return map[string]any{"ClothingColdnessStats": map[string]any{"ColdProtectionValue": v}}
}

func armor(v float64) map[string]any {
	return map[string]any{"ArmorStats": map[string]any{"ColdDamageMitigationArmor": v, "ArmorValue": 28}}
}

func TestGenerateRules(t *testing.T) {
	dir := t.TempDir()
	c := writeDump(t, dir, "c.json", map[string]any{"Coat": clothing(1), "Suit_Top": clothing(30), "Stillsuit": clothing(1.25), "Only_Clothing": clothing(2)})
	a := writeDump(t, dir, "a.json", map[string]any{"Coat": armor(0), "Suit_Top": armor(0.1), "Stillsuit": armor(0.06), "Only_Armor": armor(0.25)})
	r, err := Generate(c, a)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"mitigation":{"Only_Armor":0.25,"Stillsuit":0.06,"Suit_Top":0.1},"protection":{"Coat":1,"Only_Clothing":2,"Stillsuit":1.25,"Suit_Top":30}}` + "\n"
	if string(r.JSON) != want {
		t.Errorf("file = %s, want %s", r.JSON, want)
	}
	if len(r.OnlyInArmor) != 1 || r.OnlyInArmor[0] != "Only_Armor" || len(r.OnlyInClothing) != 1 || r.OnlyInClothing[0] != "Only_Clothing" {
		t.Errorf("only-in lists = %v %v", r.OnlyInArmor, r.OnlyInClothing)
	}
	// The same dumps give the same bytes again.
	r2, err := Generate(c, a)
	if err != nil || string(r2.JSON) != string(r.JSON) {
		t.Errorf("a second run differs: %v", err)
	}
	if !strings.Contains(r.Summary(), "3 mitigation entries") {
		t.Errorf("summary = %s", r.Summary())
	}
}

func TestGenerateRefusesABadRow(t *testing.T) {
	dir := t.TempDir()
	good := writeDump(t, dir, "good.json", map[string]any{"A": clothing(1)})
	goodArmor := writeDump(t, dir, "ga.json", map[string]any{"A": armor(0)})
	noField := writeDump(t, dir, "nf.json", map[string]any{"A": map[string]any{"ClothingColdnessStats": map[string]any{}}})
	negative := writeDump(t, dir, "neg.json", map[string]any{"A": armor(-0.5)})
	if _, err := Generate(noField, goodArmor); err == nil {
		t.Error("a clothing row without ColdProtectionValue was accepted")
	}
	if _, err := Generate(good, negative); err == nil {
		t.Error("a negative mitigation was accepted")
	}
	if _, err := Generate(good, filepath.Join(dir, "missing.json")); err == nil {
		t.Error("a missing dump was accepted")
	}
}
