package catalog

import (
	"encoding/json"
	"testing"
)

// #1392: HalloweenCoin (Blood Marks) is hidden from every picker. It stays in the catalog, so its name, its stack size and the checks of the write paths are as they were; the entry
// carries "hidden": true for the page, and no other entry does.
func TestOnlyBloodMarksIsHiddenAndItStaysInTheCatalog(t *testing.T) {
	if !Hidden("HalloweenCoin") {
		t.Fatal("HalloweenCoin is not hidden")
	}
	if name, ok := Name("HalloweenCoin"); !ok || name != "Blood Marks" {
		t.Errorf("HalloweenCoin: %q %v, want the name Blood Marks kept", name, ok)
	}
	if n, ok := MaxStack("HalloweenCoin"); !ok || n != 50000 {
		t.Errorf("HalloweenCoin stack %d %v, want 50000 kept", n, ok)
	}
	n := 0
	for _, e := range All() {
		if e.Hidden {
			n++
			if e.ID != "HalloweenCoin" {
				t.Errorf("%s is hidden too", e.ID)
			}
		}
		if e.Hidden != Hidden(e.ID) {
			t.Errorf("%s: entry flag and accessor disagree", e.ID)
		}
	}
	if n != 1 {
		t.Errorf("%d entries hidden, want 1", n)
	}
	for _, id := range []string{"ProcessedIce", "Emote_Chestpump", "NoSuchItem_x", ""} {
		if Hidden(id) {
			t.Errorf("%q is hidden", id)
		}
	}
}

// The flag reaches the page's catalog list as "hidden", on that one entry, and the entry keeps its other fields.
func TestHiddenReachesThePageAsAFlagOnOneEntry(t *testing.T) {
	b, err := json.Marshal(All())
	if err != nil {
		t.Fatal(err)
	}
	var back []map[string]any
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	flagged := 0
	for _, m := range back {
		if v, ok := m["hidden"]; ok {
			flagged++
			if v != true || m["id"] != "HalloweenCoin" || m["name"] != "Blood Marks" || m["category"] == "" {
				t.Errorf("unexpected flagged entry %v", m)
			}
		}
	}
	if flagged != 1 {
		t.Errorf("%d entries carry hidden, want 1", flagged)
	}
}
