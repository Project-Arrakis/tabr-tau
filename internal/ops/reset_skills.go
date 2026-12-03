package ops

import (
	"fmt"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/skills"
)

// playableSchool says whether a catalog category is one of the five schools the Skills tab lists with ranks. The Hidden group (skills the
// game grants by itself) and modules the catalog omits are not part of a reset, as they are not part of "Max all skills".
func playableSchool(category string) bool {
	for _, s := range skills.Schools {
		if s.Key == category {
			return true
		}
	}
	return false
}

// resettableSkills are the catalog modules of the five schools that hold points, in the catalog's order. A reset puts exactly these at rank 0;
// the Skills tab shows their number, and the reset counts them again inside its own edit. With tree >= 0 and a school key only the modules of that one
// tree (or, for skills.KeysTree, that school's key rows) are listed: the reset of one tree card.
func resettableSkills(spentBy map[string]int64, tree int, school string) []skills.Module {
	var out []skills.Module
	for _, m := range skills.All() {
		if playableSchool(m.Category) && spentBy[m.ID] > 0 && inSkillScope(m, tree, school) {
			out = append(out, m)
		}
	}
	return out
}

// inSkillScope says whether a module is in the scope of a request: the whole catalog (tree < 0 and no school), a school (tree < 0), or one tree of a school.
func inSkillScope(m skills.Module, tree int, school string) bool {
	if school != "" && school != "all" && m.Category != school {
		return false
	}
	if tree < 0 {
		return true
	}
	pl, ok := skills.PlaceOf(m.ID)
	return ok && pl.School == m.Category && pl.Tree == tree
}

// skillScope reads the optional school and tree of a bulk skill request. A tree is a number from 0 to skills.KeysTree and needs one of the five schools, never "all".
func skillScope(a Args) (school string, tree int, err error) {
	school, tree = a.Str("school"), -1
	if _, has := a["tree"]; !has {
		return school, tree, nil
	}
	if !playableSchool(school) {
		return "", 0, apierr.New(apierr.ErrBadArgument, "a tree needs one of the five schools")
	}
	n, err := a.IntRange("tree", 0, int64(skills.KeysTree))
	if err != nil {
		return "", 0, err
	}
	return school, int(n), nil
}

// ResetSkills puts every skill module of the five schools at rank 0, or with school and tree only those of one tree card (args expected: the number of modules the page showed and the person
// confirmed; charge: also give the points back to the unspent points, the same box as the per-skill rank control). It is the per-skill edit
// (setModuleTx) applied to each module that holds points, in one transaction, so the points and the unspent count stay consistent in exactly
// the way Set rank keeps them. Hidden modules, modules the catalog does not know, the level, the XP and the total of skill points are not
// touched. The modules are read inside the edit; a count that is not the confirmed one is refused with a conflict and nothing is written.
func (o *Ops) ResetSkills(a Args) (any, error) {
	expected, err := expectedCount(a)
	if err != nil {
		return nil, err
	}
	charge, err := strictBool(a, "charge", false)
	if err != nil {
		return nil, err
	}
	school, tree, err := skillScope(a)
	if err != nil {
		return nil, err
	}
	if _, has := a["tree"]; !has && school != "" {
		return nil, apierr.New(apierr.ErrBadArgument, "a reset covers every school, or one tree of a school")
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var changed int64
	what := "reset skills"
	if tree >= 0 {
		what = fmt.Sprintf("reset skills: %s tree %d", school, tree+1)
	}
	if _, err := o.S.Mutate(what, func(m *save.Mut) error {
		if _, _, err := characterLevel(m, p.Pawn); err != nil {
			return err
		}
		spentBy, err := savedModules(m, p.Pawn)
		if err != nil {
			return err
		}
		set := resettableSkills(spentBy, tree, school)
		if int64(len(set)) != expected {
			return resetMismatch("the number of skills", int64(len(set)), expected)
		}
		for _, mod := range set {
			if _, _, err := setModuleTx(m, p.Pawn, mod.ID, 0, charge); err != nil {
				return err
			}
		}
		changed = int64(len(set))
		if charge {
			m.Desc = fmt.Sprintf("%s (%d changed, points given back)", what, changed)
		} else {
			m.Desc = fmt.Sprintf("%s (%d changed)", what, changed)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return resetAnswer(changed, nil), nil
}
