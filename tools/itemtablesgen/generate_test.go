package main

import (
	"encoding/json"
	"os"
	"path/filepath"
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

func item(size, stack float64) map[string]any {
	return map[string]any{"StaticData": map[string]any{"ItemSize": size}, "StackAndDurability": map[string]any{"MaxStackSize": stack}}
}

func TestGenerateRules(t *testing.T) {
	dir := t.TempDir()
	writeDump(t, dir, "x__DT_BaseItems_A.json", map[string]any{"Bar": item(0.7, 500), "Tool": item(3, 1), "Probe": item(2, 10), "Same": item(1, 5)})
	writeDump(t, dir, "x__DT_BaseItems_B.json", map[string]any{"Probe": item(4, 1), "Same": item(1, 5)})
	writeDump(t, dir, "x__CDT_BaseItems.json", map[string]any{"Ignored": item(9, 9)}) // the composite table is not read
	cust := writeDump(t, dir, "cust.json", map[string]any{
		"Token": map[string]any{"CustomizationItemStats": map[string]any{"UnlockableCustomizations": []string{"B", "A"}}},
		"Empty": map[string]any{"CustomizationItemStats": map[string]any{"UnlockableCustomizations": []string{}}},
	})
	r, err := Generate(dir, cust)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(r.Volumes), `{"size":{"Bar":0.7,"Same":1,"Tool":3}}`; got != want {
		t.Errorf("volumes = %s, want %s", got, want)
	}
	if got, want := string(r.Stacks), `{"max":{"Bar":500,"Same":5}}`; got != want {
		t.Errorf("stacks = %s, want %s", got, want)
	}
	if got, want := string(r.Unlocks), `{"Token":["B","A"]}`; got != want {
		t.Errorf("unlocks = %s, want %s", got, want)
	}
	if len(r.SizeConflicts) != 1 || r.SizeConflicts[0] != "Probe" || len(r.StackConflicts) != 1 {
		t.Errorf("conflicts = %v %v", r.SizeConflicts, r.StackConflicts)
	}
}

func TestGenerateRefusesARowWithoutTheFields(t *testing.T) {
	dir := t.TempDir()
	writeDump(t, dir, "DT_BaseItems_A.json", map[string]any{"Bad": map[string]any{"StaticData": map[string]any{}}})
	cust := writeDump(t, dir, "cust.json", map[string]any{})
	if _, err := Generate(dir, cust); err == nil {
		t.Fatal("a row without ItemSize and MaxStackSize was accepted")
	}
}
