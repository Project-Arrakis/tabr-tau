package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"
)

// sha256 of emote_no_ability.json as tools/emoteabilitygen wrote it from the installed client (Steam build 26983797, game 1.6.0.0): DT_ItemTableEmotes (43 rows, 42 with their
// ability in the pak, 1 without) and the client's list of GA_ packages (595). A change to the file that is meant is made with the tool, and this hash is updated with it.
const emoteNoAbilitySHA256 = "172514ac092c4d83215752ffde5a0c32" + "56e9dbbc2dd4e3277b6bc35de5593ef0" // written in two halves

func TestEmoteNoAbilityFileIsTheOneTheToolWrote(t *testing.T) {
	sum := sha256.Sum256(rawEmoteNoAbility)
	if got := hex.EncodeToString(sum[:]); got != emoteNoAbilitySHA256 {
		t.Errorf("emote_no_ability.json is not the file this test pins (sha256 %s): it was changed by hand, or regenerated without updating the hash", got)
	}
}

// What the game's tables prove (the emote table row names GA_Emote_Chestpump, whose package is not in the 1.6.0.0 pak): one emote, and no other.
func TestEmoteNoAbilityIsChestpumpOnly(t *testing.T) {
	if !AbilityRemoved("Emote_Chestpump") {
		t.Error("Emote_Chestpump is not marked")
	}
	n := 0
	for _, e := range All() {
		if e.AbilityRemoved {
			n++
		}
		if e.AbilityRemoved != AbilityRemoved(e.ID) {
			t.Errorf("%s: entry flag and accessor disagree", e.ID)
		}
	}
	if n != 1 {
		t.Errorf("%d entries marked, want 1", n)
	}
	for _, id := range []string{"Emote_Wave_01", "Emote_Crouch", "Emote_Sardaukar_Kneel", "NoSuchItem_x", ""} {
		if AbilityRemoved(id) {
			t.Errorf("%q is marked", id)
		}
	}
}

// Every marked id is an emote of the catalog, so the note shows in the picker; and the flag reaches the page's catalog list as "abilityRemoved".
func TestEmoteNoAbilityIdsAreCatalogEmotes(t *testing.T) {
	for id := range noAbility {
		e, ok := byID[id]
		if !ok || e.Category != "emotes" {
			t.Errorf("%s is not an emote of the catalog", id)
		}
	}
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
		if v, ok := m["abilityRemoved"]; ok {
			flagged++
			if v != true || m["id"] != "Emote_Chestpump" {
				t.Errorf("unexpected flagged entry %v", m)
			}
		}
	}
	if flagged != 1 {
		t.Errorf("%d entries carry abilityRemoved, want 1", flagged)
	}
}
