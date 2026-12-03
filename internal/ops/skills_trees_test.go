package ops

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/skills"
)

// The Skills tab groups by tree (#1418): every row says where it is shown, and the bulk ops can be limited to one tree card, with the same points rule as one rank.

func skillRows(t *testing.T, o *Ops) (map[string]SkillRow, map[string]any) {
	t.Helper()
	r, err := o.Skills()
	if err != nil {
		t.Fatal(err)
	}
	m := r.(map[string]any)
	by := map[string]SkillRow{}
	for _, s := range m["modules"].([]SkillRow) {
		by[s.ID] = s
	}
	return by, m
}

func TestSkillsRowsSayWhereTheyAreShown(t *testing.T) {
	o := resetSkillOps(t, 45)
	by, m := skillRows(t, o)
	if e := by["Skills.Ability.EnergyCapsule"]; e.Tree != 0 || e.Order != 0 || !e.Top || e.School != "Trooper" || e.Type != "Ability" {
		t.Errorf("the top skill of Gunnery: %+v", e)
	}
	if b := by["Skills.Perk.BodyShots"]; b.Tree != 0 || b.Top || b.Order <= 0 || b.Type != "Technique" {
		t.Errorf("a skill of Gunnery: %+v", b)
	}
	if k := by["Skills.Key.Trooper1"]; k.Tree != skills.KeysTree || k.Type != "Key" || k.Top {
		t.Errorf("a key row is in the fourth group: %+v", k)
	}
	if c := by["Skills.Ability.ControlSpace"]; c.Tree != -1 || c.School != "Hidden" {
		t.Errorf("a hidden skill is in no tree: %+v", c)
	}
	if e := by["Skills.Attribute.Explorer6"]; e.Tree != -1 || e.School != "Other" || e.Known {
		t.Errorf("the game's duplicate Explorer6 is in no tree and is listed once, as a module the catalog does not know: %+v", e)
	}
	trees := m["trees"].(map[string][]string)
	if len(trees) != 5 || strings.Join(trees["Trooper"], "|") != "Gunnery|Suspensor Training|Tactical Tech|School keys" {
		t.Errorf("trees: %v", trees)
	}
	// every row of the five schools is in a tree or the key group; only the hidden skills and the unknown modules are not
	for id, s := range by {
		if s.Tree < 0 && s.School != "Hidden" && s.School != "Other" {
			t.Errorf("%s (%s) is in no tree", id, s.School)
		}
		if s.Tree >= 0 && int(s.Tree) >= len(trees[s.School]) {
			t.Errorf("%s: tree %d of %s", id, s.Tree, s.School)
		}
	}
	// the rows of one tree, in order, are the tree's skills once each
	seen := map[int]bool{}
	for _, s := range by {
		if s.School == "Trooper" && s.Tree == 0 {
			if seen[s.Order] {
				t.Errorf("two skills of Gunnery at place %d", s.Order)
			}
			seen[s.Order] = true
		}
	}
	if len(seen) != 9 {
		t.Errorf("Gunnery shows %d skills, want 9", len(seen))
	}
}

// Gunnery's ids and what it costs to max them all, from the ladder, less what the save holds.
func gunnery(t *testing.T) (ids []string, full int64) {
	t.Helper()
	for _, tr := range skills.Trees("Trooper")[:1] {
		for _, k := range tr.Skills {
			mod, _ := skills.Lookup(k.ID)
			p, _ := skills.Points(mod, mod.MaxLevel)
			ids = append(ids, k.ID)
			full += int64(p)
		}
	}
	return
}

func TestMaxSkillsOneTreeLeavesTheRestAndTheUnspentPoints(t *testing.T) {
	o := resetSkillOps(t, 45)
	ids, _ := gunnery(t)
	r, err := o.MaxSkills(Args{"school": "Trooper", "tree": 0.0})
	if err != nil {
		t.Fatal(err)
	}
	if r.(map[string]any)["changed"].(int) != 9 {
		t.Fatalf("answer %v", r)
	}
	for _, id := range ids {
		mod, _ := skills.Lookup(id)
		want, _ := skills.Points(mod, mod.MaxLevel)
		if got := moduleSpent(t, o, id); got.(int64) != int64(want) {
			t.Errorf("%s = %v, want %d", id, got, want)
		}
	}
	if got := moduleSpent(t, o, "Skills.Ability.Hypersprint"); got.(int64) != 3 {
		t.Errorf("a skill of another tree is untouched: %v", got)
	}
	if got := moduleSpent(t, o, "Skills.Ability.ControlSpace"); got.(int64) != 2 {
		t.Errorf("a hidden skill is untouched: %v", got)
	}
	if unspentNow(t, o) != 45 {
		t.Errorf("without charge the unspent points do not change: %d", unspentNow(t, o))
	}
}

func TestMaxSkillsWithChargeTakesThePointsAndRefusesWhenShort(t *testing.T) {
	_, full := gunnery(t)
	need := full - 2 // BodyShots already holds 2 points
	o := resetSkillOps(t, int(need))
	r, err := o.MaxSkills(Args{"school": "Trooper", "tree": 0.0, "charge": true})
	if err != nil {
		t.Fatal(err)
	}
	m := r.(map[string]any)
	if m["charged"].(int64) != need || m["unspentAfter"].(int64) != 0 || unspentNow(t, o) != 0 {
		t.Fatalf("answer %v, unspent %d, need %d", m, unspentNow(t, o), need)
	}
	// one point short: refused with the numbers, nothing changed
	o = resetSkillOps(t, int(need)-1)
	before := digest(t, o, nil, -99)
	_, err = o.MaxSkills(Args{"school": "Trooper", "tree": 0.0, "charge": true})
	if !errors.Is(err, apierr.ErrBadArgument) || !strings.Contains(err.Error(), "Max needs") || !strings.Contains(err.Error(), "Nothing changed") {
		t.Fatalf("a short balance is refused with the numbers: %v", err)
	}
	if digest(t, o, nil, -99) != before {
		t.Error("a refused Max changed the save")
	}
	// a charge that is not true or false is refused, not read as false
	if _, err := o.MaxSkills(Args{"school": "Trooper", "tree": 0.0, "charge": "yes"}); !errors.Is(err, apierr.ErrBadArgument) {
		t.Errorf("charge must be a boolean: %v", err)
	}
}

func TestMaxSkillsScopeIsChecked(t *testing.T) {
	o := resetSkillOps(t, 45)
	for _, a := range []Args{
		{"school": "all", "tree": 0.0}, {"school": "Hidden", "tree": 0.0}, {"school": "Trooper", "tree": 4.0}, {"school": "Trooper", "tree": -1.0}, {"school": "Trooper", "tree": 0.5}, {"school": "Nobody"},
	} {
		if _, err := o.MaxSkills(a); !errors.Is(err, apierr.ErrBadArgument) {
			t.Errorf("%v: %v", a, err)
		}
	}
}

func TestResetSkillsOneTreeGivesTheirPointsBack(t *testing.T) {
	o := resetSkillOps(t, 45)
	if n := resetCountShown(t, o); n != 2 {
		t.Fatalf("resetCount %d", n)
	}
	// Gunnery holds BodyShots (2 points); the other learned skill is in another school
	if _, err := o.ResetSkills(Args{"expected": 2.0, "school": "Trooper", "tree": 0.0}); !errors.Is(err, apierr.ErrConflict) {
		t.Fatalf("a count that is not the tree's is a conflict: %v", err)
	}
	if moduleSpent(t, o, "Skills.Perk.BodyShots").(int64) != 2 {
		t.Fatal("a refused reset changed the save")
	}
	r, err := o.ResetSkills(Args{"expected": 1.0, "school": "Trooper", "tree": 0.0, "charge": true})
	if err != nil {
		t.Fatal(err)
	}
	if r.(map[string]any)["changed"].(int64) != 1 {
		t.Fatalf("answer %v", r)
	}
	if moduleSpent(t, o, "Skills.Perk.BodyShots").(int64) != 0 || moduleSpent(t, o, "Skills.Ability.Hypersprint").(int64) != 3 {
		t.Error("only the tree's skill went back to rank 0")
	}
	if unspentNow(t, o) != 47 {
		t.Errorf("the 2 points came back: %d", unspentNow(t, o))
	}
	// a tree without a school, a school without a tree, and "all" are refused
	for _, a := range []Args{{"expected": 1.0, "tree": 0.0}, {"expected": 1.0, "school": "Trooper"}, {"expected": 1.0, "school": "all", "tree": 0.0}, {"expected": 1.0, "school": "Trooper", "tree": 9.0}} {
		if _, err := o.ResetSkills(a); !errors.Is(err, apierr.ErrBadArgument) {
			t.Errorf("%v: %v", a, err)
		}
	}
}

func TestSetSkillModuleRanksSetsSeveralInOneEdit(t *testing.T) {
	o := resetSkillOps(t, 45)
	// BodyShots 2 -> 9 points (rank 3) costs 7; Hypersprint 3 -> 0 gives 3 back
	r, err := o.SetSkillModule(Args{"ranks": map[string]any{"Skills.Perk.BodyShots": 3.0, "Skills.Ability.Hypersprint": 0.0}, "charge": true})
	if err != nil {
		t.Fatal(err)
	}
	m := r.(map[string]any)
	if m["changed"].(int) != 2 || m["unspentBefore"].(int64) != 45 || m["unspentAfter"].(int64) != 41 || unspentNow(t, o) != 41 {
		t.Fatalf("answer %v, unspent %d", m, unspentNow(t, o))
	}
	if moduleSpent(t, o, "Skills.Perk.BodyShots").(int64) != 9 || moduleSpent(t, o, "Skills.Ability.Hypersprint").(int64) != 0 {
		t.Error("both modules were set")
	}
}

func TestSetSkillModuleRanksIsAllOrNothing(t *testing.T) {
	o := resetSkillOps(t, 5)
	before := digest(t, o, nil, -99)
	for name, a := range map[string]Args{
		"an unknown module":      {"ranks": map[string]any{"Skills.Perk.BodyShots": 3.0, "Skills.Perk.NoSuchThing": 1.0}},
		"a rank the skill lacks": {"ranks": map[string]any{"Skills.Perk.BodyShots": 4.0}},
		"a fraction":             {"ranks": map[string]any{"Skills.Perk.BodyShots": 1.5}},
		"a hostile id":           {"ranks": map[string]any{`Skills.Perk.BodyShots")":{"x`: 1.0}},
		"nothing":                {"ranks": map[string]any{}},
		"not an object":          {"ranks": []any{"Skills.Perk.BodyShots"}},
		"module and ranks":       {"module": "Skills.Perk.BodyShots", "ranks": map[string]any{"Skills.Perk.BodyShots": 1.0}},
		"charge that is no bool": {"ranks": map[string]any{"Skills.Perk.BodyShots": 1.0}, "charge": 1.0},
		"a charge it cannot pay": {"ranks": map[string]any{"Skills.Perk.BodyShots": 3.0, "Skills.Ability.Hypersprint": 3.0, "Skills.Ability.Blindspot": 3.0}, "charge": true},
	} {
		if _, err := o.SetSkillModule(a); err == nil {
			t.Errorf("%s: no error", name)
		}
		if digest(t, o, nil, -99) != before {
			t.Fatalf("%s: the save changed", name)
		}
	}
	// 201 well-formed ids (the length check comes before the id check): the cap itself is what refuses it, and nothing changes
	tooMany := map[string]any{}
	for i := 0; i <= maxSkillRanks; i++ {
		tooMany[fmt.Sprintf("Skills.Perk.Extra%d", i)] = 0.0
	}
	if len(tooMany) != maxSkillRanks+1 {
		t.Fatalf("the test batch has %d entries", len(tooMany))
	}
	_, err := o.SetSkillModule(Args{"ranks": tooMany})
	if !errors.Is(err, apierr.ErrBadArgument) || !strings.Contains(err.Error(), "1 to 200") {
		t.Errorf("a batch over the bound is refused by the bound: %v", err)
	}
	if digest(t, o, nil, -99) != before {
		t.Fatal("the over-long batch changed the save")
	}
}

// A batch that is affordable as a whole is not refused for the order of its ids: Blindspot (an Ability, sorted first) costs 2 and the unspent points are 0, but BodyShots (a Perk, sorted later)
// lowered to 0 gives 2 back. The raise waits for the lowering.
func TestSetSkillModuleRanksChargedMixedBatchDoesNotDependOnIDOrder(t *testing.T) {
	o := resetSkillOps(t, 0)
	r, err := o.SetSkillModule(Args{"ranks": map[string]any{"Skills.Ability.Blindspot": 1.0, "Skills.Perk.BodyShots": 0.0}, "charge": true})
	if err != nil {
		t.Fatal(err)
	}
	if m := r.(map[string]any); m["changed"].(int) != 2 || m["unspentBefore"].(int64) != 0 || m["unspentAfter"].(int64) != 0 {
		t.Fatalf("answer %v", m)
	}
	if moduleSpent(t, o, "Skills.Ability.Blindspot").(int64) != 2 || moduleSpent(t, o, "Skills.Perk.BodyShots").(int64) != 0 {
		t.Error("both modules were set")
	}
	// one point short in total is still refused, with nothing changed
	o = resetSkillOps(t, 0)
	before := digest(t, o, nil, -99)
	if _, err := o.SetSkillModule(Args{"ranks": map[string]any{"Skills.Ability.Blindspot": 1.0, "Skills.Perk.BodyShots": 1.0, "Skills.Ability.Hypersprint": 3.0}, "charge": true}); err == nil || !strings.Contains(err.Error(), "not enough unspent skill points") {
		t.Fatalf("a batch that is short in total is refused: %v", err)
	}
	if digest(t, o, nil, -99) != before {
		t.Fatal("a refused batch changed the save")
	}
}
