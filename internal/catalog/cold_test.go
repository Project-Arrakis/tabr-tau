package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// sha256 of cold.json as tools/coldstatsgen wrote it from the dumps of the installed client (Steam build 26983797, game 1.6.0.0): DT_ClothingColdnessItemTable (608 rows)
// and DT_ArmorItemTable (608 rows). A change to the file that is meant is made with the tool, and this hash is updated with it.
const coldSHA256 = "26ed6b12ee03c45eebba884f1d78ce79" + "8b1bc53cf121e6e90f2d00624725c3f1" // written in two halves

func TestColdFileIsTheOneTheToolWrote(t *testing.T) {
	sum := sha256.Sum256(rawCold)
	if got := hex.EncodeToString(sum[:]); got != coldSHA256 {
		t.Errorf("cold.json is not the file this test pins (sha256 %s): it was changed by hand, or regenerated without updating the hash", got)
	}
	if len(cold.Protection) != 608 || len(cold.Mitigation) != 186 {
		t.Errorf("cold.json has %d protection and %d mitigation entries, want 608 and 186", len(cold.Protection), len(cold.Mitigation))
	}
}

// Values the game's own tables give, read from the game's own clothing and armor tables of game 1.6.0.0 (Steam build 26983797); see the paragraph on cold.json in internal/catalog/PROVENANCE.md.
func TestColdStatsOfNamedGear(t *testing.T) {
	for _, c := range []struct {
		id         string
		protection float64
		mitigation float64
	}{
		{"Radiation_Suit", 10, 0.25},
		{"ExplorationSuit_Choam_06_Top", 30, 0.10},
		{"Insulated_Combat_Choam_Light06_Top", 6, 0.06},
		{"ExplorationSuit_Choam_06_Unique_Top", 40, 0.10},
	} {
		got, ok := Cold(c.id)
		if !ok {
			t.Errorf("%s: not listed", c.id)
			continue
		}
		if got.Protection != c.protection || got.Mitigation != c.mitigation {
			t.Errorf("%s: %+v, want protection %v mitigation %v", c.id, got, c.protection, c.mitigation)
		}
	}
}

func TestColdUnknownIdAndPlainClothing(t *testing.T) {
	if _, ok := Cold("NoSuchItem_x"); ok {
		t.Error("an unknown id has cold stats")
	}
	if got, ok := Cold("D_AdvancedStillsuit"); !ok || got.Protection != 1.25 || got.Mitigation != 0 {
		t.Errorf("D_AdvancedStillsuit = %+v %v, want protection 1.25 and no mitigation", got, ok)
	}
}

// Every id in the file is a template id the save writes can hold, so a stray character in a regenerated file is seen here.
func TestColdIdsAreTemplateIds(t *testing.T) {
	for id := range cold.Protection {
		if id == "" || len(id) > 128 {
			t.Errorf("odd id %q", id)
		}
		for _, r := range id {
			if !(r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
				t.Errorf("id %q has a character %q outside letters, digits and _", id, r)
				break
			}
		}
	}
	for id := range cold.Mitigation {
		if _, ok := cold.Protection[id]; !ok {
			t.Errorf("%s has a mitigation but no protection row (the two tables list the same 608 ids)", id)
		}
	}
}
