package catalog

import (
	"regexp"
	"testing"
)

// #1367, refs #1344: the catalog's ids and names against the game's own item tables.
//
// volumes.json is the snapshot of those tables the catalog carries (#1334, #1336): one row for every item of the 20 DT_BaseItems_* tables, StaticData.ItemSize, except the
// ids two tables list with different sizes (the generator leaves those out rather than guess). So an id of the catalog is an item of the game when it has a volume row, or is
// one of the ids the generator left out, which the test lists by hand and checks are really absent from the file.

// idsTwoTablesDisagree are the catalog ids that are items of the game but have no row in volumes.json, because two of the game's tables list them with different sizes
// (tools/itemtablesgen leaves such an id out of the file).
var idsTwoTablesDisagree = []string{
	"RespawnBeacon", "Stilltent", "Stilltent_Unique_01", "Thumper", "UniqueThumper", "UniqueThumper_02", "UniqueThumper_03",
	"Halloween2026_Radsuit_Variant", "Halloween2026_PlagueDoctorMask_Hood", "Halloween2026_PlagueDoctorMask_NoHood",
}

func TestEveryCatalogIdIsAnItemOfTheGameTables(t *testing.T) {
	left := map[string]bool{}
	for _, id := range idsTwoTablesDisagree {
		left[id] = true
		if _, ok := volumes[id]; ok {
			t.Errorf("%s is listed as left out of volumes.json, but it has a row: take it off the list", id)
		}
		if _, ok := byID[id]; !ok {
			t.Errorf("%s is listed as a catalog id the generator left out, but the catalog has no such id: take it off the list", id)
		}
	}
	for _, e := range entries {
		if _, ok := volumes[e.ID]; !ok && !left[e.ID] {
			t.Errorf("catalog id %s has no row in the game's item tables (volumes.json): the game has no item of that name", e.ID)
		}
	}
}

// placeholderRe matches the names the game's tables hold where a name was never written: the prefixes XX_, NA_, NOTUSED_ and PH_, EMPTY_TEXT, "N/A", and a localization
// key (capitals and underscores ending in _NAME).
var placeholderRe = regexp.MustCompile(`^(?:XX_|XXWEAPON|NA_|NOTUSED_|PH_|EMPTY_TEXT)|N/A|^[A-Z0-9]+(?:_[A-Z0-9]+)+_NAME$`)

// stillPlaceholderNames are the ten names that look like placeholders and are still in the catalog, and the one name EMPTY_TEXT of a real building set. For nine of them the game's
// own text is the same placeholder and they are enabled items of the game (only LandsraadEnvironmentalControlStimBlueprint is blank in the game); whether they leave the
// catalog is decided separately (#1367 kept them). MTX_Atre_BreakfastRoomSet_Patent is a real learnable building set (8 pieces, m_bRequiresLearning true) that Unlock all
// building sets must keep teaching, so it stays too, with the game's own text for its name. Each one that is given a real name must also come off this list.
var stillPlaceholderNames = map[string]string{
	"JourneyElaccaShipmentInfoMap":               "PH_Elacca shipment map",
	"LandsraadEnvironmentalControlStimBlueprint": "PH_Stim Blueprint",
	"MTX_Neut_MuralPainting_02_Patent":           "N/A - Auto generated",
	"Polarcap_Legendary_Light":                   "PH_Legendary Light Set NAME",
	"B1C6_Unique_Kindjal1":                       "PH_B1C6_Unique_Kindjal1 NAME",
	"B1C6_Unique_LMG1":                           "PH_B1C6_Unique_LMG1 NAME",
	"B1C6_Unique_Sword1":                         "PH_B1C6_Unique_Sword1 NAME",
	"B1C6_Unique_Kindjal1_Schematic":             "PH_Polarcap Unique Kindjal1 Schematic NAME",
	"B1C6_Unique_LMG1_Schematic":                 "PH_Polarcap Unique LMG1 Schematic NAME",
	"B1C6_Unique_Sword1_Schematic":               "PH_Polarcap Unique Sword1 Schematic NAME",
	"MTX_Atre_BreakfastRoomSet_Patent":           "EMPTY_TEXT", // a real learnable building set: Unlock all building sets must keep teaching it
}

func TestNoCatalogNameIsPlaceholderStyleOutsideThePinnedList(t *testing.T) {
	for _, e := range entries {
		want, listed := stillPlaceholderNames[e.ID]
		switch {
		case placeholderRe.MatchString(e.Name) && !listed:
			t.Errorf("%s is named %q, a placeholder, and not on the pinned list: the catalog lists only items that have a localized name", e.ID, e.Name)
		case listed && e.Name != want:
			t.Errorf("%s is named %q; the list of the placeholder names still in the catalog says %q: update the list", e.ID, e.Name, want)
		}
	}
	for id := range stillPlaceholderNames {
		if _, ok := byID[id]; !ok {
			t.Errorf("%s is on the list of placeholder names still in the catalog but is not in the catalog: take it off the list", id)
		}
	}
}

// The 49 items whose catalog name was a placeholder equal to the game's own text (XX_*, NOTUSED_*, NA_*, three ContractRamiAtonement* keys and the like) left the catalog
// with the rule "has a localized name" (#1367), and with the two ids the game has retired: Emote_SillySalute (deprecated, disabled) and EventChoamCargo (disabled).
func TestTheItemsWithNoLocalizedNameAndTheRetiredIdsAreOutOfTheCatalog(t *testing.T) {
	ids := []string{"Emote_SillySalute", "EventChoamCargo",
		"AtreLMGRadiationNPC", "AtreSmg1", "B1C4_NPCweapon_Cryo_HeavyPistol", "B1C4_NPCweapon_Cryo_Karpov", "B1C4_NPCweapon_Cryo_LMG",
		"B1C4_NPCweapon_Cryo_MaulaPistol", "B1C4_NPCweapon_Cryo_SMG", "B1C4_NPCweapon_Cryo_Scattergun", "B1C4_NPCweapon_Cryo_Shotgun",
		"B1C4_NPCweapon_Cryo_Spitdart", "BoostAbility", "BoostOneShotAbility", "ChoamFlameThrower_T4", "Combat_Heavy_B1C4_Unique_Top1",
		"Combat_Light_B1C4_Unique_Helmet1", "Combat_Light_B1C4_Unique_Top1", "ContractRamiAtonementDetonator", "ContractRamiAtonementExplosives",
		"ContractRamiAtonementWSComms", "Contract_LandsraadPhaseDancersSolidoDissembler_Schematic", "Fireballer_NPC",
		"HandHeldTorch_Story_TheBloodline_NPC", "HarkAr1", "HarkHeavyPistolNPC", "Hark_AR_T4_Poison", "MOrnithopterLasgunAbility",
		"MOrnithopterRocketsAbility", "OrnithopterDashAbility", "OrnithopterHarnessAbility",
		"OrnithopterLasgunAbility", "OrnithopterRocketsAbility", "OrnithopterScannerDirectionalAbility", "OrnithopterScannerOmniAbility",
		"OrnithopterTransportBoostAbility", "OrnithopterVultureAbility", "QualityLevelTest_Schematic", "Rifle_Long_T3_NPC",
		"Rifle_Long_T4_Explosive_NPC", "SandbikeScannerDirectionalAbility", "Sandflies_Flamethrower_NPC", "Scattergun_Prototype_RadiationNPC",
		"SeekerDashAbility", "T6SchematicFragmentQL2_Schematic", "T6SchematicFragmentQL3_Schematic", "T6SchematicFragmentQL4_Schematic",
		"T6SchematicFragmentQL5_Schematic", "ThrusterAbility", "UniqueAr_Burst_RadiationNPC", "VehicleHarvestingAbility",
	}
	if len(ids) != 51 {
		t.Fatalf("%d ids listed, want 51", len(ids))
	}
	for _, id := range ids {
		if _, ok := byID[id]; ok {
			t.Errorf("%s is still in the catalog", id)
		}
		if _, ok := Name(id); ok {
			t.Errorf("Name(%s) still answers", id)
		}
	}
}

// #1367: the game's item row is MTX_Neut_DesertMechanicSet_02_Patent; the spelling without the underscore before 02 is the name of the set in the game's table of
// unlockable building sets, and is not an item. The learned-set checks use BuildingSetKey, so they keep reading and writing the game's spelling.
func TestDesertMechanicSet02IsTheGamesItemIdAndKeepsItsUnlockKey(t *testing.T) {
	const item, set = "MTX_Neut_DesertMechanicSet_02_Patent", "MTX_Neut_DesertMechanicSet02_Patent"
	e, ok := byID[item]
	if !ok || e.Name != "Desert Mechanic Set 02" || e.Category != "buildings" || e.Source != "BuildingSets" {
		t.Errorf("%s: %+v %v", item, e, ok)
	}
	if _, ok := Volume(item); !ok {
		t.Errorf("%s has no row in volumes.json", item)
	}
	if _, ok := byID[set]; ok {
		t.Errorf("%s is the unlockable-sets spelling and not an item: it must not be a catalog id", set)
	}
	if got := BuildingSetKey(item); got != set {
		t.Errorf("BuildingSetKey(%s) = %s, want %s", item, got, set)
	}
	for _, id := range []string{"MTX_Neut_DesertMechanicSet_Patent", "IceRefinery_Patent", "NotASet"} {
		if got := BuildingSetKey(id); got != id {
			t.Errorf("BuildingSetKey(%s) = %s, want the id itself", id, got)
		}
	}
}

// #1367: the game says "Luvenne's body" for PCContractLuvennesBody; the catalog showed the id.
func TestLuvennesBodyHasTheGamesName(t *testing.T) {
	if n, ok := Name("PCContractLuvennesBody"); !ok || n != "Luvenne's body" {
		t.Errorf("PCContractLuvennesBody is %q %v", n, ok)
	}
}
