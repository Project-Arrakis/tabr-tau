package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"testing"
)

// sha256 of keystones.json as tools/keystonesgen wrote it from the dumps of the installed client (Steam build 26983797, game 1.6.0.0): the five DA_<Line>Track assets, their 235
// keystone assets and GUI assets. A change to the file that is meant is made with the tool, and this hash is updated with it.
const listFileSHA256 = "d0118012148da6d9780bdc956bc1343f" +
	"7abdf317112f790344636f2237bd7da4" // written in two halves

var keystoneLinesInOrder = []string{"Combat", "Crafting", "Exploration", "Gathering", "Sabotage"}

func TestKeystonesFileIsTheOneTheToolWrote(t *testing.T) {
	sum := sha256.Sum256(rawKeystones)
	if got := hex.EncodeToString(sum[:]); got != listFileSHA256 {
		t.Errorf("keystones.json is not the file this test pins (sha256 %s): it was changed by hand, or regenerated without updating the hash", got)
	}
}

// The game 1.6.0.0 lists 47 keystones on each track (41 before the update), 235 in all, every id once, each starting with its track's name.
func TestKeystonesFileShape(t *testing.T) {
	idRe := regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	seen := map[string]bool{}
	for _, line := range keystoneLinesInOrder {
		ks := LineKeystones(line)
		if len(ks) != 47 {
			t.Errorf("%s lists %d keystones, want 47", line, len(ks))
		}
		for i, k := range ks {
			if !idRe.MatchString(k.ID) || !strings.HasPrefix(k.ID, line+"_") {
				t.Errorf("%s: odd id %q", line, k.ID)
			}
			if seen[k.ID] {
				t.Errorf("%s is listed twice", k.ID)
			}
			seen[k.ID] = true
			if k.Name == "" {
				t.Errorf("%s has no name", k.ID)
			}
			if i > 0 && (ks[i-1].Level > k.Level || ks[i-1].Level == k.Level && ks[i-1].ID >= k.ID) {
				t.Errorf("%s: %s is out of order (level, then id)", line, k.ID)
			}
		}
	}
	if len(seen) != 235 || len(keystoneByID) != 235 {
		t.Errorf("%d distinct ids, want 235", len(seen))
	}
	if len(keystoneLines) != 5 {
		t.Errorf("%d lines, want 5", len(keystoneLines))
	}
}

// Values read from the track and GUI assets of the game (the research of #1379).
func TestKeystoneNamedExamples(t *testing.T) {
	for _, c := range []struct {
		id    string
		level int
		name  string
	}{
		{"Combat_CombatKeystone_SkillPoint1", 1, "Skill Points"},
		{"Crafting_CraftingKeystone_ArmoirAugmentSlots10", 10, "Garment Augmentation Limit"},
		{"Crafting_CraftingKeystone_RefiningYield12", 12, "Superior Spice Yield"},
		// the id of this Sabotage keystone says Exploration; the track it is listed on is Sabotage, which is also the prefix the save's map uses
		{"Sabotage_ExplorationKeystone_SubFiefLimit4", 4, "Increased Sub-Fief Limit"},
	} {
		k, ok := Keystone(c.id)
		if !ok || k.Level != c.level || k.Name != c.name {
			t.Errorf("%s = %+v %v, want level %d, name %q", c.id, k, ok, c.level, c.name)
		}
	}
	if _, ok := Keystone("Crafting_CraftingKeystone_NoSuchOne"); ok {
		t.Error("an unknown id has an entry")
	}
	if LineKeystones("Nope") != nil {
		t.Error("an unknown line has keystones")
	}
}
