package skills

import "testing"

// The table the Skills tab groups by (skill-trees.json): five schools of three trees, 108 skills, each listed once, each a module of the catalog in the school its tree belongs to.
func TestTreeTableHasFiveSchoolsOfThreeTreesAndEverySkillOnce(t *testing.T) {
	schools, other := TreeTable()
	if len(schools) != 5 || len(Schools) != 5 {
		t.Fatalf("%d schools in the table, %d in the catalog's list", len(schools), len(Schools))
	}
	seen := map[string]string{}
	total := 0
	for i, s := range schools {
		if s.Key != Schools[i].Key {
			t.Errorf("school %d is %q, the catalog's order has %q", i, s.Key, Schools[i].Key)
		}
		if len(s.Trees) != 3 {
			t.Errorf("%s has %d trees, want 3", s.Key, len(s.Trees))
		}
		for ti, tr := range s.Trees {
			if tr.Name == "" || len(tr.Skills) < 6 || len(tr.Skills) > 9 {
				t.Errorf("%s tree %d %q has %d skills", s.Key, ti, tr.Name, len(tr.Skills))
			}
			for oi, k := range tr.Skills {
				total++
				m, ok := Lookup(k.ID)
				if !ok {
					t.Errorf("%s is in a tree and not in the catalog", k.ID)
					continue
				}
				if m.Category != s.Key {
					t.Errorf("%s is in the %s tree %q and the catalog files it under %s", k.ID, s.Key, tr.Name, m.Category)
				}
				if prev, dup := seen[k.ID]; dup {
					t.Errorf("%s is listed twice (%s and %s/%s)", k.ID, prev, s.Key, tr.Name)
				}
				seen[k.ID] = s.Key + "/" + tr.Name
				if Kind(k.ID) == "Key" {
					t.Errorf("%s is a key row, not a skill of a tree", k.ID)
				}
				pl, ok := PlaceOf(k.ID)
				if !ok || pl.School != s.Key || pl.Tree != ti || pl.Order != oi || pl.Top != (oi == 0) {
					t.Errorf("%s: place %+v, want %s tree %d order %d", k.ID, pl, s.Key, ti, oi)
				}
			}
		}
	}
	if total != 108 {
		t.Errorf("%d skills in trees, want 108", total)
	}
	if len(other) != 7 {
		t.Errorf("%d skills outside every tree in the table, want the 7 the game keeps hidden", len(other))
	}
}

// Every module of the catalog resolves: a skill of a tree, a key row of its school (the fourth group), or one of the skills the game keeps outside the trees (Hidden). The game's duplicate
// Explorer6 is in no tree, so it resolves to Other as a module the catalog does not know.
func TestEveryCatalogModuleResolvesToATreeAKeyGroupOrOther(t *testing.T) {
	keys, trees, hidden := 0, 0, 0
	for _, m := range All() {
		pl, ok := PlaceOf(m.ID)
		switch {
		case ok && pl.Tree == KeysTree:
			keys++
			if Kind(m.ID) != "Key" || pl.School != m.Category {
				t.Errorf("%s: %+v is not a key row of its school", m.ID, pl)
			}
		case ok:
			trees++
			if pl.School != m.Category || pl.Tree < 0 || pl.Tree > 2 {
				t.Errorf("%s: %+v", m.ID, pl)
			}
		default:
			hidden++
			if m.Category != "Hidden" {
				t.Errorf("%s (school %s) resolves to no tree and no key group", m.ID, m.Category)
			}
		}
	}
	if keys != 30 || trees != 108 || hidden != 7 {
		t.Errorf("keys %d, tree skills %d, hidden %d; want 30, 108 and 7", keys, trees, hidden)
	}
	if _, ok := PlaceOf("Skills.Attribute.Explorer6"); ok {
		t.Error("the game's duplicate Explorer6 must not be in a tree")
	}
	if _, ok := Lookup("Skills.Attribute.Explorer6"); ok {
		t.Error("the catalog is expected to omit Explorer6; the table's comment and the Skills tab rely on it")
	}
}

// Each key row is in exactly one place, the keys of a school are six in id order, and the names of a school's groups are its three trees then the keys.
func TestKeyRowsAreTheFourthGroupAndTheNamesFollow(t *testing.T) {
	for _, s := range Schools {
		names := TreeNames(s.Key)
		if len(names) != 4 || names[3] != KeysName {
			t.Fatalf("%s: names %v", s.Key, names)
		}
		var n int
		for _, m := range All() {
			if pl, ok := PlaceOf(m.ID); ok && pl.School == s.Key && pl.Tree == KeysTree {
				if pl.Order != n {
					t.Errorf("%s: key order %d, want %d", m.ID, pl.Order, n)
				}
				n++
			}
		}
		if n != 6 {
			t.Errorf("%s has %d key rows, want 6", s.Key, n)
		}
	}
	if TreeNames("Hidden") != nil || Trees("Nobody") != nil {
		t.Error("a key that is not a school has no trees")
	}
}

// Pictures: every skill of a tree has a picture key of the fixed form but Control Space, which the game gives none; a hostile id has none.
func TestPictureKeysHaveTheFixedFormAndOnlyControlSpaceHasNone(t *testing.T) {
	schools, other := TreeTable()
	check := func(k TreeSkill) {
		if k.Icon == "" {
			if k.ID != "Skills.Ability.ControlSpace" {
				t.Errorf("%s has no picture", k.ID)
			}
			return
		}
		if len(k.Icon) != 6 || k.Icon[:3] != "sk-" {
			t.Errorf("%s: picture key %q", k.ID, k.Icon)
		}
		if IconKey(k.ID) != k.Icon {
			t.Errorf("%s: IconKey %q, table %q", k.ID, IconKey(k.ID), k.Icon)
		}
	}
	for _, s := range schools {
		for _, tr := range s.Trees {
			for _, k := range tr.Skills {
				check(k)
			}
		}
	}
	for _, k := range other {
		check(k)
	}
	if IconKey("Skills.Perk.<img src=x>") != "" || IconKey("Skills.Attribute.Explorer6") != "" {
		t.Error("a module the table does not list has no picture")
	}
}

// The type chips of the page are the game's own words. A tree skill has one in the table, agreeing with its id's kind (Perk is a Technique, or a spice effect where the game says so); a key row and a
// module the table never saw still get one from the id.
func TestEveryTreeSkillHasATypeThatAgreesWithItsKind(t *testing.T) {
	schools, _ := TreeTable()
	ok := map[string][]string{"Ability": {"Ability"}, "Attribute": {"Passive"}, "Science": {"Passive"}, "Perk": {"Technique", "Spice effect"}, "Spice": {"Spice effect"}}
	for _, s := range schools {
		for _, tr := range s.Trees {
			for _, k := range tr.Skills {
				allowed, known := ok[Kind(k.ID)]
				good := false
				for _, a := range allowed {
					good = good || a == k.Type
				}
				if !known || !good || TypeOf(k.ID) != k.Type {
					t.Errorf("%s: kind %q, type %q", k.ID, Kind(k.ID), k.Type)
				}
			}
		}
	}
	if TypeOf("Skills.Key.Trooper1") != "Key" || TypeOf("Skills.Perk.Whatever") != "Technique" || TypeOf("Skills.Attribute.Explorer6") != "Passive" || TypeOf("nonsense") != "" {
		t.Error("the type of a module outside the table follows its id")
	}
}
