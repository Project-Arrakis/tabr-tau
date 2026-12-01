package ops

// Research entries of game 1.6.0.0 that the word rules of researchCategory and researchProductGroup get wrong, and the Polar tab (#1342).
//
// The 1.6.0.0 Research screen has a ninth tab, POLAR, whose categories are Water Discipline, Combat, Construction and Exploration. The game's tech-tree
// nodes (Content/Dune/Systems/TechKnowledge/Data/TechTreeNodes, read from Steam build 26983797 with the trainer's `pakread dumpassets`, read-only)
// sort into a folder per category (Combat, Construction, Exploration, Uniques, Vehicles, WaterDiscipline) and, below it, a folder per tier (Salvage, Copper,
// Iron, Steel, Aluminum, Duraluminum, T6); the 1.6.0.0 content of the polar chapter sits in folders named Chapter4. The table lists the nodes of those
// folders and the other new Combat and Exploration nodes of the chapter's armor and consumables: the save's key of each (a recipe node is RCP_ and its
// m_RecipeID, a group node its asset name, a building node BLD_<name>_Patent, where <name> is the placeable's name without the chapter prefix and _Placeable: a 1.6.0.0
// save checked on 2026-12-01 lists BLD_AmmoContainer_Patent, BLD_ComponentsContainer_Patent, BLD_FastRefinery_Patent, BLD_IsotopeGenerator_Patent, BLD_MedicalContainer_Patent,
// BLD_OreContainer_Patent, BLD_SandContainer_Patent, BLD_SchematicContainer_Patent and BLD_SuperCooler_Patent for the nodes DA_BLD_C4<name>_Placeable, and has the sets IceRefinery_Patent,
// PolarFabricator_Patent and WaterTower_Patent learned, so those three keys follow the same rule but were not in its list), the category its folder gives, and the product
// group (the tier folder; "Polar Products" for the Chapter4 folders, which have no tier folder). Tab "Polar" is set only where the folder and the
// operator's screenshot of the tab agree (Construction has 11 nodes in its Chapter4 folder and the tab shows 11; the tab's Water Discipline holds the
// water tower). The nodes carry no tab or category of their own: the game's category table (SDT_TechTreeCategories) is an empty schema table in the
// pak, so the rest of the tab's membership is an open question (see the pull request of #1342).
type researchNode struct{ category, group, tab string }

var gameResearch = map[string]researchNode{
	"BLD_WaterTower_Patent":                                {"Water Discipline", "Polar Products", "Polar"},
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
	"DA_GRP_ChromiumBuggy":                                 {"Vehicles", "Polar Products", ""},
	"DA_GRP_ChromiumSandbike":                              {"Vehicles", "Polar Products", ""},
	"DA_GRP_ExplorationSuit_Choam_06":                      {"Combat", "Plastanium Products", ""},
	"DA_GRP_Insulated_Combat_Choam_Heavy06":                {"Combat", "Plastanium Products", ""},
	"DA_GRP_Insulated_Combat_Choam_Light06":                {"Combat", "Plastanium Products", ""},
	"RCP_B1C4_Unique_Consumable_Recipe":                    {"Exploration", "Plastanium Products", ""},
	"RCP_B1C4_Unique_Consumable_T2_Recipe":                 {"Exploration", "Plastanium Products", ""},
	"RCP_BuggyBoost_7_Recipe":                              {"Vehicles", "Polar Products", ""},
	"RCP_BuggyChassis_7_Recipe":                            {"Vehicles", "Polar Products", ""},
	"RCP_BuggyEngine_7_Recipe":                             {"Vehicles", "Polar Products", ""},
	"RCP_BuggyGenerator_PolarCap_6_Recipe":                 {"Vehicles", "Polar Products", ""},
	"RCP_BuggyHullBack_7_Recipe":                           {"Vehicles", "Polar Products", ""},
	"RCP_BuggyHullBackExtra_7_Recipe":                      {"Vehicles", "Polar Products", ""},
	"RCP_BuggyHullFront_7_Recipe":                          {"Vehicles", "Polar Products", ""},
	"RCP_BuggyHullFront_Insulated_6_Recipe":                {"Vehicles", "Polar Products", ""},
	"RCP_BuggyInventory_7_Recipe":                          {"Vehicles", "Polar Products", ""},
	"RCP_BuggyLocomotion_7_Recipe":                         {"Vehicles", "Polar Products", ""},
	"RCP_BuggyMining_Polarcap_6_Recipe":                    {"Vehicles", "Polar Products", ""},
	"RCP_BuggyWaterStorage_1_Recipe":                       {"Vehicles", "Polar Products", ""},
	"RCP_BuggyWaterStorage_Unique_1_Recipe":                {"Vehicles", "Polar Products", ""},
	"RCP_ExplorationSuit_Choam_06_Boots_Recipe":            {"Combat", "Plastanium Products", ""},
	"RCP_ExplorationSuit_Choam_06_Gloves_Recipe":           {"Combat", "Plastanium Products", ""},
	"RCP_ExplorationSuit_Choam_06_Mask_Recipe":             {"Combat", "Plastanium Products", ""},
	"RCP_ExplorationSuit_Choam_06_Top_Recipe":              {"Combat", "Plastanium Products", ""},
	"RCP_Insulated_Combat_Choam_Heavy06_Bottom_Recipe":     {"Combat", "Plastanium Products", ""},
	"RCP_Insulated_Combat_Choam_Heavy06_Gloves_Recipe":     {"Combat", "Plastanium Products", ""},
	"RCP_Insulated_Combat_Choam_Heavy06_Helmet_Recipe":     {"Combat", "Plastanium Products", ""},
	"RCP_Insulated_Combat_Choam_Heavy06_Shoes_Recipe":      {"Combat", "Plastanium Products", ""},
	"RCP_Insulated_Combat_Choam_Heavy06_Top_Recipe":        {"Combat", "Plastanium Products", ""},
	"RCP_Insulated_Combat_Choam_Light06_Boots_Recipe":      {"Combat", "Plastanium Products", ""},
	"RCP_Insulated_Combat_Choam_Light06_Bottom_Recipe":     {"Combat", "Plastanium Products", ""},
	"RCP_Insulated_Combat_Choam_Light06_Gloves_Recipe":     {"Combat", "Plastanium Products", ""},
	"RCP_Insulated_Combat_Choam_Light06_Helmet_Recipe":     {"Combat", "Plastanium Products", ""},
	"RCP_Insulated_Combat_Choam_Light06_Top_Recipe":        {"Combat", "Plastanium Products", ""},
	"RCP_OrnithopterLightGenerator_PolarCap_6_Recipe":      {"Vehicles", "Polar Products", ""},
	"RCP_OrnithopterLightHullFront_Insulated_6_Recipe":     {"Vehicles", "Polar Products", ""},
	"RCP_OrnithopterLightWaterStorage_1_Recipe":            {"Vehicles", "Polar Products", ""},
	"RCP_OrnithopterLightWaterStorage_Unique_1_Recipe":     {"Vehicles", "Polar Products", ""},
	"RCP_OrnithopterMediumGenerator_PolarCap_6_Recipe":     {"Vehicles", "Polar Products", ""},
	"RCP_OrnithopterMediumHullFront_Insulated_6_Recipe":    {"Vehicles", "Polar Products", ""},
	"RCP_OrnithopterMediumWaterStorage_1_Recipe":           {"Vehicles", "Polar Products", ""},
	"RCP_OrnithopterMediumWaterStorage_Unique_1_Recipe":    {"Vehicles", "Polar Products", ""},
	"RCP_OrnithopterTransportGenerator_PolarCap_6_Recipe":  {"Vehicles", "Polar Products", ""},
	"RCP_OrnithopterTransportHullFront_Insulated_6_Recipe": {"Vehicles", "Polar Products", ""},
	"RCP_SandbikeBoost_7_Recipe":                           {"Vehicles", "Polar Products", ""},
	"RCP_SandbikeChassis_7_Recipe":                         {"Vehicles", "Polar Products", ""},
	"RCP_SandbikeEngine_7_Recipe":                          {"Vehicles", "Polar Products", ""},
	"RCP_SandbikeGenerator_PolarCap_6_Recipe":              {"Vehicles", "Polar Products", ""},
	"RCP_SandbikeHull_7_Recipe":                            {"Vehicles", "Polar Products", ""},
	"RCP_SandbikeHull_Insulated_6_Recipe":                  {"Vehicles", "Polar Products", ""},
	"RCP_SandbikeInventory_7_Recipe":                       {"Vehicles", "Polar Products", ""},
	"RCP_SandbikeLocomotion_7_Recipe":                      {"Vehicles", "Polar Products", ""},
	"RCP_SandbikeScanner_7_Recipe":                         {"Vehicles", "Polar Products", ""},
	"RCP_TreadwheelGenerator_PolarCap_6_Recipe":            {"Vehicles", "Polar Products", ""},
	"RCP_TreadwheelHull_Insulated_6_Recipe":                {"Vehicles", "Polar Products", ""},
	"RCP_WaterContainerVehicle_Recipe":                     {"Vehicles", "Polar Products", ""},
}
