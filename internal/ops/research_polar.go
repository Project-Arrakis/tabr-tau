package ops

// The Polar tab of game 1.6.0.0's Research screen, and the research entries the word rules of researchCategory and researchProductGroup get wrong (#1342).
//
// The 1.6.0.0 Research screen has a ninth tab, POLAR, with the categories Water Discipline, Combat, Construction, Exploration and Vehicles. The game's
// tech-tree nodes (Content/Dune/Systems/TechKnowledge/Data/TechTreeNodes, read from Steam build 26983797 with the trainer's `pakread dumpassets`,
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
// also be ManuallyLocked, which matches the pak flag m_bIsManuallyBlocked; the editor leaves those entries alone (researchBuyable). The product group is "Polar Products" for
// every entry of the tab (the Chapter4 folders have no tier folder, and the game's own group label is not known).
type researchNode struct{ category, group, tab string }

var gameResearch = map[string]researchNode{
	"BLD_AmmoContainer_Patent":                             {"Construction", "Polar Products", "Polar"},
	"BLD_ComponentsContainer_Patent":                       {"Construction", "Polar Products", "Polar"},
	"BLD_FastRefinery_Patent":                              {"Construction", "Polar Products", "Polar"},
	"BLD_IceRefinery_Patent":                               {"Construction", "Polar Products", "Polar"},
	"BLD_IsotopeGenerator_Patent":                          {"Construction", "Polar Products", "Polar"},
	"BLD_MedicalContainer_Patent":                          {"Construction", "Polar Products", "Polar"},
	"BLD_OreContainer_Patent":                              {"Construction", "Polar Products", "Polar"},
	"BLD_PolarFabricator_Patent":                           {"Construction", "Polar Products", "Polar"},
	"BLD_SandContainer_Patent":                             {"Construction", "Polar Products", "Polar"},
	"BLD_SchematicContainer_Patent":                        {"Construction", "Polar Products", "Polar"},
	"BLD_SuperCooler_Patent":                               {"Construction", "Polar Products", "Polar"},
	"BLD_WaterTower_Patent":                                {"Water Discipline", "Polar Products", "Polar"},
	"DA_GRP_ChromiumBuggy":                                 {"Vehicles", "Polar Products", "Polar"},
	"DA_GRP_ChromiumSandbike":                              {"Vehicles", "Polar Products", "Polar"},
	"DA_GRP_ExplorationSuit_Choam_06":                      {"Water Discipline", "Polar Products", "Polar"},
	"DA_GRP_Insulated_Combat_Choam_Heavy06":                {"Combat", "Polar Products", "Polar"},
	"DA_GRP_Insulated_Combat_Choam_Light06":                {"Combat", "Polar Products", "Polar"},
	"RCP_B1C4_Unique_Consumable_Recipe":                    {"Exploration", "Polar Products", "Polar"},
	"RCP_B1C4_Unique_Consumable_T2_Recipe":                 {"Exploration", "Polar Products", "Polar"},
	"RCP_BuggyBoost_7_Recipe":                              {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyChassis_7_Recipe":                            {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyEngine_7_Recipe":                             {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyGenerator_PolarCap_6_Recipe":                 {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyHullBackExtra_7_Recipe":                      {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyHullBack_7_Recipe":                           {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyHullFront_7_Recipe":                          {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyHullFront_Insulated_6_Recipe":                {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyInventory_7_Recipe":                          {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyLocomotion_7_Recipe":                         {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyMining_Polarcap_6_Recipe":                    {"Vehicles", "Polar Products", "Polar"},
	"RCP_BuggyWaterStorage_1_Recipe":                       {"Vehicles", "Polar Products", "Polar"},
	"RCP_ExplorationSuit_Choam_06_Boots_Recipe":            {"Water Discipline", "Polar Products", "Polar"},
	"RCP_ExplorationSuit_Choam_06_Gloves_Recipe":           {"Water Discipline", "Polar Products", "Polar"},
	"RCP_ExplorationSuit_Choam_06_Mask_Recipe":             {"Water Discipline", "Polar Products", "Polar"},
	"RCP_ExplorationSuit_Choam_06_Top_Recipe":              {"Water Discipline", "Polar Products", "Polar"},
	"RCP_Insulated_Combat_Choam_Heavy06_Bottom_Recipe":     {"Combat", "Polar Products", "Polar"},
	"RCP_Insulated_Combat_Choam_Heavy06_Gloves_Recipe":     {"Combat", "Polar Products", "Polar"},
	"RCP_Insulated_Combat_Choam_Heavy06_Helmet_Recipe":     {"Combat", "Polar Products", "Polar"},
	"RCP_Insulated_Combat_Choam_Heavy06_Shoes_Recipe":      {"Combat", "Polar Products", "Polar"},
	"RCP_Insulated_Combat_Choam_Heavy06_Top_Recipe":        {"Combat", "Polar Products", "Polar"},
	"RCP_Insulated_Combat_Choam_Light06_Boots_Recipe":      {"Combat", "Polar Products", "Polar"},
	"RCP_Insulated_Combat_Choam_Light06_Bottom_Recipe":     {"Combat", "Polar Products", "Polar"},
	"RCP_Insulated_Combat_Choam_Light06_Gloves_Recipe":     {"Combat", "Polar Products", "Polar"},
	"RCP_Insulated_Combat_Choam_Light06_Helmet_Recipe":     {"Combat", "Polar Products", "Polar"},
	"RCP_Insulated_Combat_Choam_Light06_Top_Recipe":        {"Combat", "Polar Products", "Polar"},
	"RCP_OrnithopterLightGenerator_PolarCap_6_Recipe":      {"Vehicles", "Polar Products", "Polar"},
	"RCP_OrnithopterLightHullFront_Insulated_6_Recipe":     {"Vehicles", "Polar Products", "Polar"},
	"RCP_OrnithopterLightWaterStorage_1_Recipe":            {"Vehicles", "Polar Products", "Polar"},
	"RCP_OrnithopterMediumGenerator_PolarCap_6_Recipe":     {"Vehicles", "Polar Products", "Polar"},
	"RCP_OrnithopterMediumHullFront_Insulated_6_Recipe":    {"Vehicles", "Polar Products", "Polar"},
	"RCP_OrnithopterMediumWaterStorage_1_Recipe":           {"Vehicles", "Polar Products", "Polar"},
	"RCP_OrnithopterTransportGenerator_PolarCap_6_Recipe":  {"Vehicles", "Polar Products", "Polar"},
	"RCP_OrnithopterTransportHullFront_Insulated_6_Recipe": {"Vehicles", "Polar Products", "Polar"},
	"RCP_SandbikeBoost_7_Recipe":                           {"Vehicles", "Polar Products", "Polar"},
	"RCP_SandbikeChassis_7_Recipe":                         {"Vehicles", "Polar Products", "Polar"},
	"RCP_SandbikeEngine_7_Recipe":                          {"Vehicles", "Polar Products", "Polar"},
	"RCP_SandbikeGenerator_PolarCap_6_Recipe":              {"Vehicles", "Polar Products", "Polar"},
	"RCP_SandbikeHull_7_Recipe":                            {"Vehicles", "Polar Products", "Polar"},
	"RCP_SandbikeHull_Insulated_6_Recipe":                  {"Vehicles", "Polar Products", "Polar"},
	"RCP_SandbikeInventory_7_Recipe":                       {"Vehicles", "Polar Products", "Polar"},
	"RCP_SandbikeLocomotion_7_Recipe":                      {"Vehicles", "Polar Products", "Polar"},
	"RCP_SandbikeScanner_7_Recipe":                         {"Vehicles", "Polar Products", "Polar"},
	"RCP_TreadwheelGenerator_PolarCap_6_Recipe":            {"Vehicles", "Polar Products", "Polar"},
	"RCP_TreadwheelHull_Insulated_6_Recipe":                {"Vehicles", "Polar Products", "Polar"},
}
