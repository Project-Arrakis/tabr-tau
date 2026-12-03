package skills

import (
	_ "embed"
	"encoding/json"
	"sort"
)

// skill-trees.json is the table the Skills tab groups by: for each of the five schools its three trees in the order the game lists them, and in each tree
// its skills in display order (the top skill first, then the rest in the order of the game's grid: column, then row), with the neutral key of the
// skill's picture (static/skill-pictures/, map.json). It was made from the game's own tables (DT_TrainingModules, DT_SkillTreeBlockNames) with the picture
// extract of #1487. The game's tables carry no column that says which tree a skill belongs to, so the membership was derived from the prerequisites:
// a tree is the group of skills connected, through the prerequisite links, to the skill the tree's capstone key gates, and each school splits into exactly three such
// groups, one per tree name; the names and counts agree with the console's own skill cards. `other` lists the skills the game keeps outside every tree
// (SkillArea Hidden) that have a picture. The game's table holds one more row than the console lists, Skills.Attribute.Explorer6 ("Cartographer"), which has
// the same grid cell and picture as Skills.Attribute.Explorer1 and which the console's catalog leaves out on purpose; it is not in a tree here, so no skill is
// listed twice, and a save that holds it shows it in Other like any module the catalog does not know.
//
// The key rows (Skills.Key.*, six per school) are not skills of a tree: they gate the schools and the trees' top skills. They form a fourth group, KeysTree,
// that is derived from the catalog (a module of a school whose id has the kind Key) and not listed in the file.
//
//go:embed skill-trees.json
var treesRaw []byte

// KeysTree is the index of the group of a school's key rows, after its three trees.
const KeysTree = 3

// KeysName is the display name of that group.
const KeysName = "School keys"

// TreeSkill is one skill of a tree, in display order. Icon is the neutral key of its picture ("" when it has none).
type TreeSkill struct {
	ID   string `json:"id"`
	Type string `json:"type"` // the game's word for what it is: Ability, Passive, Technique or Spice effect (from its cost curve; "" for a skill the table lists only for its picture)
	Icon string `json:"icon"`
}

// Tree is one tree of a school.
type Tree struct {
	Name   string      `json:"name"`
	Skills []TreeSkill `json:"skills"`
}

// SchoolTrees is a school's trees.
type SchoolTrees struct {
	Key   string `json:"key"`
	Trees []Tree `json:"trees"`
}

type treeFile struct {
	Schools []SchoolTrees `json:"schools"`
	Other   []TreeSkill   `json:"other"`
}

// Place says where a module is shown: its school, the index of its tree (KeysTree for a key row, -1 for none), its place in the tree and whether it is the tree's top skill.
type Place struct {
	School string
	Tree   int
	Order  int
	Top    bool
}

var (
	treeTable  treeFile
	placeOf    map[string]Place
	iconOf     map[string]string
	typeOfID   map[string]string
	schoolTree map[string][]Tree
)

// buildTrees reads the table; skills.go's init calls it once the catalog is loaded, because the key rows come from the catalog.
func buildTrees() {
	if err := json.Unmarshal(treesRaw, &treeTable); err != nil {
		panic("skills: skill-trees.json is not valid: " + err.Error())
	}
	placeOf = map[string]Place{}
	iconOf = map[string]string{}
	typeOfID = map[string]string{}
	schoolTree = map[string][]Tree{}
	for _, s := range treeTable.Schools {
		schoolTree[s.Key] = s.Trees
		for ti, t := range s.Trees {
			for oi, k := range t.Skills {
				placeOf[k.ID] = Place{School: s.Key, Tree: ti, Order: oi, Top: oi == 0}
				if k.Icon != "" {
					iconOf[k.ID] = k.Icon
				}
				typeOfID[k.ID] = k.Type
			}
		}
	}
	for _, k := range treeTable.Other {
		if k.Icon != "" {
			iconOf[k.ID] = k.Icon
		}
	}
	// the key rows of each school, in id order, are the fourth group
	var keys []Module
	for _, m := range mods {
		if Kind(m.ID) == "Key" && isSchool(m.Category) {
			keys = append(keys, m)
		}
	}
	sort.SliceStable(keys, func(i, j int) bool { return keys[i].ID < keys[j].ID })
	next := map[string]int{}
	for _, m := range keys {
		placeOf[m.ID] = Place{School: m.Category, Tree: KeysTree, Order: next[m.Category]}
		next[m.Category]++
	}
}

func isSchool(key string) bool {
	for _, s := range Schools {
		if s.Key == key {
			return true
		}
	}
	return false
}

// PlaceOf says where a module is shown. ok is false for a module in no tree and no key group (the skills the game keeps outside the trees, and modules the catalog does not know).
func PlaceOf(id string) (Place, bool) { p, ok := placeOf[id]; return p, ok }

// Trees lists a school's three trees in the game's order (nil for a key that is not a school).
func Trees(school string) []Tree { return schoolTree[school] }

// TreeNames lists the names of a school's groups: its three trees, then KeysName.
func TreeNames(school string) []string {
	ts := schoolTree[school]
	if ts == nil {
		return nil
	}
	out := make([]string, 0, len(ts)+1)
	for _, t := range ts {
		out = append(out, t.Name)
	}
	return append(out, KeysName)
}

// TypeOf is the word the page's type chip shows for a module: the game's own (Ability, Passive, Technique, Spice effect) where the table has it, else the one the
// id's kind stands for (Attribute and Science are Passive, Perk is Technique, Spice is Spice effect), and Key for a key row.
func TypeOf(id string) string {
	if t := typeOfID[id]; t != "" {
		return t
	}
	switch Kind(id) {
	case "Ability":
		return "Ability"
	case "Attribute", "Science":
		return "Passive"
	case "Perk":
		return "Technique"
	case "Spice":
		return "Spice effect"
	case "Key":
		return "Key"
	}
	return ""
}

// IconKey is the neutral key of a module's picture, "" when it has none.
func IconKey(id string) string { return iconOf[id] }

// TreeTable is the embedded table as it is read, for the tests. The slices must not be changed.
func TreeTable() (schools []SchoolTrees, other []TreeSkill) {
	return treeTable.Schools, treeTable.Other
}
