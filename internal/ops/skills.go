package ops

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/Project-Arrakis/tabr-tau/internal/apierr"
	"github.com/Project-Arrakis/tabr-tau/internal/save"
	"github.com/Project-Arrakis/tabr-tau/internal/skills"
)

const (
	moduleDataPath = "$.FLevelComponent[1].ModuleData"
	unspentPath    = "$.FLevelComponent[1].UnspentSkillPoints"
	maxUnspent     = 100000 // the console's limit when it sets unspent points
)

var moduleKeyRe = regexp.MustCompile(`^\(TagName="(Skills\.[^"]+)"\)$`)

// modulePath is the JSON path of one module inside ModuleData. The module key in a save is `(TagName="Skills.Perk.X")`, quotes and
// all; the id must already have passed skills.ValidID, so it holds nothing that could end the quoted key early.
func modulePath(id string) string {
	return moduleDataPath + `."(TagName=\"` + id + `\")"`
}

// SkillRow is one skill module of the character.
type SkillRow struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	School string `json:"school"` // Trooper, Mentat, Planetologist, BeneGesserit, Swordmaster, Hidden or Other
	Kind   string `json:"kind"`
	Type   string `json:"type"` // the type chip: Ability, Passive, Technique, Spice effect or Key (skills.TypeOf)
	Rank   int    `json:"rank"`
	Max    int    `json:"max"`
	Spent  int64  `json:"spent"`
	Ladder []int  `json:"ladder"`
	Known  bool   `json:"known"` // in the console's catalog (its ranks and costs are known)
	// Where the Skills tab shows it (skills/trees.go): the index of its tree in the school's list (skills.KeysTree for a key row, -1 for a skill in no tree), its place in the tree, and whether it is the tree's top skill.
	Tree  int  `json:"tree"`
	Order int  `json:"order"`
	Top   bool `json:"top"`
}

// Skills is the character's skill modules as the console's Skill Browser lists them, with the point totals. Spent is what the
// modules' SkillPointsSpent adds up to; the save does not guarantee that spent plus unspent equals the total (some skills are
// granted free), so none of the three is derived from the others.
func (o *Ops) Skills() (any, error) {
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	r, _ := o.S.One(`select json_extract(f.components,'$.FLevelComponent[1].TotalSkillPoints') total,
			json_extract(f.components,'$.FLevelComponent[1].UnspentSkillPoints') unspent
		from actor_fgl_entities a join fgl_entities f on f.entity_id=a.entity_id
		where a.actor_id=? and a.slot_name='DuneCharacter' and json_valid(f.components, 8)
			and json_type(f.components,'$.FLevelComponent[1].ModuleData') is not null`, p.Pawn)
	if len(r) == 0 {
		return nil, errors.New("this save has no skill record for the character")
	}
	spentBy, err := savedModules(o.S, p.Pawn)
	if err != nil {
		return nil, err
	}
	var spentTotal int64
	for _, n := range spentBy {
		spentTotal += n
	}
	rows := make([]SkillRow, 0, len(spentBy))
	seen := map[string]bool{}
	for _, m := range skills.All() {
		seen[m.ID] = true
		sp := spentBy[m.ID]
		row := SkillRow{ID: m.ID, Name: skills.DisplayName(m), School: m.Category, Kind: skills.Kind(m.ID), Type: skills.TypeOf(m.ID), Rank: skills.Rank(int(sp), m, true), Max: m.MaxLevel, Spent: sp, Ladder: m.PointLadder, Known: true, Tree: -1}
		if pl, ok := skills.PlaceOf(m.ID); ok && pl.School == m.Category {
			row.Tree, row.Order, row.Top = pl.Tree, pl.Order, pl.Top
		}
		rows = append(rows, row)
	}
	// modules the save has and the catalog omits are listed, not hidden, but their ranks are not known
	var extra []string
	for id := range spentBy {
		if !seen[id] {
			extra = append(extra, id)
		}
	}
	sort.Strings(extra)
	for _, id := range extra {
		sp := spentBy[id]
		name := id
		if i := strings.LastIndex(id, "."); i >= 0 {
			name = id[i+1:]
		}
		rows = append(rows, SkillRow{ID: id, Name: name, School: "Other", Kind: skills.Kind(id), Type: skills.TypeOf(id), Rank: skills.Rank(int(sp), skills.Module{}, false), Spent: sp, Known: false, Tree: -1})
	}
	total, _ := toInt(r["total"])
	unspent, _ := toInt(r["unspent"])
	trees := map[string][]string{}
	for _, sc := range skills.Schools {
		trees[sc.Key] = skills.TreeNames(sc.Key)
	}
	return map[string]any{"total": total, "unspent": unspent, "spent": spentTotal, "modules": rows, "schools": skills.Schools, "trees": trees, "resetCount": int64(len(resettableSkills(spentBy, -1, "")))}, nil
}

// rowQuerier is what a read needs: the save itself outside an edit, the edit's own handle inside one.
type rowQuerier interface {
	Query(q string, args ...any) ([]save.Row, error)
}

// savedModules is what the character's ModuleData holds: the points spent, by module id. Keys that are not a skill tag are ignored.
func savedModules(q rowQuerier, pawn int64) (map[string]int64, error) {
	saved, err := q.Query(`select m.key k, json_extract(m.value,'$.SkillPointsSpent') s
		from actor_fgl_entities a join fgl_entities f on f.entity_id=a.entity_id,
			json_each(f.components,'`+moduleDataPath+`') m
		where a.actor_id=? and a.slot_name='DuneCharacter' and json_valid(f.components, 8)`, pawn)
	if err != nil {
		return nil, err
	}
	spentBy := map[string]int64{}
	for _, s := range saved {
		m := moduleKeyRe.FindStringSubmatch(fmt.Sprint(s["k"]))
		if m == nil {
			continue
		}
		n, _ := toInt(s["s"])
		spentBy[m[1]] = n
	}
	return spentBy, nil
}

// characterLevel reads the character's level entity inside an edit.
func characterLevel(m *save.Mut, pawn int64) (entity any, unspent int64, err error) {
	rows, err := m.Query(`select f.entity_id id, json_extract(f.components,'`+unspentPath+`') unspent
		from actor_fgl_entities a join fgl_entities f on f.entity_id=a.entity_id
		where a.actor_id=? and a.slot_name='DuneCharacter' and json_valid(f.components, 8)
			and json_type(f.components,'$.FLevelComponent[1].ModuleData') is not null`, pawn)
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return nil, 0, errors.New("this save has no skill record for the character")
	}
	u, ok := toInt(rows[0]["unspent"])
	if !ok {
		return nil, 0, errors.New("this save has no skill record for the character")
	}
	return rows[0]["id"], u, nil
}

// setModuleTx sets one module to a rank by writing the points that rank costs (cumulative). With charge the difference is taken
// from, or given back to, the unspent points. It returns the points before and after.
func setModuleTx(m *save.Mut, pawn int64, id string, rank int, charge bool) (before, after int64, err error) {
	mod, known := skills.Lookup(id)
	if !known {
		return 0, 0, fmt.Errorf("%s is not in the skill catalog, so its ranks and costs are not known", id)
	}
	points, ok := skills.Points(mod, rank)
	if !ok {
		return 0, 0, fmt.Errorf("%s has ranks 0 to %d", id, mod.MaxLevel)
	}
	ent, unspent, err := characterLevel(m, pawn)
	if err != nil {
		return 0, 0, err
	}
	cur, err := m.Query(`select json_extract(components,'`+modulePath(id)+`.SkillPointsSpent') s from fgl_entities where entity_id=?`, ent)
	if err != nil {
		return 0, 0, err
	}
	var had bool
	if len(cur) > 0 {
		before, had = toInt(cur[0]["s"])
	}
	after = int64(points)
	if charge {
		if unspent-(after-before) < 0 {
			return 0, 0, fmt.Errorf("%w: %s needs %d more than you have", errUnspentShort, id, after-before-unspent)
		}
		if _, err := m.Exec(`update fgl_entities set components=jsonb_set(components,'`+unspentPath+`', ?) where entity_id=?`, unspent-(after-before), ent); err != nil {
			return 0, 0, err
		}
	}
	if had {
		_, err = m.Exec(`update fgl_entities set components=jsonb_set(components, ?, ?) where entity_id=?`, modulePath(id)+".SkillPointsSpent", after, ent)
	} else {
		_, err = m.Exec(`update fgl_entities set components=jsonb_set(components, ?, jsonb(?)) where entity_id=?`, modulePath(id), fmt.Sprintf(`{"SkillPointsSpent":%d}`, after), ent)
	}
	return before, after, err
}

// errUnspentShort is the refusal of setModuleTx when a charged raise costs more than the unspent points; nothing was written for that module.
var errUnspentShort = errors.New("not enough unspent skill points")

// maxSkillRanks bounds the number of modules one batch of ranks may name; the game has 145.
const maxSkillRanks = 200

// SetSkillModule sets a skill module to a rank (args module, level; charge to pay for it from, or refund it to, the unspent
// points; the console's own control does not touch the points, so the default does not either). With ranks (an object of module id to rank, instead
// of module and level) it sets several modules in one edit, each exactly as the single form does, charge included: the Skills tab's Undo of a tree
// or school Max or Reset puts the ranks back this way, so one change is one edit and one backup, never a string of them.
func (o *Ops) SetSkillModule(a Args) (any, error) {
	if _, batch := a["ranks"]; batch {
		return o.setSkillRanks(a)
	}
	id := a.Str("module")
	if !skills.ValidID(id) {
		return nil, apierr.New(apierr.ErrBadArgument, "invalid skill module")
	}
	rank, err := a.IntRange("level", 0, 100)
	if err != nil {
		return nil, err
	}
	charge := a.Bool("charge", false)
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var before, after int64
	if _, err := o.S.Mutate(fmt.Sprintf("skill %s rank %d", id, rank), func(m *save.Mut) (e error) {
		before, after, e = setModuleTx(m, p.Pawn, id, int(rank), charge)
		return
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "pointsBefore": before, "pointsAfter": after}, nil
}

// setSkillRanks is the batch form of SetSkillModule: args ranks (module id -> rank) and charge. Every id must be a module of the catalog and every rank one it has; one that is
// not refuses the whole request before anything is written. The modules are set inside one edit (setModuleTx for each; with charge, raises the unspent points cannot pay yet come after the lowerings), and with charge the unspent points must
// cover the whole batch, or nothing is changed.
func (o *Ops) setSkillRanks(a Args) (any, error) {
	if a.Str("module") != "" {
		return nil, apierr.New(apierr.ErrBadArgument, "give module and level, or ranks, not both")
	}
	charge, err := strictBool(a, "charge", false)
	if err != nil {
		return nil, err
	}
	raw, ok := a["ranks"].(map[string]any)
	if !ok || len(raw) == 0 || len(raw) > maxSkillRanks {
		return nil, apierr.Newf(apierr.ErrBadArgument, "ranks must name 1 to %d skills", maxSkillRanks)
	}
	ids := make([]string, 0, len(raw))
	want := map[string]int{}
	for id := range raw {
		mod, known := skills.Lookup(id)
		if !skills.ValidID(id) || !known {
			return nil, apierr.New(apierr.ErrBadArgument, "invalid skill module")
		}
		r, err := Args(raw).IntRange(id, 0, int64(mod.MaxLevel))
		if err != nil {
			return nil, apierr.Newf(apierr.ErrBadArgument, "%s has ranks 0 to %d", id, mod.MaxLevel)
		}
		ids = append(ids, id)
		want[id] = int(r)
	}
	sort.Strings(ids)
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var changed int
	var unspentBefore, unspentAfter int64
	if _, err := o.S.Mutate(fmt.Sprintf("skills: set the ranks of %d skills", len(ids)), func(m *save.Mut) error {
		_, unspentBefore, err = characterLevel(m, p.Pawn)
		if err != nil {
			return err
		}
		// A raise that the unspent points cannot pay for yet waits until every other module is set (the lowerings give points back), so a batch that is affordable as a whole is
		// never refused for the order of its ids. setModuleTx writes nothing for a module it refuses, so deferring one is safe.
		var later []string
		for pass := 0; pass < 2; pass++ {
			todo := ids
			if pass == 1 {
				todo = later
			}
			for _, id := range todo {
				before, after, err := setModuleTx(m, p.Pawn, id, want[id], charge)
				if errors.Is(err, errUnspentShort) && pass == 0 {
					later = append(later, id)
					continue
				}
				if err != nil {
					return err
				}
				if before != after {
					changed++
				}
			}
		}
		_, unspentAfter, err = characterLevel(m, p.Pawn)
		return err
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "changed": changed, "unspentBefore": unspentBefore, "unspentAfter": unspentAfter}, nil
}

// SetSkillPoints sets the unspent skill points (0 to 100,000, the console's limit). Nothing else in the level record changes.
func (o *Ops) SetSkillPoints(a Args) (any, error) {
	n, err := a.IntRange("points", 0, maxUnspent)
	if err != nil {
		return nil, err
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	var before int64
	if _, err := o.S.Mutate(fmt.Sprintf("unspent skill points = %d", n), func(m *save.Mut) error {
		ent, cur, err := characterLevel(m, p.Pawn)
		if err != nil {
			return err
		}
		before = cur
		if cur == n {
			return nil
		}
		_, err = m.Exec(`update fgl_entities set components=jsonb_set(components,'`+unspentPath+`', ?) where entity_id=?`, n, ent)
		return err
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "before": before, "after": n}, nil
}

// RestoreStarterSkills raises a school's starter skills (its first Key skill and first ability, as the console's preset does) to
// rank 1 when they are lower. It never lowers anything and does not touch the unspent points.
func (o *Ops) RestoreStarterSkills(a Args) (any, error) {
	school := a.Str("school")
	starters := skills.StarterSkills(school)
	if len(starters) == 0 {
		return nil, apierr.New(apierr.ErrBadArgument, "unknown school")
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	changed := 0
	if _, err := o.S.Mutate("restore starter skills: "+school, func(m *save.Mut) error {
		for _, s := range starters {
			ent, _, err := characterLevel(m, p.Pawn)
			if err != nil {
				return err
			}
			mod, _ := skills.Lookup(s.ID)
			cur, err := m.Query(`select json_extract(components,'`+modulePath(s.ID)+`.SkillPointsSpent') s from fgl_entities where entity_id=?`, ent)
			if err != nil {
				return err
			}
			var spent int64
			if len(cur) > 0 {
				spent, _ = toInt(cur[0]["s"])
			}
			if skills.Rank(int(spent), mod, true) >= s.Rank {
				continue
			}
			if _, _, err := setModuleTx(m, p.Pawn, s.ID, s.Rank, false); err != nil {
				return err
			}
			changed++
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "changed": changed}, nil
}

// MaxSkills sets every skill module of a school (args school: its key, or "all" for the five schools) to its highest rank; with a tree (a number from 0 to
// skills.KeysTree, and a school) only the modules of that tree card. It does not touch the unspent points unless charge is true: then the points the ranks cost are
// taken from the unspent points, and when those do not cover them nothing is changed and the refusal says how many are missing (Max with Pay for changes on, the same
// rule as a single rank of the same box). The cost is what setModuleTx takes for each module: the ladder's points for the highest rank less what the module holds.
func (o *Ops) MaxSkills(a Args) (any, error) {
	school := a.Str("school")
	valid := school == "all"
	for _, s := range skills.Schools {
		valid = valid || s.Key == school
	}
	if !valid {
		return nil, apierr.New(apierr.ErrBadArgument, "unknown school")
	}
	school, tree, err := skillScope(a)
	if err != nil {
		return nil, err
	}
	charge, err := strictBool(a, "charge", false)
	if err != nil {
		return nil, err
	}
	p, err := o.player()
	if err != nil {
		return nil, err
	}
	changed := 0
	var need, unspent int64
	what := "max skills: " + school
	if tree >= 0 {
		what = fmt.Sprintf("max skills: %s tree %d", school, tree+1)
	}
	if _, err := o.S.Mutate(what, func(m *save.Mut) error {
		_, unspent, err = characterLevel(m, p.Pawn)
		if err != nil {
			return err
		}
		spentBy, err := savedModules(m, p.Pawn)
		if err != nil {
			return err
		}
		var set []skills.Module
		for _, mod := range skills.All() {
			if !playableSchool(mod.Category) || !inSkillScope(mod, tree, school) {
				continue
			}
			if skills.Rank(int(spentBy[mod.ID]), mod, true) >= mod.MaxLevel {
				continue
			}
			full, _ := skills.Points(mod, mod.MaxLevel)
			need += int64(full) - spentBy[mod.ID]
			set = append(set, mod)
		}
		if charge && need > unspent {
			return apierr.Newf(apierr.ErrBadArgument, "Max needs %d skill points and %d are unspent. Nothing changed.", need, unspent)
		}
		for _, mod := range set {
			if _, _, err := setModuleTx(m, p.Pawn, mod.ID, mod.MaxLevel, charge); err != nil {
				return err
			}
			changed++
		}
		return nil
	}); err != nil {
		return nil, err
	}
	out := map[string]any{"ok": true, "changed": changed}
	if charge {
		out["charged"] = need
		out["unspentBefore"] = unspent
		out["unspentAfter"] = unspent - need
	}
	return out, nil
}
