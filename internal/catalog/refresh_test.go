package catalog

import (
	"os"
	"strings"
	"testing"
)

// #405: the catalog follows the console's item file. These tests name what the refresh added and the rules that settle the
// differences, so a later copy of the file cannot lose them without a test saying so.

// The item the console added in v1.4.52 is in the catalog, and it is an item of the game: its id is in the game's own
// item tables (volumes.json is read from them).
func TestTheIxianIconIsInTheCatalog(t *testing.T) {
	const id = "MTX_IxianTotem_Patent"
	if _, ok := Volume(id); !ok {
		t.Fatalf("%s is expected in the game's item tables (volumes.json); the test's premise is wrong", id)
	}
	e, ok := byID[id]
	if !ok {
		t.Fatalf("%s is in the game's item tables but not in the catalog", id)
	}
	if e.Name != "Ixian Icon" || e.Category != "buildings" || e.Source != "BuildingSets" {
		t.Errorf("%s: %+v", id, e)
	}
	if n, ok := MaxStack(id); !ok || n != 1 {
		t.Errorf("a building-set patent holds one per slot: %d %v", n, ok)
	}
}

// The seven ids the console lists twice (once as a placeable, once as a weapon) keep one entry. The rule: the first entry wins, and
// in the console's file the placeable comes first. Since the 1.6.0.0 refresh (#1344) the console's own placeable entries for UniqueThumper_02
// and _03 carry the names of the weapon entries ("Wormsong Echo", "Song of Shai-Hulud"), taken from the installed game's tables, so the two
// entries of each id agree and the source settles which name the game shows.
func TestTheSevenDuplicatedIdsKeepTheirPlaceableEntry(t *testing.T) {
	want := map[string][2]string{ // id -> name, name the console's weapon entry gives
		"RespawnBeacon":       {"Respawn Beacon", "Respawn Beacon"},
		"Stilltent":           {"Stilltent", "Stilltent"},
		"Thumper":             {"Thumper", "Thumper"},
		"UniqueThumper":       {"Clapper Mk4", "Clapper Mk4"},
		"UniqueThumper_02":    {"Wormsong Echo", "Wormsong Echo"},
		"UniqueThumper_03":    {"Song of Shai-Hulud", "Song of Shai-Hulud"},
		"Stilltent_Unique_01": {"Double-sealed Stilltent", "Double-sealed Stilltent"},
	}
	for id, names := range want {
		e, ok := byID[id]
		if !ok || e.Category != "placeables" || e.Name != names[0] {
			t.Errorf("%s: %+v %v, want the placeable %q", id, e, ok, names[0])
		}
	}
	for id := range want {
		n := 0
		for _, e := range entries {
			if e.ID == id {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s has %d entries, want 1", id, n)
		}
	}
}

// The console's group of an item (component, refined resource, raw resource) and the Steam DLC id of the eight Filmic Archive items.
func TestGroupAndSteamDlcAreCarried(t *testing.T) {
	for id, want := range map[string]string{
		"FremenComponent1": "component", "AluminiumBar": "refined_resource", "AzuriteOre": "raw_resource", "Mouse_Corpse": "raw_resource", "Oil": "raw_resource",
	} {
		if got := Group(id); got != want {
			t.Errorf("group of %s: %q, want %q", id, got, want)
		}
	}
	for _, id := range []string{"Literjon", "NotAnItem", "HighCapacityLiterjon_06"} {
		if g := Group(id); g != "" {
			t.Errorf("%s has no group, got %q", id, g)
		}
	}
	counts := map[string]int{}
	for _, e := range entries {
		if e.Group != "" {
			counts[e.Group]++
		}
	}
	if counts["component"] != 74 || counts["refined_resource"] != 25 || counts["raw_resource"] != 30 {
		t.Errorf("group sizes: %v, want 74 components, 25 refined, 30 raw resources", counts)
	}
	steam := 0
	for _, e := range entries {
		if e.RequiredSteamDLC != "" {
			steam++
			if e.RequiredDLC != "Filmic Archive" || e.RequiredSteamDLC != "4857580" {
				t.Errorf("%s: %+v", e.ID, e)
			}
		}
	}
	if steam != 8 {
		t.Errorf("%d items carry a Steam DLC id, want 8", steam)
	}
}

// The provenance file names the commit the catalog was copied from and says what the refresh did.
func TestProvenanceNamesTheCatalogCommitAndTheDuplicateRule(t *testing.T) {
	b, err := os.ReadFile("PROVENANCE.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"82548d72", "ecffc834", "MTX_IxianTotem_Patent", "a9d50345", "739ecaef", "MTX_HalloweenEvent_Skeleton_Patent", "cc4fd0ed", "394b71bc", "3a6c8fc9", "7fef31c8", "#1344", "first entry", "UniqueThumper_02", "`group`", "`requiredSteamDlc`"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("PROVENANCE.md does not say %q", want)
		}
	}
}

// #495: the console's release v1.4.54 added the seven Halloween 2026 building sets. They are in the catalog, they are items of the game
// (volumes.json is read from the game's tables), and the catalog holds one entry per id.
func TestTheHalloween2026BuildingSetsAreInTheCatalog(t *testing.T) {
	want := map[string]string{
		"MTX_HalloweenEvent_Crucifixion_Patent":    "Decussate Cross",
		"MTX_HalloweenEvent_Fleshtube_Patent":      "Flesh Sculpting Displays",
		"MTX_HalloweenEvent_LightPole_Patent":      "Jury-Rigged Light Stand",
		"MTX_HalloweenEvent_RadiationCrate_Patent": "Sealed Radiation Containment Chest",
		"MTX_HalloweenEvent_RottingCorpse_Patent":  "Cadaverous Decorations",
		"MTX_HalloweenEvent_Skeleton_Patent":       "Osseous Decorations",
		"MTX_HalloweenEvent_VacumBodies_Patent":    "Vacuum-Sealed Body Display",
	}
	for id, name := range want {
		if _, ok := Volume(id); !ok {
			t.Errorf("%s is expected in the game's item tables (volumes.json); the test's premise is wrong", id)
		}
		e, ok := byID[id]
		if !ok {
			t.Errorf("%s is in the game's item tables but not in the catalog", id)
			continue
		}
		if e.Name != name || e.Category != "buildings" || e.Source != "BuildingSets" {
			t.Errorf("%s: %+v", id, e)
		}
	}
	if len(entries) != 3023 || len(byID) != 3023 {
		t.Errorf("the catalog holds %d entries and %d ids, want 3,023 of each (one entry per id)", len(entries), len(byID))
	}
}

// #495: four Halloween 2026 cosmetics were missing from the console's file and were added by hand; since #1344 the console's file lists them with
// the same four names. The names are the customization display names from the game's data, and customization_unlocks.json already unlocks each by
// the id of the same name.
func TestTheHalloween2026CosmeticsAreInTheCatalog(t *testing.T) {
	want := map[string]string{
		"Halloween2026_Radsuit_Variant":         "Derelict Recovery Suit",
		"Halloween2026_PlagueDoctorMask_Hood":   "Contagion Cowl",
		"Halloween2026_PlagueDoctorMask_NoHood": "Contagion Visor",
		"Swatch_Halloween2026":                  "Hot Zone",
	}
	for id, name := range want {
		e, ok := byID[id]
		if !ok {
			t.Errorf("%s is not in the catalog", id)
			continue
		}
		if e.Name != name || e.Category != "customizations" || e.Source != "Customizations" || e.RequiredDLC != "" || e.RequiredSteamDLC != "" {
			t.Errorf("%s: %+v", id, e)
		}
		if got, ok := Name(id); !ok || got != name {
			t.Errorf("Name(%s) = %q, %v", id, got, ok)
		}
		if u := Unlocks(id); len(u) != 1 || u[0] != id {
			t.Errorf("Unlocks(%s) = %v, want the customization of the same name", id, u)
		}
	}
}

func TestProvenanceNamesTheHalloween2026Cosmetics(t *testing.T) {
	b, err := os.ReadFile("PROVENANCE.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Halloween2026_Radsuit_Variant", "Halloween2026_PlagueDoctorMask_Hood", "Halloween2026_PlagueDoctorMask_NoHood", "Swatch_Halloween2026", "3,023"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("PROVENANCE.md does not say %q", want)
		}
	}
}

// #1344: the refresh for game 1.6.0.0. The console's file (the fork's main, which holds upstream's 1.6.0 commit and the names of the installed game)
// adds 453 items to the 2,570 of before, retires three and renames 127; the three building sets whose ids contain "&" were held back and were added by #1346 (456 added in all, 3,023
// items). These tests pin a sample of what was added (every one of them is an item of the
// game: it has a row in volumes.json, which is read from the game's tables), a sample of the renames of both kinds (placeholder names and test-client
// names), the retired three, and the three building sets whose ids contain "&".
func TestTheGame160RefreshAddedTheNewItems(t *testing.T) {
	want := map[string]string{ // id -> name, one or two from each group
		"Insulated_Combat_Choam_Heavy06_Unique_Boots_Schematic": "Auditor Boots",
		"OrnithopterMediumWaterStorage_1_Schematic":             "Assault Ornithopter Water Storage Schematic",
		"T6_Augment_Powerpack3_Schematic":                       "Auxiliary Power Bank Schematic",
		"MTX_Letos_Meeting_Room_Patent":                         "Duke Leto's Office",
		"MTX_Reception_Room_Patent":                             "Reception Hall",
		"MTX_Reception_Building_Set_Patent":                     "Reception Hall Building Kit",
		"MTX_Leto_Chair_&_Desk_pack_Patent":                     "Duke Leto's Desk & Chair", // the three ids with an "&" (#1346)
		"MTX_Reception_Light_&_Carpet_pack_Patent":              "Reception Hall Light & Carpet Pack",
		"MTX_Wall_Reliefs_&_Artwork_pack_Patent":                "Wall Reliefs & Artwork Pack",
		"Taligari_Pistol":                                       "Taligari Denuder",
		"ChromiumIngot":                                         "Chromium Ingot",
		"ExplorationSuit_Choam_06_Top":                          "Insulated Stillsuit Garment",
		// The source's own placeholder names, kept as the source has them and flagged in the PR (#1344).
		"ContractRamiAtonementDetonator": "CONTRACT_CONTRACTRAMIATONEMENTDETONATOR_NAME",
		"B1C6_Unique_LMG1":               "PH_B1C6_Unique_LMG1 NAME",
	}
	for id, name := range want {
		e, ok := byID[id]
		if !ok {
			t.Errorf("%s is not in the catalog", id)
			continue
		}
		if e.Name != name {
			t.Errorf("%s is named %q, want %q", id, e.Name, name)
		}
		if _, ok := Volume(id); !ok {
			t.Errorf("%s has no row in volumes.json: it is not an item of the game's tables", id)
		}
	}
}

// The renames: placeholder names ("PH_...", "N/A - Auto generated", "BUILDING_SET_..._NAME") and names of the public-test client are replaced by the
// names the game ships.
func TestTheGame160RefreshRenamedItems(t *testing.T) {
	want := map[string]string{
		"MTX_Thorvald_LMG_Variant":              "Thorvald Vulcan GAU-92",
		"B1C4_TaligariPistol":                   "Taligari Denuder",
		"WaterShipperWarmsuit":                  "Insulated Stillsuit",
		"BuggyBoost_7":                          "Chromium Buggy Booster",
		"IceRefinery_Patent":                    "Ice Refinery",
		"LandsraadTerrainRecorder":              "Sonic Terrain Probe",
		"SardaukarSword_1":                      "Aramsham’s Caress",
		"Stillsuit_Unique_ThermalSuit_06_Top":   "Clairby’s Insulated Stillsuit Garment",
		"MTX_Neut_MuralPainting_03_Patent":      "Mural: Call to Adventure",
		"T6_Augment_Lmg1":                       "Vulcan GAU-92 Expander",
		"MTX_Atre_CaladanTrenchcoat_SetVariant": "Caladan Stormcoat Ensemble",
		"Emote_SlaveWarning":                    "Breaking Shackles",
		"T6DiamodineBladeParts":                 "Diamondine blade parts",
	}
	for id, name := range want {
		if e, ok := byID[id]; !ok || e.Name != name {
			t.Errorf("%s: %+v %v, want the name %q", id, e, ok, name)
		}
	}
}

// Retired in 1.6.0.0 (the console's source flags all three deprecated, and two had the placeholder name XX_CUT): the console removed them and so does the
// catalog, whose rule is "not deprecated, has a localized name". They stay in stacks.json and volumes.json, which are the game's tables as read.
func TestTheGame160RetiredItemsAreOutOfTheCatalog(t *testing.T) {
	for _, id := range []string{"Heatsource", "B1C4_Unique_Consumable", "HoltzmanShieldActiveDrain_Unique_B1C4_1"} {
		if _, ok := byID[id]; ok {
			t.Errorf("%s was retired in 1.6.0.0 and is still in the catalog", id)
		}
	}
}

// No entry is blank. The three building sets whose ids contain "&" are in the catalog (#1346): the write path takes an id with an "&" only when the catalog lists it
// (ops.validTemplateID), and the ops tests give each of them on every path that takes an id.
func TestTheGame160RefreshHasNoBlankEntries(t *testing.T) {
	for _, e := range entries {
		if strings.TrimSpace(e.Name) == "" || strings.TrimSpace(e.ID) == "" || e.Category == "" || e.Source == "" {
			t.Errorf("incomplete entry: %+v", e)
		}
	}
	for id, name := range ampersandIDs {
		e, ok := byID[id]
		if !ok {
			t.Errorf("%s is not in the catalog", id)
			continue
		}
		if e.Name != name || e.Category != "buildings" || e.Source != "BuildingSets" || e.RequiredDLC != "" || e.RequiredSteamDLC != "" || e.Group != "" {
			t.Errorf("%s: %+v", id, e)
		}
		if v, ok := Volume(id); !ok || v != 0 {
			t.Errorf("%s: volume %v %v, want the game's 0", id, v, ok)
		}
	}
}
