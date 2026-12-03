package ops

import "sort"

// The Water Discipline tab of game 1.6.0.0's Research screen, and the research entries the word rules of researchCategory and researchProductGroup get wrong (#1342, named in #1351).
//
// The 1.6.0.0 Research screen has a new tab, Water Discipline (one icon between Vehicles and Augments), with the sections Water Discipline, Combat, Construction, Exploration and Vehicles. The game's
// tech-tree nodes (Content/Dune/Systems/TechKnowledge/Data/TechTreeNodes, read from Steam build 26983797 with an offline extraction tool,
// read-only) sit in a folder per category and, below it, a folder per tier. No node property names a tab, and the category table
// (SDT_TechTreeCategories) is an empty schema table in the pak, so the tab's membership is not data the editor can read. The rule below is the one that
// gives the 40 cards of the tab as the game shows them, 2 Water Discipline, 2 Combat, 11 Construction, 2 Exploration and 23 Vehicles (a group node is one card,
// and its member recipes are the stack on it):
//   - Construction: the 11 buildable nodes of Construction/Chapter4.
//   - Vehicles: the recipe nodes of Vehicles/Chapter4 and its two groups (Chromium Sandbike, Chromium Buggy), except the 4 recipes with
//     m_bCanBePurchased false and no m_bIsManuallyBlocked (they have no card): 31 recipes, 10 of them members of a group, and 2 groups make 23 cards.
//   - Water Discipline: the water tower (WaterDiscipline/Chapter4) and the group "Insulated Stillsuit" (DA_GRP_ExplorationSuit_Choam_06, 4 members, which the
//     pak keeps in Combat/T6: the category of a card is not always the folder).
//   - Combat: the groups Water Shipper Heavy Armor and Scout Armor (DA_GRP_Insulated_Combat_Choam_Heavy06 and _Light06, 5 members each).
//   - Exploration: the two RCP_B1C4_Unique_Consumable recipes (costs 20 and 40). The first is certain; which node is the second (cost 40) is inferred from its name.
//
// The card of the Insulated Stillsuit group and the second Exploration card were placed by counting (nothing else fits the stack size, cost and category count); the pull
// request of #1342 lists them as the entries to confirm in the game.
//
// The key of an entry in the save: a recipe node is RCP_ and its m_RecipeID, a group node is its asset name, and a building node is BLD_<name>_Patent, where <name> is the
// placeable's name without the chapter prefix and _Placeable (unlockOf maps it to the building set <name>_Patent and the piece <name>_Placeable). A save's UnlockedState can
// also be ManuallyLocked, which matches the pak flag m_bIsManuallyBlocked; the editor leaves those entries alone (researchBuyable). The product group of an entry of the tab is its section
// (the category: the game's own group label is not known, and the Chapter4 folders have no tier folder to name one).
type researchNode struct{ category, tab string }

var gameResearch = map[string]researchNode{
	"BLD_AmmoContainer_Patent":                             {"Construction", "Water Discipline"},
	"BLD_ComponentsContainer_Patent":                       {"Construction", "Water Discipline"},
	"BLD_FastRefinery_Patent":                              {"Construction", "Water Discipline"},
	"BLD_IceRefinery_Patent":                               {"Construction", "Water Discipline"},
	"BLD_IsotopeGenerator_Patent":                          {"Construction", "Water Discipline"},
	"BLD_MedicalContainer_Patent":                          {"Construction", "Water Discipline"},
	"BLD_OreContainer_Patent":                              {"Construction", "Water Discipline"},
	"BLD_PolarFabricator_Patent":                           {"Construction", "Water Discipline"},
	"BLD_SandContainer_Patent":                             {"Construction", "Water Discipline"},
	"BLD_SchematicContainer_Patent":                        {"Construction", "Water Discipline"},
	"BLD_SuperCooler_Patent":                               {"Construction", "Water Discipline"},
	"BLD_WaterTower_Patent":                                {"Water Discipline", "Water Discipline"},
	"DA_GRP_ChromiumBuggy":                                 {"Vehicles", "Water Discipline"},
	"DA_GRP_ChromiumSandbike":                              {"Vehicles", "Water Discipline"},
	"DA_GRP_ExplorationSuit_Choam_06":                      {"Water Discipline", "Water Discipline"},
	"DA_GRP_Insulated_Combat_Choam_Heavy06":                {"Combat", "Water Discipline"},
	"DA_GRP_Insulated_Combat_Choam_Light06":                {"Combat", "Water Discipline"},
	"RCP_B1C4_Unique_Consumable_Recipe":                    {"Exploration", "Water Discipline"},
	"RCP_B1C4_Unique_Consumable_T2_Recipe":                 {"Exploration", "Water Discipline"},
	"RCP_BuggyBoost_7_Recipe":                              {"Vehicles", "Water Discipline"},
	"RCP_BuggyChassis_7_Recipe":                            {"Vehicles", "Water Discipline"},
	"RCP_BuggyEngine_7_Recipe":                             {"Vehicles", "Water Discipline"},
	"RCP_BuggyGenerator_PolarCap_6_Recipe":                 {"Vehicles", "Water Discipline"},
	"RCP_BuggyHullBackExtra_7_Recipe":                      {"Vehicles", "Water Discipline"},
	"RCP_BuggyHullBack_7_Recipe":                           {"Vehicles", "Water Discipline"},
	"RCP_BuggyHullFront_7_Recipe":                          {"Vehicles", "Water Discipline"},
	"RCP_BuggyHullFront_Insulated_6_Recipe":                {"Vehicles", "Water Discipline"},
	"RCP_BuggyInventory_7_Recipe":                          {"Vehicles", "Water Discipline"},
	"RCP_BuggyLocomotion_7_Recipe":                         {"Vehicles", "Water Discipline"},
	"RCP_BuggyMining_Polarcap_6_Recipe":                    {"Vehicles", "Water Discipline"},
	"RCP_BuggyWaterStorage_1_Recipe":                       {"Vehicles", "Water Discipline"},
	"RCP_ExplorationSuit_Choam_06_Boots_Recipe":            {"Water Discipline", "Water Discipline"},
	"RCP_ExplorationSuit_Choam_06_Gloves_Recipe":           {"Water Discipline", "Water Discipline"},
	"RCP_ExplorationSuit_Choam_06_Mask_Recipe":             {"Water Discipline", "Water Discipline"},
	"RCP_ExplorationSuit_Choam_06_Top_Recipe":              {"Water Discipline", "Water Discipline"},
	"RCP_Insulated_Combat_Choam_Heavy06_Bottom_Recipe":     {"Combat", "Water Discipline"},
	"RCP_Insulated_Combat_Choam_Heavy06_Gloves_Recipe":     {"Combat", "Water Discipline"},
	"RCP_Insulated_Combat_Choam_Heavy06_Helmet_Recipe":     {"Combat", "Water Discipline"},
	"RCP_Insulated_Combat_Choam_Heavy06_Shoes_Recipe":      {"Combat", "Water Discipline"},
	"RCP_Insulated_Combat_Choam_Heavy06_Top_Recipe":        {"Combat", "Water Discipline"},
	"RCP_Insulated_Combat_Choam_Light06_Boots_Recipe":      {"Combat", "Water Discipline"},
	"RCP_Insulated_Combat_Choam_Light06_Bottom_Recipe":     {"Combat", "Water Discipline"},
	"RCP_Insulated_Combat_Choam_Light06_Gloves_Recipe":     {"Combat", "Water Discipline"},
	"RCP_Insulated_Combat_Choam_Light06_Helmet_Recipe":     {"Combat", "Water Discipline"},
	"RCP_Insulated_Combat_Choam_Light06_Top_Recipe":        {"Combat", "Water Discipline"},
	"RCP_OrnithopterLightGenerator_PolarCap_6_Recipe":      {"Vehicles", "Water Discipline"},
	"RCP_OrnithopterLightHullFront_Insulated_6_Recipe":     {"Vehicles", "Water Discipline"},
	"RCP_OrnithopterLightWaterStorage_1_Recipe":            {"Vehicles", "Water Discipline"},
	"RCP_OrnithopterMediumGenerator_PolarCap_6_Recipe":     {"Vehicles", "Water Discipline"},
	"RCP_OrnithopterMediumHullFront_Insulated_6_Recipe":    {"Vehicles", "Water Discipline"},
	"RCP_OrnithopterMediumWaterStorage_1_Recipe":           {"Vehicles", "Water Discipline"},
	"RCP_OrnithopterTransportGenerator_PolarCap_6_Recipe":  {"Vehicles", "Water Discipline"},
	"RCP_OrnithopterTransportHullFront_Insulated_6_Recipe": {"Vehicles", "Water Discipline"},
	"RCP_SandbikeBoost_7_Recipe":                           {"Vehicles", "Water Discipline"},
	"RCP_SandbikeChassis_7_Recipe":                         {"Vehicles", "Water Discipline"},
	"RCP_SandbikeEngine_7_Recipe":                          {"Vehicles", "Water Discipline"},
	"RCP_SandbikeGenerator_PolarCap_6_Recipe":              {"Vehicles", "Water Discipline"},
	"RCP_SandbikeHull_7_Recipe":                            {"Vehicles", "Water Discipline"},
	"RCP_SandbikeHull_Insulated_6_Recipe":                  {"Vehicles", "Water Discipline"},
	"RCP_SandbikeInventory_7_Recipe":                       {"Vehicles", "Water Discipline"},
	"RCP_SandbikeLocomotion_7_Recipe":                      {"Vehicles", "Water Discipline"},
	"RCP_SandbikeScanner_7_Recipe":                         {"Vehicles", "Water Discipline"},
	"RCP_TreadwheelGenerator_PolarCap_6_Recipe":            {"Vehicles", "Water Discipline"},
	"RCP_TreadwheelHull_Insulated_6_Recipe":                {"Vehicles", "Water Discipline"},
}

// The stacks of the tab (#1352): a group node is one card of the game's tab and its member recipes are the stack on it, so the page draws the group and not its members.
// The members are the recipes the group node lists (m_GroupNodes in the game's package files, read from the same build as the table above); the save lists a member as an entry of its own, which is why
// the page needs to know them to count cards. The table is display data only: it decides no write (a group still has nothing of its own to unlock, and every member is bought through its own key).
var researchStacks = map[string][]string{
	"DA_GRP_ChromiumBuggy":                  {"RCP_BuggyChassis_7_Recipe", "RCP_BuggyEngine_7_Recipe", "RCP_BuggyHullBack_7_Recipe", "RCP_BuggyHullBackExtra_7_Recipe", "RCP_BuggyHullFront_7_Recipe", "RCP_BuggyLocomotion_7_Recipe"},
	"DA_GRP_ChromiumSandbike":               {"RCP_SandbikeChassis_7_Recipe", "RCP_SandbikeEngine_7_Recipe", "RCP_SandbikeHull_7_Recipe", "RCP_SandbikeLocomotion_7_Recipe"},
	"DA_GRP_ExplorationSuit_Choam_06":       {"RCP_ExplorationSuit_Choam_06_Top_Recipe", "RCP_ExplorationSuit_Choam_06_Boots_Recipe", "RCP_ExplorationSuit_Choam_06_Gloves_Recipe", "RCP_ExplorationSuit_Choam_06_Mask_Recipe"},
	"DA_GRP_Insulated_Combat_Choam_Heavy06": {"RCP_Insulated_Combat_Choam_Heavy06_Top_Recipe", "RCP_Insulated_Combat_Choam_Heavy06_Shoes_Recipe", "RCP_Insulated_Combat_Choam_Heavy06_Bottom_Recipe", "RCP_Insulated_Combat_Choam_Heavy06_Gloves_Recipe", "RCP_Insulated_Combat_Choam_Heavy06_Helmet_Recipe"},
	"DA_GRP_Insulated_Combat_Choam_Light06": {"RCP_Insulated_Combat_Choam_Light06_Top_Recipe", "RCP_Insulated_Combat_Choam_Light06_Boots_Recipe", "RCP_Insulated_Combat_Choam_Light06_Bottom_Recipe", "RCP_Insulated_Combat_Choam_Light06_Gloves_Recipe", "RCP_Insulated_Combat_Choam_Light06_Helmet_Recipe"},
}

// researchStackOf is the group node whose stack an entry belongs to, or "" when the entry is a card of its own.
var researchStackOf = func() map[string]string {
	m := map[string]string{}
	for g, ms := range researchStacks {
		for _, k := range ms {
			m[k] = g
		}
	}
	return m
}()

// ResearchTabEntry is one entry of the Water Discipline tab as the table above has it, listed whether or not the save lists it (#1352). The game writes a character's research entries lazily, so a save can list only some of
// the 64 keys; the page draws the others as cards "not in your save yet" and takes its sections and totals from this list. Read-only display data: the server still acts only on entries the save lists.
type ResearchTabEntry struct {
	ItemKey  string `json:"itemKey"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Type     string `json:"type"`
	StackOf  string `json:"stackOf,omitempty"`
}

func researchTabEntries() []ResearchTabEntry {
	out := make([]ResearchTabEntry, 0, len(gameResearch))
	for k, n := range gameResearch {
		if n.tab == "" {
			continue
		}
		out = append(out, ResearchTabEntry{ItemKey: k, Name: researchName(k), Category: n.category, Type: researchType(k), StackOf: researchStackOf[k]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ItemKey < out[j].ItemKey })
	return out
}
